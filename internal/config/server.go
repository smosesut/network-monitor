package config

type ServerConfig struct {
	Host string `yaml:"host"`
	Port uint16 `yaml:"port"`
}

// Returns a ServerConfig with default values
func DefaultServerConfig() ServerConfig {
	return ServerConfig{
		Host: "localhost", // 0.0.0.0 for container compatibility
		Port: 8080,
	}
}
