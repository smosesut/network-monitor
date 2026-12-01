// Package alerts records alerts pushed by Prometheus (rules live in
// deploy/prometheus/rules.yml) and serves alert history and acks to the frontend.
package alerts

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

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

// AckHandler serves POST /api/alerts/{id}/ack. Any logged-in user may ack an
// active alert, once. The first ack wins; later acks get 409 Conflict, as do
// acks of resolved alerts. Returns the updated alert.
func AckHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid alert id"})
			return
		}
		username, _ := r.Context().Value("username").(string) // set by auth.AuthMiddleware
		if username == "" {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized"})
			return
		}

		acked, err := storage.AcknowledgeAlert(db, id, username, time.Now())
		if err != nil {
			log.Printf("AckHandler: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		alert, found, err := storage.GetAlert(db, id)
		if err != nil {
			log.Printf("AckHandler: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		switch {
		case !found:
			writeJSON(w, http.StatusNotFound, map[string]string{"message": "Alert not found"})
		case acked:
			writeJSON(w, http.StatusOK, alert)
		// 0 rows updated: work out which rule stopped it.
		case alert.ResolvedAt != nil:
			writeJSON(w, http.StatusConflict, map[string]string{"message": "Alert is already resolved"})
		default:
			writeJSON(w, http.StatusConflict, map[string]string{"message": "Alert already acknowledged by " + *alert.AcknowledgedBy})
		}
	}
}
