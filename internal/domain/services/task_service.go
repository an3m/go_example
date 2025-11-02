package services

import (
	"context"
	"errors"
	"time"

	"task-management-system/internal/domain/entities"
	"task-management-system/internal/domain/repositories"

	"github.com/google/uuid"
)

// TaskService defines the interface for task business logic
type TaskService interface {
	// CreateTask creates a new task
	CreateTask(ctx context.Context, userID uuid.UUID, req *CreateTaskRequest) (*entities.Task, error)

	// GetTask retrieves a task by ID
	GetTask(ctx context.Context, userID, taskID uuid.UUID) (*entities.Task, error)

	// UpdateTask updates an existing task
	UpdateTask(ctx context.Context, userID, taskID uuid.UUID, req *UpdateTaskRequest) (*entities.Task, error)

	// DeleteTask deletes a task
	DeleteTask(ctx context.Context, userID, taskID uuid.UUID) error

	// ListTasks retrieves tasks for a user with filtering and pagination
	ListTasks(ctx context.Context, userID uuid.UUID, req *ListTasksRequest) (*ListTasksResponse, error)

	// UpdateTaskStatus updates the status of a task
	UpdateTaskStatus(ctx context.Context, userID, taskID uuid.UUID, status entities.TaskStatus) (*entities.Task, error)

	// GetTaskStats returns task statistics for a user
	GetTaskStats(ctx context.Context, userID uuid.UUID) (*TaskStats, error)

	// GetOverdueTasks retrieves overdue tasks for a user
	GetOverdueTasks(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error)

	// GetTasksDueSoon retrieves tasks due within 24 hours
	GetTasksDueSoon(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error)
}

// CreateTaskRequest represents the request to create a new task
type CreateTaskRequest struct {
	Title       string                `json:"title" binding:"required,min=1,max=200"`
	Description string                `json:"description" binding:"max=1000"`
	Priority    entities.TaskPriority `json:"priority" binding:"required,oneof=low medium high urgent"`
	DueDate     *time.Time            `json:"due_date"`
}

// UpdateTaskRequest represents the request to update a task
type UpdateTaskRequest struct {
	Title       *string                `json:"title" binding:"omitempty,min=1,max=200"`
	Description *string                `json:"description" binding:"omitempty,max=1000"`
	Priority    *entities.TaskPriority `json:"priority" binding:"omitempty,oneof=low medium high urgent"`
	DueDate     *time.Time             `json:"due_date"`
}

// ListTasksRequest represents the request to list tasks
type ListTasksRequest struct {
	Status   *entities.TaskStatus   `json:"status" form:"status"`
	Priority *entities.TaskPriority `json:"priority" form:"priority"`
	Limit    int                    `json:"limit" form:"limit,default=10"`
	Offset   int                    `json:"offset" form:"offset,default=0"`
}

// ListTasksResponse represents the response for listing tasks
type ListTasksResponse struct {
	Tasks  []*entities.Task `json:"tasks"`
	Total  int64            `json:"total"`
	Limit  int              `json:"limit"`
	Offset int              `json:"offset"`
}

// TaskStats represents task statistics for a user
type TaskStats struct {
	Total      int64 `json:"total"`
	Pending    int64 `json:"pending"`
	InProgress int64 `json:"in_progress"`
	Completed  int64 `json:"completed"`
	Cancelled  int64 `json:"cancelled"`
	Overdue    int64 `json:"overdue"`
}

// taskService implements TaskService interface
type taskService struct {
	taskRepo repositories.TaskRepository
}

// NewTaskService creates a new task service
func NewTaskService(taskRepo repositories.TaskRepository) TaskService {
	return &taskService{
		taskRepo: taskRepo,
	}
}

// CreateTask creates a new task
func (s *taskService) CreateTask(ctx context.Context, userID uuid.UUID, req *CreateTaskRequest) (*entities.Task, error) {
	// Validate due date
	if req.DueDate != nil && req.DueDate.Before(time.Now()) {
		return nil, errors.New("due date cannot be in the past")
	}

	// Create task entity
	task := &entities.Task{
		Title:       req.Title,
		Description: req.Description,
		Status:      entities.TaskStatusPending,
		Priority:    req.Priority,
		DueDate:     req.DueDate,
		UserID:      userID,
	}

	// Save task
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, errors.New("failed to create task")
	}

	return task, nil
}

// GetTask retrieves a task by ID
func (s *taskService) GetTask(ctx context.Context, userID, taskID uuid.UUID) (*entities.Task, error) {
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, errors.New("task not found")
	}

	// Check if task belongs to user
	if task.UserID != userID {
		return nil, errors.New("access denied")
	}

	return task, nil
}

// UpdateTask updates an existing task
func (s *taskService) UpdateTask(ctx context.Context, userID, taskID uuid.UUID, req *UpdateTaskRequest) (*entities.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, errors.New("task not found")
	}

	// Check if task belongs to user
	if task.UserID != userID {
		return nil, errors.New("access denied")
	}

	// Update fields if provided
	if req.Title != nil {
		task.Title = *req.Title
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Priority != nil {
		task.Priority = *req.Priority
	}
	if req.DueDate != nil {
		if req.DueDate.Before(time.Now()) {
			return nil, errors.New("due date cannot be in the past")
		}
		task.DueDate = req.DueDate
	}

	// Save updated task
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, errors.New("failed to update task")
	}

	return task, nil
}

// DeleteTask deletes a task
func (s *taskService) DeleteTask(ctx context.Context, userID, taskID uuid.UUID) error {
	// Get task to verify ownership
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return errors.New("task not found")
	}

	// Check if task belongs to user
	if task.UserID != userID {
		return errors.New("access denied")
	}

	// Delete task
	if err := s.taskRepo.Delete(ctx, taskID); err != nil {
		return errors.New("failed to delete task")
	}

	return nil
}

// ListTasks retrieves tasks for a user with filtering and pagination
func (s *taskService) ListTasks(ctx context.Context, userID uuid.UUID, req *ListTasksRequest) (*ListTasksResponse, error) {
	var tasks []*entities.Task
	var total int64
	var err error

	// Set default limit
	if req.Limit <= 0 {
		req.Limit = 10
	}

	// Filter by status and priority
	if req.Status != nil && req.Priority != nil {
		// This would require a more complex query in the repository
		// For now, we'll filter by status only
		tasks, err = s.taskRepo.ListByStatus(ctx, userID, *req.Status, req.Limit, req.Offset)
		total, _ = s.taskRepo.CountByStatus(ctx, userID, *req.Status)
	} else if req.Status != nil {
		tasks, err = s.taskRepo.ListByStatus(ctx, userID, *req.Status, req.Limit, req.Offset)
		total, _ = s.taskRepo.CountByStatus(ctx, userID, *req.Status)
	} else if req.Priority != nil {
		tasks, err = s.taskRepo.ListByPriority(ctx, userID, *req.Priority, req.Limit, req.Offset)
		total, _ = s.taskRepo.CountByUserID(ctx, userID)
	} else {
		tasks, err = s.taskRepo.ListByUserID(ctx, userID, req.Limit, req.Offset)
		total, _ = s.taskRepo.CountByUserID(ctx, userID)
	}

	if err != nil {
		return nil, errors.New("failed to retrieve tasks")
	}

	return &ListTasksResponse{
		Tasks:  tasks,
		Total:  total,
		Limit:  req.Limit,
		Offset: req.Offset,
	}, nil
}

// UpdateTaskStatus updates the status of a task
func (s *taskService) UpdateTaskStatus(ctx context.Context, userID, taskID uuid.UUID, status entities.TaskStatus) (*entities.Task, error) {
	// Get existing task
	task, err := s.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		return nil, errors.New("task not found")
	}

	// Check if task belongs to user
	if task.UserID != userID {
		return nil, errors.New("access denied")
	}

	// Validate status transition
	switch status {
	case entities.TaskStatusCompleted:
		if !task.CanBeCompleted() {
			return nil, errors.New("task cannot be marked as completed")
		}
	case entities.TaskStatusCancelled:
		if !task.CanBeCancelled() {
			return nil, errors.New("task cannot be cancelled")
		}
	}

	// Update status
	task.Status = status

	// Save updated task
	if err := s.taskRepo.Update(ctx, task); err != nil {
		return nil, errors.New("failed to update task status")
	}

	return task, nil
}

// GetTaskStats returns task statistics for a user
func (s *taskService) GetTaskStats(ctx context.Context, userID uuid.UUID) (*TaskStats, error) {
	total, err := s.taskRepo.CountByUserID(ctx, userID)
	if err != nil {
		return nil, errors.New("failed to get task count")
	}

	pending, _ := s.taskRepo.CountByStatus(ctx, userID, entities.TaskStatusPending)
	inProgress, _ := s.taskRepo.CountByStatus(ctx, userID, entities.TaskStatusInProgress)
	completed, _ := s.taskRepo.CountByStatus(ctx, userID, entities.TaskStatusCompleted)
	cancelled, _ := s.taskRepo.CountByStatus(ctx, userID, entities.TaskStatusCancelled)

	// Get overdue tasks count
	overdueTasks, _ := s.taskRepo.ListOverdue(ctx, userID)
	overdue := int64(len(overdueTasks))

	return &TaskStats{
		Total:      total,
		Pending:    pending,
		InProgress: inProgress,
		Completed:  completed,
		Cancelled:  cancelled,
		Overdue:    overdue,
	}, nil
}

// GetOverdueTasks retrieves overdue tasks for a user
func (s *taskService) GetOverdueTasks(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error) {
	tasks, err := s.taskRepo.ListOverdue(ctx, userID)
	if err != nil {
		return nil, errors.New("failed to retrieve overdue tasks")
	}

	return tasks, nil
}

// GetTasksDueSoon retrieves tasks due within 24 hours
func (s *taskService) GetTasksDueSoon(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error) {
	tasks, err := s.taskRepo.GetTasksDueSoon(ctx, userID, 24*time.Hour)
	if err != nil {
		return nil, errors.New("failed to retrieve tasks due soon")
	}

	return tasks, nil
}




