package config

import "time"

type TelemetryConfig struct {
	TraceTimeout  time.Duration `yaml:"trace_timeout"`
	MeterInterval time.Duration `yaml:"meter_interval"`
}

func DefaultTelemetryConfig() TelemetryConfig {
	return TelemetryConfig{
		TraceTimeout:  time.Second * 5,
		MeterInterval: time.Minute,
	}
}
