package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/rella-raffick/task-queue-api/internal/models"
	"github.com/rella-raffick/task-queue-api/internal/storage"
	"github.com/rella-raffick/task-queue-api/internal/worker"
)

type TaskHandler struct {
	storage    storage.TaskStorage
	workerPool *worker.WorkerPool
}

func NewTaskHandler(storage storage.TaskStorage, workerPool *worker.WorkerPool) *TaskHandler {
	return &TaskHandler{
		storage:    storage,
		workerPool: workerPool,
	}
}

// CreateTaskRequest represents the payload for creating a new task.
type CreateTaskRequest struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// CreateTask handles the creation of a new task.
func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	// Only allow POST method
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	var req CreateTaskRequest
	// Decode the request body
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Create task
	task := models.NewTask(req.Type, req.Payload)

	// Validate
	if err := task.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}

	// Save to storage
	if err := h.storage.Create(r.Context(), task); err != nil {
		respondError(w, http.StatusInternalServerError, "failed to create task")
		return
	}

	// Submit to worker pool - NEW CODE
	if err := h.workerPool.Submit(task); err != nil {
		// Failed to queue - mark task as failed
		task.Status = models.TaskStatusFailed
		task.Error = "failed to queue task: " + err.Error()
		h.storage.Update(r.Context(), task)

		respondError(w, http.StatusServiceUnavailable, "task queue is full")
		return
	}

	// Respond with created task
	respondJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract task ID from URL path
	id := extractIDFromPath(r.URL.Path, "/api/v1/tasks/")
	if id == "" {
		respondError(w, http.StatusBadRequest, "Task ID is required")
		return
	}

	// Retrieve the task from storage
	task, err := h.storage.GetByID(r.Context(), id)
	if err != nil {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	// Respond with the retrieved task
	respondJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	// Only allow PUT method
	if r.Method != http.MethodPut {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract task ID from URL path
	id := extractIDFromPath(r.URL.Path, "/api/v1/tasks/")
	if id == "" {
		respondError(w, http.StatusBadRequest, "Task ID is required")
		return
	}

	var task models.Task
	// Decode the request body
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid request payload")
		return
	}

	// Ensure the task ID matches the URL ID
	if task.ID != id {
		respondError(w, http.StatusBadRequest, "Task ID mismatch")
		return
	}

	// Validate the task
	if err := task.Validate(); err != nil {
		respondError(w, http.StatusBadRequest, "Invalid task data: "+err.Error())
		return
	}

	// Update the task in storage
	if err := h.storage.Update(r.Context(), &task); err != nil {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	// Respond with the updated task
	respondJSON(w, http.StatusOK, task)
}

// GetStats handles GET /api/v1/stats
func (h *TaskHandler) GetStats(w http.ResponseWriter, r *http.Request) {
	stats := h.workerPool.GetStats()
	respondJSON(w, http.StatusOK, stats)
}

func (h *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	// Only allow DELETE method
	if r.Method != http.MethodDelete {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract task ID from URL path
	id := extractIDFromPath(r.URL.Path, "/api/v1/tasks/")
	if id == "" {
		respondError(w, http.StatusBadRequest, "Task ID is required")
		return
	}

	// Delete the task from storage
	if err := h.storage.Delete(r.Context(), id); err != nil {
		respondError(w, http.StatusNotFound, "Task not found")
		return
	}

	// Respond with no content status
	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	limit := r.URL.Query().Get("limit")
	offset := r.URL.Query().Get("offset")

	// Convert limit and offset to integers with default values
	limitInt := 10
	offsetInt := 0

	if limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			limitInt = l
		}
	}
	if offset != "" {
		if o, err := strconv.Atoi(offset); err == nil {
			offsetInt = o
		}
	}

	tasks, err := h.storage.List(r.Context(), limitInt, offsetInt)
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve tasks")
		return
	}

	respondJSON(w, http.StatusOK, map[string]interface{}{
		"tasks":  tasks,
		"limit":  limitInt,
		"offset": offsetInt,
		"total":  len(tasks),
	})
}

func (h *TaskHandler) GetTasksByStatus(w http.ResponseWriter, r *http.Request) {
	// Only allow GET method
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "Method not allowed")
		return
	}

	// Extract status from URL path
	status := extractIDFromPath(r.URL.Path, "/api/v1/tasks/status/")
	if status == "" {
		respondError(w, http.StatusBadRequest, "Task status is required")
		return
	}

	// Retrieve tasks by status from storage
	tasks, err := h.storage.GetByStatus(r.Context(), models.TaskStatus(status))
	if err != nil {
		respondError(w, http.StatusInternalServerError, "Failed to retrieve tasks")
		return
	}
	// Respond with the list of tasks
	respondJSON(w, http.StatusOK, tasks)
}

// respondJSON sends a JSON response
func respondJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		http.Error(w, "failed to encode response", http.StatusInternalServerError)
	}
}

// respondError sends an error response
func respondError(w http.ResponseWriter, status int, message string) {
	respondJSON(w, status, map[string]string{
		"error": message,
	})
}

// extractIDFromPath extracts ID from URL path
// Example: /api/v1/tasks/123 with prefix /api/v1/tasks/ returns "123"
func extractIDFromPath(path, prefix string) string {
	if len(path) <= len(prefix) {
		return ""
	}
	return path[len(prefix):]
}
