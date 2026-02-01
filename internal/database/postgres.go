package database

import (
	"database/sql"
	"encoding/json"
	"log/slog"
	"time"

	"email-manager/internal/database/models"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type postgresRepository struct {
	db     *sqlx.DB
	logger *QueryLogger
}

// NewRepository creates a new PostgreSQL repository instance
func NewRepository(db *sqlx.DB, logger *slog.Logger) Repository {
	queryLogger := NewQueryLogger(db, logger)
	return &postgresRepository{
		db:     db,
		logger: queryLogger,
	}
}

// SMTP Config operations

func (r *postgresRepository) GetSMTPConfig(companyID uuid.UUID) (*models.SMTPConfig, error) {
	var config models.SMTPConfig
	query := `SELECT id, company_id, server_address, port, encryption_method, from_address, username, password, created_at, updated_at 
	          FROM smtp_configs WHERE company_id = $1`

	err := r.logger.Get(&config, query, companyID)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *postgresRepository) CreateSMTPConfig(companyID uuid.UUID, config *models.SMTPConfig) error {
	query := `INSERT INTO smtp_configs (company_id, server_address, port, encryption_method, from_address, username, password, created_at, updated_at)
	          VALUES (:company_id, :server_address, :port, :encryption_method, :from_address, :username, :password, :created_at, :updated_at)`

	config.CompanyID = companyID
	config.CreatedAt = time.Now()
	config.UpdatedAt = time.Now()

	_, err := r.logger.NamedExec(query, config)
	return err
}

func (r *postgresRepository) UpdateSMTPConfig(companyID uuid.UUID, config *models.SMTPConfig) error {
	query := `UPDATE smtp_configs 
	          SET server_address = :server_address, port = :port, encryption_method = :encryption_method, 
	              from_address = :from_address, username = :username, password = :password, updated_at = :updated_at
	          WHERE company_id = :company_id`

	config.CompanyID = companyID
	config.UpdatedAt = time.Now()

	_, err := r.logger.NamedExec(query, config)
	return err
}

func (r *postgresRepository) DeleteSMTPConfig(companyID uuid.UUID) error {
	query := `DELETE FROM smtp_configs WHERE company_id = $1`
	_, err := r.logger.Exec(query, companyID)
	return err
}

// Template Customizations operations

func (r *postgresRepository) GetTemplateCustomizations(companyID uuid.UUID) (*models.TemplateCustomizations, error) {
	var customizations models.TemplateCustomizations
	query := `SELECT id, company_id, content_description, linkedin_page_url, linkedin_enabled, other_links, logo_base64, created_at, updated_at 
	          FROM template_customizations WHERE company_id = $1`

	var otherLinksJSON []byte
	err := r.logger.QueryRow(query, companyID).Scan(
		&customizations.ID,
		&customizations.CompanyID,
		&customizations.ContentDescription,
		&customizations.LinkedInPageURL,
		&customizations.LinkedInEnabled,
		&otherLinksJSON,
		&customizations.LogoBase64,
		&customizations.CreatedAt,
		&customizations.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	if len(otherLinksJSON) > 0 {
		if err := json.Unmarshal(otherLinksJSON, &customizations.OtherLinks); err != nil {
			return nil, err
		}
	} else {
		customizations.OtherLinks = make(map[string]interface{})
	}

	return &customizations, nil
}

func (r *postgresRepository) CreateTemplateCustomizations(companyID uuid.UUID, customizations *models.TemplateCustomizations) error {
	otherLinksJSON, err := json.Marshal(customizations.OtherLinks)
	if err != nil {
		return err
	}

	query := `INSERT INTO template_customizations (company_id, content_description, linkedin_page_url, linkedin_enabled, other_links, logo_base64, created_at, updated_at)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	customizations.CompanyID = companyID
	customizations.CreatedAt = time.Now()
	customizations.UpdatedAt = time.Now()

	_, err = r.logger.Exec(query, companyID, customizations.ContentDescription, customizations.LinkedInPageURL,
		customizations.LinkedInEnabled, otherLinksJSON, customizations.LogoBase64, customizations.CreatedAt, customizations.UpdatedAt)
	return err
}

func (r *postgresRepository) UpdateTemplateCustomizations(companyID uuid.UUID, customizations *models.TemplateCustomizations) error {
	otherLinksJSON, err := json.Marshal(customizations.OtherLinks)
	if err != nil {
		return err
	}

	query := `UPDATE template_customizations 
	          SET content_description = $1, linkedin_page_url = $2, linkedin_enabled = $3, other_links = $4, logo_base64 = $5, updated_at = $6
	          WHERE company_id = $7`

	customizations.CompanyID = companyID
	customizations.UpdatedAt = time.Now()

	_, err = r.logger.Exec(query, customizations.ContentDescription, customizations.LinkedInPageURL,
		customizations.LinkedInEnabled, otherLinksJSON, customizations.LogoBase64, customizations.UpdatedAt, companyID)
	return err
}

func (r *postgresRepository) DeleteTemplateCustomizations(companyID uuid.UUID) error {
	query := `DELETE FROM template_customizations WHERE company_id = $1`
	_, err := r.logger.Exec(query, companyID)
	return err
}
