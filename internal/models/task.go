package models

import "time"

// Task represents a single todo item in our system.
// Each task now belongs to a specific User via UserID.
type Task struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	Title     string    `json:"title" binding:"required"`
	Completed bool      `json:"completed"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateTaskInput defines the schema expected when creating a new task.
type CreateTaskInput struct {
	Title string `json:"title" binding:"required"`
}

// UpdateTaskInput defines the schema expected when updating an existing task.
type UpdateTaskInput struct {
	Title     string `json:"title" binding:"required"`
	Completed bool   `json:"completed"`
}
