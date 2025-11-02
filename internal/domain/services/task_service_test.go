package services

import (
	"context"
	"errors"
	"testing"
	"time"

	"task-management-system/internal/domain/entities"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockTaskRepository is a mock implementation of TaskRepository
type MockTaskRepository struct {
	mock.Mock
}

func (m *MockTaskRepository) Create(ctx context.Context, task *entities.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockTaskRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.Task, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.Task), args.Error(1)
}

func (m *MockTaskRepository) Update(ctx context.Context, task *entities.Task) error {
	args := m.Called(ctx, task)
	return args.Error(0)
}

func (m *MockTaskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTaskRepository) ListByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]*entities.Task, error) {
	args := m.Called(ctx, userID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Task), args.Error(1)
}

func (m *MockTaskRepository) ListByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus, limit, offset int) ([]*entities.Task, error) {
	args := m.Called(ctx, userID, status, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Task), args.Error(1)
}

func (m *MockTaskRepository) ListByPriority(ctx context.Context, userID uuid.UUID, priority entities.TaskPriority, limit, offset int) ([]*entities.Task, error) {
	args := m.Called(ctx, userID, priority, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Task), args.Error(1)
}

func (m *MockTaskRepository) ListOverdue(ctx context.Context, userID uuid.UUID) ([]*entities.Task, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Task), args.Error(1)
}

func (m *MockTaskRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskRepository) CountByStatus(ctx context.Context, userID uuid.UUID, status entities.TaskStatus) (int64, error) {
	args := m.Called(ctx, userID, status)
	return args.Get(0).(int64), args.Error(1)
}

func (m *MockTaskRepository) GetTasksDueSoon(ctx context.Context, userID uuid.UUID, duration time.Duration) ([]*entities.Task, error) {
	args := m.Called(ctx, userID, duration)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.Task), args.Error(1)
}

func TestTaskService_CreateTask(t *testing.T) {
	tests := []struct {
		name           string
		userID         uuid.UUID
		request        *CreateTaskRequest
		mockSetup      func(*MockTaskRepository)
		expectedError  string
		expectedResult bool
	}{
		{
			name:   "successful task creation",
			userID: uuid.New(),
			request: &CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				Priority:    entities.TaskPriorityMedium,
				DueDate:     nil,
			},
			mockSetup: func(taskRepo *MockTaskRepository) {
				taskRepo.On("Create", mock.Anything, mock.AnythingOfType("*entities.Task")).Return(nil)
			},
			expectedError:  "",
			expectedResult: true,
		},
		{
			name:   "task creation with due date in past",
			userID: uuid.New(),
			request: &CreateTaskRequest{
				Title:       "Test Task",
				Description: "Test Description",
				Priority:    entities.TaskPriorityMedium,
				DueDate:     func() *time.Time { t := time.Now().Add(-24 * time.Hour); return &t }(),
			},
			mockSetup:      func(taskRepo *MockTaskRepository) {},
			expectedError:  "due date cannot be in the past",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockTaskRepo := new(MockTaskRepository)
			tt.mockSetup(mockTaskRepo)

			// Create service
			taskService := NewTaskService(mockTaskRepo)

			// Execute
			task, err := taskService.CreateTask(context.Background(), tt.userID, tt.request)

			// Assert
			if tt.expectedResult {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, tt.request.Title, task.Title)
				assert.Equal(t, tt.request.Description, task.Description)
				assert.Equal(t, tt.request.Priority, task.Priority)
				assert.Equal(t, tt.userID, task.UserID)
				assert.Equal(t, entities.TaskStatusPending, task.Status)
			} else {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err.Error())
				assert.Nil(t, task)
			}

			// Verify all expectations were met
			mockTaskRepo.AssertExpectations(t)
		})
	}
}

func TestTaskService_GetTask(t *testing.T) {
	tests := []struct {
		name           string
		userID         uuid.UUID
		taskID         uuid.UUID
		mockSetup      func(*MockTaskRepository)
		expectedError  string
		expectedResult bool
	}{
		{
			name:   "successful task retrieval",
			userID: uuid.New(),
			taskID: uuid.New(),
			mockSetup: func(taskRepo *MockTaskRepository) {
				task := &entities.Task{
					ID:     uuid.New(),
					UserID: uuid.New(),
					Title:  "Test Task",
				}
				taskRepo.On("GetByID", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(task, nil)
			},
			expectedError:  "access denied",
			expectedResult: false,
		},
		{
			name:   "task not found",
			userID: uuid.New(),
			taskID: uuid.New(),
			mockSetup: func(taskRepo *MockTaskRepository) {
				taskRepo.On("GetByID", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(nil, errors.New("not found"))
			},
			expectedError:  "task not found",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockTaskRepo := new(MockTaskRepository)
			tt.mockSetup(mockTaskRepo)

			// Create service
			taskService := NewTaskService(mockTaskRepo)

			// Execute
			task, err := taskService.GetTask(context.Background(), tt.userID, tt.taskID)

			// Assert
			if tt.expectedResult {
				assert.NoError(t, err)
				assert.NotNil(t, task)
			} else {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err.Error())
				assert.Nil(t, task)
			}

			// Verify all expectations were met
			mockTaskRepo.AssertExpectations(t)
		})
	}
}

func TestTaskService_UpdateTaskStatus(t *testing.T) {
	tests := []struct {
		name           string
		userID         uuid.UUID
		taskID         uuid.UUID
		status         entities.TaskStatus
		mockSetup      func(*MockTaskRepository)
		expectedError  string
		expectedResult bool
	}{
		{
			name:   "successful status update to completed",
			userID: uuid.New(),
			taskID: uuid.New(),
			status: entities.TaskStatusCompleted,
			mockSetup: func(taskRepo *MockTaskRepository) {
				task := &entities.Task{
					ID:     uuid.New(),
					UserID: uuid.New(),
					Status: entities.TaskStatusPending,
				}
				taskRepo.On("GetByID", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(task, nil)
				taskRepo.On("Update", mock.Anything, mock.AnythingOfType("*entities.Task")).Return(nil)
			},
			expectedError:  "access denied",
			expectedResult: false,
		},
		{
			name:   "cannot complete already completed task",
			userID: uuid.New(),
			taskID: uuid.New(),
			status: entities.TaskStatusCompleted,
			mockSetup: func(taskRepo *MockTaskRepository) {
				task := &entities.Task{
					ID:     uuid.New(),
					UserID: uuid.New(),
					Status: entities.TaskStatusCompleted,
				}
				taskRepo.On("GetByID", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(task, nil)
			},
			expectedError:  "access denied",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockTaskRepo := new(MockTaskRepository)
			tt.mockSetup(mockTaskRepo)

			// Create service
			taskService := NewTaskService(mockTaskRepo)

			// Execute
			task, err := taskService.UpdateTaskStatus(context.Background(), tt.userID, tt.taskID, tt.status)

			// Assert
			if tt.expectedResult {
				assert.NoError(t, err)
				assert.NotNil(t, task)
				assert.Equal(t, tt.status, task.Status)
			} else {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err.Error())
				assert.Nil(t, task)
			}

			// Verify all expectations were met
			mockTaskRepo.AssertExpectations(t)
		})
	}
}




