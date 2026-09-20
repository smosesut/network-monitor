package config

type ServerConfig struct {
	Host string `yaml:"host"`
	Port uint16 `yaml:"port"`
}

// Returns a ServerConfig with default values
func NewServerConfig() ServerConfig {
	return ServerConfig{
		Host: "localhost",
		Port: 8080,
	}
}
