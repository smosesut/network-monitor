// Package alerts evaluates alert rules against device metrics and serves
// stored alerts to the frontend.
package alerts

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

// AlertsHandler serves GET /api/alerts. With ?active=true, only unresolved
// alerts are returned.
func AlertsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
			return
		}
		activeOnly := r.URL.Query().Get("active") == "true"
		alerts, err := storage.ListAlerts(db, activeOnly)
		if err != nil {
			log.Printf("AlertsHandler: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"alerts": alerts})
	}
}
