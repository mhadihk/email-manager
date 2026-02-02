//go:build integration

package email

import (
	"context"
	"testing"
	"time"

	pb "email-manager/proto/email"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestSendTemplatedEmail_VerificationCode(t *testing.T) {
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

	// Test with verification code
	templateData := map[string]string{
		"twilio_code": "123456",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "sign_up_verification_code_otp",
		To: []*pb.EmailAddress{
			{Email: "user@example.com", Name: "Test User"},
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
		"Trio Sign up Verification Code",
		[]string{"user@example.com"},
		"test@example.com",
		[]string{
			"Verification Code",
			"You have requested to sign up for Trio",
			"Please use the code below to verify your email",
			"Your verification code:",
			"123456",
			"If you didn't sign up for Trio, you can ignore this email.",
		},
	)
}

func TestSendTemplatedEmail_TrialPlanActivated(t *testing.T) {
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

	// Test with trial activation link
	templateData := map[string]string{
		"link": "https://trio.so/dashboard?trial=true&token=abc123",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "trial_plan_activated",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "Trial User"},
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
		"Trio Trial Plan Activated",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Trial Plan Activated",
			"Thank you for starting Trio's 21-day free trial",
			"To begin using your trial account, click the button below",
			"Get Started",
			"If the button doesn't work, click on the link below",
			"Click here",
			"https://trio.so/dashboard?trial=true&amp;token=abc123",
			"If you didn't sign up for Trio, you can ignore this email.",
		},
	)
}

func TestSendTemplatedEmail_NewPortalCreated(t *testing.T) {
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

	// Test with portal creation details
	templateData := map[string]string{
		"time":       "2024-01-15 14:30:00 UTC",
		"domainName": "acme-corp.trio.so",
		"region":     "us-east-1",
		"link":       "https://acme-corp.trio.so/dashboard",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "new_portal_created",
		To: []*pb.EmailAddress{
			{Email: "admin@acme.com", Name: "Portal Admin"},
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
		"Trio New Portal Created",
		[]string{"admin@acme.com"},
		"test@example.com",
		[]string{
			"New Portal Created",
			"It looks like you've successfully created a new portal",
			"Trio portal details",
			"Time:",
			"2024-01-15 14:30:00 UTC",
			"Domain name:",
			"acme-corp.trio.so",
			"Region:",
			"us-east-1",
			"Link:",
			"https://acme-corp.trio.so/dashboard",
			"If this was you, no further action is required",
			"If not, we'll help you secure your account",
			"support",
			"If you didn't sign up for Trio, you can ignore this email.",
		},
	)
}

func TestSendTemplatedEmail_EmailVerification(t *testing.T) {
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

	// Test with email verification link
	templateData := map[string]string{
		"userName":  "John Doe",
		"link":      "https://trio.so/verify-email?token=abc123xyz",
		"userEmail": "john.doe@company.com",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "email_verification",
		To: []*pb.EmailAddress{
			{Email: "john.doe@company.com", Name: "John Doe"},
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
		"Email Verification",
		[]string{"john.doe@company.com"},
		"test@example.com",
		[]string{
			"Email Verification",
			"Hello John Doe!",
			"Thank you for choosing Trio to manage your IT assets",
			"To access your account, click the button below",
			"Verify email",
			"If the button isn't working, click the link below",
			"Click here",
			"https://trio.so/verify-email?token=abc123xyz",
			"If you didn't sign up for Trio, you can ignore this email",
			"We sent this email to",
			"john.doe@company.com",
		},
	)
}

func TestSendTemplatedEmail_UsersImportedSuccessfully(t *testing.T) {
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

	// Test with user import details using camelCase
	templateData := map[string]string{
		"image":        "https://example.com/success-image.png",
		"userCount":    "25",
		"platformName": "Active Directory",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "users_imported_successfully",
		To: []*pb.EmailAddress{
			{Email: "admin@company.com", Name: "IT Administrator"},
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
		"Trio Users Imported Successfully",
		[]string{"admin@company.com"},
		"test@example.com",
		[]string{
			"Users Imported Successfully",
			"https://example.com/success-image.png",
			"user(s) have been added to Trio from",
			"25",
			"Active Directory",
			"You now have access to their data in your users list",
		},
	)
}

func TestSendTemplatedEmail_MFAResetRequest(t *testing.T) {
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

	// Test with MFA reset link
	templateData := map[string]string{
		"link": "https://trio.so/reset-mfa?token=xyz789&userId=123",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "mfa_reset_request",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "MFA User"},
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
		"Trio Request for MFA Reset",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Request for MFA Reset",
			"An administrator has requested a reset of Multi-Factor Authentication (MFA) for your account",
			"Click 'Set Up MFA' to log in to your admin portal and follow the instructions",
			"After setup, you'll need to enter your username, password, and a second authentication factor to log in",
			"To reset your MFA, click the button below",
			"Reset MFA",
			"If you can't see the button, click the link to open it in your browser",
			"Click here",
			"https://trio.so/reset-mfa?token=xyz789&amp;userId=123",
		},
	)
}

func TestSendTemplatedEmail_MFAActivation(t *testing.T) {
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

	// Test MFA activation notification - this template has no dynamic variables
	templateData := map[string]string{}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "mfa_activation",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "John Doe"},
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
		"Trio MFA Activation",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"MFA Activation",
			"Your Multi-Factor Authentication (MFA) has been activated for your Trio account",
			"You can reset MFA at any time",
			"Now that MFA is set up, you will need to enter your username, password, and a second authentication factor",
			"Thank you,",
			"Trio Team",
		},
	)
}

func TestSendTemplatedEmail_SignupLink(t *testing.T) {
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

	// Test sign-up link email with camelCase variable
	templateData := map[string]string{
		"link": "https://trio.so/signup?token=abc123xyz&email=user@company.com",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "signup_link",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "New User"},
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
		"Trio Sign-up Link",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Sign-up Link",
			"We're excited to welcome you to Trio!",
			"To register for the Trio panel, please click the link below:",
			"Click here",
			"https://trio.so/signup?token=abc123xyz&amp;email=user@company.com",
			"If you didn't sign up for Trio, you can ignore this email.",
		},
	)
}

func TestSendTemplatedEmail_SigninVerificationCode(t *testing.T) {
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

	// Test sign-in verification code with camelCase variable
	templateData := map[string]string{
		"twilioCode": "789012", // camelCase
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "signin_verification_code",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "User"},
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
		"Trio Sign-in Verification Code",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Sign-in Verification Code",
			"To sign in to your Trio account, use the verification code below:",
			"789012",
			"If you didn't sign up for Trio, you can ignore this email.",
			"If this was you, no action is needed",
			"If not, we'll help secure your account",
			"support",
			"hello@trio.so",
		},
	)
}

func TestSendTemplatedEmail_PasswordChangedSuccessfully(t *testing.T) {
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

	// Test password changed successfully notification with camelCase variable
	templateData := map[string]string{
		"link": "https://trio.so/login",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "password_successfully_changed",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "User"},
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
		"Trio Password Successfully Changed",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Password Successfully Changed",
			"Your password has been changed successfully",
			"Please don't share this email or your password with anyone",
			"Login to Trio",
			"If you can't see the button, click the link to open it in your browser:",
			"Click here",
			"https://trio.so/login",
			"If this was you, no action is needed",
			"If not, we'll help secure your account",
			"support",
			"hello@trio.so",
		},
	)
}

func TestSendTemplatedEmail_PlanExpired(t *testing.T) {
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

	// Test plan expired notification with camelCase variable
	templateData := map[string]string{
		"link": "https://trio.so/billing/upgrade",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "billing_plan_expired",
		To: []*pb.EmailAddress{
			{Email: "billing@company.com", Name: "Billing Contact"},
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
		"Trio Plan Expired",
		[]string{"billing@company.com"},
		"test@example.com",
		[]string{
			"Plan Expired",
			"Your plan has been expired",
			"Without upgrading your plan, you won't be able to access to your account and data",
			"To upgrade your plan, click on the button:",
			"Upgrade Plan",
			"If you can't see the button, click the link to open it in your browser",
			"Click here",
			"https://trio.so/billing/upgrade",
		},
	)
}

func TestSendTemplatedEmail_TrialPlanEndsIn3Days(t *testing.T) {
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

	// Test trial plan ending reminder with camelCase variable
	templateData := map[string]string{
		"link": "https://trio.so/billing/upgrade?trial=ending",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "billing_trial_plan_ends_in_3_days",
		To: []*pb.EmailAddress{
			{Email: "user@company.com", Name: "Trial User"},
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
		"Trio Trial Plan Ends in 3 Days",
		[]string{"user@company.com"},
		"test@example.com",
		[]string{
			"Trial Plan Ends in 3 Days",
			"Your trial ends in 3 days",
			"Upgrade now to avoid losing access to your data",
			"Upgrade Plan",
			"Click here",
			"https://trio.so/billing/upgrade?trial=ending",
		},
	)
}

func TestSendTemplatedEmail_IntegrationExpired(t *testing.T) {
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

	// Test integration expired notification with camelCase variables
	templateData := map[string]string{
		"toolName": "Slack", // camelCase
		"image":    "https://example.com/integration-expired.png",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "integration_expired",
		To: []*pb.EmailAddress{
			{Email: "admin@company.com", Name: "Integration Admin"},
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
		"Trio Integration with Slack Expired",
		[]string{"admin@company.com"},
		"test@example.com",
		[]string{
			"Integration with Slack Expired",
			"https://example.com/integration-expired.png",
			"The integration with",
			"Slack",
			"has expired",
			"Please update your settings to ensure continued functionality",
		},
	)
}

func TestSendTemplatedEmail_SuccessfullyIntegratedWithOkta(t *testing.T) {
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

	// Test successful integration notification - this template has no dynamic variables
	templateData := map[string]string{}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "integration_okta_done",
		To: []*pb.EmailAddress{
			{Email: "admin@company.com", Name: "IT Admin"},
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
		"Trio Successfully Integrated with Okta",
		[]string{"admin@company.com"},
		"test@example.com",
		[]string{
			"Successfully Integrated with Okta",
			"Now your users can automatically log in to Trio using the Okta platform",
		},
	)
}

func TestSendTemplatedEmail_SuccessfullyIntegratedWithVanta(t *testing.T) {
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

	// Test successful Vanta integration notification - this template has no dynamic variables
	templateData := map[string]string{}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "integration_vanta_done",
		To: []*pb.EmailAddress{
			{Email: "security@company.com", Name: "Security Team"},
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
		"Trio Successfully Integrated with Vanta",
		[]string{"security@company.com"},
		"test@example.com",
		[]string{
			"Successfully Integrated with Vanta",
			"Vanta is a security and compliance platform that helps businesses manage risk and prove security",
		},
	)
}

func TestSendTemplatedEmail_NewDeviceEnrolled(t *testing.T) {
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
		"deviceName":   "iPhone 15 Pro",
		"serialNumber": "ABC123XYZ789",
		"ownership":    "Company Owned",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "device_enrolled",
		To: []*pb.EmailAddress{
			{Email: "admin@example.com", Name: "Admin User"},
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
		"New Device Enrolled",
		[]string{"admin@example.com"},
		"test@example.com",
		[]string{
			"You have successfully enrolled 1 new device(s) into your inventory.",
			"Device Name:",
			"iPhone 15 Pro",
			"Serial Number:",
			"ABC123XYZ789",
			"Ownership:",
			"Company Owned",
		},
	)
}

func TestSendTemplatedEmail_BillingPlanRenewal(t *testing.T) {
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
		"link": "https://example.com/invoices/inv_12345.pdf",
	}

	req := &pb.SendTemplatedEmailRequest{
		CompanyId:    companyID.String(),
		TemplateName: "billing_plan_renewal",
		To: []*pb.EmailAddress{
			{Email: "billing@example.com", Name: "Billing Manager"},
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
		"Trio Billing Plan Renewal",
		[]string{"billing@example.com"},
		"test@example.com",
		[]string{
			"Thank you for renewing your plan!",
			"You now have full access to all your data and configurations.",
			"Invoice PDF",
		},
	)
}
