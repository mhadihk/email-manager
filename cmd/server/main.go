package main

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"

	"email-manager/internal/config"
	"email-manager/internal/controller"
	"email-manager/internal/database"
	"email-manager/internal/email"
	"email-manager/internal/server"
)

func main() {
	// Initialize logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})).With("component", "email-manager")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		logger.Error("Failed to load config", "error", err)
		log.Fatalf("Failed to load config: %v", err)
	}

	// Connect to database
	db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
	if err != nil {
		logger.Error("Failed to connect to database", "error", err)
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := runMigrations(cfg.DatabaseURL); err != nil {
		logger.Error("Failed to run migrations", "error", err)
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Initialize repository with logger
	dbLogger := logger.With("component", "database")
	repo := database.NewRepository(db, dbLogger)

	// Initialize SMTP client
	smtpClient := email.NewSMTPClient()

	// Initialize template engine
	templateEngine := email.NewTemplateEngine("templates")
	if err := templateEngine.LoadTemplates(); err != nil {
		logger.Warn("Failed to load templates", "error", err)
	}

	// Create default SMTP config
	defaultConfig := email.SMTPConfig{
		ServerAddress:    cfg.DefaultSMTPHost,
		Port:             cfg.DefaultSMTPPort,
		EncryptionMethod: cfg.DefaultSMTPEncryptionMethod,
		FromAddress:      cfg.DefaultSMTPFromEmail,
		Username:         cfg.DefaultSMTPUsername,
		Password:         cfg.DefaultSMTPPassword,
	}

	// Initialize email service with dependency injection
	emailService := email.NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	// Initialize controller with validation
	controllerLogger := logger.With("component", "controller")
	emailController := controller.NewEmailController(emailService, controllerLogger)

	// Initialize gRPC server with logger and interceptors
	serverLogger := logger.With("component", "grpc-server")
	grpcServer := server.NewServer(cfg.GRPCPort, emailController, serverLogger)

	// Start server in goroutine
	go func() {
		if err := grpcServer.Start(); err != nil {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := grpcServer.Shutdown(ctx); err != nil {
		log.Printf("Error during shutdown: %v", err)
	}

	log.Println("Server stopped")
}

func runMigrations(databaseURL string) error {
	m, err := migrate.New(
		"file://migrations",
		databaseURL,
	)
	if err != nil {
		return fmt.Errorf("failed to create migrate instance: %w", err)
	}
	defer m.Close()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Println("Migrations completed successfully")
	return nil
}
