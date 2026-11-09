package auth

import (
	"context"
	"net/http"
)

// Middleware ensuring that the user has a valid login token to access a route
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized: Missing token"})
			return
		}
		claims, err := validateToken(cookie.Value)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "Unauthorized: Invalid token"})
			return
		}
		// TODO: extract claims and pass to next handler
		ctx := context.WithValue(r.Context(), "username", claims.Username)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
