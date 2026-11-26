package models

import "time"

// User represents an authenticated user account.
type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"` // "-" prevents the hash from ever being exposed in JSON responses!
	CreatedAt    time.Time `json:"created_at"`
}

// AuthInput defines credentials expected during /register and /login.
type AuthInput struct {
	Username string `json:"username" binding:"required,min=3,max=30"`
	Password string `json:"password" binding:"required,min=6"`
}

// AuthResponse defines the payload returned on successful login or registration.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
