package alerts

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"network-monitor/internal/storage"
)

// The one rule for now: CPU load over a threshold.
const (
	RuleHighCPULoad     = "high_cpu_load"
	CPULoadMetric       = "device_cpu_load_1m" // Prometheus name for OTel's device.cpu_load_1m
	CPULoadThreshold    = 80.0                 // percent
	highCPULoadSeverity = "warning"
)

type action int

const (
	doNothing action = iota
	createAlert
	resolveAlert
)

// decide is Ryan's decision table:
//
//	over threshold | active alert | action
//	yes            | no           | create
//	yes            | yes          | nothing (already alerted, no duplicate)
//	no             | yes          | resolve (keep the row as history)
//	no             | no           | nothing
func decide(over, active bool) action {
	switch {
	case over && !active:
		return createAlert
	case !over && active:
		return resolveAlert
	default:
		return doNothing
	}
}

// Evaluate applies the high CPU load rule to one round of readings
// (device name -> CPU load %). Devices with no reading are left alone.
func Evaluate(db *sql.DB, readings map[string]float64, now time.Time) error {
	devices, err := storage.ListDevices(db)
	if err != nil {
		return err
	}
	for _, d := range devices {
		load, ok := readings[d.Name]
		if !ok {
			continue // no data this round; don't guess
		}
		activeID, active, err := storage.ActiveAlertID(db, d.ID, RuleHighCPULoad)
		if err != nil {
			return err
		}
		switch decide(load > CPULoadThreshold, active) {
		case createAlert:
			details := fmt.Sprintf("cpu_load = %.1f%% (threshold %.0f%%)", load, CPULoadThreshold)
			if _, err := storage.CreateAlert(db, d.ID, RuleHighCPULoad, highCPULoadSeverity, details, now); err != nil {
				return err
			}
			log.Printf("alert: %s %s", d.Name, details)
		case resolveAlert:
			if err := storage.ResolveAlert(db, activeID, now); err != nil {
				return err
			}
			log.Printf("alert resolved: %s cpu_load = %.1f%%", d.Name, load)
		}
	}
	return nil
}

// queryLatest asks Prometheus for the current value of metric for every
// device, using the instant query API (/api/v1/query).
func queryLatest(ctx context.Context, client *http.Client, promURL, metric string) (map[string]float64, error) {
	u := promURL + "/api/v1/query?query=" + url.QueryEscape(metric)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query prometheus: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("query prometheus: status %d", resp.StatusCode)
	}

	// Shape: {"data":{"result":[{"metric":{"device":"x"},"value":[<ts>,"12.3"]}]}}
	var body struct {
		Data struct {
			Result []struct {
				Metric map[string]string `json:"metric"`
				Value  [2]any            `json:"value"`
			} `json:"result"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("decode prometheus response: %w", err)
	}

	out := map[string]float64{}
	for _, r := range body.Data.Result {
		name := r.Metric["device"]
		s, ok := r.Value[1].(string)
		if name == "" || !ok {
			continue
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			continue
		}
		out[name] = v
	}
	return out, nil
}

// Run evaluates alert rules every interval until ctx is cancelled.
// promURL is the Prometheus base URL, e.g. http://prometheus:9090.
func Run(ctx context.Context, db *sql.DB, promURL string, interval time.Duration) {
	client := &http.Client{Timeout: 5 * time.Second}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			readings, err := queryLatest(ctx, client, promURL, CPULoadMetric)
			if err != nil {
				log.Printf("alerts: %v", err)
				continue
			}
			if err := Evaluate(db, readings, time.Now()); err != nil {
				log.Printf("alerts: %v", err)
			}
		}
	}
}
