package main

import (
	"log"
	"old-pawnbroker-woman-bot/internal/config"
	"old-pawnbroker-woman-bot/internal/database"
	"old-pawnbroker-woman-bot/internal/handlers"
	"old-pawnbroker-woman-bot/internal/repository"
	"old-pawnbroker-woman-bot/internal/services"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	dbCfg := database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		DBName:   cfg.DBName,
	}

	conn, err := database.NewConnection(dbCfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer conn.Close()

	log.Println("Connected to database")

	// Initialize repositories
	userRepo := repository.NewUserRepository(conn.DB)
	txRepo := repository.NewTransactionRepository(conn.DB)

	// Initialize services
	userService := services.NewUserService(userRepo)
	txService := services.NewTransactionService(txRepo, userRepo)

	// Initialize bot
	bot, err := tgbotapi.NewBotAPI(cfg.TelegramToken)
	if err != nil {
		log.Fatalf("Failed to create bot: %v", err)
	}

	bot.Debug = cfg.Debug
	log.Printf("Authorized on account %s", bot.Self.UserName)

	// Initialize handler
	messageHandler := handlers.NewMessageHandler(bot, userRepo, userService, txService)

	// Start polling
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60

	updates := bot.GetUpdatesChan(u)

	log.Println("Bot started. Waiting for messages...")

	for update := range updates {
		if update.Message != nil {
			go messageHandler.Handle(update)
		}
	}
}
