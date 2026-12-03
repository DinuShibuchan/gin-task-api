package handlers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"task-api/models"
	"task-api/routes"
	"task-api/storage"
)

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	store := storage.NewTaskStore()
	return routes.SetupRouter(store)
}

func TestCreateAndGetTasks(t *testing.T) {
	router := setupTestRouter()

	// 1. Initially empty list
	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}

	var tasks []models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &tasks); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if len(tasks) != 0 {
		t.Fatalf("expected 0 tasks, got %d", len(tasks))
	}

	// 2. Create a valid task
	body := []byte(`{"title":"Learn Gin","description":"Build a REST API","completed":false}`)
	req = httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d: %s", w.Code, w.Body.String())
	}

	var created models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil {
		t.Fatalf("failed to unmarshal created task: %v", err)
	}
	if created.ID != 1 || created.Title != "Learn Gin" || created.Completed {
		t.Fatalf("unexpected created task: %+v", created)
	}

	// 3. Get task by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/1", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestCreateTaskValidation(t *testing.T) {
	router := setupTestRouter()

	cases := []struct {
		name string
		body string
	}{
		{"missing title", `{"description":"No title"}`},
		{"short title", `{"title":"ab"}`},
		{"whitespace title", `{"title":"   "}`},
		{"invalid json", `{"title":`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != http.StatusBadRequest {
				t.Fatalf("expected status 400 for %s, got %d", tc.name, w.Code)
			}
		})
	}
}

func TestUpdateAndDeleteTask(t *testing.T) {
	router := setupTestRouter()

	// Create task
	createBody := []byte(`{"title":"Initial Task","description":"First","completed":false}`)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBuffer(createBody))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}

	// Update task
	updateBody := []byte(`{"title":"Updated Task","description":"Done","completed":true}`)
	req = httptest.NewRequest(http.MethodPut, "/api/v1/tasks/1", bytes.NewBuffer(updateBody))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200 on update, got %d: %s", w.Code, w.Body.String())
	}

	var updated models.Task
	if err := json.Unmarshal(w.Body.Bytes(), &updated); err != nil {
		t.Fatalf("failed to unmarshal updated task: %v", err)
	}
	if updated.Title != "Updated Task" || !updated.Completed {
		t.Fatalf("unexpected updated task: %+v", updated)
	}

	// Delete task
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/1", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNoContent {
		t.Fatalf("expected status 204 on delete, got %d", w.Code)
	}

	// Verify deleted task returns 404
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/1", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 after delete, got %d", w.Code)
	}
}

func TestNotFoundAndInvalidID(t *testing.T) {
	router := setupTestRouter()

	// 404 on GET, PUT, DELETE for missing task
	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		req := httptest.NewRequest(method, "/api/v1/tasks/999", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != http.StatusNotFound {
			t.Fatalf("expected 404 for %s /api/v1/tasks/999, got %d", method, w.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPut, "/api/v1/tasks/999", bytes.NewBufferString(`{"title":"Valid Title"}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for PUT /api/v1/tasks/999, got %d", w.Code)
	}

	// 400 on invalid ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/abc", nil)
	w = httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid ID, got %d", w.Code)
	}
}
