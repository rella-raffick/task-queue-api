package storage

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"github.com/rella-raffick/task-queue-api/internal/models"
)

var (
	ErrTaskNotFound = "Task Not Found"
	ErrTaskExists   = "Task Already Exists"
)

// MemoryStorage is an in-memory implementation of TaskStorage
type MemoryStorage struct {
	tasks map[string]*models.Task
	mu    sync.RWMutex // Protects access to tasks map
}

// NewMemoryStorage creates a new instance of MemoryStorage
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tasks: make(map[string]*models.Task),
	}
}

// Create stores a new task in memory
func (m *MemoryStorage) Create(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.New("task cannot is nil")
	}

	if err := task.Validate(); err != nil {
		return fmt.Errorf("invalid task: %w", err)
	}

	m.mu.Lock()         // Acquire write lock
	defer m.mu.Unlock() // Ensure the lock is released

	// Check if task with the same ID already exists
	if _, exists := m.tasks[task.ID]; exists {
		return errors.New(ErrTaskExists)
	}

	// Store the task
	m.tasks[task.ID] = task
	return nil
}

// Get retrieves a task by its ID
func (m *MemoryStorage) GetByID(ctx context.Context, id string) (*models.Task, error) {
	m.mu.RLock()         // Acquire read lock
	defer m.mu.RUnlock() // Ensure the lock is released

	task, exists := m.tasks[id]
	if !exists {
		return nil, errors.New(ErrTaskNotFound)
	}
	return task, nil
}

// Update modifies an existing task
func (m *MemoryStorage) Update(ctx context.Context, task *models.Task) error {
	if task == nil {
		return errors.New("task cannot is nil")
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if task exists
	if _, exists := m.tasks[task.ID]; !exists {
		return errors.New(ErrTaskNotFound)
	}
	// Update the task
	m.tasks[task.ID] = task
	return nil
}

// Delete removes a task by its ID
func (m *MemoryStorage) Delete(ctx context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if task exists
	if _, exists := m.tasks[id]; !exists {
		return errors.New(ErrTaskNotFound)
	}
	// Delete the task
	delete(m.tasks, id)
	return nil
}

func (m *MemoryStorage) GetByStatus(ctx context.Context, status models.TaskStatus) ([]*models.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Collect tasks with the specified status
	result := make([]*models.Task, 0)
	for _, task := range m.tasks {
		if task.Status == status {
			result = append(result, task)
		}
	}
	return result, nil
}

func (m *MemoryStorage) List(ctx context.Context, limit, offset int) ([]*models.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// Collect all tasks
	result := make([]*models.Task, 0, len(m.tasks))
	for _, task := range m.tasks {
		result = append(result, task)
	}

	// Handles Pagination
	if offset >= len(result) {
		return []*models.Task{}, nil
	}

	// Calculate end index
	end := offset + limit
	if end > len(result) || limit <= 0 {
		end = len(result)
	}

	return result[offset:end], nil
}
