package handlers

import (
	"encoding/json"
	"net/http"

	"crud-api/internal/auth"
)

// AuthHandler handles authentication-related requests
type AuthHandler struct {
	sessionManager *auth.SessionManager
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(sm *auth.SessionManager) *AuthHandler {
	return &AuthHandler{
		sessionManager: sm,
	}
}

// Login handles user login and returns a session token
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Simple login - in production, you'd validate credentials
	// For testing, we accept any username and create a session
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid JSON")
		return
	}

	// Create session
	session, err := h.sessionManager.CreateSession(req.Username)
	if err != nil {
		SendErrorResponse(w, http.StatusInternalServerError, "Failed to create session")
		return
	}

	// Return token
	SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"token":     session.Token,
		"user_id":   session.UserID,
		"expires_at": session.ExpiresAt,
	})
}

// ProtectedEndpoint is a demo endpoint that requires authentication
// This demonstrates the race condition when multiple concurrent requests
// use the same token while the cleanup goroutine is active
func (h *AuthHandler) ProtectedEndpoint(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		SendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	SendSuccessResponse(w, http.StatusOK, map[string]interface{}{
		"message": "You have accessed a protected endpoint!",
		"warning": "Multiple concurrent requests with the same token may experience random failures due to race condition in token validation",
	})
}
