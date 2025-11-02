package services

import (
	"context"
	"errors"
	"testing"

	"task-management-system/internal/domain/entities"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockUserRepository is a mock implementation of UserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(ctx context.Context, user *entities.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) GetByID(ctx context.Context, id uuid.UUID) (*entities.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserRepository) GetByEmail(ctx context.Context, email string) (*entities.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserRepository) GetByUsername(ctx context.Context, username string) (*entities.User, error) {
	args := m.Called(ctx, username)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*entities.User), args.Error(1)
}

func (m *MockUserRepository) Update(ctx context.Context, user *entities.User) error {
	args := m.Called(ctx, user)
	return args.Error(0)
}

func (m *MockUserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockUserRepository) List(ctx context.Context, limit, offset int) ([]*entities.User, error) {
	args := m.Called(ctx, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*entities.User), args.Error(1)
}

func (m *MockUserRepository) Count(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

// MockJWTService is a mock implementation of JWTService
type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateToken(userID, email string) (string, error) {
	args := m.Called(userID, email)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateToken(tokenString string) (*JWTClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*JWTClaims), args.Error(1)
}

func TestUserService_Register(t *testing.T) {
	tests := []struct {
		name           string
		request        *RegisterUserRequest
		mockSetup      func(*MockUserRepository, *MockJWTService)
		expectedError  string
		expectedResult bool
	}{
		{
			name: "successful registration",
			request: &RegisterUserRequest{
				Email:     "test@example.com",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, errors.New("not found"))
				userRepo.On("GetByUsername", mock.Anything, "testuser").Return(nil, errors.New("not found"))
				userRepo.On("Create", mock.Anything, mock.AnythingOfType("*entities.User")).Return(nil)
			},
			expectedError:  "",
			expectedResult: true,
		},
		{
			name: "email already exists",
			request: &RegisterUserRequest{
				Email:     "existing@example.com",
				Username:  "testuser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				existingUser := &entities.User{Email: "existing@example.com"}
				userRepo.On("GetByEmail", mock.Anything, "existing@example.com").Return(existingUser, nil)
			},
			expectedError:  "user with this email already exists",
			expectedResult: false,
		},
		{
			name: "username already exists",
			request: &RegisterUserRequest{
				Email:     "test@example.com",
				Username:  "existinguser",
				Password:  "password123",
				FirstName: "Test",
				LastName:  "User",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(nil, errors.New("not found"))
				existingUser := &entities.User{Username: "existinguser"}
				userRepo.On("GetByUsername", mock.Anything, "existinguser").Return(existingUser, nil)
			},
			expectedError:  "user with this username already exists",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockUserRepo := new(MockUserRepository)
			mockJWTService := new(MockJWTService)
			tt.mockSetup(mockUserRepo, mockJWTService)

			// Create service
			userService := NewUserService(mockUserRepo, mockJWTService)

			// Execute
			user, err := userService.Register(context.Background(), tt.request)

			// Assert
			if tt.expectedResult {
				assert.NoError(t, err)
				assert.NotNil(t, user)
				assert.Equal(t, tt.request.Email, user.Email)
				assert.Equal(t, tt.request.Username, user.Username)
				assert.Equal(t, tt.request.FirstName, user.FirstName)
				assert.Equal(t, tt.request.LastName, user.LastName)
			} else {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err.Error())
				assert.Nil(t, user)
			}

			// Verify all expectations were met
			mockUserRepo.AssertExpectations(t)
			mockJWTService.AssertExpectations(t)
		})
	}
}

func TestUserService_Login(t *testing.T) {
	tests := []struct {
		name           string
		request        *LoginRequest
		mockSetup      func(*MockUserRepository, *MockJWTService)
		expectedError  string
		expectedResult bool
	}{
		{
			name: "successful login",
			request: &LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				user := &entities.User{
					ID:       uuid.New(),
					Email:    "test@example.com",
					Password: "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjdQvOQ0/7xIamKprF9yOXcD8eaXG2", // "password123"
					IsActive: true,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
				jwtSvc.On("GenerateToken", user.ID.String(), user.Email).Return("jwt-token", nil)
			},
			expectedError:  "",
			expectedResult: true,
		},
		{
			name: "user not found",
			request: &LoginRequest{
				Email:    "nonexistent@example.com",
				Password: "password123",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				userRepo.On("GetByEmail", mock.Anything, "nonexistent@example.com").Return(nil, errors.New("not found"))
			},
			expectedError:  "invalid credentials",
			expectedResult: false,
		},
		{
			name: "invalid password",
			request: &LoginRequest{
				Email:    "test@example.com",
				Password: "wrongpassword",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				user := &entities.User{
					ID:       uuid.New(),
					Email:    "test@example.com",
					Password: "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjdQvOQ0/7xIamKprF9yOXcD8eaXG2", // "password123"
					IsActive: true,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			expectedError:  "invalid credentials",
			expectedResult: false,
		},
		{
			name: "inactive account",
			request: &LoginRequest{
				Email:    "test@example.com",
				Password: "password123",
			},
			mockSetup: func(userRepo *MockUserRepository, jwtSvc *MockJWTService) {
				user := &entities.User{
					ID:       uuid.New(),
					Email:    "test@example.com",
					Password: "$2a$10$N9qo8uLOickgx2ZMRZoMye.IjdQvOQ0/7xIamKprF9yOXcD8eaXG2", // "password123"
					IsActive: false,
				}
				userRepo.On("GetByEmail", mock.Anything, "test@example.com").Return(user, nil)
			},
			expectedError:  "account is deactivated",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup mocks
			mockUserRepo := new(MockUserRepository)
			mockJWTService := new(MockJWTService)
			tt.mockSetup(mockUserRepo, mockJWTService)

			// Create service
			userService := NewUserService(mockUserRepo, mockJWTService)

			// Execute
			response, err := userService.Login(context.Background(), tt.request)

			// Assert
			if tt.expectedResult {
				assert.NoError(t, err)
				assert.NotNil(t, response)
				assert.NotNil(t, response.User)
				assert.Equal(t, "jwt-token", response.Token)
			} else {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedError, err.Error())
				assert.Nil(t, response)
			}

			// Verify all expectations were met
			mockUserRepo.AssertExpectations(t)
			mockJWTService.AssertExpectations(t)
		})
	}
}




