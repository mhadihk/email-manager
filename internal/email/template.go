package email

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"email-manager/internal/database/models"
	"github.com/google/uuid"
)

// TemplateEngine handles template loading and rendering
type TemplateEngine interface {
	RenderTemplate(companyID uuid.UUID, templateName string, variables map[string]interface{}, customizations *models.TemplateCustomizations) (string, string, string, error) // Returns subject, html, text, error
	LoadTemplates() error
	ExtractSubject(templateName string, variables map[string]interface{}, customizations *models.TemplateCustomizations) (string, error)
}

type templateEngine struct {
	templates       map[string]*template.Template
	templateContent map[string]string // Store raw template content for subject extraction
	templatesDir    string
	mu              sync.RWMutex
}

// NewTemplateEngine creates a new template engine
func NewTemplateEngine(templatesDir string) TemplateEngine {
	return &templateEngine{
		templates:       make(map[string]*template.Template),
		templateContent: make(map[string]string),
		templatesDir:    templatesDir,
	}
}

// LoadTemplates loads all templates from the templates directory
func (te *templateEngine) LoadTemplates() error {
	te.mu.Lock()
	defer te.mu.Unlock()

	if te.templatesDir == "" {
		te.templatesDir = "templates"
	}

	return filepath.WalkDir(te.templatesDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			return nil
		}

		if filepath.Ext(path) != ".tmpl" {
			return nil
		}

		templateName := filepath.Base(path[:len(path)-5]) // Remove .tmpl extension

		content, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read template %s: %w", path, err)
		}

		// Store raw content for subject extraction
		te.templateContent[templateName] = string(content)

		// Parse template with Go template functions
		tmpl, err := template.New(templateName).Funcs(template.FuncMap{
			"len": func(slice interface{}) int {
				switch v := slice.(type) {
				case []interface{}:
					return len(v)
				case []string:
					return len(v)
				default:
					return 0
				}
			},
			"index": func(slice interface{}, i int) interface{} {
				switch v := slice.(type) {
				case []interface{}:
					if i >= 0 && i < len(v) {
						return v[i]
					}
				case []string:
					if i >= 0 && i < len(v) {
						return v[i]
					}
				}
				return nil
			},
		}).Parse(string(content))

		if err != nil {
			return fmt.Errorf("failed to parse template %s: %w", path, err)
		}

		te.templates[templateName] = tmpl
		return nil
	})
}

// ExtractSubject extracts and renders the subject line from a template
func (te *templateEngine) ExtractSubject(templateName string, variables map[string]interface{}, customizations *models.TemplateCustomizations) (string, error) {
	te.mu.RLock()
	content, exists := te.templateContent[templateName]
	te.mu.RUnlock()

	if !exists {
		return "", fmt.Errorf("template %s not found", templateName)
	}

	// Merge customizations with variables
	data := make(map[string]interface{})

	// Copy variables first
	for k, v := range variables {
		data[k] = v
	}

	// Add customizations if provided
	if customizations != nil {
		if customizations.ContentDescription != "" {
			data["ContentDescription"] = customizations.ContentDescription
		}
		if customizations.LinkedInPageURL != "" && customizations.LinkedInEnabled {
			// Provide both PascalCase and camelCase for template compatibility
			data["LinkedInPageURL"] = customizations.LinkedInPageURL
			data["linkedInPageURL"] = customizations.LinkedInPageURL
		}
		if len(customizations.OtherLinks) > 0 {
			// Provide both PascalCase and camelCase for template compatibility
			data["OtherLinks"] = customizations.OtherLinks
			data["otherLinks"] = customizations.OtherLinks
		}
	}

	// Parse subject line (first line starting with "Subject:")
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Subject:") {
			subjectLine := strings.TrimPrefix(line, "Subject:")
			subjectLine = strings.TrimSpace(subjectLine)

			// Render subject with template variables
			tmpl, err := template.New("subject").Parse(subjectLine)
			if err != nil {
				return "", fmt.Errorf("failed to parse subject template: %w", err)
			}

			var subjectBuf bytes.Buffer
			if err := tmpl.Execute(&subjectBuf, data); err != nil {
				return "", fmt.Errorf("failed to render subject: %w", err)
			}

			return subjectBuf.String(), nil
		}
	}

	// Default subject if not found
	return "Email", nil
}

// RenderTemplate renders a template with company customizations and variables
// Returns: subject, html, text, error
func (te *templateEngine) RenderTemplate(companyID uuid.UUID, templateName string, variables map[string]interface{}, customizations *models.TemplateCustomizations) (string, string, string, error) {
	te.mu.RLock()
	content, contentExists := te.templateContent[templateName]
	te.mu.RUnlock()

	if !contentExists {
		return "", "", "", fmt.Errorf("template %s not found", templateName)
	}

	// Merge customizations with variables
	data := make(map[string]interface{})

	// Copy variables first
	for k, v := range variables {
		data[k] = v
	}

	// Add customizations if provided
	if customizations != nil {
		if customizations.ContentDescription != "" {
			data["ContentDescription"] = customizations.ContentDescription
		}
		if customizations.LinkedInPageURL != "" && customizations.LinkedInEnabled {
			// Provide both PascalCase and camelCase for template compatibility
			data["LinkedInPageURL"] = customizations.LinkedInPageURL
			data["linkedInPageURL"] = customizations.LinkedInPageURL
		}
		if len(customizations.OtherLinks) > 0 {
			// Provide both PascalCase and camelCase for template compatibility
			data["OtherLinks"] = customizations.OtherLinks
			data["otherLinks"] = customizations.OtherLinks
		}
	}

	// Extract subject
	subject, err := te.ExtractSubject(templateName, variables, customizations)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to extract subject: %w", err)
	}

	// Remove subject line from content before rendering body
	lines := strings.Split(content, "\n")
	bodyLines := []string{}
	skipNext := false
	for i, line := range lines {
		if skipNext {
			skipNext = false
			continue
		}
		if strings.HasPrefix(strings.TrimSpace(line), "Subject:") {
			// Skip subject line and next empty line if present
			if i+1 < len(lines) && strings.TrimSpace(lines[i+1]) == "" {
				skipNext = true
			}
			continue
		}
		bodyLines = append(bodyLines, line)
	}
	bodyContent := strings.Join(bodyLines, "\n")

	// Parse body template
	bodyTmpl, err := template.New(templateName).Funcs(template.FuncMap{
		"len": func(slice interface{}) int {
			switch v := slice.(type) {
			case []interface{}:
				return len(v)
			case []string:
				return len(v)
			default:
				return 0
			}
		},
		"index": func(slice interface{}, i int) interface{} {
			switch v := slice.(type) {
			case []interface{}:
				if i >= 0 && i < len(v) {
					return v[i]
				}
			case []string:
				if i >= 0 && i < len(v) {
					return v[i]
				}
			}
			return nil
		},
	}).Parse(bodyContent)

	if err != nil {
		return "", "", "", fmt.Errorf("failed to parse body template: %w", err)
	}

	// Render HTML version
	var htmlBuf bytes.Buffer
	if err := bodyTmpl.Execute(&htmlBuf, data); err != nil {
		return "", "", "", fmt.Errorf("failed to render template: %w", err)
	}

	// For text version, we'll use the same template but could have a separate .txt version
	// For now, we'll use HTML as text (in production, you'd want separate templates)
	textBuf := htmlBuf

	return subject, htmlBuf.String(), textBuf.String(), nil
}
