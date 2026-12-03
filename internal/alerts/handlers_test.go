package alerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"network-monitor/internal/storage"
)

func getAlerts(t *testing.T, h http.HandlerFunc, url string) []map[string]any {
	t.Helper()
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodGet, url, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: expected 200, got %d", url, rec.Code)
	}
	var body struct {
		Alerts []map[string]any `json:"alerts"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	return body.Alerts
}

func TestAlertsHandler(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	id, err := storage.UpsertDevice(db, "router1", "192.168.1.1", "router")
	if err != nil {
		t.Fatal(err)
	}
	// One resolved (older) and one active (newer) alert.
	for _, q := range []string{
		`INSERT INTO alerts (device_id, rule_name, severity, triggered_at, resolved_at) VALUES (?, 'high_cpu_load', 'warning', 100, 200)`,
		`INSERT INTO alerts (device_id, rule_name, severity, triggered_at) VALUES (?, 'high_cpu_load', 'warning', 300)`,
	} {
		if _, err := db.Exec(q, id); err != nil {
			t.Fatal(err)
		}
	}
	h := AlertsHandler(db)

	all := getAlerts(t, h, "/api/alerts")
	if len(all) != 2 {
		t.Fatalf("expected 2 alerts, got %d", len(all))
	}
	if all[0]["resolved_at"] != nil {
		t.Errorf("expected newest (active) alert first, got %+v", all[0])
	}
	if all[0]["device_name"] != "router1" {
		t.Errorf("expected device_name router1, got %v", all[0]["device_name"])
	}
	if v, ok := all[0]["acknowledged_by"]; !ok || v != nil {
		t.Errorf("expected acknowledged_by present and null, got %v", v)
	}

	active := getAlerts(t, h, "/api/alerts?active=true")
	if len(active) != 1 || active[0]["resolved_at"] != nil {
		t.Errorf("expected only the 1 active alert, got %+v", active)
	}
}

func TestAlertsHandlerRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	AlertsHandler(nil)(rec, httptest.NewRequest(http.MethodPost, "/api/alerts", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}

// ack POSTs /api/alerts/{id}/ack as username (what AuthMiddleware would set).
func ack(t *testing.T, db *sql.DB, id, username string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	mux.Handle("POST /api/alerts/{id}/ack", AckHandler(db))
	req := httptest.NewRequest(http.MethodPost, "/api/alerts/"+id+"/ack", nil)
	req = req.WithContext(context.WithValue(req.Context(), "username", username))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestAckHandler(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	devID, err := storage.UpsertDevice(db, "router1", "192.168.1.1", "router")
	if err != nil {
		t.Fatal(err)
	}
	for _, u := range []string{"collin", "tyler"} {
		if err := storage.CreateUser(db, storage.User{Username: u, Salt: []byte("s"), Hash: []byte("h"), Role: "user"}); err != nil {
			t.Fatal(err)
		}
	}
	activeID, _ := storage.CreateAlert(db, devID, "HighCPULoad", "warning", "", time.Unix(100, 0))
	resolvedID, _ := storage.CreateAlert(db, devID, "HighCPULoad", "warning", "", time.Unix(50, 0))
	storage.ResolveAlert(db, resolvedID, time.Unix(60, 0))
	id := func(n int64) string { return strconv.FormatInt(n, 10) }

	// First ack wins and returns the updated alert.
	rec := ack(t, db, id(activeID), "collin")
	if rec.Code != http.StatusOK {
		t.Fatalf("first ack: expected 200, got %d: %s", rec.Code, rec.Body)
	}
	var got storage.Alert
	json.NewDecoder(rec.Body).Decode(&got)
	if got.AcknowledgedBy == nil || *got.AcknowledgedBy != "collin" || got.AcknowledgedAt == nil {
		t.Errorf("expected acked by collin, got %+v", got)
	}

	// Second ack is rejected and doesn't overwrite.
	if rec := ack(t, db, id(activeID), "tyler"); rec.Code != http.StatusConflict {
		t.Errorf("second ack: expected 409, got %d", rec.Code)
	}
	if a, _, _ := storage.GetAlert(db, activeID); *a.AcknowledgedBy != "collin" {
		t.Errorf("second ack overwrote the first: %v", *a.AcknowledgedBy)
	}

	// Resolved alerts can't be acked.
	if rec := ack(t, db, id(resolvedID), "tyler"); rec.Code != http.StatusConflict {
		t.Errorf("resolved ack: expected 409, got %d", rec.Code)
	}
	if rec := ack(t, db, "999", "tyler"); rec.Code != http.StatusNotFound {
		t.Errorf("missing alert: expected 404, got %d", rec.Code)
	}
	if rec := ack(t, db, "abc", "tyler"); rec.Code != http.StatusBadRequest {
		t.Errorf("bad id: expected 400, got %d", rec.Code)
	}
}
