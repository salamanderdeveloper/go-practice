# Go Backend from Scratch: JWT Authentication, Clean Architecture & Task API

Welcome to your Go backend project! This repository contains a production-ready, multi-tenant RESTful CRUD API built with Go and the **Gin** web framework. It features **stateless JWT authentication**, password hashing with **bcrypt**, user-isolated task ownership, custom middlewares, and automated integration testing with `net/http/httptest`.

---

## 📚 Table of Contents
1. [Core Concepts Learned](#1-core-concepts-learned)
2. [Project Architecture & Directory Layout](#2-project-architecture--directory-layout)
3. [Authentication & Security Architecture](#3-authentication--security-architecture)
4. [API Endpoints Reference](#4-api-endpoints-reference)
5. [Running the Application](#5-running-the-application)
6. [Testing the Endpoints with cURL](#6-testing-the-endpoints-with-curl)
7. [Automated Testing (`go test`)](#7-automated-testing-go-test)
8. [Next Steps](#8-next-steps)

---

## 1. Core Concepts Learned

### Standard Library (`net/http`) vs. Frameworks (`Gin`)
- **`net/http`**: Go's built-in web package. Fast, rock-solid, zero external dependencies.
- **`Gin`**: High-performance HTTP framework. Provides convenient routing, JSON binding/validation, middleware chaining, and crash recovery.

### Password Security (`bcrypt`)
- Plaintext passwords must **never** be stored.
- When a user registers or logs in, we use `golang.org/x/crypto/bcrypt`:
  - `bcrypt.GenerateFromPassword`: Converts passwords into salted, one-way hashes.
  - `bcrypt.CompareHashAndPassword`: Securely verifies login credentials without decrypting anything.
  - The `User` struct hides the hash from all JSON outputs using `json:"-"`:
    ```go
    type User struct {
        ID           int       `json:"id"`
        Username     string    `json:"username"`
        PasswordHash string    `json:"-"` // Hidden from JSON responses!
        CreatedAt    time.Time `json:"created_at"`
    }
    ```

### Stateless JWT Authentication (`golang-jwt/jwt/v5`)
- **No server-side session storage**: The server does not maintain an active session table in RAM or a database.
- **HMAC-SHA256 Signing**:
  - The server signs tokens containing user claims (`user_id`, `username`, `exp`) using `JWT_SECRET`.
  - On every request, the `RequireJWT` middleware re-calculates the signature using `JWT_SECRET` to verify the payload has not been tampered with.

### Interfaces & Dependency Injection
By defining decoupled interfaces in `internal/store`:
```go
type TaskStore interface {
    Create(userID int, title string) models.Task
    GetAllByUserID(userID int) []models.Task
    GetByID(userID, taskID int) (models.Task, bool)
    Update(userID, taskID int, title string, completed bool) (models.Task, bool)
    Delete(userID, taskID int) bool
}
```
The HTTP handlers (`internal/handlers`) depend strictly on interfaces, allowing storage implementations (In-Memory, SQLite, PostgreSQL) to be swapped with zero changes to route handlers.

---

## 2. Project Architecture & Directory Layout

```text
go-practice/
├── cmd/
│   └── server/
│       └── main.go                  # Application entry point: wires stores, auth, handlers & router
├── internal/
│   ├── auth/
│   │   └── jwt.go                   # Password hashing (bcrypt) & JWT generation/validation
│   ├── handlers/
│   │   ├── auth_handler.go          # Route handlers for /register and /login
│   │   ├── task_handler.go          # Route handlers for /tasks (scoped to authenticated user)
│   │   └── task_handler_test.go     # End-to-end HTTP integration tests for auth and tasks
│   ├── middleware/
│   │   ├── middleware.go            # RequestIDAndLogger (observability) & RequireJWT (auth)
│   │   └── middleware_test.go       # Unit tests for middleware behaviors
│   ├── models/
│   │   ├── task.go                  # Task model & input schemas
│   │   └── user.go                  # User model & credentials DTOs
│   └── store/
│       ├── task_store.go            # User-isolated TaskStore interface & MemoryTaskStore
│       ├── user_store.go            # UserStore interface & MemoryUserStore (unique username check)
│       └── task_store_test.go       # Unit tests for user and task storage
├── go.mod                           # Module definitions & dependencies
├── go.sum                           # Cryptographic dependency checksums
├── server                           # Compiled binary (executable)
└── README.md
```

---

## 3. Authentication & Security Architecture

### Request Flow with JWT & Middleware

```text
1. USER REGISTRATION / LOGIN
Client  ── POST /register or /login ──────────────────►  AuthHandler
Client  ◄── Returns { "token": "eyJhbGci..." } ─────────  (Signs JWT with JWT_SECRET)

2. ACCESSING PROTECTED ROUTES
Client  ── GET /tasks ────────────────────────────────►  RequestIDAndLogger Middleware
           (Header: Authorization: Bearer <token>)        (Attaches X-Request-ID & starts latency timer)
                                                                 │
                                                                 ▼
                                                         RequireJWT Middleware
                                                         (Re-verifies HMAC signature with JWT_SECRET)
                                                         (Sets "userID" in Gin context)
                                                                 │
                                                                 ▼
                                                         TaskHandler.GetAllTasks
                                                         (Fetches tasks strictly for that userID)
                                                                 │
                                                                 ▼
Client  ◄── Returns ONLY that user's tasks ────────────── MemoryTaskStore
```

### Why Stateless JWT?
- **Zero Database Session Lookups**: The token carries its own cryptographically verified payload.
- **Multi-Tenant Isolation**: Every task belongs to a `user_id`. Alice can never see, modify, or delete Bob's tasks (returns `404 Not Found`).

---

## 4. API Endpoints Reference

| Method | Endpoint | Protection | Description | Request Body | Headers | Success Status |
|---|---|---|---|---|---|---|
| **POST** | `/register` | **Public** | Register new user | `{"username": "...", "password": "..."}` | *None* | `201 Created` |
| **POST** | `/login` | **Public** | Authenticate & get JWT | `{"username": "...", "password": "..."}` | *None* | `200 OK` |
| **GET** | `/health` | **Public** | Health check | *None* | *None* | `200 OK` |
| **GET** | `/tasks` | **JWT Required** | List my tasks | *None* | `Authorization: Bearer <token>` | `200 OK` |
| **POST** | `/tasks` | **JWT Required** | Create new task | `{"title": "..."}` | `Authorization: Bearer <token>` | `201 Created` |
| **GET** | `/tasks/:id` | **JWT Required** | Get my task by ID | *None* | `Authorization: Bearer <token>` | `200 OK` |
| **PUT** | `/tasks/:id` | **JWT Required** | Update my task | `{"title": "...", "completed": true}` | `Authorization: Bearer <token>` | `200 OK` |
| **DELETE** | `/tasks/:id` | **JWT Required** | Delete my task | *None* | `Authorization: Bearer <token>` | `204 No Content` |

---

## 5. Running the Application

### Option A: Development Mode
```bash
# Uses default development JWT secret
go run ./cmd/server

# Or specify a custom production JWT secret:
JWT_SECRET="my-super-secret-key-32-chars-long" go run ./cmd/server
```

### Option B: Production Binary Build
```bash
# 1. Compile to a standalone binary
go build -o server ./cmd/server

# 2. Run the executable
./server
```

The server listens on `http://localhost:8080`.

---

## 6. Testing the Endpoints with cURL

Open another terminal and walk through the authentication flow:

### 1. Register a New User (`alice`)
```bash
curl -X POST http://localhost:8080/register \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "password": "password123"}'
```
*Response:*
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "alice",
    "created_at": "..."
  }
}
```

### 2. Login to Get Token
```bash
curl -X POST http://localhost:8080/login \
  -H "Content-Type: application/json" \
  -d '{"username": "alice", "password": "password123"}'
```

### 3. Store Token in a Variable
```bash
TOKEN="<paste-token-from-step-1-or-2>"
```

### 4. Create Task (Authenticated)
```bash
curl -i -X POST http://localhost:8080/tasks \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title": "Alice private task"}'
```

### 5. List Authenticated User's Tasks
```bash
curl -i http://localhost:8080/tasks \
  -H "Authorization: Bearer $TOKEN"
```

### 6. Verify Security (Calling without Token fails with 401)
```bash
curl -i http://localhost:8080/tasks
```
*Response: `HTTP/1.1 401 Unauthorized`*

### 7. Update Task
```bash
curl -i -X PUT http://localhost:8080/tasks/1 \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{"title": "Alice completed task", "completed": true}'
```

### 8. Delete Task
```bash
curl -i -X DELETE http://localhost:8080/tasks/1 \
  -H "Authorization: Bearer $TOKEN"
```

---

## 7. Automated Testing (`go test`)

The test suite validates password hashing, JWT signing/expiry, middleware interception, and multi-user isolation in memory without opening network ports.

### Run All Tests
```bash
go test -v ./internal/...
```

### Test Suite Output
```text
=== RUN   TestAuthFlow_RegisterAndLogin
--- PASS: TestAuthFlow_RegisterAndLogin (0.18s)
=== RUN   TestTasks_UserIsolationWithJWT
--- PASS: TestTasks_UserIsolationWithJWT (0.00s)
=== RUN   TestRequestIDAndLogger
--- PASS: TestRequestIDAndLogger (0.00s)
=== RUN   TestRequireJWT
--- PASS: TestRequireJWT (0.00s)
=== RUN   TestMemoryUserStore_CreateAndGet
--- PASS: TestMemoryUserStore_CreateAndGet (0.00s)
=== RUN   TestMemoryTaskStore_ScopedToUser
--- PASS: TestMemoryTaskStore_ScopedToUser (0.00s)
PASS
```

---

## 8. Next Steps
- **Database Persistence with SQLite**: Replace `MemoryUserStore` and `MemoryTaskStore` with SQLite via `database/sql` so users and tasks survive server restarts.
- **Refresh Tokens**: Implement a refresh token rotation pattern for long-lived sessions.
- **Role-Based Access Control (RBAC)**: Add user roles (e.g. `admin`, `member`) and role verification middleware.
