package worker

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"github.com/rella-raffick/task-queue-api/internal/models"
)

type TaskProcessor struct{}

func NewTaskProcessor() *TaskProcessor {
	return &TaskProcessor{}
}

func (p *TaskProcessor) ProcessTask(ctx context.Context, task *models.Task) error {

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	switch task.Type {
	case "email":
		return p.processEmail(ctx, task)
	case "image":
		return p.processImage(ctx, task)
	case "report":
		return p.processReport(ctx, task)
	case "compute":
		return p.processCompute(ctx, task)
	default:
		return fmt.Errorf("unknown task type: %s", task.Type)
	}
}

func (p *TaskProcessor) processEmail(ctx context.Context, task *models.Task) error {
	duration := time.Duration(1+rand.Intn(3)) * time.Second
	select {
	case <-time.After(duration):
		// Simulate success
		fmt.Printf("Email sent: %s\n", task.Payload)
		return nil
	case <-ctx.Done():
		// Context cancelled
		return ctx.Err()
	}
}

func (p *TaskProcessor) processImage(ctx context.Context, task *models.Task) error {
	duuration := time.Duration(2+rand.Intn(4)) * time.Second
	select {
	case <-time.After(duuration):
		// Simulate success
		fmt.Printf("Image processed: %s\n", task.Payload)
		return nil
	case <-ctx.Done():
		// Context cancelled
		return ctx.Err()
	}
}

func (p *TaskProcessor) processReport(ctx context.Context, task *models.Task) error {
	duration := time.Duration(5+rand.Intn(5)) * time.Second
	select {
	case <-time.After(duration):
		// Simulate success
		fmt.Printf("Report generated: %s\n", task.Payload)
		return nil
	case <-ctx.Done():
		// Context cancelled
		return ctx.Err()
	}
}

func (p *TaskProcessor) processCompute(ctx context.Context, task *models.Task) error {
	// Simulate work with periodic context checks
	iterations := 1000000
	for i := 0; i < iterations; i++ {
		// Check context every 100k iterations
		if i%100000 == 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}
		}

		// Simulate computation
		_ = i * i
	}

	fmt.Printf("Computation completed: %s\n", task.Payload)
	return nil
}
