package auth

import (
	"net/http"
	"strings"
)

// AuthMiddleware validates session tokens
// POTENTIAL RACE CONDITION: Multiple concurrent requests may access the same token
func AuthMiddleware(sm *SessionManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Extract token from Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, "Authorization header required", http.StatusUnauthorized)
				return
			}

			// Expected format: "Bearer <token>"
			parts := strings.Split(authHeader, " ")
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, "Invalid authorization format", http.StatusUnauthorized)
				return
			}

			token := parts[1]

			// RACE CONDITION: ValidateSession reads from map without proper locking
			// If multiple requests with the same token arrive simultaneously,
			// one might read while cleanup is deleting the token
			session, err := sm.ValidateSession(token)
			if err != nil {
				// Token might have been expired by cleanup goroutine
				// This is where users get randomly logged out
				http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
				return
			}

			// Add user info to request context
			// In production, you'd use r.Context() with proper context values
			_ = session.UserID

			next.ServeHTTP(w, r)
		})
	}
}
