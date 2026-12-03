package storage

import (
	"errors"
	"sort"
	"sync"

	"task-api/models"
)

// ErrTaskNotFound is returned when a requested task ID does not exist.
var ErrTaskNotFound = errors.New("task not found")

// TaskStore provides thread-safe in-memory storage for tasks.
type TaskStore struct {
	mu     sync.RWMutex
	tasks  map[int]models.Task
	nextID int
}

// NewTaskStore initializes an empty in-memory TaskStore.
func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make(map[int]models.Task),
		nextID: 1,
	}
}

// GetAll returns all stored tasks sorted by ID.
func (s *TaskStore) GetAll() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		result = append(result, task)
	}

	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})

	return result
}

// GetByID retrieves a single task by its ID.
func (s *TaskStore) GetByID(id int) (models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return models.Task{}, ErrTaskNotFound
	}
	return task, nil
}

// Create adds a new task to the store and assigns it a unique ID.
func (s *TaskStore) Create(req models.CreateTaskRequest) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task := models.Task{
		ID:          s.nextID,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
	}
	s.tasks[task.ID] = task
	s.nextID++

	return task
}

// Update modifies an existing task by ID.
func (s *TaskStore) Update(id int, req models.UpdateTaskRequest) (models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return models.Task{}, ErrTaskNotFound
	}

	updated := models.Task{
		ID:          id,
		Title:       req.Title,
		Description: req.Description,
		Completed:   req.Completed,
	}
	s.tasks[id] = updated

	return updated, nil
}

// Delete removes a task by ID from the store.
func (s *TaskStore) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.tasks[id]; !exists {
		return ErrTaskNotFound
	}

	delete(s.tasks, id)
	return nil
}
