package devices

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"network-monitor/internal/storage"
)

func TestDevicesHandler(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := storage.UpsertDevice(db, "router1", "192.168.1.1", "router"); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	DevicesHandler(db)(rec, httptest.NewRequest(http.MethodGet, "/api/devices", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	var body struct {
		Devices []map[string]any `json:"devices"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if len(body.Devices) != 1 || body.Devices[0]["name"] != "router1" {
		t.Errorf("unexpected body: %+v", body)
	}
	if body.Devices[0]["host"] != "192.168.1.1" || body.Devices[0]["created_at"] == nil {
		t.Errorf("expected host and created_at, got %+v", body.Devices[0])
	}
	if v, ok := body.Devices[0]["last_seen"]; !ok || v != nil {
		t.Errorf("expected last_seen to be present and null, got %v", v)
	}
}

func TestDevicesHandlerRejectsPost(t *testing.T) {
	rec := httptest.NewRecorder()
	DevicesHandler(nil)(rec, httptest.NewRequest(http.MethodPost, "/api/devices", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("expected 405, got %d", rec.Code)
	}
}
