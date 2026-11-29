package alerts

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"time"

	"network-monitor/internal/storage"
)

func TestDecide(t *testing.T) {
	cases := []struct {
		over, active bool
		want         action
	}{
		{true, false, createAlert},
		{true, true, doNothing},
		{false, true, resolveAlert},
		{false, false, doNothing},
	}
	for _, c := range cases {
		if got := decide(c.over, c.active); got != c.want {
			t.Errorf("decide(over=%v, active=%v) = %v, want %v", c.over, c.active, got, c.want)
		}
	}
}

// One device goes hot, stays hot, cools down: expect exactly one alert,
// created on the first hot round and resolved on the cool round.
func TestEvaluateLifecycle(t *testing.T) {
	db, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := storage.UpsertDevice(db, "router1", "192.168.1.1", "router"); err != nil {
		t.Fatal(err)
	}
	t0 := time.Unix(1000, 0)

	for i, load := range []float64{95, 97} {
		if err := Evaluate(db, map[string]float64{"router1": load}, t0.Add(time.Duration(i)*time.Minute)); err != nil {
			t.Fatal(err)
		}
	}
	all, _ := storage.ListAlerts(db, false)
	if len(all) != 1 || all[0].ResolvedAt != nil {
		t.Fatalf("after two hot rounds expected 1 active alert, got %+v", all)
	}

	if err := Evaluate(db, map[string]float64{"router1": 20}, t0.Add(5*time.Minute)); err != nil {
		t.Fatal(err)
	}
	all, _ = storage.ListAlerts(db, false)
	if len(all) != 1 || all[0].ResolvedAt == nil {
		t.Fatalf("after cooling expected the alert resolved (not deleted), got %+v", all)
	}

	// No reading for the device: nothing should change.
	if err := Evaluate(db, map[string]float64{}, t0.Add(6*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if active, _ := storage.ListAlerts(db, true); len(active) != 0 {
		t.Errorf("expected no active alerts, got %+v", active)
	}
}

func TestQueryLatest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" || r.URL.Query().Get("query") != CPULoadMetric {
			t.Errorf("unexpected request %s", r.URL)
		}
		w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"__name__":"device_cpu_load_1m","device":"network-monitor"},"value":[1732900000.1,"91.5"]}
		]}}`))
	}))
	defer srv.Close()

	got, err := queryLatest(context.Background(), srv.Client(), srv.URL, CPULoadMetric)
	if err != nil {
		t.Fatal(err)
	}
	if got["network-monitor"] != 91.5 {
		t.Errorf("expected network-monitor = 91.5, got %v", got)
	}
}
