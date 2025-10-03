package services

import (
	"fmt"
	"old-pawnbroker-woman-bot/internal/models"
	"old-pawnbroker-woman-bot/internal/repository"
	"strings"
)

// UserService provides business logic for user operations
type UserService struct {
	userRepo *repository.UserRepository
}

// NewUserService creates a new user service
func NewUserService(userRepo *repository.UserRepository) *UserService {
	return &UserService{
		userRepo: userRepo,
	}
}

// CreateUser creates or updates a user with validation and normalization
func (s *UserService) CreateUser(id int64, username, firstName, lastName string) error {
	// Normalize username (remove @ prefix if present)
	username = strings.TrimPrefix(username, "@")
	username = strings.TrimSpace(username)

	// Validate ID
	if id <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	// Create user model
	user := &models.User{
		ID:        id,
		Username:  username,
		FirstName: strings.TrimSpace(firstName),
		LastName:  strings.TrimSpace(lastName),
	}

	// Save to repository
	err := s.userRepo.Create(user)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}
