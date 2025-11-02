package entities

import (
	"time"

	"github.com/google/uuid"
)

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending    TaskStatus = "pending"
	TaskStatusInProgress TaskStatus = "in_progress"
	TaskStatusCompleted  TaskStatus = "completed"
	TaskStatusCancelled  TaskStatus = "cancelled"
)

// TaskPriority represents the priority of a task
type TaskPriority string

const (
	TaskPriorityLow    TaskPriority = "low"
	TaskPriorityMedium TaskPriority = "medium"
	TaskPriorityHigh   TaskPriority = "high"
	TaskPriorityUrgent TaskPriority = "urgent"
)

// Task represents a task in the system
type Task struct {
	ID          uuid.UUID    `json:"id" gorm:"type:uuid;primary_key;default:gen_random_uuid()"`
	Title       string       `json:"title" gorm:"not null"`
	Description string       `json:"description"`
	Status      TaskStatus   `json:"status" gorm:"default:'pending'"`
	Priority    TaskPriority `json:"priority" gorm:"default:'medium'"`
	DueDate     *time.Time   `json:"due_date"`
	UserID      uuid.UUID    `json:"user_id" gorm:"type:uuid;not null"`
	User        User         `json:"user" gorm:"foreignKey:UserID"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// TableName returns the table name for the Task entity
func (Task) TableName() string {
	return "tasks"
}

// IsOverdue checks if the task is overdue
func (t *Task) IsOverdue() bool {
	if t.DueDate == nil {
		return false
	}
	return t.Status != TaskStatusCompleted && time.Now().After(*t.DueDate)
}

// CanBeCompleted checks if the task can be marked as completed
func (t *Task) CanBeCompleted() bool {
	return t.Status == TaskStatusPending || t.Status == TaskStatusInProgress
}

// CanBeCancelled checks if the task can be cancelled
func (t *Task) CanBeCancelled() bool {
	return t.Status == TaskStatusPending || t.Status == TaskStatusInProgress
}

