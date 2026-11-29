package alerts

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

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
