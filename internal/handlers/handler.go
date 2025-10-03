package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"old-pawnbroker-woman-bot/internal/models"
	"old-pawnbroker-woman-bot/internal/repository"
	"old-pawnbroker-woman-bot/internal/services"
	"strconv"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

// MessageHandler handles incoming messages
type MessageHandler struct {
	bot         *tgbotapi.BotAPI
	userRepo    *repository.UserRepository
	userService *services.UserService
	txService   *services.TransactionService
}

// NewMessageHandler creates a new message handler
func NewMessageHandler(bot *tgbotapi.BotAPI, userRepo *repository.UserRepository, userService *services.UserService, txService *services.TransactionService) *MessageHandler {
	return &MessageHandler{
		bot:         bot,
		userRepo:    userRepo,
		userService: userService,
		txService:   txService,
	}
}

// Handle processes incoming updates
func (h *MessageHandler) Handle(update tgbotapi.Update) {
	if update.Message == nil {
		return
	}

	userID := update.Message.From.ID
	text := update.Message.Text

	// Handle /start command
	if text == "/start" {
		h.handleStart(update)
		return
	}

	// Get user state
	state, err := h.userRepo.GetState(userID)
	if err != nil {
		log.Printf("Error getting user state: %v", err)
		h.sendMessage(userID, "Произошла ошибка. Попробуйте снова.")
		return
	}

	// Route based on state
	switch state.State {
	case models.StateIdle:
		h.handleMainMenu(update)
	case models.StateBorrowWaitingUsername:
		h.handleBorrowUsername(update)
	case models.StateBorrowWaitingAmount:
		h.handleBorrowAmount(update)
	case models.StateReturnWaitingUsername:
		h.handleReturnUsername(update)
	case models.StateReturnWaitingAmount:
		h.handleReturnAmount(update)
	default:
		h.handleMainMenu(update)
	}
}

// handleStart processes /start command
func (h *MessageHandler) handleStart(update tgbotapi.Update) {
	userID := update.Message.From.ID

	err := h.userService.CreateUser(
		userID,
		update.Message.From.UserName,
		update.Message.From.FirstName,
		update.Message.From.LastName,
	)
	if err != nil {
		log.Printf("Error creating user: %v", err)
	}

	// Reset state to idle
	err = h.userRepo.SetState(&models.UserState{
		UserID: userID,
		State:  models.StateIdle,
		Data:   "{}",
	})
	if err != nil {
		log.Printf("Error setting user state: %v", err)
	}

	msg := tgbotapi.NewMessage(userID, "Добро пожаловать! Выберите действие:")
	msg.ReplyMarkup = h.getMainKeyboard()
	h.bot.Send(msg)
}

// handleMainMenu processes main menu buttons
func (h *MessageHandler) handleMainMenu(update tgbotapi.Update) {
	userID := update.Message.From.ID
	text := update.Message.Text

	switch text {
	case "Занять":
		h.userRepo.SetState(&models.UserState{
			UserID: userID,
			State:  models.StateBorrowWaitingUsername,
			Data:   "{}",
		})
		h.sendMessage(userID, "Введите username человека, которому вы заняли (например: @username):")

	case "Вернуть":
		h.userRepo.SetState(&models.UserState{
			UserID: userID,
			State:  models.StateReturnWaitingUsername,
			Data:   "{}",
		})
		h.sendMessage(userID, "Введите username человека, которому вы возвращаете (например: @username):")

	case "Баланс":
		h.handleBalance(userID)

	default:
		msg := tgbotapi.NewMessage(userID, "Выберите действие:")
		msg.ReplyMarkup = h.getMainKeyboard()
		h.bot.Send(msg)
	}
}

// handleBorrowUsername processes username input for borrow flow
func (h *MessageHandler) handleBorrowUsername(update tgbotapi.Update) {
	userID := update.Message.From.ID
	username := strings.TrimPrefix(update.Message.Text, "@")

	// Validate user exists
	borrower, err := h.userRepo.GetByUsername(username)
	if err != nil {
		log.Printf("Error getting user by username: %v", err)
		h.sendMessage(userID, "Произошла ошибка. Попробуйте снова.")
		return
	}

	if borrower == nil {
		h.sendMessage(userID, "Пользователь не найден. Попробуйте снова или отмените командой /start")
		return
	}

	// Save username in state
	stateData := map[string]interface{}{
		"borrower_id": borrower.ID,
		"username":    username,
	}
	dataJSON, _ := json.Marshal(stateData)

	h.userRepo.SetState(&models.UserState{
		UserID: userID,
		State:  models.StateBorrowWaitingAmount,
		Data:   string(dataJSON),
	})

	h.sendMessage(userID, "Введите сумму:")
}

// handleBorrowAmount processes amount input for borrow flow
func (h *MessageHandler) handleBorrowAmount(update tgbotapi.Update) {
	userID := update.Message.From.ID
	amountStr := update.Message.Text

	// Parse amount
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		h.sendMessage(userID, "Неверная сумма. Введите положительное число:")
		return
	}

	// Get borrower from state
	state, _ := h.userRepo.GetState(userID)
	var stateData map[string]interface{}
	json.Unmarshal([]byte(state.Data), &stateData)

	borrowerID := int64(stateData["borrower_id"].(float64))

	// Create transaction (borrower borrowed from current user)
	_, err = h.txService.CreateTransaction(borrowerID, userID, amount)
	if err != nil {
		log.Printf("Error creating transaction: %v", err)
		h.sendMessage(userID, "Произошла ошибка при создании транзакции.")
		return
	}

	// Reset state
	h.userRepo.SetState(&models.UserState{
		UserID: userID,
		State:  models.StateIdle,
		Data:   "{}",
	})

	msg := fmt.Sprintf("✅ Записано: @%s занял у вас %.2f", stateData["username"], amount)
	msgObj := tgbotapi.NewMessage(userID, msg)
	msgObj.ReplyMarkup = h.getMainKeyboard()
	h.bot.Send(msgObj)
}

// handleReturnUsername processes username input for return flow
func (h *MessageHandler) handleReturnUsername(update tgbotapi.Update) {
	userID := update.Message.From.ID
	username := strings.TrimPrefix(update.Message.Text, "@")

	// Validate user exists
	creditor, err := h.userRepo.GetByUsername(username)
	if err != nil {
		log.Printf("Error getting user by username: %v", err)
		h.sendMessage(userID, "Произошла ошибка. Попробуйте снова.")
		return
	}

	if creditor == nil {
		h.sendMessage(userID, "Пользователь не найден. Попробуйте снова или отмените командой /start")
		return
	}

	// Save username in state
	stateData := map[string]interface{}{
		"creditor_id": creditor.ID,
		"username":    username,
	}
	dataJSON, _ := json.Marshal(stateData)

	h.userRepo.SetState(&models.UserState{
		UserID: userID,
		State:  models.StateReturnWaitingAmount,
		Data:   string(dataJSON),
	})

	h.sendMessage(userID, "Введите сумму:")
}

// handleReturnAmount processes amount input for return flow
func (h *MessageHandler) handleReturnAmount(update tgbotapi.Update) {
	userID := update.Message.From.ID
	amountStr := update.Message.Text

	// Parse amount
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil || amount <= 0 {
		h.sendMessage(userID, "Неверная сумма. Введите положительное число:")
		return
	}

	// Get creditor from state
	state, _ := h.userRepo.GetState(userID)
	var stateData map[string]interface{}
	json.Unmarshal([]byte(state.Data), &stateData)

	creditorID := int64(stateData["creditor_id"].(float64))

	// Create transaction (current user returns to creditor)
	_, err = h.txService.CreateTransaction(userID, creditorID, amount)
	if err != nil {
		log.Printf("Error creating transaction: %v", err)
		h.sendMessage(userID, "Произошла ошибка при создании транзакции.")
		return
	}

	// Reset state
	h.userRepo.SetState(&models.UserState{
		UserID: userID,
		State:  models.StateIdle,
		Data:   "{}",
	})

	msg := fmt.Sprintf("✅ Записано: вы вернули @%s %.2f", stateData["username"], amount)
	msgObj := tgbotapi.NewMessage(userID, msg)
	msgObj.ReplyMarkup = h.getMainKeyboard()
	h.bot.Send(msgObj)
}

// handleBalance shows balance with all users
func (h *MessageHandler) handleBalance(userID int64) {
	balances, err := h.txService.GetAllBalances(userID)
	if err != nil {
		log.Printf("Error getting balances: %v", err)
		h.sendMessage(userID, "Произошла ошибка при получении баланса.")
		return
	}

	if len(balances) == 0 {
		h.sendMessage(userID, "У вас пока нет транзакций.")
		return
	}

	var message strings.Builder
	message.WriteString("📊 Ваш баланс:\n\n")

	for otherUserID, balance := range balances {
		otherUser, err := h.userRepo.GetByID(otherUserID)
		if err != nil || otherUser == nil {
			continue
		}

		username := otherUser.Username
		if username == "" {
			username = otherUser.FirstName
		}

		if balance > 0 {
			message.WriteString(fmt.Sprintf("@%s: +%.2f (должен вам)\n", username, balance))
		} else {
			message.WriteString(fmt.Sprintf("@%s: %.2f (вы должны)\n", username, balance))
		}
	}

	h.sendMessage(userID, message.String())
}

// getMainKeyboard returns the main keyboard
func (h *MessageHandler) getMainKeyboard() tgbotapi.ReplyKeyboardMarkup {
	return tgbotapi.NewReplyKeyboard(
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Занять"),
			tgbotapi.NewKeyboardButton("Вернуть"),
		),
		tgbotapi.NewKeyboardButtonRow(
			tgbotapi.NewKeyboardButton("Баланс"),
		),
	)
}

// sendMessage sends a text message
func (h *MessageHandler) sendMessage(chatID int64, text string) {
	msg := tgbotapi.NewMessage(chatID, text)
	h.bot.Send(msg)
}
