package models

import "time"

// Transaction represents a transaction between users
type Transaction struct {
	ID         int64     `json:"id" db:"id"`
	FromUserID int64     `json:"from_user_id" db:"from_user_id"`
	ToUserID   int64     `json:"to_user_id" db:"to_user_id"`
	Amount     float64   `json:"amount" db:"amount"`
	Status     string    `json:"status" db:"status"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
}

// Transaction status constants
const (
	TransactionStatusNew       = "new"
	TransactionStatusDeclined  = "declined"
	TransactionStatusCompleted = "completed"
)
