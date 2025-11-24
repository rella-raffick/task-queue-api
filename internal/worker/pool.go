package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/rella-raffick/task-queue-api/internal/models"
	"github.com/rella-raffick/task-queue-api/internal/storage"
)

// Manages a pool of workers to process tasks
type WorkerPool struct {
	workerCount int
	taskQueue   chan *models.Task
	processor   *TaskProcessor
	storage     storage.TaskStorage
	wg          sync.WaitGroup
	mu          sync.Mutex
	stats       WorkerStats
}

type WorkerStats struct {
	ActiveWorkers  int `json:"active_workers"`
	QueuedTasks    int `json:"queued_tasks"`
	CompletedTasks int `json:"completed_tasks"`
	FailedTasks    int `json:"failed_tasks"`
}

// NewWorkerPool creates a new worker pool
func NewWorkerPool(workerCount int, queueSize int, storage storage.TaskStorage) *WorkerPool {
	return &WorkerPool{
		workerCount: workerCount,
		taskQueue:   make(chan *models.Task, queueSize),
		storage:     storage,
		processor:   NewTaskProcessor(),
		stats: WorkerStats{
			ActiveWorkers: 0,
		},
	}
}

// Start spawns worker goroutines to process tasks
func (wp *WorkerPool) Start(ctx context.Context) {
	fmt.Printf("Starting worker pool with %d workers\n", wp.workerCount)

	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.worker(ctx, i)
	}

	wp.mu.Lock()
	wp.stats.ActiveWorkers = wp.workerCount
	wp.mu.Unlock()

	fmt.Println("Worker pool started")
}

// Submits a task to the worker pool
func (wp *WorkerPool) Submit(task *models.Task) error {
	select {
	case wp.taskQueue <- task:
		return nil
	default:
		return fmt.Errorf("task queue is full")
	}
}

// Stop stops all workers gracefully
func (wp *WorkerPool) Stop() {
	fmt.Println("Stopping worker pool...")

	// Close the task queue to signal workers to stop
	close(wp.taskQueue)

	// Wait for all workers to finish
	wp.wg.Wait()

	// Update stats
	wp.mu.Lock()
	wp.stats.ActiveWorkers = 0
	wp.mu.Unlock()

	fmt.Println("Worker pool stopped")
}

// GetStats returns current worker pool statistics
func (wp *WorkerPool) GetStats() WorkerStats {
	wp.mu.Lock()
	defer wp.mu.Unlock()
	wp.stats.QueuedTasks = len(wp.taskQueue)
	return wp.stats
}

// Worker function to process tasks
func (wp *WorkerPool) worker(ctx context.Context, workerID int) {
	defer wp.wg.Done()

	fmt.Println("Worker", workerID, "started!")
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker", workerID, "stopping due to context cancellation")
			return
		case task, ok := <-wp.taskQueue:
			if !ok {
				// Task queue closed, exit worker
				fmt.Println("Worker", workerID, "stopping as task queue is closed")
				return
			}

			// Process the task
			wp.processTask(ctx, task, workerID)
		}
	}
}

// processTask processes a single task and updates stats
func (wp *WorkerPool) processTask(ctx context.Context, task *models.Task, workerID int) {
	fmt.Printf("Worker %d: processing task %s (type: %s)\n", workerID, task.ID, task.Type)

	// Update task status to processing
	task.Status = models.TaskStatusProcessing
	now := time.Now()
	task.UpdatedAt = &now

	if err := wp.storage.Update(ctx, task); err != nil {
		fmt.Printf("Worker %d: failed to update task %s status to processing: %v\n", workerID, task.ID, err)
		return
	}

	taskCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	// Process the task
	err := wp.processor.ProcessTask(taskCtx, task)

	// Update Task based on processing result
	completedAt := time.Now()
	task.CompletedAt = &completedAt

	if err != nil {
		// Task failed
		task.Status = models.TaskStatusFailed
		task.Error = err.Error()

		wp.mu.Lock()
		wp.stats.FailedTasks++
		wp.mu.Unlock()

		fmt.Printf("Worker %d: task %s failed: %v\n", workerID, task.ID, err)
	} else {
		task.Status = models.TaskStatusCompleted

		wp.mu.Lock()
		wp.stats.CompletedTasks++
		wp.mu.Unlock()

		fmt.Printf("Worker %d: task %s completed successfully\n", workerID, task.ID)
	}

	// Save Final Task Status
	if err := wp.storage.Update(ctx, task); err != nil {
		fmt.Printf("Worker %d: failed to update task %s status: %v\n", workerID, task.ID, err)
	}
}
