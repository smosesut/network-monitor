package alerts

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"network-monitor/internal/storage"
)

// Alert rules live in deploy/prometheus/rules.yml and are evaluated by
// Prometheus. Prometheus pushes firing and resolved alerts here using the
// Alertmanager API (POST /api/v2/alerts), so to Prometheus we look like an
// Alertmanager. This handler only records those alerts in SQLite, which keeps
// the history and acknowledgements that Prometheus doesn't.

// promAlert is one alert in Prometheus's POST /api/v2/alerts body.
// Only the fields we use are listed; the rest are ignored.
type promAlert struct {
	Labels      map[string]string `json:"labels"`      // alertname, device, severity, ...
	Annotations map[string]string `json:"annotations"` // summary, description
	StartsAt    time.Time         `json:"startsAt"`
	EndsAt      time.Time         `json:"endsAt"`
}

// resolved reports whether Prometheus is saying this alert has stopped.
// While firing, Prometheus sets endsAt a few minutes in the FUTURE (and keeps
// re-sending to push it forward); once resolved, endsAt is the PAST time it ended.
func (a promAlert) resolved(now time.Time) bool {
	return !a.EndsAt.IsZero() && !a.EndsAt.After(now)
}

type action int

const (
	doNothing action = iota
	createAlert
	resolveAlert
)

// decide is Ryan's decision table. Prometheus re-sends both firing and
// resolved alerts, so most pushes land on a "nothing" row:
//
//	firing | active row | action
//	yes    | no         | create
//	yes    | yes        | nothing (re-send of an alert we already have)
//	no     | yes        | resolve (keep the row as history)
//	no     | no         | nothing (re-send of an alert we already resolved)
func decide(firing, active bool) action {
	switch {
	case firing && !active:
		return createAlert
	case !firing && active:
		return resolveAlert
	default:
		return doNothing
	}
}

var validSeverity = map[string]bool{"info": true, "warning": true, "critical": true}

// record applies one pushed alert to the alerts table.
func record(db *sql.DB, a promAlert, now time.Time) error {
	rule := a.Labels["alertname"]
	deviceName := a.Labels["device"]
	if rule == "" || deviceName == "" {
		log.Printf("alert receiver: skipping alert without alertname/device labels: %v", a.Labels)
		return nil
	}
	deviceID, found, err := storage.DeviceIDByName(db, deviceName)
	if err != nil {
		return err
	}
	if !found {
		log.Printf("alert receiver: skipping %s for unknown device %q", rule, deviceName)
		return nil
	}
	activeID, active, err := storage.ActiveAlertID(db, deviceID, rule)
	if err != nil {
		return err
	}

	switch decide(!a.resolved(now), active) {
	case createAlert:
		severity := a.Labels["severity"]
		if !validSeverity[severity] {
			log.Printf("alert receiver: %s has severity %q, storing as warning", rule, severity)
			severity = "warning"
		}
		details := a.Annotations["description"]
		if _, err := storage.CreateAlert(db, deviceID, rule, severity, details, a.StartsAt); err != nil {
			return err
		}
		log.Printf("alert: %s on %s: %s", rule, deviceName, details)
	case resolveAlert:
		if err := storage.ResolveAlert(db, activeID, a.EndsAt); err != nil {
			return err
		}
		log.Printf("alert resolved: %s on %s", rule, deviceName)
	}
	return nil
}

// ReceiverHandler serves POST /api/v2/alerts for Prometheus. It must only be
// served on the internal alert port, never on the public (frontend) server.
func ReceiverHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
			return
		}
		var pushed []promAlert
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&pushed); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": fmt.Sprintf("bad alert payload: %v", err)})
			return
		}
		now := time.Now()
		failed := false
		for _, a := range pushed {
			if err := record(db, a, now); err != nil {
				log.Printf("alert receiver: %v", err)
				failed = true // keep going; one bad alert shouldn't drop the rest
			}
		}
		if failed {
			// Prometheus logs this; the alert is re-sent on its next push anyway.
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}
