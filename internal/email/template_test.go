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

func TestTemplateEngine_ExtractSubject_WelcomeTrio(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	subject, err := engine.ExtractSubject("welcome_trio", variables, nil)
	require.NoError(t, err)
	assert.Equal(t, "Welcome to Trio!", subject)
}

func TestTemplateEngine_RenderTemplate_WelcomeTrio_Basic(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "John Doe",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_trio", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Trio!", subject)
	assert.Contains(t, html, "Welcome to Trio")
	assert.Contains(t, html, "Hi John Doe")
	assert.Contains(t, html, "You're all set to manage your company's IT assets")
	assert.Contains(t, html, "We've got your back")
}

func TestTemplateEngine_RenderTemplate_WelcomeTrio_WithCustomizations(t *testing.T) {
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
			"Help Center":    "https://help.test.com",
			"Privacy Policy": "https://test.com/privacy",
			"Contact Us":     "https://test.com/contact",
		},
		LogoBase64: "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_trio", variables, customizations)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Trio!", subject)
	assert.Contains(t, html, "Welcome to Trio")
	assert.Contains(t, html, "Hi John Doe")
	// Check that logo is included (base64 data URI)
	assert.Contains(t, html, "data:image/png;base64,")
	// Check that LinkedIn link is included
	assert.Contains(t, html, "https://linkedin.com/company/test")
	// Check that footer links are included
	assert.Contains(t, html, "Help Center")
	assert.Contains(t, html, "Privacy Policy")
	assert.Contains(t, html, "Contact Us")
}

func TestTemplateEngine_RenderTemplate_WelcomeTrio_WithPlaceholderLogo(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Test Company",
		"userName":    "Jane Smith",
	}

	// Customizations without logo (should use placeholder)
	customizations := &models.TemplateCustomizations{
		LinkedInPageURL: "https://linkedin.com/company/test",
		LinkedInEnabled: true,
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_trio", variables, customizations)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Trio!", subject)
	// Should contain placeholder logo (Trio logo SVG)
	assert.Contains(t, html, "data:image/svg+xml;base64,")
	assert.Contains(t, html, "PHN2ZyB3aWR0aD0iNjQiIGhlaWdodD0iMjQiIHZpZXdCb3g9IjAgMCA2NCAyNCIgZmlsbD0ibm9uZSIgeG1sbnM9Imh0dHA6Ly93d3cudzMub3JnLzIwMDAvc3ZnIj4K")
	assert.Contains(t, html, "Welcome to Trio")
	assert.Contains(t, html, "Hi Jane Smith")
}

func TestTemplateEngine_RenderTemplate_WelcomeTrio_WithoutUserName(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Test Company",
		// userName not provided
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_trio", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Trio!", subject)
	assert.Contains(t, html, "Welcome to Trio")
	// Should still work without userName
	assert.Contains(t, html, "You're all set to manage your company's IT assets")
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

func TestTemplateEngine_RenderTemplate_WelcomeTrio_HeaderFooterIncluded(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"companyName": "Trio",
		"userName":    "Test User",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "welcome_trio", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Welcome to Trio!", subject)
	// Check that header structure is included (DOCTYPE, html, head, body)
	assert.Contains(t, html, "<!DOCTYPE html")
	assert.Contains(t, html, "<html")
	assert.Contains(t, html, "<head>")
	assert.Contains(t, html, "<body>")
	// Check that footer structure is included (closing tags)
	assert.Contains(t, html, "</body>")
	assert.Contains(t, html, "</html>")
	// Check that header content is present
	assert.Contains(t, html, "Welcome to Trio")
	// Check that body content mentions Trio
	assert.Contains(t, html, "Welcome to Trio!")
	assert.Contains(t, html, "Trio admin panel")
	assert.Contains(t, html, "sign up for Trio")
	// Check that footer content is present (default links)
	assert.Contains(t, html, "Help Center")
	assert.Contains(t, html, "Privacy Policy")
	assert.Contains(t, html, "Contact Us")
}

func TestTemplateEngine_RenderTemplate_EnrollmentInstructionWindows(t *testing.T) {
	engine := NewTemplateEngine(getTemplateDir())
	err := engine.LoadTemplates()
	require.NoError(t, err)

	companyID := uuid.New()
	variables := map[string]interface{}{
		"name":            "Test Company",
		"companyImage":    "https://example.com/logo.png",
		"link":            "https://example.com/download",
		"organizationUrl": "https://trio.so/organization",
		"enrollCode":      "ABC123XYZ",
		"qrCode":          "https://example.com/qr.png",
	}

	subject, html, _, err := engine.RenderTemplate(companyID, "enrollment_instruction_windows", variables, nil)
	require.NoError(t, err)

	assert.Equal(t, "Enrollment Instruction Windows", subject)
	assert.Contains(t, html, "Enrollment Instruction")
	assert.Contains(t, html, "Test Company")
	assert.Contains(t, html, "Follow these steps to quickly enroll your Windows devices")
	assert.Contains(t, html, "Download the agent")
	assert.Contains(t, html, "Install the Trio agent")
	assert.Contains(t, html, "Choose device ownership")
	assert.Contains(t, html, "Provide information")
	assert.Contains(t, html, "You're all set")
	assert.Contains(t, html, "ABC123XYZ")
	assert.Contains(t, html, "https://trio.so/organization")
}
