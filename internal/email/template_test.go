package email

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"email-manager/internal/database/models"
	"github.com/google/uuid"
)

// getTemplateDir returns the path to templates directory
// Tests run from internal/email, so we need to go up two levels
func getTemplateDir() string {
	return filepath.Join("..", "..", "templates")
}

func TestTemplateEngine_LoadTemplates(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)
}

func TestTemplateEngine_ExtractSubject_WelcomeEmail(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	subject, err := engine.ExtractSubject("welcome_email", variables, nil)
	require.NoError(t, err)
	assert.Equal(t, "Welcome to Test Company!", subject)
}

func TestTemplateEngine_ExtractSubject_PasswordReset(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	variables := map[string]interface{}{}

	subject, err := engine.ExtractSubject("password_reset", variables, nil)
	require.NoError(t, err)
	assert.Equal(t, "Password Reset Request", subject)
}

func TestTemplateEngine_RenderTemplate_WelcomeEmail_Basic(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_email", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Test Company!", subject)
	assert.Contains(t, html, "Welcome to Test Company!")
	assert.Contains(t, html, "Hi John Doe")
	assert.Contains(t, html, "Your account has been created successfully")
}

func TestTemplateEngine_RenderTemplate_WelcomeEmail_WithCustomizations(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	customizations := &models.TemplateCustomizations{
		ContentDescription: "This is a custom description",
		LinkedInPageURL:    "https://linkedin.com/company/test",
		LinkedInEnabled:    true,
		OtherLinks: map[string]interface{}{
			"help_center": "https://help.test.com",
		},
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_email", variables, customizations)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Test Company!", subject)
	assert.Contains(t, html, "This is a custom description")
	assert.Contains(t, html, "https://linkedin.com/company/test")
	assert.Contains(t, html, "help_center")
}

func TestTemplateEngine_RenderTemplate_PasswordReset_Basic(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"UserName":   "Jane Smith",
		"ResetLink":  "https://example.com/reset?token=abc123",
		"CompanyName": "Test Company",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "password_reset", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Password Reset Request", subject)
	assert.Contains(t, html, "Hi Jane Smith")
	assert.Contains(t, html, "https://example.com/reset?token=abc123")
	assert.Contains(t, html, "Reset Password")
	assert.Contains(t, html, "Test Company")
}

func TestTemplateEngine_RenderTemplate_PasswordReset_WithCustomizations(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"UserName":   "Jane Smith",
		"ResetLink":  "https://example.com/reset?token=abc123",
		"CompanyName": "Test Company",
	}

	customizations := &models.TemplateCustomizations{
		ContentDescription: "Custom password reset message",
		LinkedInPageURL:    "https://linkedin.com/company/test",
		LinkedInEnabled:    true,
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "password_reset", variables, customizations)
	require.NoError(t, err)

	assert.Equal(t, "Password Reset Request", subject)
	assert.Contains(t, html, "Custom password reset message")
	assert.Contains(t, html, "https://linkedin.com/company/test")
}

func TestTemplateEngine_RenderTemplate_MissingTemplate(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{}

	_, _, _, err = engine.RenderTemplate(companyID, "nonexistent_template", variables, nil)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
}

func TestTemplateEngine_RenderTemplate_ConditionalRendering(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()

	// Test without ContentDescription (should not appear)
	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	_, html, _, err := engine.RenderTemplate(companyID, "welcome_email", variables, nil)
	require.NoError(t, err)
	assert.NotContains(t, html, "ContentDescription")

	// Test with ContentDescription (should appear)
	customizations := &models.TemplateCustomizations{
		ContentDescription: "Test description",
	}
	_, html, _, err = engine.RenderTemplate(companyID, "welcome_email", variables, customizations)
	require.NoError(t, err)
	assert.Contains(t, html, "Test description")
}

