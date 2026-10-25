package auth

import (
	"encoding/json"
	"net/http"
)

// Handle /api/login endpoint
func LoginHandler(w http.ResponseWriter, r *http.Request) {
	//ctx := r.Context()
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var userCreds Credentials
	err := json.NewDecoder(r.Body).Decode(&userCreds)
	if err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}
	expected, err := getAuthentication(userCreds.Username)
	if err != nil {
		http.Error(w, "Invalid user", http.StatusUnauthorized)
		return
	}
	if !validateAuthentication(userCreds.Password, *expected) {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}
	role := EmptyRole
	claims := newClaims(userCreds.Username, role)
	token, err := generateToken(claims)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "token",
		Value:    token,
		Expires:  claims.ExpiresAt.Time,
		HttpOnly: true,                 // prevent XSS
		Secure:   true,                 // requires HTTPS
		SameSite: http.SameSiteLaxMode, // protect from CSRF // TODO: check
		Path:     "/",                  // any subpath
	})
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Login successful"))
}
