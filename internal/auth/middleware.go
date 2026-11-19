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
		// NOTE: extract claims and pass to next handler here
		ctx := context.WithValue(r.Context(), "username", claims.Username)
		ctx = context.WithValue(ctx, "role", Role(claims.Role))
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}

// Middleware ensuring that the user has permission for the given request.
func RoleMiddleware(required Role) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			role, ok := r.Context().Value("role").(Role)
			if !ok || !checkRole(role, required) {
				writeJSON(w, http.StatusForbidden, map[string]string{"message": "Insufficient privileges"})
				return
			}
			next.ServeHTTP(w, r)
		}
	}
}
