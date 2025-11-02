package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"task-management-system/internal/domain/entities"
	"task-management-system/internal/domain/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserService is a mock implementation of UserService
type MockUserService struct {
	mock.Mock
}

func (m *MockUserService) Register(ctx context.Context, req *services.RegisterUserRequest) (*entities.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserService) Login(ctx context.Context, req *services.LoginRequest) (*services.LoginResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.LoginResponse), args.Error(1)
}

func (m *MockUserService) GetProfile(ctx context.Context, userID uuid.UUID) (*entities.User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *services.UpdateProfileRequest) (*entities.User, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserService) ChangePassword(ctx context.Context, userID uuid.UUID, req *services.ChangePasswordRequest) error {
	args := m.Called(ctx, userID, req)
	return args.Error(0)
}

func (m *MockUserService) DeactivateAccount(ctx context.Context, userID uuid.UUID) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestUserHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful registration",
			requestBody: services.RegisterUserRequest{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			mockSetup: func(userService *MockUserService) {
				user := &entities.User{
					ID:        uuid.New(),
					Email:     "test@example.com",
					Username:  "testuser",
					FirstName: "Test",
					LastName:  "User",
				}
				userService.On("Register", mock.Anything, mock.AnythingOfType("*services.RegisterUserRequest")).Return(user, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedError:  "",
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"email": "invalid-email",
			},
			mockSetup:      func(userService *MockUserService) {},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "",
		},
		{
			name: "user already exists",
			requestBody: services.RegisterUserRequest{
				Email:     "existing@example.com",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			mockSetup: func(userService *MockUserService) {
				userService.On("Register", mock.Anything, mock.AnythingOfType("*services.RegisterUserRequest")).Return(nil, errors.New("user with this email already exists"))
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  "user with this email already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockUserService := new(MockUserService)
			tt.mockSetup(mockUserService)

			handler := NewUserHandler(mockUserService)
			router := setupTestRouter()
			router.POST("/register", handler.Register)

			// Prepare request
			jsonBody, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/register", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedError, response["error"])
			}

			mockUserService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedError  string
	}{
		{
			name: "successful login",
			requestBody: services.LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(userService *MockUserService) {
				user := &entities.User{
					ID:       uuid.New(),
					Email:    "test@example.com",
					Username: "testuser",
				}
				response := &services.LoginResponse{
					User:  user,
					Token: "jwt-token",
				}
				userService.On("Login", mock.Anything, mock.AnythingOfType("*services.LoginRequest")).Return(response, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name: "invalid credentials",
			requestBody: services.LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			mockSetup: func(userService *MockUserService) {
				userService.On("Login", mock.Anything, mock.AnythingOfType("*services.LoginRequest")).Return(nil, errors.New("invalid credentials"))
			},
			expectedStatus: http.StatusUnauthorized,
			expectedError:  "invalid credentials",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockUserService := new(MockUserService)
			tt.mockSetup(mockUserService)

			handler := NewUserHandler(mockUserService)
			router := setupTestRouter()
			router.POST("/login", handler.Login)

			// Prepare request
			jsonBody, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest("POST", "/login", bytes.NewBuffer(jsonBody))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedError, response["error"])
			}

			mockUserService.AssertExpectations(t)
		})
	}
}

func TestUserHandler_GetProfile(t *testing.T) {
	tests := []struct {
		name           string
		userID         string
		mockSetup      func(*MockUserService)
		expectedStatus int
		expectedError  string
	}{
		{
			name:   "successful profile retrieval",
			userID: uuid.New().String(),
			mockSetup: func(userService *MockUserService) {
				user := &entities.User{
					ID:       uuid.New(),
					Email:    "test@example.com",
					Username: "testuser",
				}
				userService.On("GetProfile", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(user, nil)
			},
			expectedStatus: http.StatusOK,
			expectedError:  "",
		},
		{
			name:   "user not found",
			userID: uuid.New().String(),
			mockSetup: func(userService *MockUserService) {
				userService.On("GetProfile", mock.Anything, mock.AnythingOfType("uuid.UUID")).Return(nil, errors.New("user not found"))
			},
			expectedStatus: http.StatusNotFound,
			expectedError:  "user not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockUserService := new(MockUserService)
			tt.mockSetup(mockUserService)

			handler := NewUserHandler(mockUserService)
			router := setupTestRouter()
			router.GET("/profile", func(c *gin.Context) {
				c.Set("user_id", tt.userID)
				handler.GetProfile(c)
			})

			// Prepare request
			req := httptest.NewRequest("GET", "/profile", nil)
			w := httptest.NewRecorder()

			// Execute
			router.ServeHTTP(w, req)

			// Assert
			assert.Equal(t, tt.expectedStatus, w.Code)

			if tt.expectedError != "" {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedError, response["error"])
			}

			mockUserService.AssertExpectations(t)
		})
	}
}




