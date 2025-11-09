package main

import (
	"log"
	"os"

	"internal-transfers/application"
	"internal-transfers/database"
	"internal-transfers/handlers"
	"internal-transfers/infrastructure/repository"

	"github.com/gin-gonic/gin"
)

func main() {
	dbConfig := database.Config{
		Host:     getEnv("DB_HOST", "localhost"),
		Port:     5432,
		User:     getEnv("DB_USER", "postgres"),
		Password: getEnv("DB_PASSWORD", "postgres"),
		DBName:   getEnv("DB_NAME", "transfers_db"),
		SSLMode:  getEnv("DB_SSLMODE", "disable"),
	}

	if err := database.Connect(dbConfig); err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer database.Close()

	if err := database.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	accountRepo := repository.NewAccountRepository(database.DB)

	transaction := func() repository.Txn {
		return repository.NewTxn(database.DB)
	}

	accountService := application.NewAccountService(transaction, accountRepo)
	transactionService := application.NewTransactionService(transaction)

	accountHandler := handlers.NewAccountHandler(accountService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)

	router := gin.Default()

	api := router.Group("/")
	{
		api.POST("accounts", accountHandler.CreateAccount)
		api.GET("accounts/:account_id", accountHandler.GetAccount)
		api.POST("transactions", transactionHandler.CreateTransaction)
	}

	port := getEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
