package repository

import (
	"database/sql"
	"fmt"
	"old-pawnbroker-woman-bot/internal/models"
)

// UserRepository handles database operations for users
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// Create creates a new user or updates if exists
func (r *UserRepository) Create(user *models.User) error {
	query := `
		INSERT INTO users (id, username, first_name, last_name, created_at, updated_at)
		VALUES (?, ?, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE
			username = VALUES(username),
			first_name = VALUES(first_name),
			last_name = VALUES(last_name),
			updated_at = NOW()
	`
	_, err := r.db.Exec(query, user.ID, user.Username, user.FirstName, user.LastName)
	if err != nil {
		return fmt.Errorf("failed to create/update user: %w", err)
	}
	return nil
}

// GetByID retrieves a user by their Telegram ID
func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	query := `SELECT id, username, first_name, last_name, created_at, updated_at FROM users WHERE id = ?`

	user := &models.User{}
	err := r.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}

// GetByUsername retrieves a user by their username
func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	query := `SELECT id, username, first_name, last_name, created_at, updated_at FROM users WHERE username = ?`

	user := &models.User{}
	err := r.db.QueryRow(query, username).Scan(
		&user.ID,
		&user.Username,
		&user.FirstName,
		&user.LastName,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return user, nil
}

// GetState retrieves the current state of a user
func (r *UserRepository) GetState(userID int64) (*models.UserState, error) {
	query := `SELECT user_id, state, data, updated_at FROM user_states WHERE user_id = ?`

	state := &models.UserState{}
	err := r.db.QueryRow(query, userID).Scan(
		&state.UserID,
		&state.State,
		&state.Data,
		&state.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		// Return default idle state if not found
		return &models.UserState{
			UserID: userID,
			State:  models.StateIdle,
			Data:   "{}",
		}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user state: %w", err)
	}

	return state, nil
}

// SetState sets or updates the user's state
func (r *UserRepository) SetState(state *models.UserState) error {
	query := `
		INSERT INTO user_states (user_id, state, data, updated_at)
		VALUES (?, ?, ?, NOW())
		ON DUPLICATE KEY UPDATE
			state = VALUES(state),
			data = VALUES(data),
			updated_at = NOW()
	`
	_, err := r.db.Exec(query, state.UserID, state.State, state.Data)
	if err != nil {
		return fmt.Errorf("failed to set user state: %w", err)
	}
	return nil
}

// DeleteState removes the user's state
func (r *UserRepository) DeleteState(userID int64) error {
	query := `DELETE FROM user_states WHERE user_id = ?`
	_, err := r.db.Exec(query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete user state: %w", err)
	}
	return nil
}
