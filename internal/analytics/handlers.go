// Package analytics turns stored monitoring data into API responses for the
// frontend, and (later) evaluates alert rules.
package analytics

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"network-monitor/internal/storage"
)

// deviceJSON is the API contract for one device. It is kept separate from
// storage.Device so database changes don't silently change the API.
type deviceJSON struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Host       string  `json:"host"`
	Type       string  `json:"type"`
	MACAddress *string `json:"mac_address"`
	CreatedAt  string  `json:"created_at"` // RFC3339
	LastSeen   *string `json:"last_seen"`  // RFC3339, null if never polled
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// DevicesHandler serves GET /api/devices.
func DevicesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
			return
		}
		devices, err := storage.ListDevices(db)
		if err != nil {
			log.Printf("DevicesHandler: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		out := make([]deviceJSON, len(devices))
		for i, d := range devices {
			out[i] = deviceJSON{
				ID:         d.ID,
				Name:       d.Name,
				Host:       d.MgmtIP,
				Type:       d.Type,
				MACAddress: d.MACAddress,
				CreatedAt:  d.CreatedAt.UTC().Format(time.RFC3339),
			}
			if d.LastSeen != nil {
				s := d.LastSeen.UTC().Format(time.RFC3339)
				out[i].LastSeen = &s
			}
		}
		writeJSON(w, http.StatusOK, map[string]any{"devices": out})
	}
}
