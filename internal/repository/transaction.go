package repository

import (
	"database/sql"
	"fmt"
	"old-pawnbroker-woman-bot/internal/models"
)

// TransactionRepository handles database operations for transactions
type TransactionRepository struct {
	db *sql.DB
}

// NewTransactionRepository creates a new transaction repository
func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create creates a new transaction
func (r *TransactionRepository) Create(tx *models.Transaction) error {
	query := `
		INSERT INTO transactions (from_user_id, to_user_id, amount, status, created_at)
		VALUES (?, ?, ?, ?, NOW())
	`
	result, err := r.db.Exec(query, tx.FromUserID, tx.ToUserID, tx.Amount, tx.Status)
	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get transaction id: %w", err)
	}
	tx.ID = id

	return nil
}

// GetByID retrieves a transaction by ID
func (r *TransactionRepository) GetByID(id int64) (*models.Transaction, error) {
	query := `SELECT id, from_user_id, to_user_id, amount, status, created_at FROM transactions WHERE id = ?`

	tx := &models.Transaction{}
	err := r.db.QueryRow(query, id).Scan(
		&tx.ID,
		&tx.FromUserID,
		&tx.ToUserID,
		&tx.Amount,
		&tx.Status,
		&tx.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction: %w", err)
	}

	return tx, nil
}

// UpdateStatus updates transaction status
func (r *TransactionRepository) UpdateStatus(id int64, status string) error {
	query := `UPDATE transactions SET status = ? WHERE id = ?`
	_, err := r.db.Exec(query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update transaction status: %w", err)
	}
	return nil
}

// GetUserTransactions retrieves all transactions for a user
func (r *TransactionRepository) GetUserTransactions(userID int64) ([]*models.Transaction, error) {
	query := `
		SELECT id, from_user_id, to_user_id, amount, status, created_at
		FROM transactions
		WHERE from_user_id = ? OR to_user_id = ?
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(query, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user transactions: %w", err)
	}
	defer rows.Close()

	var transactions []*models.Transaction
	for rows.Next() {
		tx := &models.Transaction{}
		err := rows.Scan(
			&tx.ID,
			&tx.FromUserID,
			&tx.ToUserID,
			&tx.Amount,
			&tx.Status,
			&tx.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan transaction: %w", err)
		}
		transactions = append(transactions, tx)
	}

	return transactions, nil
}

// GetCreditBalance calculates credit balance between two users
// Formula: SUM(amount) WHERE from_user_id = from AND to_user_id = to - SUM(amount) WHERE from_user_id = to AND to_user_id = from
// Positive value = 'to' owes money to 'from' (from is creditor)
// Negative value = 'from' owes money to 'to' (from is debtor)
func (r *TransactionRepository) GetCreditBalance(from, to int64) (float64, error) {
	query := `
		SELECT
			COALESCE(SUM(CASE WHEN from_user_id = ? AND to_user_id = ? AND status = 'completed' THEN amount ELSE 0 END), 0) -
			COALESCE(SUM(CASE WHEN from_user_id = ? AND to_user_id = ? AND status = 'completed' THEN amount ELSE 0 END), 0) AS balance
		FROM transactions
		WHERE (from_user_id = ? AND to_user_id = ?) OR (from_user_id = ? AND to_user_id = ?)
	`

	var balance float64
	err := r.db.QueryRow(query, from, to, to, from, from, to, to, from).Scan(&balance)
	if err != nil {
		return 0, fmt.Errorf("failed to get credit balance: %w", err)
	}

	return balance, nil
}

// GetUsersWithBalance returns all users that have non-zero balance with the given user
func (r *TransactionRepository) GetUsersWithBalance(userID int64) (map[int64]float64, error) {
	query := `
		SELECT
			CASE
				WHEN from_user_id = ? THEN to_user_id
				ELSE from_user_id
			END AS other_user_id
		FROM transactions
		WHERE (from_user_id = ? OR to_user_id = ?) AND status = 'completed'
		GROUP BY other_user_id
	`

	rows, err := r.db.Query(query, userID, userID, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get users with balance: %w", err)
	}
	defer rows.Close()

	balances := make(map[int64]float64)
	for rows.Next() {
		var otherUserID int64
		if err := rows.Scan(&otherUserID); err != nil {
			return nil, fmt.Errorf("failed to scan user id: %w", err)
		}

		balance, err := r.GetCreditBalance(userID, otherUserID)
		if err != nil {
			return nil, err
		}

		if balance != 0 {
			balances[otherUserID] = balance
		}
	}

	return balances, nil
}
