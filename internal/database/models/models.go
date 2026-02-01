package models

import (
	"github.com/google/uuid"
	"time"
)

type SMTPConfig struct {
	ID               uuid.UUID `db:"id"`
	CompanyID        uuid.UUID `db:"company_id"`
	ServerAddress    string    `db:"server_address"`
	Port             int       `db:"port"`
	EncryptionMethod string    `db:"encryption_method"`
	FromAddress      string    `db:"from_address"`
	Username         string    `db:"username"`
	Password         string    `db:"password"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
}

type TemplateCustomizations struct {
	ID                 uuid.UUID              `db:"id"`
	CompanyID          uuid.UUID              `db:"company_id"`
	ContentDescription string                 `db:"content_description"`
	LinkedInPageURL    string                 `db:"linkedin_page_url"`
	LinkedInEnabled    bool                   `db:"linkedin_enabled"`
	OtherLinks         map[string]interface{} `db:"other_links"`
	LogoBase64         string                 `db:"logo_base64"`
	CreatedAt          time.Time              `db:"created_at"`
	UpdatedAt          time.Time              `db:"updated_at"`
}







