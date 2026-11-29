package storage

import (
	"database/sql"
	"fmt"
	"time"
)

// Alert is one alert row, joined with its device's name.
// It is also the /api/alerts response shape.
// Pointer fields are nullable columns (nil = NULL, encoded as JSON null).
type Alert struct {
	ID             int64      `json:"id"`
	DeviceID       int64      `json:"device_id"`
	DeviceName     string     `json:"device_name"`
	RuleName       string     `json:"rule_name"`
	Severity       string     `json:"severity"` // info, warning, critical
	Details        *string    `json:"details"`
	TriggeredAt    time.Time  `json:"triggered_at"`
	ResolvedAt     *time.Time `json:"resolved_at"`     // nil while active
	AcknowledgedBy *string    `json:"acknowledged_by"` // username, nil until acked
	AcknowledgedAt *time.Time `json:"acknowledged_at"`
}

// Column order must match the Scan in ListAlerts.
const listAlertsSelect = `
	SELECT a.id, a.device_id, d.name, a.rule_name, a.severity, a.details,
	       a.triggered_at, a.resolved_at, a.acknowledged_by, a.acknowledged_at
	FROM alerts AS a
	JOIN devices AS d ON a.device_id = d.id`

// ListAlerts returns alerts, newest first. If activeOnly is true, only
// unresolved alerts (resolved_at IS NULL) are returned. Times are UTC.
func ListAlerts(db *sql.DB, activeOnly bool) ([]Alert, error) {
	// SQL clause order is fixed (... JOIN -> WHERE -> ORDER BY), so the
	// optional filter is inserted between the SELECT and the ORDER BY.
	query := listAlertsSelect
	if activeOnly {
		query += ` WHERE a.resolved_at IS NULL`
	}
	query += ` ORDER BY a.triggered_at DESC`

	rows, err := db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("ListAlerts: %w", err)
	}
	defer rows.Close()

	alerts := []Alert{} // non-nil so it encodes as [] rather than null
	for rows.Next() {
		var a Alert
		var details, ackBy sql.NullString
		var triggeredAt int64
		var resolvedAt, ackAt sql.NullInt64
		if err := rows.Scan(&a.ID, &a.DeviceID, &a.DeviceName, &a.RuleName, &a.Severity,
			&details, &triggeredAt, &resolvedAt, &ackBy, &ackAt); err != nil {
			return nil, fmt.Errorf("ListAlerts scan: %w", err)
		}
		a.Details = nullString(details)
		a.AcknowledgedBy = nullString(ackBy)
		a.TriggeredAt = time.Unix(triggeredAt, 0).UTC()
		a.ResolvedAt = nullTime(resolvedAt)
		a.AcknowledgedAt = nullTime(ackAt)
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}

func nullString(s sql.NullString) *string {
	if !s.Valid {
		return nil
	}
	return &s.String
}

func nullTime(t sql.NullInt64) *time.Time {
	if !t.Valid {
		return nil
	}
	u := time.Unix(t.Int64, 0).UTC()
	return &u
}

// ActiveAlertID returns the id of the device's unresolved alert for rule,
// and false if there is none.
func ActiveAlertID(db *sql.DB, deviceID int64, rule string) (int64, bool, error) {
	var id int64
	err := db.QueryRow(
		`SELECT id FROM alerts
		 WHERE device_id = ? AND rule_name = ? AND resolved_at IS NULL
		 ORDER BY triggered_at DESC LIMIT 1`,
		deviceID, rule,
	).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, fmt.Errorf("ActiveAlertID: %w", err)
	}
	return id, true, nil
}

// CreateAlert inserts a new active alert and returns its id.
func CreateAlert(db *sql.DB, deviceID int64, rule, severity, details string, at time.Time) (int64, error) {
	var id int64
	err := db.QueryRow(
		`INSERT INTO alerts (device_id, rule_name, severity, details, triggered_at)
		 VALUES (?, ?, ?, ?, ?) RETURNING id`,
		deviceID, rule, severity, details, at.Unix(),
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("CreateAlert: %w", err)
	}
	return id, nil
}

// ResolveAlert marks an alert resolved. The row is kept as history.
func ResolveAlert(db *sql.DB, id int64, at time.Time) error {
	if _, err := db.Exec(`UPDATE alerts SET resolved_at = ? WHERE id = ?`, at.Unix(), id); err != nil {
		return fmt.Errorf("ResolveAlert: %w", err)
	}
	return nil
}
