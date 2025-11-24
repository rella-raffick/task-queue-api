package storage

import (
	"context"

	"github.com/rella-raffick/task-queue-api/internal/models"
)

type TaskStorage interface {
	Create(ctx context.Context, task *models.Task) error
	GetByID(ctx context.Context, id string) (*models.Task, error)
	Update(ctx context.Context, task *models.Task) error
	Delete(ctx context.Context, id string) error
	GetByStatus(ctx context.Context, status models.TaskStatus) ([]*models.Task, error)
	List(ctx context.Context, limit, offset int) ([]*models.Task, error)
}
