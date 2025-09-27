package protocol

// Message represents a protocol message
type Message struct {
	Type    string `json:"type"`
	Payload []byte `json:"payload"`
}

// Message types
const (
	MessageTypeTunnelRequest  = "tunnel_request"
	MessageTypeTunnelResponse = "tunnel_response"
	MessageTypeData           = "data"
	MessageTypeTunnelClose    = "tunnel_close"
	MessageTypePing           = "ping"
	MessageTypePong           = "pong"
)

// TunnelRequest represents a request to create a tunnel
type TunnelRequest struct {
	TunnelID   string `json:"tunnel_id"`
	RemoteHost string `json:"remote_host"`
	RemotePort int    `json:"remote_port"`
	Protocol   string `json:"protocol,omitempty"`
}

// TunnelResponse represents a response to a tunnel request
type TunnelResponse struct {
	TunnelID string `json:"tunnel_id"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}

// DataMessage represents data being forwarded through a tunnel
type DataMessage struct {
	TunnelID string `json:"tunnel_id"`
	Data     []byte `json:"data"`
}

// TunnelClose represents a tunnel close notification
type TunnelClose struct {
	TunnelID string `json:"tunnel_id"`
	Reason   string `json:"reason,omitempty"`
}
