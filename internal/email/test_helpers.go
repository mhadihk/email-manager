//go:build integration

package email

import (
	"log/slog"
	"os"
	"testing"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"email-manager/internal/database"
	"email-manager/internal/database/models"
	"github.com/google/uuid"
)

const (
	testDatabaseURL = "postgres://email_user:email_password@localhost:5432/email_manager?sslmode=disable"
	mailhogAPIURL   = "http://localhost:8025"
)

// setupTestDB creates a test database connection
func setupTestDB(t *testing.T) *sqlx.DB {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		dbURL = testDatabaseURL
	}

	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	return db
}

// setupTestRepository creates a test repository with a logger
func setupTestRepository(t *testing.T, db *sqlx.DB) database.Repository {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelError, // Only log errors in tests
	}))
	return database.NewRepository(db, logger)
}

// setupTestCompany creates a test company ID (we don't have a companies table, so just use a UUID)
func setupTestCompany(t *testing.T) uuid.UUID {
	return uuid.New()
}

// setupTestSMTPConfig creates an SMTP config pointing to MailHog
func setupTestSMTPConfig(t *testing.T, repo database.Repository, companyID uuid.UUID) {
	config := &models.SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "test@example.com",
		Username:         "",
		Password:         "",
	}

	err := repo.CreateSMTPConfig(companyID, config)
	if err != nil {
		t.Fatalf("Failed to create test SMTP config: %v", err)
	}
}

// setupTestCustomizations creates test template customizations
func setupTestCustomizations(t *testing.T, repo database.Repository, companyID uuid.UUID) *models.TemplateCustomizations {
	customizations := &models.TemplateCustomizations{
		ContentDescription: "This is a test content description for email templates.",
		LinkedInPageURL:    "https://www.linkedin.com/company/test-company",
		LinkedInEnabled:     true,
		OtherLinks: map[string]interface{}{
			"help_center":    "https://help.test.com",
			"privacy_policy": "https://test.com/privacy",
			"contact_us":     "https://test.com/contact",
		},
	}

	err := repo.CreateTemplateCustomizations(companyID, customizations)
	if err != nil {
		t.Fatalf("Failed to create test customizations: %v", err)
	}

	return customizations
}

// cleanupTestData cleans up test data from database
func cleanupTestData(t *testing.T, repo database.Repository, companyID uuid.UUID) {
	_ = repo.DeleteSMTPConfig(companyID)
	_ = repo.DeleteTemplateCustomizations(companyID)
}


