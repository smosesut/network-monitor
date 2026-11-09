package auth

import (
	"encoding/json"
	"net/http"
	"network-monitor/internal/config"
	"network-monitor/internal/storage"
	"time"
)

type loginResponse struct {
	Token string `json:"token"`
}

func writeJSON(w http.ResponseWriter, status int, payload map[string]string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Handle /api/login endpoint
func LoginHandler(tlsConfig *config.TlsConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		//ctx := r.Context()
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
			return
		}
		var userCreds Credentials
		err := json.NewDecoder(r.Body).Decode(&userCreds)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid request payload"})
			return
		}
		expected, err := storage.GetUser(storage.DB, userCreds.Username)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid user"})
			return
		}
		if !validateUser(userCreds.Password, *expected) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid credentails"})
			return
		}
		claims := newClaims(userCreds.Username, Role(expected.Role))
		token, err := generateToken(claims)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    token,
			Expires:  claims.ExpiresAt.Time,
			HttpOnly: true,                 // prevent XSS
			Secure:   tlsConfig != nil,     // requires HTTPS if TLS is enabled on server
			SameSite: http.SameSiteLaxMode, // protect from CSRF // TODO: check
			Path:     "/",                  // any subpath
		})
		writeJSON(w, http.StatusOK, map[string]string{"message": "Login successful"})
	}
}

// Handles /api/logout endpoint
func LogoutHandler(tlsConfig *config.TlsConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// overwrites existing JWT
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    "", // non-valid token
			MaxAge:   -1, // tells browser to discard
			Expires:  time.Unix(1, 0),
			HttpOnly: true,
			Secure:   tlsConfig != nil,
			SameSite: http.SameSiteLaxMode, // TODO: check
			Path:     "/",
		})
		writeJSON(w, http.StatusOK, map[string]string{"message": "Logged out"})
	}
}
