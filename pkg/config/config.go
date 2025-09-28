package config

import "time"

// ServerConfig holds server configuration
type ServerConfig struct {
	Host              string        `yaml:"host" mapstructure:"host"`
	Port              int           `yaml:"port" mapstructure:"port"`
	Protocol          string        `yaml:"protocol" mapstructure:"protocol"`
	TLS               TLSConfig     `yaml:"tls" mapstructure:"tls"`
	ConnectionTimeout time.Duration `yaml:"connection_timeout" mapstructure:"connection_timeout"`
}

// ClientConfig holds client configuration
type ClientConfig struct {
	ServerURL    string              `yaml:"server_url" mapstructure:"server_url"`
	LocalPort    int                 `yaml:"local_port" mapstructure:"local_port"`
	RemotePort   int                 `yaml:"remote_port" mapstructure:"remote_port"`
	RemoteHost   string              `yaml:"remote_host" mapstructure:"remote_host"`
	Protocol     string              `yaml:"protocol" mapstructure:"protocol"`
	Tunnels      []TunnelConfig      `yaml:"tunnels" mapstructure:"tunnels"`
	PortMappings []PortMappingConfig `yaml:"port_mappings" mapstructure:"port_mappings"`
	PingInterval time.Duration       `yaml:"ping_interval" mapstructure:"ping_interval"`
}

// TunnelConfig defines a single tunnel mapping
type TunnelConfig struct {
	Name       string `yaml:"name" mapstructure:"name"`
	LocalPort  int    `yaml:"local_port" mapstructure:"local_port"`
	RemoteHost string `yaml:"remote_host" mapstructure:"remote_host"`
	RemotePort int    `yaml:"remote_port" mapstructure:"remote_port"`
	Protocol   string `yaml:"protocol" mapstructure:"protocol"`
}

// PortMappingConfig defines a server-side port mapping
type PortMappingConfig struct {
	Name        string `yaml:"name" mapstructure:"name"`
	ServerPort  int    `yaml:"server_port" mapstructure:"server_port"`
	ClientHost  string `yaml:"client_host" mapstructure:"client_host"`
	ClientPort  int    `yaml:"client_port" mapstructure:"client_port"`
	Protocol    string `yaml:"protocol" mapstructure:"protocol"`
	Description string `yaml:"description" mapstructure:"description"`
}

// TLSConfig holds TLS configuration
type TLSConfig struct {
	Enabled  bool   `yaml:"enabled" mapstructure:"enabled"`
	CertFile string `yaml:"cert_file" mapstructure:"cert_file"`
	KeyFile  string `yaml:"key_file" mapstructure:"key_file"`
}
