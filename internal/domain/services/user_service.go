package services

import (
	"context"
	"errors"

	"task-management-system/internal/domain/entities"
	"task-management-system/internal/domain/repositories"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// UserService defines the interface for user business logic
type UserService interface {
	// Register creates a new user account
	Register(ctx context.Context, req *RegisterUserRequest) (*entities.User, error)

	// Login authenticates a user and returns a JWT token
	Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error)

	// GetProfile retrieves user profile by ID
	GetProfile(ctx context.Context, userID uuid.UUID) (*entities.User, error)

	// UpdateProfile updates user profile
	UpdateProfile(ctx context.Context, userID uuid.UUID, req *UpdateProfileRequest) (*entities.User, error)

	// ChangePassword changes user password
	ChangePassword(ctx context.Context, userID uuid.UUID, req *ChangePasswordRequest) error

	// DeactivateAccount deactivates a user account
	DeactivateAccount(ctx context.Context, userID uuid.UUID) error
}

// RegisterUserRequest represents the request to register a new user
type RegisterUserRequest struct {
	Email     string `json:"email" binding:"required,email"`
	Username  string `json:"username" binding:"required,min=3,max=20"`
	Password  string `json:"password" binding:"required,min=6"`
	FirstName string `json:"first_name" binding:"required,min=1,max=50"`
	LastName  string `json:"last_name" binding:"required,min=1,max=50"`
}

// LoginRequest represents the request to login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// LoginResponse represents the response after successful login
type LoginResponse struct {
	User  *entities.User `json:"user"`
	Token string         `json:"token"`
}

// UpdateProfileRequest represents the request to update user profile
type UpdateProfileRequest struct {
	FirstName string `json:"first_name" binding:"required,min=1,max=50"`
	LastName  string `json:"last_name" binding:"required,min=1,max=50"`
	Username  string `json:"username" binding:"required,min=3,max=20"`
}

// ChangePasswordRequest represents the request to change password
type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

// userService implements UserService interface
type userService struct {
	userRepo repositories.UserRepository
	jwtSvc   JWTService
}

// NewUserService creates a new user service
func NewUserService(userRepo repositories.UserRepository, jwtSvc JWTService) UserService {
	return &userService{
		userRepo: userRepo,
		jwtSvc:   jwtSvc,
	}
}

// Register creates a new user account
func (s *userService) Register(ctx context.Context, req *RegisterUserRequest) (*entities.User, error) {
	// Check if user already exists
	existingUser, _ := s.userRepo.GetByEmail(ctx, req.Email)
	if existingUser != nil {
		return nil, errors.New("user with this email already exists")
	}

	existingUser, _ = s.userRepo.GetByUsername(ctx, req.Username)
	if existingUser != nil {
		return nil, errors.New("user with this username already exists")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	// Create user entity
	user := &entities.User{
		Email:     req.Email,
		Username:  req.Username,
		Password:  string(hashedPassword),
		FirstName: req.FirstName,
		LastName:  req.LastName,
		IsActive:  true,
	}

	// Save user
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, errors.New("failed to create user")
	}

	return user, nil
}

// Login authenticates a user and returns a JWT token
func (s *userService) Login(ctx context.Context, req *LoginRequest) (*LoginResponse, error) {
	// Get user by email
	user, err := s.userRepo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid credentials")
	}

	// Generate JWT token
	token, err := s.jwtSvc.GenerateToken(user.ID.String(), user.Email)
	if err != nil {
		return nil, errors.New("failed to generate token")
	}

	return &LoginResponse{
		User:  user,
		Token: token,
	}, nil
}

// GetProfile retrieves user profile by ID
func (s *userService) GetProfile(ctx context.Context, userID uuid.UUID) (*entities.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	return user, nil
}

// UpdateProfile updates user profile
func (s *userService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *UpdateProfileRequest) (*entities.User, error) {
	// Get existing user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	// Check if username is already taken by another user
	if req.Username != user.Username {
		existingUser, _ := s.userRepo.GetByUsername(ctx, req.Username)
		if existingUser != nil && existingUser.ID != userID {
			return nil, errors.New("username already taken")
		}
	}

	// Update user fields
	user.FirstName = req.FirstName
	user.LastName = req.LastName
	user.Username = req.Username

	// Save updated user
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, errors.New("failed to update profile")
	}

	return user, nil
}

// ChangePassword changes user password
func (s *userService) ChangePassword(ctx context.Context, userID uuid.UUID, req *ChangePasswordRequest) error {
	// Get user
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	// Verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		return errors.New("current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash new password")
	}

	// Update password
	user.Password = string(hashedPassword)
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.New("failed to update password")
	}

	return nil
}

// DeactivateAccount deactivates a user account
func (s *userService) DeactivateAccount(ctx context.Context, userID uuid.UUID) error {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return errors.New("user not found")
	}

	user.IsActive = false
	if err := s.userRepo.Update(ctx, user); err != nil {
		return errors.New("failed to deactivate account")
	}

	return nil
}
