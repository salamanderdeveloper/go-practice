package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"go-practice/internal/auth"
	"go-practice/internal/handlers"
	"go-practice/internal/models"
	"go-practice/internal/store"
)

const testJWTSecret = "test-secret-key"

func setupTestEnvironment() (*gin.Engine, store.UserStore, store.TaskStore) {
	gin.SetMode(gin.TestMode)
	r := gin.New()

	uStore := store.NewMemoryUserStore()
	tStore := store.NewMemoryTaskStore()

	authHandler := handlers.NewAuthHandler(uStore, testJWTSecret)
	taskHandler := handlers.NewTaskHandler(tStore)

	authHandler.RegisterRoutes(r)
	taskHandler.RegisterRoutes(r, testJWTSecret)

	return r, uStore, tStore
}

func TestAuthFlow_RegisterAndLogin(t *testing.T) {
	router, _, _ := setupTestEnvironment()

	// 1. Register new user
	regPayload := `{"username": "testuser", "password": "password123"}`
	req, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(regPayload))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created on register, got %d: %s", w.Code, w.Body.String())
	}

	var res models.AuthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if res.Token == "" || res.User.Username != "testuser" {
		t.Errorf("invalid register response: %+v", res)
	}

	// 2. Duplicate registration should fail with 409 Conflict
	wDup := httptest.NewRecorder()
	reqDup, _ := http.NewRequest(http.MethodPost, "/register", bytes.NewBufferString(regPayload))
	reqDup.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wDup, reqDup)
	if wDup.Code != http.StatusConflict {
		t.Errorf("expected 409 Conflict for duplicate username, got %d", wDup.Code)
	}

	// 3. Login with correct password
	loginPayload := `{"username": "testuser", "password": "password123"}`
	wLogin := httptest.NewRecorder()
	reqLogin, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(loginPayload))
	reqLogin.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wLogin, reqLogin)

	if wLogin.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on login, got %d", wLogin.Code)
	}

	// 4. Login with wrong password should fail with 401 Unauthorized
	wrongPayload := `{"username": "testuser", "password": "wrongpassword"}`
	wWrong := httptest.NewRecorder()
	reqWrong, _ := http.NewRequest(http.MethodPost, "/login", bytes.NewBufferString(wrongPayload))
	reqWrong.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(wWrong, reqWrong)

	if wWrong.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for wrong password, got %d", wWrong.Code)
	}
}

func TestTasks_UserIsolationWithJWT(t *testing.T) {
	router, _, _ := setupTestEnvironment()

	// Generate valid tokens directly using auth service for two different users
	tokenAlice, _ := auth.GenerateToken(1, "alice", testJWTSecret)
	tokenBob, _ := auth.GenerateToken(2, "bob", testJWTSecret)

	// 1. Request without token must be blocked (401)
	reqNoAuth, _ := http.NewRequest(http.MethodGet, "/tasks", nil)
	wNoAuth := httptest.NewRecorder()
	router.ServeHTTP(wNoAuth, reqNoAuth)
	if wNoAuth.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without token, got %d", wNoAuth.Code)
	}

	// 2. Alice creates a task
	taskPayload := `{"title": "Alice's Secret Plan"}`
	reqCreate, _ := http.NewRequest(http.MethodPost, "/tasks", bytes.NewBufferString(taskPayload))
	reqCreate.Header.Set("Content-Type", "application/json")
	reqCreate.Header.Set("Authorization", "Bearer "+tokenAlice)
	wCreate := httptest.NewRecorder()
	router.ServeHTTP(wCreate, reqCreate)
	if wCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", wCreate.Code, wCreate.Body.String())
	}

	var created models.Task
	json.Unmarshal(wCreate.Body.Bytes(), &created)

	// 3. Bob attempts to list tasks -> should receive empty list []
	reqBobList, _ := http.NewRequest(http.MethodGet, "/tasks", nil)
	reqBobList.Header.Set("Authorization", "Bearer "+tokenBob)
	wBobList := httptest.NewRecorder()
	router.ServeHTTP(wBobList, reqBobList)

	var bobTasks []models.Task
	json.Unmarshal(wBobList.Body.Bytes(), &bobTasks)
	if len(bobTasks) != 0 {
		t.Errorf("Bob should see 0 tasks, got %d", len(bobTasks))
	}

	// 4. Bob attempts to GET Alice's task by ID -> 404 Not Found
	reqBobGet, _ := http.NewRequest(http.MethodGet, "/tasks/1", nil)
	reqBobGet.Header.Set("Authorization", "Bearer "+tokenBob)
	wBobGet := httptest.NewRecorder()
	router.ServeHTTP(wBobGet, reqBobGet)
	if wBobGet.Code != http.StatusNotFound {
		t.Errorf("expected 404 when Bob tries to get Alice's task, got %d", wBobGet.Code)
	}

	// 5. Alice can get her own task -> 200 OK
	reqAliceGet, _ := http.NewRequest(http.MethodGet, "/tasks/1", nil)
	reqAliceGet.Header.Set("Authorization", "Bearer "+tokenAlice)
	wAliceGet := httptest.NewRecorder()
	router.ServeHTTP(wAliceGet, reqAliceGet)
	if wAliceGet.Code != http.StatusOK {
		t.Errorf("expected 200 for Alice accessing her own task, got %d", wAliceGet.Code)
	}
}
