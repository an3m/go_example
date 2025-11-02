package repositories

import (
	"context"
	"time"

	"task-management-system/internal/domain/entities"
	"task-management-system/internal/domain/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// taskRepository implements repositories.TaskRepository interface
type taskRepository struct {
	db *gorm.DB
}

// NewTaskRepository creates a new task repository
func NewTaskRepository(db *gorm.DB) repositories.TaskRepository {
	return &taskRepository{
		db: db,
	}
}

// Create creates a new task
func (r *taskRepository) Create(ctx context.Context, task *entities.Task) error {
	return r.db.WithContext(ctx).Create(task).Error
}

// GetByID retrieves a task by ID
func (r *taskRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Task, error) {
	var task entities.Task
	err := r.db.WithContext(ctx).Preload("User").First(&task, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

// Update updates an existing task
func (r *taskRepository) Update(ctx context.Context, task *entities.Task) error {
	return r.db.WithContext(ctx).Save(task).Error
}

// Delete deletes a task by ID
func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&entities.Task{}, "id = ?", id).Error
}

// ListByUserID retrieves tasks for a specific user with pagination
func (r *taskRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Task, error) {
	var tasks []*entities.Task
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListByStatus retrieves tasks by status for a specific user
func (r *taskRepository) ListByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus, limit, offset int) ([]*entities.Task, error) {
	var tasks []*entities.Task
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, status).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListByPriority retrieves tasks by priority for a specific user
func (r *taskRepository) ListByPriority(ctx context.Context, userID uuid.UUID, priority entities.TaskPriority, limit, offset int) ([]*entities.Task, error) {
	var tasks []*entities.Task
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND priority = ?", userID, priority).
		Limit(limit).
		Offset(offset).
		Order("created_at DESC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// ListOverdue retrieves overdue tasks for a specific user
func (r *taskRepository) ListOverdue(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error) {
	var tasks []*entities.Task
	now := time.Now()
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND due_date < ? AND status != ?", userID, now, entities.TaskStatusCompleted).
		Order("due_date ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}

// CountByUserID returns the total number of tasks for a user
func (r *taskRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entities.Task{}).Where("user_id = ?", userID).Count(&count).Error
	return count, err
}

// CountByStatus returns the number of tasks by status for a user
func (r *taskRepository) CountByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&entities.Task{}).Where("user_id = ? AND status = ?", userID, status).Count(&count).Error
	return count, err
}

// GetTasksDueSoon retrieves tasks due within the specified duration
func (r *taskRepository) GetTasksDueSoon(ctx context.Context, userID uuid.UUID, duration time.Duration) ([]*entities.Task, error) {
	var tasks []*entities.Task
	now := time.Now()
	dueSoon := now.Add(duration)

	err := r.db.WithContext(ctx).
		Where("user_id = ? AND due_date BETWEEN ? AND ? AND status NOT IN (?)",
			userID, now, dueSoon, []entities.TaskStatus{entities.TaskStatusCompleted, entities.TaskStatusCancelled}).
		Order("due_date ASC").
		Find(&tasks).Error
	if err != nil {
		return nil, err
	}
	return tasks, nil
}




