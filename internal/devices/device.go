package devices

import (
	"context"
	"fmt"
	"log"
	"time"

	"network-monitor/internal/config"
	"network-monitor/internal/storage"
)

// Device is a device being actively monitored: its stored info (Name, Host, ...)
// plus the live protocol clients used to poll it. The clients hold credentials,
// so they are excluded from JSON.
type Device struct {
	storage.Device
	SNMP *SNMP `json:"-"`
	SSH  *SSH  `json:"-"`
}

func NewDevice(cfg config.DeviceConfig) (*Device, error) {
	snmp, err := newSNMP(cfg)
	if err != nil {
		return nil, err
	}
	// TODO: ssh here
	return &Device{
		Device: storage.Device{Name: cfg.Name, Host: cfg.Host, Type: cfg.Type},
		SNMP:   snmp,
		SSH:    nil, // TODO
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
