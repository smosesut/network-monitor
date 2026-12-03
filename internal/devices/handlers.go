package devices

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"

	"network-monitor/internal/storage"
)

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
		writeJSON(w, http.StatusOK, map[string]any{"devices": devices})
	}
}

// ConfiguredDeviceIDsHandler serves the IDs of devices in the running config.
func ConfiguredDeviceIDsHandler(ids []int64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"device_ids": ids})
	}
}
