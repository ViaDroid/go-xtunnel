package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"go-xtunnel/pkg/config"
	"go-xtunnel/pkg/logger"
	"go-xtunnel/pkg/protocol"
)

// Server represents the tunnel server
type Server struct {
	config       *config.ServerConfig
	logger       *logger.Logger
	server       *http.Server
	upgrader     websocket.Upgrader
	clients      sync.Map // map[string]*ClientConnection
	portMappings sync.Map // map[string]*PortMapping
	BufferSize   int      // Buffer size for tunnel forwarding
}

// ClientConnection represents a connected client
type ClientConnection struct {
	ID           string
	Conn         *websocket.Conn
	Tunnels      map[string]*TunnelConnection
	PortMappings map[string]*PortMapping
	Logger       *logger.Logger
	mu           sync.RWMutex
}

// TunnelConnection represents an active tunnel
type TunnelConnection struct {
	ID         string
	LocalConn  net.Conn
	RemoteConn net.Conn
	Logger     *logger.Logger
}

// PortMapping represents a server-side port mapping
type PortMapping struct {
	ID             string
	ServerPort     int
	ClientHost     string
	ClientPort     int
	Listener       net.Listener
	Client         *ClientConnection
	Logger         *logger.Logger
	ctx            context.Context
	cancel         context.CancelFunc
	pendingTunnels sync.Map // map[string]*TunnelConnection - waiting for client connection
}

// NewServer creates a new server instance
func NewServer(config *config.ServerConfig, logger *logger.Logger) *Server {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return true // Allow all origins for now
		},
	}

	return &Server{
		config:     config,
		logger:     logger,
		upgrader:   upgrader,
		BufferSize: 32 * 1024, // Default buffer size, can be changed for tuning
	}
}

// Start starts the server
func (s *Server) Start(ctx context.Context) error {
	mux := http.NewServeMux()

	// WebSocket endpoint for tunnel connections
	mux.HandleFunc("/tunnel", s.handleTunnel)

	// Health check endpoint
	mux.HandleFunc("/health", s.handleHealth)

	// API endpoints
	mux.HandleFunc("/api/status", s.handleStatus)

	addr := fmt.Sprintf("%s:%d", s.config.Host, s.config.Port)
	s.server = &http.Server{
		Addr:    addr,
		Handler: mux,
	}

	s.logger.Info("Server starting", "address", addr)

	if err := s.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return fmt.Errorf("server failed to start: %w", err)
	}

	return nil
}

// Shutdown gracefully shuts down the server
func (s *Server) Shutdown(ctx context.Context) error {
	// Close all client connections
	s.clients.Range(func(key, value interface{}) bool {
		if client, ok := value.(*ClientConnection); ok {
			client.Conn.Close()
		}
		return true
	})

	return s.server.Shutdown(ctx)
}

// handleTunnel handles WebSocket tunnel connections
func (s *Server) handleTunnel(w http.ResponseWriter, r *http.Request) {
	conn, err := s.upgrader.Upgrade(w, r, nil)
	if err != nil {
		s.logger.Error("Failed to upgrade connection", "error", err)
		return
	}

	clientID := generateClientID()
	client := &ClientConnection{
		ID:           clientID,
		Conn:         conn,
		Tunnels:      make(map[string]*TunnelConnection),
		PortMappings: make(map[string]*PortMapping),
		Logger:       s.logger.WithFields("client_id", clientID),
	}

	s.clients.Store(clientID, client)
	client.Logger.Info("Client connected")

	// Handle client connection in goroutine
	go s.handleClient(client)
}

// handleClient handles individual client connections
func (s *Server) handleClient(client *ClientConnection) {
	defer func() {
		s.clients.Delete(client.ID)

		// Clean up port mappings
		client.mu.Lock()
		for _, mapping := range client.PortMappings {
			mapping.cancel()
			s.portMappings.Delete(mapping.ID)
		}
		client.mu.Unlock()

		client.Conn.Close()
		client.Logger.Info("Client disconnected")
	}()

	for {
		var msg protocol.Message
		if err := client.Conn.ReadJSON(&msg); err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				client.Logger.Error("WebSocket error", "error", err)
			}
			break
		}

		if err := s.handleMessage(client, &msg); err != nil {
			client.Logger.Error("Failed to handle message", "error", err, "type", msg.Type)
		}
	}
}

// handleMessage processes messages from clients
func (s *Server) handleMessage(client *ClientConnection, msg *protocol.Message) error {
	switch msg.Type {
	case protocol.MessageTypeTunnelRequest:
		return s.handleTunnelRequest(client, msg)
	case protocol.MessageTypeData:
		return s.handleDataMessage(client, msg)
	case protocol.MessageTypeTunnelClose:
		return s.handleTunnelClose(client, msg)
	case protocol.MessageTypePortMappingRequest:
		return s.handlePortMappingRequest(client, msg)
	case protocol.MessageTypeReverseConnectResponse:
		return s.handleReverseConnectResponse(client, msg)
	case protocol.MessageTypePing:
		return s.handlePing(client, msg)
	case protocol.MessageTypePong:
		// Just acknowledge pong, no action needed
		client.Logger.Debug("Received pong")
		return nil
	default:
		return fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

// handlePing handles ping messages from clients
func (s *Server) handlePing(client *ClientConnection, msg *protocol.Message) error {
	// Send pong response
	return s.sendMessage(client, protocol.MessageTypePong, nil)
}

// handleTunnelRequest creates a new tunnel
func (s *Server) handleTunnelRequest(client *ClientConnection, msg *protocol.Message) error {
	var req protocol.TunnelRequest
	if err := json.Unmarshal(msg.Payload, &req); err != nil {
		return fmt.Errorf("failed to unmarshal tunnel request: %w", err)
	}

	client.Logger.Info("Creating tunnel",
		"tunnel_id", req.TunnelID,
		"remote_host", req.RemoteHost,
		"remote_port", req.RemotePort)

	// Connect to the target service
	targetAddr := net.JoinHostPort(req.RemoteHost, fmt.Sprintf("%d", req.RemotePort))
	timeout := s.config.ConnectionTimeout
	if timeout == 0 {
		timeout = 10 * time.Second // Default to 10 seconds if not set
	}
	remoteConn, err := net.DialTimeout("tcp", targetAddr, timeout)
	if err != nil {
		// Send error response
		response := protocol.TunnelResponse{
			TunnelID: req.TunnelID,
			Success:  false,
			Error:    err.Error(),
		}
		return s.sendMessage(client, protocol.MessageTypeTunnelResponse, response)
	}

	// Store tunnel connection
	tunnel := &TunnelConnection{
		ID:         req.TunnelID,
		RemoteConn: remoteConn,
		Logger:     client.Logger.WithFields("tunnel_id", req.TunnelID),
	}

	client.mu.Lock()
	client.Tunnels[req.TunnelID] = tunnel
	client.mu.Unlock()

	// Send success response
	response := protocol.TunnelResponse{
		TunnelID: req.TunnelID,
		Success:  true,
	}

	if err := s.sendMessage(client, protocol.MessageTypeTunnelResponse, response); err != nil {
		remoteConn.Close()
		return err
	}

	// Start forwarding data from remote connection to client
	go s.forwardFromRemote(client, tunnel)

	return nil
}

// handleDataMessage forwards data to the remote connection
func (s *Server) handleDataMessage(client *ClientConnection, msg *protocol.Message) error {
	var data protocol.DataMessage
	if err := json.Unmarshal(msg.Payload, &data); err != nil {
		return fmt.Errorf("failed to unmarshal data message: %w", err)
	}

	client.mu.RLock()
	tunnel, exists := client.Tunnels[data.TunnelID]
	client.mu.RUnlock()

	if !exists {
		return fmt.Errorf("tunnel not found: %s", data.TunnelID)
	}

	// For forward tunnels, write to RemoteConn; for reverse tunnels, write to LocalConn
	var targetConn net.Conn
	if tunnel.RemoteConn != nil {
		// Forward tunnel: client -> server -> remote service
		targetConn = tunnel.RemoteConn
	} else if tunnel.LocalConn != nil {
		// Reverse tunnel: client service -> server -> external client
		targetConn = tunnel.LocalConn
	} else {
		return fmt.Errorf("tunnel has no active connection: %s", data.TunnelID)
	}

	_, err := targetConn.Write(data.Data)
	return err
}

// handleTunnelClose closes a tunnel
func (s *Server) handleTunnelClose(client *ClientConnection, msg *protocol.Message) error {
	var closeMsg protocol.TunnelClose
	if err := json.Unmarshal(msg.Payload, &closeMsg); err != nil {
		return fmt.Errorf("failed to unmarshal tunnel close: %w", err)
	}

	client.mu.Lock()
	tunnel, exists := client.Tunnels[closeMsg.TunnelID]
	if exists {
		delete(client.Tunnels, closeMsg.TunnelID)
	}
	client.mu.Unlock()

	if exists {
		// Close the appropriate connection based on tunnel type
		if tunnel.RemoteConn != nil {
			tunnel.RemoteConn.Close()
		}
		if tunnel.LocalConn != nil {
			tunnel.LocalConn.Close()
		}
		tunnel.Logger.Info("Tunnel closed")
	}

	return nil
}

// forwardFromRemote forwards data from remote connection to client
func (s *Server) forwardFromRemote(client *ClientConnection, tunnel *TunnelConnection) {
	if tunnel.RemoteConn == nil {
		tunnel.Logger.Error("Cannot forward from nil remote connection")
		return
	}
	defer tunnel.RemoteConn.Close()

	buffer := make([]byte, s.BufferSize)
	for {
		n, err := tunnel.RemoteConn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				tunnel.Logger.Error("Failed to read from remote", "error", err)
			}
			break
		}

		if n > 0 {
			data := protocol.DataMessage{
				TunnelID: tunnel.ID,
				Data:     buffer[:n],
			}

			if err := s.sendMessage(client, protocol.MessageTypeData, data); err != nil {
				tunnel.Logger.Error("Failed to send data to client", "error", err)
				break
			}
		}
	}

	// Notify client that tunnel is closed
	closeMsg := protocol.TunnelClose{
		TunnelID: tunnel.ID,
	}
	s.sendMessage(client, protocol.MessageTypeTunnelClose, closeMsg)
}

// sendMessage sends a message to the client
func (s *Server) sendMessage(client *ClientConnection, msgType string, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	msg := protocol.Message{
		Type:    msgType,
		Payload: data,
	}

	return client.Conn.WriteJSON(msg)
}

// handleHealth handles health check requests
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}

// handleStatus handles status requests
func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"status": "running",
		"clients": func() int {
			count := 0
			s.clients.Range(func(key, value interface{}) bool {
				count++
				return true
			})
			return count
		}(),
		"uptime": time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// handlePortMappingRequest handles port mapping requests from clients
func (s *Server) handlePortMappingRequest(client *ClientConnection, msg *protocol.Message) error {
	var req protocol.PortMappingRequest
	if err := json.Unmarshal(msg.Payload, &req); err != nil {
		return fmt.Errorf("failed to unmarshal port mapping request: %w", err)
	}

	client.Logger.Info("Creating port mapping",
		"mapping_id", req.MappingID,
		"server_port", req.ServerPort,
		"client_host", req.ClientHost,
		"client_port", req.ClientPort)

	// Check if port is already in use
	s.portMappings.Range(func(key, value interface{}) bool {
		if mapping, ok := value.(*PortMapping); ok && mapping.ServerPort == req.ServerPort {
			response := protocol.PortMappingResponse{
				MappingID: req.MappingID,
				Success:   false,
				Error:     fmt.Sprintf("port %d is already in use", req.ServerPort),
			}
			s.sendMessage(client, protocol.MessageTypePortMappingResponse, response)
			return false
		}
		return true
	})

	// Start listening on the server port
	listener, err := net.Listen("tcp", fmt.Sprintf(":%d", req.ServerPort))
	if err != nil {
		response := protocol.PortMappingResponse{
			MappingID: req.MappingID,
			Success:   false,
			Error:     err.Error(),
		}
		return s.sendMessage(client, protocol.MessageTypePortMappingResponse, response)
	}

	ctx, cancel := context.WithCancel(context.Background())
	mapping := &PortMapping{
		ID:         req.MappingID,
		ServerPort: req.ServerPort,
		ClientHost: req.ClientHost,
		ClientPort: req.ClientPort,
		Listener:   listener,
		Client:     client,
		Logger:     client.Logger.WithFields("mapping_id", req.MappingID, "server_port", req.ServerPort),
		ctx:        ctx,
		cancel:     cancel,
	}

	// Store mapping
	s.portMappings.Store(req.MappingID, mapping)
	client.mu.Lock()
	client.PortMappings[req.MappingID] = mapping
	client.mu.Unlock()

	// Send success response
	response := protocol.PortMappingResponse{
		MappingID: req.MappingID,
		Success:   true,
	}

	if err := s.sendMessage(client, protocol.MessageTypePortMappingResponse, response); err != nil {
		listener.Close()
		s.portMappings.Delete(req.MappingID)
		client.mu.Lock()
		delete(client.PortMappings, req.MappingID)
		client.mu.Unlock()
		return err
	}

	// Start accepting connections on the server port
	go s.acceptMappingConnections(mapping)

	return nil
}

// acceptMappingConnections accepts connections for a port mapping
func (s *Server) acceptMappingConnections(mapping *PortMapping) {
	defer func() {
		mapping.Listener.Close()
		mapping.cancel()
		s.portMappings.Delete(mapping.ID)
		mapping.Client.mu.Lock()
		delete(mapping.Client.PortMappings, mapping.ID)
		mapping.Client.mu.Unlock()
		mapping.Logger.Info("Port mapping stopped")
	}()

	mapping.Logger.Info("Port mapping started, accepting connections")

	for {
		select {
		case <-mapping.ctx.Done():
			return
		default:
		}

		conn, err := mapping.Listener.Accept()
		if err != nil {
			if mapping.ctx.Err() != nil {
				// Context cancelled, normal shutdown
				return
			}
			mapping.Logger.Error("Failed to accept connection", "error", err)
			continue
		}

		// Handle each connection in a goroutine
		go s.handleMappingConnection(mapping, conn)
	}
}

// handleMappingConnection handles a new connection to a mapped port
func (s *Server) handleMappingConnection(mapping *PortMapping, conn net.Conn) {
	defer conn.Close()

	tunnelID := generateTunnelID()
	mapping.Logger.Info("New connection accepted", "tunnel_id", tunnelID)

	// Send reverse connect request to client
	reverseReq := protocol.ReverseConnect{
		TunnelID:   tunnelID,
		MappingID:  mapping.ID,
		ClientHost: mapping.ClientHost,
		ClientPort: mapping.ClientPort,
	}

	if err := s.sendMessage(mapping.Client, protocol.MessageTypeReverseConnect, reverseReq); err != nil {
		mapping.Logger.Error("Failed to send reverse connect request", "error", err)
		return
	}

	// Create tunnel connection for this mapping
	tunnel := &TunnelConnection{
		ID:        tunnelID,
		LocalConn: conn,
		Logger:    mapping.Logger.WithFields("tunnel_id", tunnelID),
	}

	// Store tunnel as pending (waiting for client to establish connection)
	mapping.pendingTunnels.Store(tunnelID, tunnel)

	// Wait for client to respond or timeout after 10 seconds
	timeout := time.NewTimer(10 * time.Second)
	defer timeout.Stop()

	// Poll for tunnel to be moved from pending to active
	for {
		select {
		case <-timeout.C:
			mapping.pendingTunnels.Delete(tunnelID)
			tunnel.Logger.Error("Timeout waiting for client connection")
			return
		default:
			// Check if tunnel is now active (moved from pending by handleReverseConnectResponse)
			mapping.Client.mu.RLock()
			_, isActive := mapping.Client.Tunnels[tunnelID]
			mapping.Client.mu.RUnlock()

			if isActive {
				goto startForwarding
			}
			time.Sleep(100 * time.Millisecond)
		}
	}

startForwarding:
	// Forward data from local connection to client
	buffer := make([]byte, s.BufferSize)
	for {
		n, err := conn.Read(buffer)
		if err != nil {
			if err != io.EOF {
				tunnel.Logger.Error("Failed to read from connection", "error", err)
			}
			break
		}

		if n > 0 {
			data := protocol.DataMessage{
				TunnelID: tunnelID,
				Data:     buffer[:n],
			}

			if err := s.sendMessage(mapping.Client, protocol.MessageTypeData, data); err != nil {
				tunnel.Logger.Error("Failed to send data to client", "error", err)
				break
			}
		}
	}

	// Clean up tunnel
	mapping.Client.mu.Lock()
	delete(mapping.Client.Tunnels, tunnelID)
	mapping.Client.mu.Unlock()

	// Notify client that tunnel is closed
	closeMsg := protocol.TunnelClose{
		TunnelID: tunnelID,
	}
	s.sendMessage(mapping.Client, protocol.MessageTypeTunnelClose, closeMsg)
}

// handleReverseConnectResponse handles responses to reverse connection requests
func (s *Server) handleReverseConnectResponse(client *ClientConnection, msg *protocol.Message) error {
	var response protocol.ReverseConnectResponse
	if err := json.Unmarshal(msg.Payload, &response); err != nil {
		return fmt.Errorf("failed to unmarshal reverse connect response: %w", err)
	}

	client.Logger.Debug("Received reverse connect response", "tunnel_id", response.TunnelID, "success", response.Success)

	if response.Success {
		// Find the pending tunnel and move it to active
		var foundMapping *PortMapping
		client.mu.RLock()
		for _, mapping := range client.PortMappings {
			if pendingTunnel, exists := mapping.pendingTunnels.Load(response.TunnelID); exists {
				foundMapping = mapping
				tunnel := pendingTunnel.(*TunnelConnection)

				// Move from pending to active
				mapping.pendingTunnels.Delete(response.TunnelID)
				client.Tunnels[response.TunnelID] = tunnel

				tunnel.Logger.Info("Reverse connection established successfully")
				break
			}
		}
		client.mu.RUnlock()

		if foundMapping == nil {
			return fmt.Errorf("no pending tunnel found for ID: %s", response.TunnelID)
		}
	} else {
		// Handle failure - clean up pending tunnel
		client.mu.Lock()
		for _, mapping := range client.PortMappings {
			if pendingTunnel, exists := mapping.pendingTunnels.Load(response.TunnelID); exists {
				tunnel := pendingTunnel.(*TunnelConnection)
				mapping.pendingTunnels.Delete(response.TunnelID)
				tunnel.LocalConn.Close()
				tunnel.Logger.Error("Reverse connection failed", "error", response.Error)
				break
			}
		}
		client.mu.Unlock()
	}

	return nil
}

// generateTunnelID generates a unique tunnel ID
func generateTunnelID() string {
	return fmt.Sprintf("tunnel_%d", time.Now().UnixNano())
}

// generateClientID generates a unique client ID
func generateClientID() string {
	return fmt.Sprintf("client_%d", time.Now().UnixNano())
}
