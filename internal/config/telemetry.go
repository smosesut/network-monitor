package config

import "time"

type TelemetryConfig struct {
	Host          string        `yaml:"host"`
	Port          uint16        `yaml:"port"`
	TraceTimeout  time.Duration `yaml:"trace_timeout"`
	MeterInterval time.Duration `yaml:"meter_interval"`
}

func DefaultTelemetryConfig() TelemetryConfig {
	return TelemetryConfig{
		Host:          "localhost", // use 0.0.0.0 for container compatibility
		Port:          9090,
		TraceTimeout:  time.Second * 5,
		MeterInterval: time.Minute,
	}
}
