package models

import "time"

// UserState represents the current state of user interaction with the bot
type UserState struct {
	UserID    int64     `json:"user_id" db:"user_id"`
	State     string    `json:"state" db:"state"`
	Data      string    `json:"data" db:"data"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// State constants
const (
	StateIdle                  = "idle"
	StateBorrowWaitingUsername = "borrow_waiting_username"
	StateBorrowWaitingAmount   = "borrow_waiting_amount"
	StateReturnWaitingUsername = "return_waiting_username"
	StateReturnWaitingAmount   = "return_waiting_amount"
)
