package auth

import (
	"encoding/json"
	"net/http"
	"network-monitor/internal/config"
	"network-monitor/internal/storage"
	"time"
)

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

// Handle /api/login endpoint
func LoginHandler(tlsConfig *config.TlsConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		writeJSON(w, http.StatusOK, map[string]string{
			"message":    "Login successful",
			"expires_at": claims.ExpiresAt.Time.Format(time.RFC3339),
		})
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

// Handles /api/refresh endpoint. Refreshes a valid login.
func RefreshHandler(tlsConfig *config.TlsConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Missing token"})
			return
		}
		claims, err := validateToken(cookie.Value)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid token"})
			return
		}
		newClaims := newClaims(claims.Username, Role(claims.Role))
		token, err := generateToken(newClaims)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    token,
			Expires:  newClaims.ExpiresAt.Time,
			HttpOnly: true,
			Secure:   tlsConfig != nil,
			SameSite: http.SameSiteLaxMode,
			Path:     "/",
		})
		writeJSON(w, http.StatusOK, map[string]string{
			"expires_at": newClaims.ExpiresAt.Time.Format(time.RFC3339), // TODO: check time format
		})
	}
}

// Handles /api/me endpoint. Checks user is authorized.
func MeHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("token")
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Missing token"})
		return
	}
	_, err = validateToken(cookie.Value)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Invalid token"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{})
}

type UserRes struct {
	Username string `json:"username"`
	Role     string `json:"role"`
}

// Handles ANY /api/user/{username} endpoint.
func UserHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		getUserHandler(w, r)
	case http.MethodDelete:
		deleteUserHandler(w, r)
	case http.MethodPost:
		createUserHandler(w, r)
	//case http.MethodPut:
	// TODO: modifyUserHandler(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"message": "Method not allowed"})
	}
}

// Handles GET /api/user/{username}
func getUserHandler(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Missing username"})
		return
	}
	user, err := storage.GetUser(storage.DB, username)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"message": "User not found"})
		return
	}
	writeJSON(w, http.StatusOK, UserRes{
		Username: user.Username,
		Role:     user.Role,
	})
}

// Handles DELETE /api/user/{username}
func deleteUserHandler(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("username")
	if username == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"message": "Missing username"})
		return
	}
	err := storage.DeleteUser(storage.DB, username)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
	}
}

// Handles POST /api/user/{username}
func createUserHandler(w http.ResponseWriter, r *http.Request) {
	var creds Credentials
	err := json.NewDecoder(r.Body).Decode(&creds)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"message": "Invalid JSON"})
		return
	}
	auth := newAuthentication(creds)
	err = storage.CreateUser(storage.DB, storage.User{
		Username:  creds.Username,
		Salt:      auth.salt,
		Hash:      auth.hash,
		Role:      string(UserRole),
		CreatedAt: time.Now(),
	})
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"message": "Internal server error"})
	}
}
