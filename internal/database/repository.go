package database

import (
	"email-manager/internal/database/models"
	"github.com/google/uuid"
)

// Repository defines the interface for database operations
type Repository interface {
	// SMTP Config operations
	GetSMTPConfig(companyID uuid.UUID) (*models.SMTPConfig, error)
	CreateSMTPConfig(companyID uuid.UUID, config *models.SMTPConfig) error
	UpdateSMTPConfig(companyID uuid.UUID, config *models.SMTPConfig) error
	DeleteSMTPConfig(companyID uuid.UUID) error

	// Template Customizations operations
	GetTemplateCustomizations(companyID uuid.UUID) (*models.TemplateCustomizations, error)
	CreateTemplateCustomizations(companyID uuid.UUID, customizations *models.TemplateCustomizations) error
	UpdateTemplateCustomizations(companyID uuid.UUID, customizations *models.TemplateCustomizations) error
	DeleteTemplateCustomizations(companyID uuid.UUID) error
}







