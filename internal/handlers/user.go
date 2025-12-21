package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"crud-api/internal/models"
	"crud-api/internal/storage"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	storage storage.UserStorage
}

// NewUserHandler creates a new UserHandler instance
func NewUserHandler(storage storage.UserStorage) *UserHandler {
	return &UserHandler{
		storage: storage,
	}
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error string `json:"error"`
}

// SuccessResponse represents a success response with data
type SuccessResponse struct {
	Data interface{} `json:"data"`
}

// ListUsers handles GET /users endpoint
func (h *UserHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	users, err := h.storage.GetAll()
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to retrieve users: %v", err))
		return
	}

	h.sendSuccessResponse(w, http.StatusOK, users)
}

// GetUser handles GET /users/{id} endpoint
func (h *UserHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id, err := h.extractUserIDFromPath(r.URL.Path)
	if err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid user ID: %v", err))
		return
	}

	user, err := h.storage.Get(id)
	if err != nil {
		h.sendErrorResponse(w, http.StatusNotFound, fmt.Sprintf("User not found: %v", err))
		return
	}

	h.sendSuccessResponse(w, http.StatusOK, user)
}

// CreateUser handles POST /users endpoint
func (h *UserHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req models.CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	if err := req.Validate(); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Validation error: %v", err))
		return
	}

	user := models.NewUser(req, 0) // ID will be set by storage
	if err := h.storage.Create(user); err != nil {
		h.sendErrorResponse(w, http.StatusConflict, fmt.Sprintf("Failed to create user: %v", err))
		return
	}

	h.sendSuccessResponse(w, http.StatusCreated, user)
}

// UpdateUser handles PUT /users/{id} endpoint
func (h *UserHandler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut && r.Method != http.MethodPatch {
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id, err := h.extractUserIDFromPath(r.URL.Path)
	if err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid user ID: %v", err))
		return
	}

	var req models.UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid JSON: %v", err))
		return
	}

	if err := req.Validate(); err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Validation error: %v", err))
		return
	}

	// Get existing user
	existingUser, err := h.storage.Get(id)
	if err != nil {
		h.sendErrorResponse(w, http.StatusNotFound, fmt.Sprintf("User not found: %v", err))
		return
	}

	// Update user with new values
	existingUser.Update(req)

	if err := h.storage.Update(id, existingUser); err != nil {
		h.sendErrorResponse(w, http.StatusConflict, fmt.Sprintf("Failed to update user: %v", err))
		return
	}

	// Get updated user
	updatedUser, err := h.storage.Get(id)
	if err != nil {
		h.sendErrorResponse(w, http.StatusInternalServerError, fmt.Sprintf("Failed to retrieve updated user: %v", err))
		return
	}

	h.sendSuccessResponse(w, http.StatusOK, updatedUser)
}

// DeleteUser handles DELETE /users/{id} endpoint
func (h *UserHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		h.sendErrorResponse(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	id, err := h.extractUserIDFromPath(r.URL.Path)
	if err != nil {
		h.sendErrorResponse(w, http.StatusBadRequest, fmt.Sprintf("Invalid user ID: %v", err))
		return
	}

	if err := h.storage.Delete(id); err != nil {
		h.sendErrorResponse(w, http.StatusNotFound, fmt.Sprintf("Failed to delete user: %v", err))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// extractUserIDFromPath extracts user ID from URL path
func (h *UserHandler) extractUserIDFromPath(path string) (int, error) {
	// Extract ID from path like "/users/123"
	// This is a simple implementation for demonstration
	// In a real application, you might use a router like gorilla/mux or chi
	parts := []string{}
	for _, part := range path {
		if part == '/' {
			if len(parts) > 0 {
				parts = append(parts, "")
			}
		} else {
			if len(parts) == 0 {
				parts = append(parts, "")
			}
			parts[len(parts)-1] += string(part)
		}
	}

	if len(parts) < 2 || parts[0] != "users" {
		return 0, fmt.Errorf("invalid path format")
	}

	return strconv.Atoi(parts[1])
}

// sendErrorResponse sends a JSON error response
func (h *UserHandler) sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(ErrorResponse{Error: message})
}

// sendSuccessResponse sends a JSON success response
func (h *UserHandler) sendSuccessResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(SuccessResponse{Data: data})
}
