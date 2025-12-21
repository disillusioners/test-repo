package models

import (
	"fmt"
	"strings"
	"time"
)

// User represents a user in the system
type User struct {
	ID        int       `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// CreateUserRequest represents the request to create a user
type CreateUserRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// UpdateUserRequest represents the request to update a user
type UpdateUserRequest struct {
	Name  *string `json:"name"`
	Email *string `json:"email"`
}

// Validate validates the CreateUserRequest
func (r *CreateUserRequest) Validate() error {
	r.Name = strings.TrimSpace(r.Name)
	r.Email = strings.TrimSpace(r.Email)

	if r.Name == "" {
		return fmt.Errorf("name is required")
	}

	if len(r.Name) < 2 || len(r.Name) > 100 {
		return fmt.Errorf("name must be between 2 and 100 characters")
	}

	if r.Email == "" {
		return fmt.Errorf("email is required")
	}

	if len(r.Email) < 5 || len(r.Email) > 255 {
		return fmt.Errorf("email must be between 5 and 255 characters")
	}

	if !strings.Contains(r.Email, "@") {
		return fmt.Errorf("invalid email format")
	}

	return nil
}

// Validate validates the UpdateUserRequest
func (r *UpdateUserRequest) Validate() error {
	if r.Name != nil {
		name := strings.TrimSpace(*r.Name)
		if name == "" {
			return fmt.Errorf("name cannot be empty")
		}
		if len(name) < 2 || len(name) > 100 {
			return fmt.Errorf("name must be between 2 and 100 characters")
		}
		*r.Name = name
	}

	if r.Email != nil {
		email := strings.TrimSpace(*r.Email)
		if email == "" {
			return fmt.Errorf("email cannot be empty")
		}
		if len(email) < 5 || len(email) > 255 {
			return fmt.Errorf("email must be between 5 and 255 characters")
		}
		if !strings.Contains(email, "@") {
			return fmt.Errorf("invalid email format")
		}
		*r.Email = email
	}

	return nil
}

// NewUser creates a new user from CreateUserRequest
func NewUser(req CreateUserRequest, id int) *User {
	now := time.Now()
	return &User{
		ID:        id,
		Name:      req.Name,
		Email:     req.Email,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// Update updates the user with data from UpdateUserRequest
func (u *User) Update(req UpdateUserRequest) {
	if req.Name != nil {
		u.Name = *req.Name
	}
	if req.Email != nil {
		u.Email = *req.Email
	}
	u.UpdatedAt = time.Now()
}
