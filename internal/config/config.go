package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Admin     AdminConfig     `yaml:"admin"`
	Server    ServerConfig    `yaml:"server"`
	Telemetry TelemetryConfig `yaml:"telemetry"`
	Devices   []DeviceConfig  `yaml:"devices,omitempty"`
}

type AdminConfig struct {
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

// Returns a default Config
func DefaultConfig() Config {
	return Config{
		Admin: AdminConfig{
			Username: "admin",
			Password: "changeme",
		},
		Server:    DefaultServerConfig(),
		Telemetry: DefaultTelemetryConfig(),
		Devices:   nil,
	}
}

func (cfg *Config) Load(path string) error {
	file, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("Failed to read from config file: %v", err)
	}
	err = yaml.Unmarshal(file, cfg)
	if err != nil {
		return fmt.Errorf("Failed to unmarshal config file: %v", err)
	}
	return nil
}

func (cfg *Config) Save(path string) error {
	data, err := yaml.Marshal(cfg)
	if err != nil {
		return fmt.Errorf("Failed to marshal config file: %v", err)
	}
	err = os.WriteFile(path, data, 0600) // owner read/write
	if err != nil {
		return fmt.Errorf("Failed to write to config file: %v", err)
	}
	return nil
}
