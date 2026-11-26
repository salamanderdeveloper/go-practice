package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"go-practice/internal/auth"
	"go-practice/internal/models"
	"go-practice/internal/store"
)

// AuthHandler handles user registration and login.
type AuthHandler struct {
	userStore store.UserStore
	jwtSecret string
}

// NewAuthHandler constructs a new AuthHandler.
func NewAuthHandler(userStore store.UserStore, jwtSecret string) *AuthHandler {
	return &AuthHandler{
		userStore: userStore,
		jwtSecret: jwtSecret,
	}
}

// RegisterRoutes attaches authentication endpoints to Gin.
func (h *AuthHandler) RegisterRoutes(r *gin.Engine) {
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
}

// Register handles POST /register
func (h *AuthHandler) Register(c *gin.Context) {
	var input models.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Hash password with bcrypt
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to secure password"})
		return
	}

	// 2. Persist new user in store
	user, err := h.userStore.Create(input.Username, hash)
	if err != nil {
		if errors.Is(err, store.ErrUserAlreadyExists) {
			c.JSON(http.StatusConflict, gin.H{"error": "username already taken"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not create user"})
		return
	}

	// 3. Issue JWT token
	token, err := auth.GenerateToken(user.ID, user.Username, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusCreated, models.AuthResponse{
		Token: token,
		User:  user,
	})
}

// Login handles POST /login
func (h *AuthHandler) Login(c *gin.Context) {
	var input models.AuthInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 1. Look up user by username
	user, err := h.userStore.GetByUsername(input.Username)
	if err != nil {
		// Return generic unauthorized to avoid leaking whether user exists
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	// 2. Compare bcrypt hash against plaintext password
	if !auth.CheckPassword(input.Password, user.PasswordHash) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid username or password"})
		return
	}

	// 3. Issue JWT token
	token, err := auth.GenerateToken(user.ID, user.Username, h.jwtSecret)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to generate token"})
		return
	}

	c.JSON(http.StatusOK, models.AuthResponse{
		Token: token,
		User:  user,
	})
}
