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
	setupTestCustomizations(t, repo, companyID)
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
		TemplateName: "welcome_trio",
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
		"Welcome to Trio!",
		[]string{"recipient@example.com"},
		"test@example.com",
		[]string{
			"Welcome to Trio",
			"Hi John Doe",
			"You're all set to manage your company's IT assets",
			"We've got your back",
			"Trio",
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
		TemplateName: "welcome_trio",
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
		"Welcome to Trio!",
		[]string{"user@example.com"},
		"test@example.com",
		[]string{
			"Welcome to Trio",
			"Hi Jane User",
			"You're all set to manage your company's IT assets",
		},
	)
}

func TestSendTemplatedEmail_WelcomeTrio_WithCCAndBCC(t *testing.T) {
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
		"companyName": "Test Company",
		"userName":    "Bob Smith",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "welcome_trio",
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
		"Welcome to Trio!",
		[]string{"bob@example.com", "cc@example.com", "bcc@example.com"},
		"test@example.com",
		[]string{
			"Welcome to Trio",
			"Hi Bob Smith",
			"You're all set to manage your company's IT assets",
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
		TemplateName: "welcome_trio",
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
		"Welcome to Trio!",
		[]string{"default@example.com"},
		"default@example.com",
		[]string{
			"Welcome to Trio",
			"You're all set to manage your company's IT assets",
		},
	)
}

func TestSendTemplatedEmail_EnrollmentInstructionWindows(t *testing.T) {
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

	// Test data matching enrollment_instruction_windows template variables
	templateData := map[string]string{
		"name":            "Acme Corporation",
		"companyImage":    "https://example.com/logo.png",
		"link":            "https://example.com/download/agent.exe",
		"organizationUrl": "https://trio.so/organization/acme",
		"enrollCode":      "ENROLL-12345-XYZ",
		"qrCode":          "https://example.com/qr.png",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "enrollment_instruction_windows",
		To: []*pb.EmailAddress{
			{Email: "admin@acme.com", Name: "Admin User"},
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
		"Enrollment Instruction Windows",
		[]string{"admin@acme.com"},
		"test@example.com",
		[]string{
			"Enrollment Instruction",
			"Acme Corporation",
			"Follow these steps to quickly enroll your Windows devices",
			"Download the agent",
			"Install the Trio agent",
			"Choose device ownership",
			"Provide information",
			"You're all set",
			"ENROLL-12345-XYZ",
			"https://trio.so/organization/acme",
		},
	)
}

func TestSendTemplatedEmail_OutOfComplianceDevices(t *testing.T) {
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

	// Test case 1: When count is 0
	t.Run("ZeroDevices", func(t *testing.T) {
		templateData := map[string]string{
			"count":   "0",
			"devices": "[]", // Empty JSON array as string
		}

		req := &pb.SendTemplatedEmailRequest{
			CompanyId:    companyID.String(),
			TemplateName: "out_of_compliance_devices",
			To: []*pb.EmailAddress{
				{Email: "admin@acme.com", Name: "Admin User"},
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
			"Out-of-Compliance Devices",
			[]string{"admin@acme.com"},
			"test@example.com",
			[]string{
				"Out-of-Compliance Devices",
				"There is no device",
			},
		)
	})

	cleanupMailHog(t)

	// Test case 2: When count > 4
	t.Run("MoreThanFourDevices", func(t *testing.T) {
		templateData := map[string]string{
			"count":   "5",
			"devices": "[]", // Empty JSON array as string
		}

		req := &pb.SendTemplatedEmailRequest{
			CompanyId:    companyID.String(),
			TemplateName: "out_of_compliance_devices",
			To: []*pb.EmailAddress{
				{Email: "it-admin@acme.com", Name: "IT Admin"},
			},
			TemplateData: templateData,
		}

		ctx := context.Background()
		resp, err := service.SendTemplatedEmail(ctx, req)
		require.NoError(t, err)
		require.True(t, resp.Success, "Email should be sent successfully")

		time.Sleep(500 * time.Millisecond)
		messages := waitForMailHogMessage(t, 5*time.Second)
		require.Greater(t, len(messages), 0, "Email should appear in MailHog")

		verifyEmailContent(t, messages,
			"Out-of-Compliance Devices",
			[]string{"it-admin@acme.com"},
			"test@example.com",
			[]string{
				"Out-of-Compliance Devices",
				"You have 5 out-of-compliance device(s) in your inventory",
				"Open Trio panel, go to",
				"Devices &gt; Inventory",
			},
		)
	})

	cleanupMailHog(t)

	// Test case 3: When count <= 4 with device details
	t.Run("FourOrLessDevicesWithDetails", func(t *testing.T) {
		// Create JSON string for devices array
		devicesJSON := `[
			{
				"name": "Employee Laptop - John Doe",
				"serialNumber": "SN123456789", 
				"ownershipType": "Corporate"
			},
			{
				"name": "Meeting Room PC",
				"serialNumber": "SN987654321",
				"ownershipType": "Shared"
			},
			{
				"name": "Developer Workstation",
				"serialNumber": "SN567891234",
				"ownershipType": "Corporate"
			}
		]`

		templateData := map[string]string{
			"count":   "3",
			"devices": devicesJSON,
		}

		req := &pb.SendTemplatedEmailRequest{
			CompanyId:    companyID.String(),
			TemplateName: "out_of_compliance_devices",
			To: []*pb.EmailAddress{
				{Email: "compliance@acme.com", Name: "Compliance Officer"},
			},
			TemplateData: templateData,
		}

		ctx := context.Background()
		resp, err := service.SendTemplatedEmail(ctx, req)
		require.NoError(t, err)
		require.True(t, resp.Success, "Email should be sent successfully")

		time.Sleep(500 * time.Millisecond)
		messages := waitForMailHogMessage(t, 5*time.Second)
		require.Greater(t, len(messages), 0, "Email should appear in MailHog")

		verifyEmailContent(t, messages,
			"Out-of-Compliance Devices",
			[]string{"compliance@acme.com"},
			"test@example.com",
			[]string{
				"Out-of-Compliance Devices",
				"You have 3 out-of-compliance device(s) in your inventory",
				"Details",
				"Employee Laptop - John Doe",
				"SN123456789",
				"Corporate",
				"Meeting Room PC",
				"SN987654321",
				"Shared",
				"Developer Workstation",
				"SN567891234",
				"Corporate",
			},
		)
	})
}