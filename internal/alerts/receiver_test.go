package alerts

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"network-monitor/internal/storage"
)

func TestDecide(t *testing.T) {
	cases := []struct {
		firing, active bool
		want           action
	}{
		{true, false, createAlert},
		{true, true, doNothing},
		{false, true, resolveAlert},
		{false, false, doNothing},
	}
	for _, c := range cases {
		if got := decide(c.firing, c.active); got != c.want {
			t.Errorf("decide(firing=%v, active=%v) = %v, want %v", c.firing, c.active, got, c.want)
		}
	}
}

// push POSTs one alert the way Prometheus does. endsAt in the future means
// firing; in the past means resolved.
func push(t *testing.T, h http.HandlerFunc, device string, startsAt, endsAt time.Time) {
	t.Helper()
	body := fmt.Sprintf(`[{
		"labels": {"alertname": "HighCPULoad", "device": %q, "severity": "warning"},
		"annotations": {"description": "%s CPU load is 95.0%% (threshold 80%%)."},
		"startsAt": %q, "endsAt": %q,
		"generatorURL": "http://prometheus:9090/graph"
	}]`, device, device, startsAt.Format(time.RFC3339), endsAt.Format(time.RFC3339))
	rec := httptest.NewRecorder()
	h(rec, httptest.NewRequest(http.MethodPost, "/api/v2/alerts", strings.NewReader(body)))
	if rec.Code != http.StatusOK {
		t.Fatalf("push: expected 200, got %d: %s", rec.Code, rec.Body)
	}
}

// Prometheus fires, re-sends the firing alert, resolves, then re-sends the
// resolved alert: expect exactly one row, active and then resolved (not deleted).
func TestReceiverLifecycle(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := storage.UpsertDevice(db, "router1", "192.168.1.1", "router"); err != nil {
		t.Fatal(err)
	}
	h := ReceiverHandler(db)
	now := time.Now().UTC().Truncate(time.Second)
	started := now.Add(-2 * time.Minute)
	future := now.Add(4 * time.Minute)

	push(t, h, "router1", started, future) // fires
	push(t, h, "router1", started, future) // re-send
	all, _ := storage.ListAlerts(db, false)
	if len(all) != 1 || all[0].ResolvedAt != nil {
		t.Fatalf("after firing + re-send expected 1 active alert, got %+v", all)
	}
	if !all[0].TriggeredAt.Equal(started) || all[0].RuleName != "HighCPULoad" || all[0].Severity != "warning" {
		t.Errorf("unexpected alert row %+v", all[0])
	}

	ended := now.Add(-10 * time.Second)
	push(t, h, "router1", started, ended) // resolves
	push(t, h, "router1", started, ended) // re-send of resolved
	all, _ = storage.ListAlerts(db, false)
	if len(all) != 1 || all[0].ResolvedAt == nil || !all[0].ResolvedAt.Equal(ended) {
		t.Fatalf("expected the one alert resolved at %v (not deleted), got %+v", ended, all)
	}

	// Alert for a device not in config: skipped, no error.
	push(t, h, "ghost", started, future)
	if active, _ := storage.ListAlerts(db, true); len(active) != 0 {
		t.Errorf("expected no active alerts, got %+v", active)
	}
}

func TestReceiverBadPayload(t *testing.T) {
	rec := httptest.NewRecorder()
	ReceiverHandler(nil)(rec, httptest.NewRequest(http.MethodPost, "/api/v2/alerts", strings.NewReader(`{not json`)))
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}
