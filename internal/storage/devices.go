package storage

import (
	"database/sql"
	"fmt"
	"time"
)

// Device is a monitored device as stored in SQLite.
// Pointer fields are nullable columns (nil = NULL).
type Device struct {
	ID         int64
	Name       string
	MgmtIP     string
	MACAddress *string
	Type       string
	CreatedAt  time.Time
	LastSeen   *time.Time
}

// UpsertDevice inserts a device, or updates its IP and type if a device with
// the same name already exists. The row's id (and so its alert/event history)
// survives restarts and IP changes. An empty deviceType is stored as 'unknown'.
func UpsertDevice(db *sql.DB, name, mgmtIP, deviceType string) (int64, error) {
	if deviceType == "" {
		deviceType = "unknown"
	}
	var id int64
	err := db.QueryRow(
		`INSERT INTO devices (name, mgmt_ip, device_type, created_at)
		 VALUES (?, ?, ?, ?)
		 ON CONFLICT(name) DO UPDATE SET
		     mgmt_ip     = excluded.mgmt_ip,
		     device_type = excluded.device_type
		 RETURNING id`,
		name, mgmtIP, deviceType, time.Now().Unix(),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("UpsertDevice %s: %w", name, err)
	}
	return id, nil
}

// ListDevices returns every stored device, ordered by name.
func ListDevices(db *sql.DB) ([]Device, error) {
	rows, err := db.Query(
		`SELECT id, name, mgmt_ip, mac_address, device_type, created_at, last_seen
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
		if err := rows.Scan(&d.ID, &d.Name, &d.MgmtIP, &mac, &d.Type, &createdAt, &lastSeen); err != nil {
			return nil, fmt.Errorf("ListDevices scan: %w", err)
		}
		if mac.Valid {
			d.MACAddress = &mac.String
		}
		d.CreatedAt = time.Unix(createdAt, 0)
		if lastSeen.Valid {
			t := time.Unix(lastSeen.Int64, 0)
			d.LastSeen = &t
		}
		devices = append(devices, d)
	}
	return devices, rows.Err()
}
