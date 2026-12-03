package config

type ServerConfig struct {
	Host string `yaml:"host"`
	Port uint16 `yaml:"port"`
	// Internal port where Prometheus pushes alerts (Alertmanager API).
	// Don't publish it to the host: it has no auth and isn't for browsers.
	AlertPort uint16     `yaml:"alert_port"`
	DB        string     `yaml:"db"`     // path to sql database file
	Secret    string     `yaml:"secret"` // JWT secret key
	TLS       *TlsConfig `yaml:"tls,omitempty"`
}

// Returns a ServerConfig with default values
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Host:      "localhost", // 0.0.0.0 for container compatibility
		Port:      8080,
		AlertPort: 9093,
		DB:        "default.db",
		Secret:    "changeme",
		TLS:       nil,
	}
}

type TlsConfig struct {
	CertFile string `yaml:"cert"` // path to cert file
	KeyFile  string `yaml:"key"`  // path to key file
}
