# Task Management REST API (Go + Gin)

A simple, beginner-friendly REST API for managing tasks, built with Go and the [Gin](https://github.com/gin-gonic/gin) web framework using thread-safe in-memory storage.

---

## Features

- Full CRUD operations for tasks under `/api/v1/tasks`
- Thread-safe in-memory storage (`map[int]models.Task` protected by `sync.RWMutex`)
- JSON binding and input validation (mandatory `title` with at least 3 non-whitespace characters)
- Custom request logging middleware (logs HTTP method and URL)
- Proper HTTP status codes (`200`, `201`, `204`, `400`, `404`)
- Automated tests using Go's `httptest` package

---

## Project Structure

```text
TASK-20/
├── go.mod                      # Go module definition and dependencies
├── main.go                     # Application entry point (mode, port, server startup)
├── models/
│   └── task.go                 # Task struct and request DTOs with validation tags
├── storage/
│   └── memory.go               # Thread-safe in-memory TaskStore
├── middleware/
│   └── logger.go               # Custom RequestLogger middleware (method & URL)
├── handlers/
│   ├── task_handler.go         # HTTP handlers for all task endpoints
│   └── task_handler_test.go    # Unit/integration tests using httptest
└── routes/
    └── routes.go               # Gin router setup, middleware registration, and routes
```

---

## Data Model

Each task has the following JSON structure:

```json
{
  "id": 1,
  "title": "Learn Gin",
  "description": "Build a REST API",
  "completed": false
}
```

### Validation Rules
- `title` is **required** (`binding:"required,min=3"`).
- Leading/trailing whitespace is trimmed, and `title` must contain at least **3 non-whitespace characters**.
- Invalid input or malformed JSON returns `400 Bad Request`.

---

## API Endpoints

Base URL: `http://localhost:8082/api/v1`

| Method | Endpoint | Description | Success Status | Error Statuses |
| :--- | :--- | :--- | :--- | :--- |
| `GET` | `/api/v1/tasks` | Get all tasks (sorted by ID) | `200 OK` | — |
| `GET` | `/api/v1/tasks/:id` | Get a single task by ID | `200 OK` | `400`, `404` |
| `POST` | `/api/v1/tasks` | Create a new task | `201 Created` | `400` |
| `PUT` | `/api/v1/tasks/:id` | Update an existing task | `200 OK` | `400`, `404` |
| `DELETE` | `/api/v1/tasks/:id` | Delete a task | `204 No Content` | `400`, `404` |

### Status Code Summary
- `200 OK` — Successful `GET` or `PUT`
- `201 Created` — Task successfully created (`POST`)
- `204 No Content` — Task successfully deleted (`DELETE`)
- `400 Bad Request` — Invalid JSON, missing/short `title`, or invalid `:id` parameter
- `404 Not Found` — Task with the given ID does not exist

---

## How a Request Flows

1. **Router (`routes/routes.go`)**: Matches the incoming HTTP method and path under `/api/v1/tasks`.
2. **Middleware (`middleware/logger.go`)**: `RequestLogger()` logs `[REQUEST] <METHOD> <URL>` and calls `c.Next()`. `gin.Recovery()` recovers from unexpected panics.
3. **Handler (`handlers/task_handler.go`)**: Parses `:id` (`parseTaskID`), binds and validates JSON (`ShouldBindJSON` + `validateTitle`), and calls the store.
4. **Storage (`storage/memory.go`)**: Acquires a read lock (`RLock`) for reads or write lock (`Lock`) for mutations on the in-memory map, then returns the result or `ErrTaskNotFound`.
5. **Response**: Handler writes the appropriate JSON payload and HTTP status code.

---

## Running the Server

Start the server from the project root:

```powershell
go run .
```

By default, the server runs in **debug** mode on port **`8082`** (configurable via environment variables):

- `PORT` — Change the listening port (default: `8082`)
- `GIN_MODE` — Set to `release` for production or `debug` for development (default: `debug`)

Example in PowerShell:

```powershell
$env:PORT = "9090"
$env:GIN_MODE = "release"
go run .
```

---

## Testing the API

### 1. Run Automated Tests (`httptest`)

```powershell
go test -v ./...
```

To force a fresh (uncached) test run:

```powershell
go test -v -count=1 ./...
```

### 2. Manual Testing (PowerShell)

While `go run .` is running in one terminal, run these in a second terminal:

**Create a task (`POST` → `201 Created`):**
```powershell
Invoke-RestMethod -Method Post -Uri "http://localhost:8082/api/v1/tasks" -ContentType "application/json" -Body '{"title":"Learn Gin","description":"Build REST API","completed":false}'
```

**Get all tasks (`GET` → `200 OK`):**
```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8082/api/v1/tasks"
```

**Get task by ID (`GET` → `200 OK`):**
```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8082/api/v1/tasks/1"
```

**Update a task (`PUT` → `200 OK`):**
```powershell
Invoke-RestMethod -Method Put -Uri "http://localhost:8082/api/v1/tasks/1" -ContentType "application/json" -Body '{"title":"Master Gin","description":"Completed API","completed":true}'
```

**Delete a task (`DELETE` → `204 No Content`):**
```powershell
Invoke-RestMethod -Method Delete -Uri "http://localhost:8082/api/v1/tasks/1"
```
