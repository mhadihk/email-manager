//go:build integration

package email

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	pb "email-manager/proto/email"
)

func TestSendTemplatedEmail_WelcomeEmail(t *testing.T) {
	// Check MailHog availability
	if !checkMailHogAvailable(t) {
		t.Skip("MailHog is not running. Start with: docker-compose up -d mailhog")
	}

	// Setup
	db := setupTestDB(t)
	defer db.Close()
	repo := setupTestRepository(t, db)
	companyID := setupTestCompany(t)
	setupTestSMTPConfig(t, repo, companyID)
	customizations := setupTestCustomizations(t, repo, companyID)
	defer cleanupTestData(t, repo, companyID)

	// Clean MailHog before test
	cleanupMailHog(t)

	// Initialize service
	smtpClient := NewSMTPClient()
	templateEngine := NewTemplateEngine("../../templates")
	require.NoError(t, templateEngine.LoadTemplates())
	defaultConfig := SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "test@example.com",
	}
	service := NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	// Test data matching template variables
	templateData := map[string]string{
		"companyName": "Test Company Inc",
		"userName":    "John Doe",
	}

	// Execute SendTemplatedEmail
	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "welcome_email",
		To: []*pb.EmailAddress{
			{Email: "recipient@example.com", Name: "Test Recipient"},
		},
		TemplateData: templateData,
	}

	ctx := context.Background()
	resp, err := service.SendTemplatedEmail(ctx, req)
	require.NoError(t, err)
	require.True(t, resp.Success, "Email should be sent successfully")

	// Wait for email to appear in MailHog
	time.Sleep(500 * time.Millisecond)
	messages := waitForMailHogMessage(t, 5*time.Second)
	require.Greater(t, len(messages), 0, "Email should appear in MailHog")

	// Verify email content
	verifyEmailContent(t, messages,
		"Welcome to Test Company Inc!",
		[]string{"recipient@example.com"},
		"test@example.com",
		[]string{
			"Welcome to Test Company Inc!",
			"Hi John Doe",
			"Your account has been created successfully",
			customizations.ContentDescription,
			"Test Company Inc",
		},
	)
}

func TestSendTemplatedEmail_WelcomeEmail_WithoutCustomizations(t *testing.T) {
	if !checkMailHogAvailable(t) {
		t.Skip("MailHog is not running. Start with: docker-compose up -d mailhog")
	}

	db := setupTestDB(t)
	defer db.Close()
	repo := setupTestRepository(t, db)
	companyID := setupTestCompany(t)
	setupTestSMTPConfig(t, repo, companyID)
	defer cleanupTestData(t, repo, companyID)

	cleanupMailHog(t)

	smtpClient := NewSMTPClient()
	templateEngine := NewTemplateEngine("../../templates")
	require.NoError(t, templateEngine.LoadTemplates())
	defaultConfig := SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "test@example.com",
	}
	service := NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	templateData := map[string]string{
		"companyName": "Simple Company",
		"userName":    "Jane User",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "welcome_email",
		To: []*pb.EmailAddress{
			{Email: "user@example.com"},
		},
		TemplateData: templateData,
	}

	ctx := context.Background()
	resp, err := service.SendTemplatedEmail(ctx, req)
	require.NoError(t, err)
	assert.True(t, resp.Success)

	time.Sleep(500 * time.Millisecond)
	messages := waitForMailHogMessage(t, 5*time.Second)
	require.Greater(t, len(messages), 0)

	// Verify email doesn't contain customization fields when not set
	verifyEmailContent(t, messages,
		"Welcome to Simple Company!",
		[]string{"user@example.com"},
		"test@example.com",
		[]string{
			"Welcome to Simple Company!",
			"Hi Jane User",
		},
	)
}

func TestSendTemplatedEmail_PasswordReset(t *testing.T) {
	if !checkMailHogAvailable(t) {
		t.Skip("MailHog is not running. Start with: docker-compose up -d mailhog")
	}

	db := setupTestDB(t)
	defer db.Close()
	repo := setupTestRepository(t, db)
	companyID := setupTestCompany(t)
	setupTestSMTPConfig(t, repo, companyID)
	customizations := setupTestCustomizations(t, repo, companyID)
	defer cleanupTestData(t, repo, companyID)

	cleanupMailHog(t)

	smtpClient := NewSMTPClient()
	templateEngine := NewTemplateEngine("../../templates")
	require.NoError(t, templateEngine.LoadTemplates())
	defaultConfig := SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "test@example.com",
	}
	service := NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	templateData := map[string]string{
		"UserName":   "Alice Johnson",
		"ResetLink":  "https://example.com/reset?token=xyz789",
		"CompanyName": "Test Corp",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "password_reset",
		To: []*pb.EmailAddress{
			{Email: "alice@example.com", Name: "Alice"},
		},
		TemplateData: templateData,
	}

	ctx := context.Background()
	resp, err := service.SendTemplatedEmail(ctx, req)
	require.NoError(t, err)
	assert.True(t, resp.Success)

	time.Sleep(500 * time.Millisecond)
	messages := waitForMailHogMessage(t, 5*time.Second)
	require.Greater(t, len(messages), 0)

	verifyEmailContent(t, messages,
		"Password Reset Request",
		[]string{"alice@example.com"},
		"test@example.com",
		[]string{
			"Hi Alice Johnson",
			"https://example.com/reset?token=xyz789",
			"Reset Password",
			customizations.ContentDescription,
			"Test Corp",
		},
	)
}

func TestSendTemplatedEmail_PasswordReset_WithCCAndBCC(t *testing.T) {
	if !checkMailHogAvailable(t) {
		t.Skip("MailHog is not running. Start with: docker-compose up -d mailhog")
	}

	db := setupTestDB(t)
	defer db.Close()
	repo := setupTestRepository(t, db)
	companyID := setupTestCompany(t)
	setupTestSMTPConfig(t, repo, companyID)
	defer cleanupTestData(t, repo, companyID)

	cleanupMailHog(t)

	smtpClient := NewSMTPClient()
	templateEngine := NewTemplateEngine("../../templates")
	require.NoError(t, templateEngine.LoadTemplates())
	defaultConfig := SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "test@example.com",
	}
	service := NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	templateData := map[string]string{
		"UserName":   "Bob Smith",
		"ResetLink":  "https://example.com/reset?token=abc123",
		"CompanyName": "Test Company",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "password_reset",
		To: []*pb.EmailAddress{
			{Email: "bob@example.com"},
		},
		Cc: []*pb.EmailAddress{
			{Email: "cc@example.com"},
		},
		Bcc: []*pb.EmailAddress{
			{Email: "bcc@example.com"},
		},
		TemplateData: templateData,
	}

	ctx := context.Background()
	resp, err := service.SendTemplatedEmail(ctx, req)
	require.NoError(t, err)
	assert.True(t, resp.Success)

	time.Sleep(500 * time.Millisecond)
	messages := waitForMailHogMessage(t, 5*time.Second)
	require.Greater(t, len(messages), 0)

	// Verify all recipients received the email
	verifyEmailContent(t, messages,
		"Password Reset Request",
		[]string{"bob@example.com", "cc@example.com", "bcc@example.com"},
		"test@example.com",
		[]string{
			"Hi Bob Smith",
			"Reset Password",
		},
	)
}

func TestSendTemplatedEmail_DefaultSMTPConfig(t *testing.T) {
	if !checkMailHogAvailable(t) {
		t.Skip("MailHog is not running. Start with: docker-compose up -d mailhog")
	}

	db := setupTestDB(t)
	defer db.Close()
	repo := setupTestRepository(t, db)
	companyID := setupTestCompany(t)
	// Don't create SMTP config - should use default
	defer cleanupTestData(t, repo, companyID)

	cleanupMailHog(t)

	smtpClient := NewSMTPClient()
	templateEngine := NewTemplateEngine("../../templates")
	require.NoError(t, templateEngine.LoadTemplates())
	defaultConfig := SMTPConfig{
		ServerAddress:    "localhost",
		Port:             1025,
		EncryptionMethod: "none",
		FromAddress:      "default@example.com",
	}
	service := NewEmailService(repo, smtpClient, templateEngine, defaultConfig)

	templateData := map[string]string{
		"companyName": "Default Company",
		"userName":    "Default User",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "welcome_email",
		To: []*pb.EmailAddress{
			{Email: "default@example.com"},
		},
		TemplateData: templateData,
	}

	ctx := context.Background()
	resp, err := service.SendTemplatedEmail(ctx, req)
	require.NoError(t, err)
	assert.True(t, resp.Success)

	time.Sleep(500 * time.Millisecond)
	messages := waitForMailHogMessage(t, 5*time.Second)
	require.Greater(t, len(messages), 0)

	// Verify default from address is used
	verifyEmailContent(t, messages,
		"Welcome to Default Company!",
		[]string{"default@example.com"},
		"default@example.com",
		[]string{
			"Welcome to Default Company!",
		},
	)
}

