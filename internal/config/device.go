package config

type DeviceConfig struct {
	Name string      `yaml:"name"`
	Host string      `yaml:"host"`
	Type string      `yaml:"type,omitempty"` // router, switch, pc, ... (defaults to "unknown")
	SSH  *SshConfig  `yaml:"ssh,omitempty"`
	SNMP *SnmpConfig `yaml:"snmp,omitempty"`
}

type SshConfig struct {
	Port uint16 `yaml:"port"`
}

type SnmpConfig struct {
	Port         uint16         `yaml:"port"`
	Version      string         `yaml:"version"`
	V2C          *SnmpV2cConfig `yaml:"v2c,omitempty"`
	V3           *SnmpV3Config  `yaml:"v3,omitempty"`
	UpTimeOid    string         `yaml:"uptime_oid,omitempty"`
	CpuTempOid   string         `yaml:"cpu_temp_oid,omitempty"`
	CpuLoadOid   string         `yaml:"cpu_load_oid,omitempty"` // 1-minute system average
	MemUsageOid  string         `yaml:"mem_usage_oid,omitempty"`
	InOctetsOid  string         `yaml:"in_octets_oid,omitempty"`
	OutOctetsOid string         `yaml:"out_octets_oid,omitempty"`
}

type SnmpV2cConfig struct {
	Community string `yaml:"community"`
}

type SnmpV3Config struct {
	Username string `yaml:"username"`
	Auth     struct {
		Protocol   string `yaml:"proto"`
		Passphrase string `yaml:"pass"`
	} `yaml:"auth"`
	Priv struct {
		Protocol   string `yaml:"proto"`
		Passphrase string `yaml:"pass"`
	} `yaml:"priv"`
}

func DefaultSnmpConfig() SnmpConfig {
	return SnmpConfig{
		Port:    161,
		Version: "v3",
		V2C:     nil,
		V3:      nil,
	}
}
