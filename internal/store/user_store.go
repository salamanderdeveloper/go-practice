package store

import (
	"errors"
	"sync"
	"time"

	"go-practice/internal/models"
)

var (
	ErrUserAlreadyExists = errors.New("username already taken")
	ErrUserNotFound      = errors.New("user not found")
)

// UserStore defines storage operations for user accounts.
type UserStore interface {
	Create(username, passwordHash string) (models.User, error)
	GetByUsername(username string) (models.User, error)
	GetByID(id int) (models.User, error)
}

// MemoryUserStore implements UserStore safely across goroutines.
type MemoryUserStore struct {
	mu     sync.RWMutex
	users  map[int]models.User
	byName map[string]int // Maps username -> ID for O(1) lookups
	nextID int
}

// NewMemoryUserStore initializes a thread-safe in-memory user store.
func NewMemoryUserStore() *MemoryUserStore {
	return &MemoryUserStore{
		users:  make(map[int]models.User),
		byName: make(map[string]int),
		nextID: 1,
	}
}

// Create stores a new user if the username is unique.
func (s *MemoryUserStore) Create(username, passwordHash string) (models.User, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.byName[username]; exists {
		return models.User{}, ErrUserAlreadyExists
	}

	user := models.User{
		ID:           s.nextID,
		Username:     username,
		PasswordHash: passwordHash,
		CreatedAt:    time.Now().UTC(),
	}

	s.users[s.nextID] = user
	s.byName[username] = s.nextID
	s.nextID++

	return user, nil
}

// GetByUsername finds a user by their unique username.
func (s *MemoryUserStore) GetByUsername(username string) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	id, exists := s.byName[username]
	if !exists {
		return models.User{}, ErrUserNotFound
	}

	return s.users[id], nil
}

// GetByID finds a user by their primary key ID.
func (s *MemoryUserStore) GetByID(id int) (models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return models.User{}, ErrUserNotFound
	}

	return user, nil
}
