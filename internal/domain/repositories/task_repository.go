package repositories

import (
	"context"
	"time"

	"task-management-system/internal/domain/entities"

	"github.com/google/uuid"
)

// TaskRepository defines the interface for task data operations
type TaskRepository interface {
	// Create creates a new task
	Create(ctx context.Context, task *entities.Task) error

	// GetByID retrieves a task by ID
	GetByID(ctx context.Context, id uuid.UUID) (*entities.Task, error)

	// Update updates an existing task
	Update(ctx context.Context, task *entities.Task) error

	// Delete deletes a task by ID
	Delete(ctx context.Context, id uuid.UUID) error

	// ListByUserID retrieves tasks for a specific user with pagination
	ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Task, error)

	// ListByStatus retrieves tasks by status for a specific user
	ListByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus, limit, offset int) ([]*entities.Task, error)

	// ListByPriority retrieves tasks by priority for a specific user
	ListByPriority(ctx context.Context, userID uuid.UUID, priority entities.TaskPriority, limit, offset int) ([]*entities.Task, error)

	// ListOverdue retrieves overdue tasks for a specific user
	ListOverdue(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error)

	// CountByUserID returns the total number of tasks for a user
	CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error)

	// CountByStatus returns the number of tasks by status for a user
	CountByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus) (int64, error)

	// GetTasksDueSoon retrieves tasks due within the specified duration
	GetTasksDueSoon(ctx context.Context, userID uuid.UUID, duration time.Duration) ([]*entities.Task, error)
}

