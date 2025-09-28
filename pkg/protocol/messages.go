package protocol

// Message represents a protocol message
type Message struct {
	Type    string `json:"type"`
	Payload []byte `json:"payload"`
}

// Message types
const (
	MessageTypeTunnelRequest          = "tunnel_request"
	MessageTypeTunnelResponse         = "tunnel_response"
	MessageTypeData                   = "data"
	MessageTypeTunnelClose            = "tunnel_close"
	MessageTypePing                   = "ping"
	MessageTypePong                   = "pong"
	MessageTypePortMappingRequest     = "port_mapping_request"
	MessageTypePortMappingResponse    = "port_mapping_response"
	MessageTypeReverseConnect         = "reverse_connect"
	MessageTypeReverseConnectResponse = "reverse_connect_response"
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

// PortMappingRequest represents a request to create a server-side port mapping
type PortMappingRequest struct {
	MappingID   string `json:"mapping_id"`
	ServerPort  int    `json:"server_port"`
	ClientHost  string `json:"client_host"`
	ClientPort  int    `json:"client_port"`
	Protocol    string `json:"protocol,omitempty"`
	Description string `json:"description,omitempty"`
}

// PortMappingResponse represents a response to a port mapping request
type PortMappingResponse struct {
	MappingID string `json:"mapping_id"`
	Success   bool   `json:"success"`
	Error     string `json:"error,omitempty"`
}

// ReverseConnect represents a reverse connection request from server to client
type ReverseConnect struct {
	TunnelID   string `json:"tunnel_id"`
	MappingID  string `json:"mapping_id"`
	ClientHost string `json:"client_host"`
	ClientPort int    `json:"client_port"`
}

// ReverseConnectResponse represents a response to a reverse connection request
type ReverseConnectResponse struct {
	TunnelID string `json:"tunnel_id"`
	Success  bool   `json:"success"`
	Error    string `json:"error,omitempty"`
}
