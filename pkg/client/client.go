package client

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"go-xtunnel/pkg/config"
	"go-xtunnel/pkg/logger"
	"go-xtunnel/pkg/protocol"
)

// Client represents the tunnel client
type Client struct {
	config      *config.ClientConfig
	logger      *logger.Logger
	conn        *websocket.Conn
	listener    net.Listener
	connections map[string]*LocalConnection
	mu          sync.RWMutex
	ctx         context.Context
	cancel      context.CancelFunc
}

// LocalConnection represents a local connection
type LocalConnection struct {
	ID       string
	Conn     net.Conn
	TunnelID string
	Logger   *logger.Logger
}

// NewClient creates a new client instance
func NewClient(config *config.ClientConfig, logger *logger.Logger) *Client {
	return &Client{
		config:      config,
		logger:      logger,
		connections: make(map[string]*LocalConnection),
	}
}

// Start starts the client
func (c *Client) Start(ctx context.Context) error {
	c.ctx, c.cancel = context.WithCancel(ctx)

	// Connect to server
	if err := c.connect(); err != nil {
		return fmt.Errorf("failed to connect to server: %w", err)
	}

	// Start message handler
	go c.handleMessages()

	// Start local listener
	if err := c.startLocalListener(); err != nil {
		return fmt.Errorf("failed to start local listener: %w", err)
	}

	c.logger.Info("Client started successfully")

	// Keep alive
	interval := c.config.PingInterval
	if interval == 0 {
		interval = 30 * time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := c.ping(); err != nil {
				c.logger.Error("Ping failed", "error", err)
				// Try to reconnect
				if err := c.reconnect(); err != nil {
					c.logger.Error("Reconnect failed", "error", err)
					return err
				}
			}
		}
	}
}

// Shutdown shuts down the client
func (c *Client) Shutdown(ctx context.Context) error {
	if c.cancel != nil {
		c.cancel()
	}

	// Close listener
	if c.listener != nil {
		c.listener.Close()
	}

	// Close all local connections
	c.mu.Lock()
	for _, localConn := range c.connections {
		localConn.Conn.Close()
	}
	c.mu.Unlock()

	// Close WebSocket connection
	if c.conn != nil {
		c.conn.Close()
	}

	return nil
}

// connect establishes WebSocket connection to server
func (c *Client) connect() error {
	u, err := url.Parse(c.config.ServerURL)
	if err != nil {
		return fmt.Errorf("invalid server URL: %w", err)
	}

	c.logger.Info("Connecting to server", "url", c.config.ServerURL)

	conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return fmt.Errorf("WebSocket dial failed: %w", err)
	}

	c.conn = conn
	c.logger.Info("Connected to server")
	return nil
}

// reconnect attempts to reconnect to the server
func (c *Client) reconnect() error {
	if c.conn != nil {
		c.conn.Close()
	}

	c.logger.Info("Attempting to reconnect...")

	for attempts := 0; attempts < 5; attempts++ {
		if err := c.connect(); err != nil {
			c.logger.Warn("Reconnect attempt failed", "attempt", attempts+1, "error", err)
			time.Sleep(time.Duration(attempts+1) * 2 * time.Second)
			continue
		}

		c.logger.Info("Reconnected successfully")
		go c.handleMessages()
		return nil
	}

	return fmt.Errorf("failed to reconnect after 5 attempts")
}

// startLocalListener starts listening on local port
func (c *Client) startLocalListener() error {
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", c.config.LocalPort))
	if err != nil {
		return fmt.Errorf("failed to listen on port %d: %w", c.config.LocalPort, err)
	}

	c.listener = listener
	c.logger.Info("Local listener started", "port", c.config.LocalPort)

	// Start accepting connections
	go c.acceptConnections()

	return nil
}

// acceptConnections accepts incoming connections
func (c *Client) acceptConnections() {
	defer c.listener.Close()

	for {
		conn, err := c.listener.Accept()
		if err != nil {
			if c.ctx.Err() != nil {
				// Context cancelled, normal shutdown
				return
			}
			c.logger.Error("Failed to accept connection", "error", err)
			continue
		}

		// Handle each connection in a goroutine
		go c.handleLocalConnection(conn)
	}
}

// handleLocalConnection handles a new local connection
func (c *Client) handleLocalConnection(conn net.Conn) {
	defer conn.Close()

	// Generate unique IDs
	tunnelID := generateTunnelID()
	connID := generateConnectionID()

	localConn := &LocalConnection{
		ID:       connID,
		Conn:     conn,
		TunnelID: tunnelID,
		Logger:   c.logger.WithFields("tunnel_id", tunnelID, "conn_id", connID),
	}

	// Store connection
	c.mu.Lock()
	c.connections[connID] = localConn
	c.mu.Unlock()

	// Clean up on exit
	defer func() {
		c.mu.Lock()
		delete(c.connections, connID)
		c.mu.Unlock()
		localConn.Logger.Info("Local connection closed")
	}()

	localConn.Logger.Info("New local connection accepted")

	// Send tunnel request to server
	request := protocol.TunnelRequest{
		TunnelID:   tunnelID,
		RemoteHost: c.config.RemoteHost,
		RemotePort: c.config.RemotePort,
	}

	if err := c.sendMessage(protocol.MessageTypeTunnelRequest, request); err != nil {
		localConn.Logger.Error("Failed to send tunnel request", "error", err)
		return
	}

	// Forward data from local connection to server
	buffer := make([]byte, 32*1024)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				localConn.Logger.Error("Failed to read from local connection", "error", err)
			}
			break
		}

		if n > 0 {
			data := protocol.DataMessage{
				TunnelID: tunnelID,
				Data:     buffer[:n],
			}

			if err := c.sendMessage(protocol.MessageTypeData, data); err != nil {
				localConn.Logger.Error("Failed to send data", "error", err)
				break
			}
		}
	}

	// Notify server that tunnel is closed
	closeMsg := protocol.TunnelClose{
		TunnelID: tunnelID,
	}
	c.sendMessage(protocol.MessageTypeTunnelClose, closeMsg)
}

// handleMessages handles incoming messages from server
func (c *Client) handleMessages() {
	defer c.conn.Close()

	for {
		var msg protocol.Message
		if err := c.conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				c.logger.Error("WebSocket error", "error", err)
			}
			break
		}

		if err := c.handleMessage(&msg); err != nil {
			c.logger.Error("Failed to handle message", "error", err, "type", msg.Type)
		}
	}
}

// handleMessage processes messages from server
func (c *Client) handleMessage(msg *protocol.Message) error {
	switch msg.Type {
	case protocol.MessageTypeTunnelResponse:
		return c.handleTunnelResponse(msg)
	case protocol.MessageTypeData:
		return c.handleDataMessage(msg)
	case protocol.MessageTypeTunnelClose:
		return c.handleTunnelClose(msg)
	case protocol.MessageTypePong:
		c.logger.Debug("Received pong")
		return nil
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

// handleTunnelResponse handles tunnel creation responses
func (c *Client) handleTunnelResponse(msg *protocol.Message) error {
	var response protocol.TunnelResponse
	if err := json.Unmarshal(msg.Payload, &response); err != nil {
		return fmt.Errorf("failed to unmarshal tunnel response: %w", err)
	}

	if response.Success {
		c.logger.Info("Tunnel created successfully", "tunnel_id", response.TunnelID)
	} else {
		c.logger.Error("Tunnel creation failed", "tunnel_id", response.TunnelID, "error", response.Error)
	}

	return nil
}

// handleDataMessage forwards data to local connection
func (c *Client) handleDataMessage(msg *protocol.Message) error {
	var data protocol.DataMessage
	if err := json.Unmarshal(msg.Payload, &data); err != nil {
		return fmt.Errorf("failed to unmarshal data message: %w", err)
	}

	// Find the local connection for this tunnel
	c.mu.RLock()
	var targetConn *LocalConnection
	for _, localConn := range c.connections {
		if localConn.TunnelID == data.TunnelID {
			targetConn = localConn
			break
		}
	}
	c.mu.RUnlock()

	if targetConn == nil {
		return fmt.Errorf("no local connection found for tunnel: %s", data.TunnelID)
	}

	// Write data to local connection
	_, err := targetConn.Conn.Write(data.Data)
	if err != nil {
		targetConn.Logger.Error("Failed to write to local connection", "error", err)
		return err
	}

	targetConn.Logger.Debug("Data forwarded to local connection", "size", len(data.Data))
	return nil
}

// handleTunnelClose handles tunnel close notifications
func (c *Client) handleTunnelClose(msg *protocol.Message) error {
	var closeMsg protocol.TunnelClose
	if err := json.Unmarshal(msg.Payload, &closeMsg); err != nil {
		return fmt.Errorf("failed to unmarshal tunnel close: %w", err)
	}

	// Find and close the local connection
	c.mu.Lock()
	var targetConn *LocalConnection
	for connID, localConn := range c.connections {
		if localConn.TunnelID == closeMsg.TunnelID {
			targetConn = localConn
			delete(c.connections, connID)
			break
		}
	}
	c.mu.Unlock()

	if targetConn != nil {
		targetConn.Conn.Close()
		targetConn.Logger.Info("Tunnel closed by server", "reason", closeMsg.Reason)
	}

	return nil
}

// sendMessage sends a message to the server
func (c *Client) sendMessage(msgType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	msg := protocol.Message{
		Type:    msgType,
		Payload: data,
	}

	return c.conn.WriteJSON(msg)
}

// ping sends a ping to keep connection alive
func (c *Client) ping() error {
	return c.sendMessage(protocol.MessageTypePing, nil)
}

// generateTunnelID generates a unique tunnel ID
func generateTunnelID() string {
	return fmt.Sprintf("tunnel_%d", time.Now().UnixNano())
}

// generateConnectionID generates a unique connection ID
func generateConnectionID() string {
	return fmt.Sprintf("conn_%d", time.Now().UnixNano())
}
