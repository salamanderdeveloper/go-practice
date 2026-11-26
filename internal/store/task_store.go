package store

import (
	"sync"
	"time"

	"go-practice/internal/models"
)

// TaskStore defines the interface for task storage operations scoped to a specific User.
type TaskStore interface {
	Create(userID int, title string) models.Task
	GetAllByUserID(userID int) []models.Task
	GetByID(userID, taskID int) (models.Task, bool)
	Update(userID, taskID int, title string, completed bool) (models.Task, bool)
	Delete(userID, taskID int) bool
}

// MemoryTaskStore manages tasks in memory safely across goroutines.
type MemoryTaskStore struct {
	mu     sync.RWMutex
	tasks  map[int]models.Task
	nextID int
}

// NewMemoryTaskStore initializes and returns a thread-safe in-memory task store.
func NewMemoryTaskStore() *MemoryTaskStore {
	return &MemoryTaskStore{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

// Create adds a new task linked to the specified userID.
func (s *MemoryTaskStore) Create(userID int, title string) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task := models.Task{
		ID:        s.nextID,
		UserID:    userID,
		Title:     title,
		Completed: false,
		CreatedAt: time.Now().UTC(),
	}

	s.tasks[s.nextID] = task
	s.nextID++

	return task
}

// GetAllByUserID returns all tasks belonging only to the specified userID.
func (s *MemoryTaskStore) GetAllByUserID(userID int) []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var list []models.Task
	for _, t := range s.tasks {
		if t.UserID == userID {
			list = append(list, t)
		}
	}
	return list
}

// GetByID retrieves a task only if it belongs to the specified userID.
func (s *MemoryTaskStore) GetByID(userID, taskID int) (models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[taskID]
	if !exists || task.UserID != userID {
		return models.Task{}, false
	}
	return task, true
}

// Update modifies a task only if it belongs to the specified userID.
func (s *MemoryTaskStore) Update(userID, taskID int, title string, completed bool) (models.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists || task.UserID != userID {
		return models.Task{}, false
	}

	task.Title = title
	task.Completed = completed
	s.tasks[taskID] = task

	return task, true
}

// Delete removes a task only if it belongs to the specified userID.
func (s *MemoryTaskStore) Delete(userID, taskID int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[taskID]
	if !exists || task.UserID != userID {
		return false
	}

	delete(s.tasks, taskID)
	return true
}
