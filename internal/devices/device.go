package devices

import (
	"context"
	"fmt"
	"log"
	"time"

	"network-monitor/internal/config"
)

type Device struct {
	Name string
	Host string
	SNMP *SNMP
	SSH  *SSH
}

func NewDevice(cfg config.DeviceConfig) (*Device, error) {
	snmp, err := newSNMP(cfg)
	if err != nil {
		return nil, err
	}
	// TODO: ssh here
	return &Device{
		Name: cfg.Name,
		Host: cfg.Host,
		SNMP: snmp,
		SSH:  nil, // TODO
	}, nil
}

// Start the monitoring of a given device.
// TODO: add ssh reading loop
func (device *Device) Watch(ctx context.Context, interval time.Duration) error {
	readings, err := device.SNMP.deviceMetrics()
	if err != nil {
		return err
	}
	if err := device.SNMP.client.Connect(); err != nil {
		return fmt.Errorf("Failed to dial SNMP device %s: %w", device.Name, err)
	} else {
		log.Printf("Dialing SNMP device %s", device.Name)
	}
	defer device.SNMP.client.Close()
	device.pollLooped(ctx, interval, readings)
	return nil
}
