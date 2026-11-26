package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-practice/internal/middleware"
	"go-practice/internal/models"
	"go-practice/internal/store"
)

// TaskHandler handles HTTP requests for tasks scoped to authenticated users.
type TaskHandler struct {
	store store.TaskStore
}

// NewTaskHandler constructs a new TaskHandler with the provided task store.
func NewTaskHandler(store store.TaskStore) *TaskHandler {
	return &TaskHandler{store: store}
}

// RegisterRoutes registers task endpoints onto a Gin engine.
// All /tasks endpoints are protected by RequireJWT.
func (h *TaskHandler) RegisterRoutes(r *gin.Engine, jwtSecret string) {
	// Public health check
	r.GET("/health", h.HealthCheck)

	// Protected routes: Require valid JWT token in "Authorization: Bearer <token>"
	protected := r.Group("/tasks")
	protected.Use(middleware.RequireJWT(jwtSecret))
	{
		protected.GET("", h.GetAllTasks)
		protected.POST("", h.CreateTask)
		protected.GET("/:id", h.GetTaskByID)
		protected.PUT("/:id", h.UpdateTask)
		protected.DELETE("/:id", h.DeleteTask)
	}
}

// HealthCheck handles GET /health
func (h *TaskHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

// getUserID extracts the authenticated user ID placed in Context by RequireJWT middleware.
func getUserID(c *gin.Context) int {
	val, _ := c.Get("userID")
	userID, _ := val.(int)
	return userID
}

// GetAllTasks handles GET /tasks (returns only the authenticated user's tasks)
func (h *TaskHandler) GetAllTasks(c *gin.Context) {
	userID := getUserID(c)
	tasks := h.store.GetAllByUserID(userID)
	if tasks == nil {
		tasks = []models.Task{} // Return empty JSON array [] instead of null
	}
	c.JSON(http.StatusOK, tasks)
}

// CreateTask handles POST /tasks (creates task owned by authenticated user)
func (h *TaskHandler) CreateTask(c *gin.Context) {
	userID := getUserID(c)

	var input models.CreateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task := h.store.Create(userID, input.Title)
	c.JSON(http.StatusCreated, task)
}

// GetTaskByID handles GET /tasks/:id (only succeeds if task belongs to user)
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID, must be an integer"})
		return
	}

	task, found := h.store.GetByID(userID, id)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// UpdateTask handles PUT /tasks/:id (only succeeds if task belongs to user)
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID, must be an integer"})
		return
	}

	var input models.UpdateTaskInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	task, found := h.store.Update(userID, id, input.Title, input.Completed)
	if !found {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask handles DELETE /tasks/:id (only succeeds if task belongs to user)
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	userID := getUserID(c)
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task ID, must be an integer"})
		return
	}

	if !h.store.Delete(userID, id) {
		c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
		return
	}

	c.Status(http.StatusNoContent)
}
