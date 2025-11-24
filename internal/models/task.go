package models

import (
	"errors"
	"fmt"
	"time"
)

// Current State of a Task
type TaskStatus string

// Task Status Constants using iota
const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusProcessing TaskStatus = "processing"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusFailed     TaskStatus = "failed"
	TaskStatusCanceled   TaskStatus = "canceled"
)

// Task represents a unit of work to be processed.
type Task struct {
	ID          string     `json:"id"`
	Type        string     `json:"type"`
	Payload     string     `json:"payload"`
	Status      TaskStatus `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
	Error       string     `json:"error,omitempty"`
}

// NewTask creates a new Task with the given type and payload.
func NewTask(taskType, payload string) *Task {
	return &Task{
		ID:        generateID(),
		Type:      taskType,
		Payload:   payload,
		Status:    TaskStatusPending,
		CreatedAt: time.Now(),
	}
}

// Validate checks if the Task has valid fields.
func (t *Task) Validate() error {
	if t.Type == "" {
		return errors.New("Task Type is required")
	}
	if t.Payload == "" {
		return errors.New("Task Payload is required")
	}
	return nil
}

// IsTerminal checks if the Task is in a terminal state.
func (t *Task) IsTerminal() bool {
	return t.Status == TaskStatusCompleted ||
		t.Status == TaskStatusFailed ||
		t.Status == TaskStatusCanceled
}

func generateID() string {
	return fmt.Sprintf("task_%d", time.Now().UnixNano())
}
