package storage

import (
	"fmt"
	"sync"
	"time"

	"crud-api/internal/models"
)

// UserStorage defines the interface for user storage operations
type UserStorage interface {
	Create(user *models.User) error
	Get(id int) (*models.User, error)
	GetAll() ([]*models.User, error)
	Update(id int, user *models.User) error
	Delete(id int) error
	GetByEmail(email string) (*models.User, error)
}

// MemoryUserStorage implements UserStorage with in-memory storage
type MemoryUserStorage struct {
	mu     sync.RWMutex
	users  map[int]*models.User
	nextID int
}

// NewMemoryUserStorage creates a new MemoryUserStorage instance
func NewMemoryUserStorage() *MemoryUserStorage {
	return &MemoryUserStorage{
		users:  make(map[int]*models.User),
		nextID: 1,
	}
}

// Create adds a new user to storage
func (s *MemoryUserStorage) Create(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Check if email already exists
	for _, existingUser := range s.users {
		if existingUser.Email == user.Email {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
	}

	user.ID = s.nextID
	now := time.Now()
	user.CreatedAt = now
	user.UpdatedAt = now

	s.users[user.ID] = user
	s.nextID++

	return nil
}

// Get retrieves a user by ID
func (s *MemoryUserStorage) Get(id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, fmt.Errorf("user with id %d not found", id)
	}

	// Return a copy to prevent external modifications
	return &models.User{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}, nil
}

// GetAll retrieves all users
func (s *MemoryUserStorage) GetAll() ([]*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]*models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, &models.User{
			ID:        user.ID,
			Name:      user.Name,
			Email:     user.Email,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		})
	}

	return users, nil
}

// Update updates an existing user
func (s *MemoryUserStorage) Update(id int, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingUser, exists := s.users[id]
	if !exists {
		return fmt.Errorf("user with id %d not found", id)
	}

	// Check if email already exists for another user
	for uid, existing := range s.users {
		if uid != id && existing.Email == user.Email {
			return fmt.Errorf("user with email %s already exists", user.Email)
		}
	}

	existingUser.Name = user.Name
	existingUser.Email = user.Email
	existingUser.UpdatedAt = time.Now()

	return nil
}

// Delete removes a user by ID
func (s *MemoryUserStorage) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, exists := s.users[id]
	if !exists {
		return fmt.Errorf("user with id %d not found", id)
	}

	delete(s.users, id)
	return nil
}

// GetByEmail retrieves a user by email
func (s *MemoryUserStorage) GetByEmail(email string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if user.Email == email {
			// Return a copy to prevent external modifications
			return &models.User{
				ID:        user.ID,
				Name:      user.Name,
				Email:     user.Email,
				CreatedAt: user.CreatedAt,
				UpdatedAt: user.UpdatedAt,
			}, nil
		}
	}

	return nil, fmt.Errorf("user with email %s not found", email)
}
