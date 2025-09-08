package service

import (
	"context"
	"fmt"

	"scrapuncle/ent"
	"scrapuncle/services/auth/repository"
	"scrapuncle/shared/config"
	"scrapuncle/shared/middleware"
	"scrapuncle/shared/utils"

	"github.com/google/uuid"
)

type AuthService struct {
	userRepo       *repository.UserRepository
	authMiddleware *middleware.AuthMiddleware
	config         *config.Config
}

type RegisterRequest struct {
	Name     string `json:"name" validate:"required,min=2,max=100"`
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type LoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UpdateProfileRequest struct {
	Name  string `json:"name,omitempty" validate:"omitempty,min=2,max=100"`
	Email string `json:"email,omitempty" validate:"omitempty,email"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password" validate:"required,min=8"`
}

type FriendRequestRequest struct {
	FriendEmail string `json:"friend_email" validate:"required,email"`
}

type AuthResponse struct {
	User  *UserResponse `json:"user"`
	Token string        `json:"token"`
}

type UserResponse struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Email    string    `json:"email"`
	IsActive bool      `json:"is_active"`
}

func NewAuthService(userRepo *repository.UserRepository, authMiddleware *middleware.AuthMiddleware, config *config.Config) *AuthService {
	return &AuthService{
		userRepo:       userRepo,
		authMiddleware: authMiddleware,
		config:         config,
	}
}

func (s *AuthService) Register(ctx context.Context, req *RegisterRequest) (*AuthResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Validate email format
	if !utils.ValidateEmail(req.Email) {
		return nil, fmt.Errorf("invalid email format")
	}

	// Validate password strength
	if errors := utils.ValidatePassword(req.Password); len(errors) > 0 {
		return nil, fmt.Errorf("password validation failed: %v", errors)
	}

	// Check if user already exists
	if _, err := s.userRepo.GetUserByEmail(ctx, utils.SanitizeString(req.Email)); err == nil {
		return nil, fmt.Errorf("user with this email already exists")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %w", err)
	}

	// Create user
	user, err := s.userRepo.CreateUser(ctx, utils.SanitizeName(req.Name), utils.SanitizeString(req.Email), hashedPassword)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	// Generate JWT token
	token, err := s.authMiddleware.GenerateToken(user.ID, user.Email, s.config.JWT.Expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResponse{
		User:  s.toUserResponse(user),
		Token: token,
	}, nil
}

func (s *AuthService) Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Get user by email
	user, err := s.userRepo.GetUserByEmail(ctx, utils.SanitizeString(req.Email))
	if err != nil {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check password
	if !utils.CheckPassword(user.PasswordHash, req.Password) {
		return nil, fmt.Errorf("invalid credentials")
	}

	// Check if user is active
	if !user.IsActive {
		return nil, fmt.Errorf("account is deactivated")
	}

	// Generate JWT token
	token, err := s.authMiddleware.GenerateToken(user.ID, user.Email, s.config.JWT.Expiration)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	return &AuthResponse{
		User:  s.toUserResponse(user),
		Token: token,
	}, nil
}

func (s *AuthService) GetProfile(ctx context.Context, userID uuid.UUID) (*UserResponse, error) {
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return s.toUserResponse(user), nil
}

func (s *AuthService) UpdateProfile(ctx context.Context, userID uuid.UUID, req *UpdateProfileRequest) (*UserResponse, error) {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return nil, fmt.Errorf("validation error: %w", err)
	}

	// Validate email if provided
	if req.Email != "" && !utils.ValidateEmail(req.Email) {
		return nil, fmt.Errorf("invalid email format")
	}

	// Check if email is already taken by another user
	if req.Email != "" {
		if existingUser, err := s.userRepo.GetUserByEmail(ctx, utils.SanitizeString(req.Email)); err == nil && existingUser.ID != userID {
			return nil, fmt.Errorf("email already taken")
		}
	}

	name := utils.SanitizeName(req.Name)
	email := utils.SanitizeString(req.Email)

	user, err := s.userRepo.UpdateUser(ctx, userID, name, email)
	if err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}

	return s.toUserResponse(user), nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID uuid.UUID, req *ChangePasswordRequest) error {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	// Validate new password strength
	if errors := utils.ValidatePassword(req.NewPassword); len(errors) > 0 {
		return fmt.Errorf("password validation failed: %v", errors)
	}

	// Get current user
	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user not found: %w", err)
	}

	// Verify current password
	if !utils.CheckPassword(user.PasswordHash, req.CurrentPassword) {
		return fmt.Errorf("current password is incorrect")
	}

	// Hash new password
	newHashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return fmt.Errorf("failed to hash new password: %w", err)
	}

	// Update password
	return s.userRepo.UpdatePassword(ctx, userID, newHashedPassword)
}

func (s *AuthService) GetFriends(ctx context.Context, userID uuid.UUID) ([]*UserResponse, error) {
	friends, err := s.userRepo.GetFriends(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get friends: %w", err)
	}

	var response []*UserResponse
	for _, friend := range friends {
		response = append(response, s.toUserResponse(friend))
	}

	return response, nil
}

func (s *AuthService) SendFriendRequest(ctx context.Context, userID uuid.UUID, req *FriendRequestRequest) error {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	// Get friend by email
	friend, err := s.userRepo.GetUserByEmail(ctx, utils.SanitizeString(req.FriendEmail))
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Check if trying to add self
	if friend.ID == userID {
		return fmt.Errorf("cannot add yourself as friend")
	}

	// Send friend request
	_, err = s.userRepo.SendFriendRequest(ctx, userID, friend.ID)
	if err != nil {
		return fmt.Errorf("failed to send friend request: %w", err)
	}

	return nil
}

func (s *AuthService) AcceptFriendRequest(ctx context.Context, userID uuid.UUID, req *FriendRequestRequest) error {
	// Validate input
	if err := utils.ValidateStruct(req); err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	// Get friend by email
	friend, err := s.userRepo.GetUserByEmail(ctx, utils.SanitizeString(req.FriendEmail))
	if err != nil {
		return fmt.Errorf("user not found")
	}

	// Accept friend request
	return s.userRepo.AcceptFriendRequest(ctx, userID, friend.ID)
}

func (s *AuthService) RemoveFriend(ctx context.Context, userID, friendID uuid.UUID) error {
	return s.userRepo.RemoveFriend(ctx, userID, friendID)
}

func (s *AuthService) toUserResponse(user *ent.User) *UserResponse {
	return &UserResponse{
		ID:       user.ID,
		Name:     user.Name,
		Email:    user.Email,
		IsActive: user.IsActive,
	}
}