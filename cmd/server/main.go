package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sathvikallundi/clearing-engine/internal/api"
	"github.com/sathvikallundi/clearing-engine/internal/engine"
	"github.com/sathvikallundi/clearing-engine/internal/settlement"
	"github.com/sathvikallundi/clearing-engine/internal/store"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Set Gin mode
	ginMode := getEnv("GIN_MODE", "debug")
	gin.SetMode(ginMode)

	// Initialize database connection
	dbStore, err := initDatabase()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer dbStore.Close()

	log.Println("Database connection established")

	// Initialize stores
	accountStore := store.NewAccountStore(dbStore)
	orderStore := store.NewOrderStore(dbStore)
	tradeStore := store.NewTradeStore(dbStore)
	ledgerStore := store.NewLedgerStore(dbStore)

	// Initialize matching engine
	matchingEngine := engine.NewMatchingEngine(orderStore, tradeStore, dbStore)
	log.Println("Matching engine initialized")

	// Initialize settlement service
	settlementService := settlement.NewService(accountStore, tradeStore, ledgerStore, dbStore)
	log.Println("Settlement service initialized")

	// Setup router
	router := api.SetupRouter(
		accountStore,
		orderStore,
		tradeStore,
		ledgerStore,
		dbStore,
		matchingEngine,
		settlementService,
	)

	// Get port from environment
	port := getEnv("PORT", "8080")
	addr := fmt.Sprintf(":%s", port)

	// Create HTTP server
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited")
}

// initDatabase initializes the database connection
func initDatabase() (*store.Store, error) {
	config := store.Config{
		Host:               getEnv("DB_HOST", "localhost"),
		Port:               getEnv("DB_PORT", "5432"),
		User:               getEnv("DB_USER", "postgres"),
		Password:           getEnv("DB_PASSWORD", "postgres"),
		Database:           getEnv("DB_NAME", "clearing_engine"),
		SSLMode:            getEnv("DB_SSLMODE", "disable"),
		MaxConnections:     getEnvAsInt32("DB_MAX_CONNECTIONS", 25),
		MaxIdleConnections: getEnvAsInt32("DB_MAX_IDLE_CONNECTIONS", 5),
		ConnMaxLifetime:    getEnvAsDuration("DB_CONNECTION_MAX_LIFETIME", 5*time.Minute),
	}

	return store.NewStore(config)
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt32 gets an environment variable as int32 or returns a default value
func getEnvAsInt32(key string, defaultValue int32) int32 {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	var value int32
	if _, err := fmt.Sscanf(valueStr, "%d", &value); err != nil {
		return defaultValue
	}

	return value
}

// getEnvAsDuration gets an environment variable as duration or returns a default value
func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := time.ParseDuration(valueStr)
	if err != nil {
		return defaultValue
	}

	return value
}

// Made with Bob
