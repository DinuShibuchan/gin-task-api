package models

// Task represents a single task item in the task management API.
type Task struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// CreateTaskRequest defines the expected JSON payload when creating a task.
type CreateTaskRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}

// UpdateTaskRequest defines the expected JSON payload when updating a task.
type UpdateTaskRequest struct {
	Title       string `json:"title" binding:"required,min=3"`
	Description string `json:"description"`
	Completed   bool   `json:"completed"`
}
