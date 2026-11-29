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
