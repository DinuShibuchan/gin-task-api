package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"task-api/models"
	"task-api/storage"
)

// TaskHandler handles HTTP requests for task operations.
type TaskHandler struct {
	store *storage.TaskStore
}

// NewTaskHandler creates a TaskHandler with the given TaskStore.
func NewTaskHandler(store *storage.TaskStore) *TaskHandler {
	return &TaskHandler{store: store}
}

// GetTasks handles GET /api/v1/tasks and returns all tasks.
func (h *TaskHandler) GetTasks(c *gin.Context) {
	tasks := h.store.GetAll()
	c.JSON(http.StatusOK, tasks)
}

// GetTaskByID handles GET /api/v1/tasks/:id and returns a single task.
func (h *TaskHandler) GetTaskByID(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	task, err := h.store.GetByID(id)
	if err != nil {
		if errors.Is(err, storage.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// CreateTask handles POST /api/v1/tasks and creates a new task.
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req models.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: title is required and must be at least 3 characters"})
		return
	}

	title, ok := validateTitle(c, req.Title)
	if !ok {
		return
	}
	req.Title = title

	task := h.store.Create(req)
	c.JSON(http.StatusCreated, task)
}

// UpdateTask handles PUT /api/v1/tasks/:id and updates an existing task.
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	var req models.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: title is required and must be at least 3 characters"})
		return
	}

	title, ok := validateTitle(c, req.Title)
	if !ok {
		return
	}
	req.Title = title

	task, err := h.store.Update(id, req)
	if err != nil {
		if errors.Is(err, storage.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask handles DELETE /api/v1/tasks/:id and deletes a task.
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id, ok := parseTaskID(c)
	if !ok {
		return
	}

	if err := h.store.Delete(id); err != nil {
		if errors.Is(err, storage.ErrTaskNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to delete task"})
		return
	}

	c.Status(http.StatusNoContent)
}

// parseTaskID extracts and validates the :id path parameter.
func parseTaskID(c *gin.Context) (int, bool) {
	idParam := c.Param("id")
	id, err := strconv.Atoi(idParam)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid task id"})
		return 0, false
	}
	return id, true
}

// validateTitle trims whitespace and ensures the title is at least 3 characters.
func validateTitle(c *gin.Context, rawTitle string) (string, bool) {
	title := strings.TrimSpace(rawTitle)
	if len(title) < 3 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request: title must be at least 3 non-whitespace characters"})
		return "", false
	}
	return title, true
}
