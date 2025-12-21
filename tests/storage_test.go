package tests

import (
	"testing"
	"time"

	"crud-api/internal/models"
	"crud-api/internal/storage"
)

func TestMemoryUserStorage_Create(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	user := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Create(user)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if user.ID != 1 {
		t.Errorf("Expected user ID to be 1, got %d", user.ID)
	}

	if user.CreatedAt.IsZero() {
		t.Error("Expected CreatedAt to be set")
	}

	if user.UpdatedAt.IsZero() {
		t.Error("Expected UpdatedAt to be set")
	}
}

func TestMemoryUserStorage_CreateDuplicateEmail(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	user1 := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	user2 := &models.User{
		Name:  "Jane Doe",
		Email: "john@example.com", // Same email
	}

	err := store.Create(user1)
	if err != nil {
		t.Errorf("Expected no error for first user, got %v", err)
	}

	err = store.Create(user2)
	if err == nil {
		t.Error("Expected error for duplicate email, got nil")
	}
}

func TestMemoryUserStorage_Get(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	originalUser := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Create(originalUser)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	retrievedUser, err := store.Get(originalUser.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrievedUser.ID != originalUser.ID {
		t.Errorf("Expected ID %d, got %d", originalUser.ID, retrievedUser.ID)
	}

	if retrievedUser.Name != originalUser.Name {
		t.Errorf("Expected Name %s, got %s", originalUser.Name, retrievedUser.Name)
	}

	if retrievedUser.Email != originalUser.Email {
		t.Errorf("Expected Email %s, got %s", originalUser.Email, retrievedUser.Email)
	}
}

func TestMemoryUserStorage_GetNotFound(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	_, err := store.Get(999)
	if err == nil {
		t.Error("Expected error for non-existent user, got nil")
	}
}

func TestMemoryUserStorage_GetAll(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	// Create multiple users
	users := []*models.User{
		{Name: "John Doe", Email: "john@example.com"},
		{Name: "Jane Doe", Email: "jane@example.com"},
		{Name: "Bob Smith", Email: "bob@example.com"},
	}

	for _, user := range users {
		err := store.Create(user)
		if err != nil {
			t.Fatalf("Failed to create user: %v", err)
		}
	}

	retrievedUsers, err := store.GetAll()
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(retrievedUsers) != len(users) {
		t.Errorf("Expected %d users, got %d", len(users), len(retrievedUsers))
	}
}

func TestMemoryUserStorage_Update(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	originalUser := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Create(originalUser)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	originalCreatedAt := originalUser.CreatedAt
	time.Sleep(1 * time.Millisecond) // Ensure time difference

	updatedUser := &models.User{
		ID:    originalUser.ID,
		Name:  "John Smith",
		Email: "johnsmith@example.com",
	}

	err = store.Update(originalUser.ID, updatedUser)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	retrievedUser, err := store.Get(originalUser.ID)
	if err != nil {
		t.Fatalf("Failed to get updated user: %v", err)
	}

	if retrievedUser.Name != "John Smith" {
		t.Errorf("Expected Name 'John Smith', got %s", retrievedUser.Name)
	}

	if retrievedUser.Email != "johnsmith@example.com" {
		t.Errorf("Expected Email 'johnsmith@example.com', got %s", retrievedUser.Email)
	}

	if !retrievedUser.CreatedAt.Equal(originalCreatedAt) {
		t.Error("Expected CreatedAt to remain unchanged")
	}

	if !retrievedUser.UpdatedAt.After(originalCreatedAt) {
		t.Error("Expected UpdatedAt to be after CreatedAt")
	}
}

func TestMemoryUserStorage_UpdateNotFound(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	user := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Update(999, user)
	if err == nil {
		t.Error("Expected error for non-existent user, got nil")
	}
}

func TestMemoryUserStorage_Delete(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	user := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	err = store.Delete(user.ID)
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	_, err = store.Get(user.ID)
	if err == nil {
		t.Error("Expected error when getting deleted user, got nil")
	}
}

func TestMemoryUserStorage_DeleteNotFound(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	err := store.Delete(999)
	if err == nil {
		t.Error("Expected error for non-existent user, got nil")
	}
}

func TestMemoryUserStorage_GetByEmail(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	user := &models.User{
		Name:  "John Doe",
		Email: "john@example.com",
	}

	err := store.Create(user)
	if err != nil {
		t.Fatalf("Failed to create user: %v", err)
	}

	retrievedUser, err := store.GetByEmail("john@example.com")
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if retrievedUser.ID != user.ID {
		t.Errorf("Expected ID %d, got %d", user.ID, retrievedUser.ID)
	}
}

func TestMemoryUserStorage_GetByEmailNotFound(t *testing.T) {
	store := storage.NewMemoryUserStorage()

	_, err := store.GetByEmail("nonexistent@example.com")
	if err == nil {
		t.Error("Expected error for non-existent email, got nil")
	}
}