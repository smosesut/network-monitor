package storage

import (
	"database/sql"
	"fmt"
	"time"
)

// Device is a monitored device's stored info: one row of the devices table.
// It is also the /api/devices response shape, and devices.Device embeds it.
// Pointer fields are nullable columns (nil = NULL, encoded as JSON null).
type Device struct {
	ID         int64      `json:"id"`
	Name       string     `json:"name"` // unique; matches the `device` label in Prometheus
	Host       string     `json:"host"` // IP or hostname, from config.yml
	Type       string     `json:"type"`
	MACAddress *string    `json:"mac_address"`
	CreatedAt  time.Time  `json:"created_at"`
	LastSeen   *time.Time `json:"last_seen"` // nil until the device first responds
}

// UpsertDevice inserts a device, or updates its host and type if a device with
// the same name already exists. The row's id (and so its alert/event history)
// survives restarts and host changes. An empty deviceType is stored as 'unknown'.
func UpsertDevice(db *sql.DB, name, host, deviceType string) (int64, error) {
	if deviceType == "" {
		deviceType = "unknown"
	}
	var id int64
	err := db.QueryRow(
		`INSERT INTO devices (name, host, device_type, created_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET
		     host        = excluded.host,
		     device_type = excluded.device_type
		 RETURNING id`,
		name, host, deviceType, time.Now().Unix(),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("UpsertDevice %s: %w", name, err)
	}
	return id, nil
}

// ListDevices returns every stored device, ordered by name. Times are UTC.
func ListDevices(db *sql.DB) ([]Device, error) {
	rows, err := db.Query(
		`SELECT id, name, host, mac_address, device_type, created_at, last_seen
		 FROM devices ORDER BY name`,
	)
	if err != nil {
		return nil, fmt.Errorf("ListDevices: %w", err)
	}
	defer rows.Close()

	devices := []Device{} // non-nil so it encodes as [] rather than null
	for rows.Next() {
		var d Device
		var mac sql.NullString
		var createdAt int64
		var lastSeen sql.NullInt64
		if err := rows.Scan(&d.ID, &d.Name, &d.Host, &mac, &d.Type, &createdAt, &lastSeen); err != nil {
			return nil, fmt.Errorf("ListDevices scan: %w", err)
		}
		if mac.Valid {
			d.MACAddress = &mac.String
		}
		d.CreatedAt = time.Unix(createdAt, 0).UTC()
		if lastSeen.Valid {
			t := time.Unix(lastSeen.Int64, 0).UTC()
			d.LastSeen = &t
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}

// DeviceIDByName returns the id of the device with the given name (the
// `device` label in Prometheus), and false if there is no such device.
func DeviceIDByName(db *sql.DB, name string) (int64, bool, error) {
	var id int64
	err := db.QueryRow(`SELECT id FROM devices WHERE name = ?`, name).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("DeviceIDByName %s: %w", name, err)
	}
	return id, true, nil
}
