package tests

import (
	"testing"

	"crud-api/internal/models"
)

func TestCreateUserRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     models.CreateUserRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request",
			req: models.CreateUserRequest{
				Name:  "John Doe",
				Email: "john@example.com",
			},
			wantErr: false,
		},
		{
			name: "missing name",
			req: models.CreateUserRequest{
				Name:  "",
				Email: "john@example.com",
			},
			wantErr: true,
			errMsg:  "name is required",
		},
		{
			name: "name too short",
			req: models.CreateUserRequest{
				Name:  "J",
				Email: "john@example.com",
			},
			wantErr: true,
			errMsg:  "name must be between 2 and 100 characters",
		},
		{
			name: "name too long",
			req: models.CreateUserRequest{
				Name:  string(make([]byte, 101)), // 101 characters
				Email: "john@example.com",
			},
			wantErr: true,
			errMsg:  "name must be between 2 and 100 characters",
		},
		{
			name: "missing email",
			req: models.CreateUserRequest{
				Name:  "John Doe",
				Email: "",
			},
			wantErr: true,
			errMsg:  "email is required",
		},
		{
			name: "email too short",
			req: models.CreateUserRequest{
				Name:  "John Doe",
				Email: "a@b", // Too short
			},
			wantErr: true,
			errMsg:  "email must be between 5 and 255 characters",
		},
		{
			name: "email too long",
			req: models.CreateUserRequest{
				Name:  "John Doe",
				Email: string(make([]byte, 256)) + "@example.com", // Too long
			},
			wantErr: true,
			errMsg:  "email must be between 5 and 255 characters",
		},
		{
			name: "invalid email format",
			req: models.CreateUserRequest{
				Name:  "John Doe",
				Email: "invalid-email",
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "valid request with whitespace",
			req: models.CreateUserRequest{
				Name:  "  John Doe  ",
				Email: "  john@example.com  ",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("CreateUserRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf("CreateUserRequest.Validate() error message = %v, want %v", err.Error(), tt.errMsg)
			}
			if !tt.wantErr && tt.req.Name != "John Doe" && tt.req.Name != "  John Doe  " {
				t.Errorf("Expected name to be trimmed or unchanged, got: %s", tt.req.Name)
			}
		})
	}
}

func TestUpdateUserRequest_Validate(t *testing.T) {
	tests := []struct {
		name    string
		req     models.UpdateUserRequest
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid request with name",
			req: models.UpdateUserRequest{
				Name: &[]string{"John Doe"}[0],
			},
			wantErr: false,
		},
		{
			name: "valid request with email",
			req: models.UpdateUserRequest{
				Email: &[]string{"john@example.com"}[0],
			},
			wantErr: false,
		},
		{
			name: "valid request with both",
			req: models.UpdateUserRequest{
				Name:  &[]string{"John Doe"}[0],
				Email: &[]string{"john@example.com"}[0],
			},
			wantErr: false,
		},
		{
			name: "valid request with nil values",
			req: models.UpdateUserRequest{
				Name:  nil,
				Email: nil,
			},
			wantErr: false,
		},
		{
			name: "empty name",
			req: models.UpdateUserRequest{
				Name: &[]string{""}[0],
			},
			wantErr: true,
			errMsg:  "name cannot be empty",
		},
		{
			name: "name too short",
			req: models.UpdateUserRequest{
				Name: &[]string{"J"}[0],
			},
			wantErr: true,
			errMsg:  "name must be between 2 and 100 characters",
		},
		{
			name: "empty email",
			req: models.UpdateUserRequest{
				Email: &[]string{""}[0],
			},
			wantErr: true,
			errMsg:  "email cannot be empty",
		},
		{
			name: "invalid email format",
			req: models.UpdateUserRequest{
				Email: &[]string{"invalid-email"}[0],
			},
			wantErr: true,
			errMsg:  "invalid email format",
		},
		{
			name: "valid request with whitespace",
			req: models.UpdateUserRequest{
				Name:  &[]string{"  John Doe  "}[0],
				Email: &[]string{"  john@example.com  "}[0],
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.req.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("UpdateUserRequest.Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err.Error() != tt.errMsg {
				t.Errorf("UpdateUserRequest.Validate() error message = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestNewUser(t *testing.T) {
	req := models.CreateUserRequest{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user := models.NewUser(req, 42)

	if user.ID != 42 {
		t.Errorf("Expected ID 42, got %d", user.ID)
	}

	if user.Name != "John Doe" {
		t.Errorf("Expected Name 'John Doe', got %s", user.Name)
	}

	if user.Email != "john@example.com" {
		t.Errorf("Expected Email 'john@example.com', got %s", user.Email)
	}

	if user.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}

	if !user.CreatedAt.Equal(user.UpdatedAt) {
		t.Error("Expected CreatedAt and UpdatedAt to be equal for new user")
	}
}

func TestUser_Update(t *testing.T) {
	user := &models.User{
		ID:        1,
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: user.CreatedAt, // This will be zero initially
		UpdatedAt: user.UpdatedAt, // This will be zero initially
	}

	// Simulate some time passing
	originalUpdatedAt := user.UpdatedAt

	req := models.UpdateUserRequest{
		Name:  &[]string{"John Smith"}[0],
		Email: &[]string{"johnsmith@example.com"}[0],
	}

	user.Update(req)

	if user.Name != "John Smith" {
		t.Errorf("Expected Name 'John Smith', got %s", user.Name)
	}

	if user.Email != "johnsmith@example.com" {
		t.Errorf("Expected Email 'johnsmith@example.com', got %s", user.Email)
	}

	if !user.UpdatedAt.After(originalUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}

func TestUser_UpdatePartial(t *testing.T) {
	user := &models.User{
		ID:        1,
		Name:      "John Doe",
		Email:     "john@example.com",
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}

	originalName := user.Name
	originalEmail := user.Email
	originalUpdatedAt := user.UpdatedAt

	// Update only name
	req := models.UpdateUserRequest{
		Name:  &[]string{"John Smith"}[0],
		Email: nil,
	}

	user.Update(req)

	if user.Name != "John Smith" {
		t.Errorf("Expected Name 'John Smith', got %s", user.Name)
	}

	if user.Email != originalEmail {
		t.Errorf("Expected Email to remain unchanged, got %s", user.Email)
	}

	if !user.UpdatedAt.After(originalUpdatedAt) {
		t.Error("Expected UpdatedAt to be updated")
	}
}