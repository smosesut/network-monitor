package devices

import (
	"context"
	"fmt"
	"log"
	"network-monitor/internal/config"
	"strings"
	"time"

	"github.com/gosnmp/gosnmp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
)

var (
	meter = otel.Meter("network-monitor.devices")
)

type SNMP struct {
	Port         uint16
	Community    string
	Version      gosnmp.SnmpVersion
	UpTimeOid    string
	CpuTempOid   string
	CpuLoadOid   string
	MemUsageOid  string
	InOctetsOid  string
	OutOctetsOid string
	client       *gosnmp.GoSNMP
}

func newSNMP(cfg config.DeviceConfig) (*SNMP, error) {
	client := &gosnmp.GoSNMP{
		Target:  cfg.Host,
		Port:    cfg.SNMP.Port,
		Timeout: 2 * time.Second,
		Retries: 3,
	}
	switch cfg.SNMP.Version {
	case "v3":
		client.Version = gosnmp.Version3
		if cfg.SNMP.V3 == nil {
			return nil, fmt.Errorf("device %s missing SNMPv3 config", cfg.Name)
		}
		client.SecurityModel = gosnmp.UserSecurityModel
		client.MsgFlags = gosnmp.AuthPriv
		client.SecurityParameters = &gosnmp.UsmSecurityParameters{
			UserName:                 cfg.SNMP.V3.Username,
			AuthenticationProtocol:   authProto(cfg.SNMP.V3.Auth.Protocol),
			AuthenticationPassphrase: cfg.SNMP.V3.Auth.Passphrase,
			PrivacyProtocol:          privProto(cfg.SNMP.V3.Priv.Protocol),
			PrivacyPassphrase:        cfg.SNMP.V3.Priv.Passphrase,
		}
	case "v2c":
		client.Version = gosnmp.Version2c
		if cfg.SNMP.V2C == nil {
			return nil, fmt.Errorf("device %s missing SNMPv2c config", cfg.Name)
		}
		client.Community = cfg.SNMP.V2C.Community
	default:
		return nil, fmt.Errorf("%s is an invalid SNMP version", cfg.SNMP.Version)
	}
	return &SNMP{
		Port:         cfg.SNMP.Port,
		UpTimeOid:    cfg.SNMP.UpTimeOid,
		CpuTempOid:   cfg.SNMP.CpuTempOid,
		CpuLoadOid:   cfg.SNMP.CpuLoadOid,
		MemUsageOid:  cfg.SNMP.MemUsageOid,
		InOctetsOid:  cfg.SNMP.InOctetsOid,
		OutOctetsOid: cfg.SNMP.OutOctetsOid,
		client:       client,
	}, nil
}

func authProto(str string) gosnmp.SnmpV3AuthProtocol {
	switch strings.ToLower(str) {
	case "md5":
		return gosnmp.MD5
	case "sha256":
		return gosnmp.SHA256
	case "sha512":
		return gosnmp.SHA512
	default:
		return gosnmp.SHA
	}
}

func privProto(str string) gosnmp.SnmpV3PrivProtocol {
	switch strings.ToLower(str) {
	case "des":
		return gosnmp.DES
	case "aes192":
		return gosnmp.AES192
	case "aes256":
		return gosnmp.AES256
	default:
		return gosnmp.AES
	}
}

type Reading struct {
	OID    string
	Record func(ctx context.Context, value float64, attrs ...attribute.KeyValue)
}

func (device *Device) poll(ctx context.Context, readings []Reading) error {
	if device.SNMP.client == nil {
		return fmt.Errorf("device %s is not connected", device.Name)
	}
	active := make([]Reading, 0, len(readings))
	oids := make([]string, 0, len(readings))
	for _, reading := range readings {
		if reading.OID != "" {
			active = append(active, reading)
			oids = append(oids, reading.OID)
		}
	}
	if len(oids) == 0 {
		return nil // nothing configured for device
	}
	res, err := device.SNMP.client.Get(oids)
	if err != nil {
		// TODO: add reconnect attempt?
		return fmt.Errorf("device %s failed SNMP get: %w", device.Name, err)
	}
	attrs := []attribute.KeyValue{attribute.String("device", device.Name)}
	for i, pdu := range res.Variables {
		if pdu.Value == nil {
			// "null" sentinel means unavailable
			log.Printf("device %s: unavailable PDU %s", device.Name, pdu.Name)
			continue
		}
		val, err := pduToFloat(pdu)
		if err != nil {
			log.Printf("device %s: skipping PDU %s: %v", device.Name, pdu.Name, err)
			continue
		}
		active[i].Record(ctx, val, attrs...)
	}
	return nil
}

func (device *Device) pollLooped(ctx context.Context, interval time.Duration, readings []Reading) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := device.poll(ctx, readings); err != nil {
				log.Printf("device %s: poll failed: %v", device.Name, err)
			}
		}
	}
}

func pduToFloat(pdu gosnmp.SnmpPDU) (float64, error) {
	switch pdu.Type {
	case gosnmp.Integer, gosnmp.Counter32, gosnmp.Gauge32, gosnmp.TimeTicks, gosnmp.Counter64, gosnmp.Uinteger32:
		switch v := pdu.Value.(type) {
		case int:
			return float64(v), nil
		case uint:
			return float64(v), nil
		case uint32:
			return float64(v), nil
		case uint64:
			return float64(v), nil
		}
	case gosnmp.OctetString:
		var s string
		switch v := pdu.Value.(type) {
		case string:
			s = v
		case []byte:
			s = string(v)
		default:
			return 0, fmt.Errorf("unsupported OctetString value %v", pdu.Value)
		}
		var f float64
		if _, err := fmt.Sscanf(s, "%f", &f); err == nil {
			return f, nil
		}
	}
	return 0, fmt.Errorf("unsupported PDU type %v (%v)", pdu.Type, pdu.Value)
}

// Returns the set of OID-intstrument readings for a device.
// NOTE: OIDs are vendor-specific
func (snmp *SNMP) deviceMetrics() ([]Reading, error) {
	sysUpTime, err := meter.Int64Gauge("device.sys_uptime_ticks")
	if err != nil {
		return nil, err
	}
	cpuTemp, err := meter.Float64Gauge("device.cpu_temp_c")
	if err != nil {
		return nil, err
	}
	cpuLoad, err := meter.Float64Gauge("device.cpu_load_1m")
	if err != nil {
		return nil, err
	}
	memUsage, err := meter.Float64Gauge("device.mem_usage_pct")
	if err != nil {
		return nil, err
	}
	ifInOctets, err := meter.Int64Gauge("device.if_in_octets")
	if err != nil {
		return nil, err
	}
	ifOutOctets, err := meter.Int64Gauge("device.if_out_octets")
	if err != nil {
		return nil, err
	}
	readings := []Reading{
		{
			OID: snmp.UpTimeOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				sysUpTime.Record(ctx, int64(value), metric.WithAttributes(attrs...))
			},
		},
		{
			OID: snmp.CpuTempOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				cpuTemp.Record(ctx, value, metric.WithAttributes(attrs...))
			},
		},
		{
			OID: snmp.CpuLoadOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				cpuLoad.Record(ctx, value, metric.WithAttributes(attrs...))
			},
		},
		{
			OID: snmp.MemUsageOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				memUsage.Record(ctx, value, metric.WithAttributes(attrs...))
			},
		},
		{
			OID: snmp.InOctetsOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				ifInOctets.Record(ctx, int64(value), metric.WithAttributes(attrs...))
			},
		},
		{
			OID: snmp.OutOctetsOid,
			Record: func(ctx context.Context, value float64, attrs ...attribute.KeyValue) {
				ifOutOctets.Record(ctx, int64(value), metric.WithAttributes(attrs...))
			},
		},
	}
	// Skip readings with no configured OID
	out := make([]Reading, 0, len(readings))
	for _, reading := range readings {
		if reading.OID != "" {
			out = append(out, reading)
		}
	}
	return out, nil
}
