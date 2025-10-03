package services

import (
	"fmt"
	"old-pawnbroker-woman-bot/internal/models"
	"old-pawnbroker-woman-bot/internal/repository"
)

// TransactionService provides business logic for transactions
type TransactionService struct {
	txRepo   *repository.TransactionRepository
	userRepo *repository.UserRepository
}

// NewTransactionService creates a new transaction service
func NewTransactionService(txRepo *repository.TransactionRepository, userRepo *repository.UserRepository) *TransactionService {
	return &TransactionService{
		txRepo:   txRepo,
		userRepo: userRepo,
	}
}

// CreateTransaction creates a new transaction with validation
func (s *TransactionService) CreateTransaction(from, to int64, amount float64) (*models.Transaction, error) {
	// Validate amount
	if amount <= 0 {
		return nil, fmt.Errorf("amount must be positive")
	}

	// Check if users exist
	fromUser, err := s.userRepo.GetByID(from)
	if err != nil {
		return nil, fmt.Errorf("failed to get sender user: %w", err)
	}
	if fromUser == nil {
		return nil, fmt.Errorf("sender user not found")
	}

	toUser, err := s.userRepo.GetByID(to)
	if err != nil {
		return nil, fmt.Errorf("failed to get recipient user: %w", err)
	}
	if toUser == nil {
		return nil, fmt.Errorf("recipient user not found")
	}

	// Create transaction
	tx := &models.Transaction{
		FromUserID: from,
		ToUserID:   to,
		Amount:     amount,
		Status:     models.TransactionStatusCompleted,
	}

	err = s.txRepo.Create(tx)
	if err != nil {
		return nil, fmt.Errorf("failed to create transaction: %w", err)
	}

	return tx, nil
}

// GetCreditBalance calculates credit balance between two users
func (s *TransactionService) GetCreditBalance(from, to int64) (float64, error) {
	balance, err := s.txRepo.GetCreditBalance(from, to)
	if err != nil {
		return 0, fmt.Errorf("failed to get credit balance: %w", err)
	}
	return balance, nil
}

// GetAllBalances returns balances with all users for a given user
func (s *TransactionService) GetAllBalances(userID int64) (map[int64]float64, error) {
	balances, err := s.txRepo.GetUsersWithBalance(userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}
	return balances, nil
}
