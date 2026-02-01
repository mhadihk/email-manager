package controller

import (
	"context"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"

	"email-manager/internal/middleware"
	pb "email-manager/proto/email"
	"github.com/google/uuid"
)

// EmailController wraps the email service with request validation
type EmailController struct {
	pb.UnimplementedEmailServiceServer
	service pb.EmailServiceServer
	logger  *slog.Logger
}

// NewEmailController creates a new email controller
func NewEmailController(service pb.EmailServiceServer, logger *slog.Logger) pb.EmailServiceServer {
	return &EmailController{
		service: service,
		logger:  logger,
	}
}

// SendEmail validates and processes SendEmail request
func (c *EmailController) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	if err := c.validateSendEmailRequest(req); err != nil {
		c.logger.Warn("SendEmail validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.SendEmailResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.SendEmail(ctx, req)
}

// SendBulkEmail validates and processes SendBulkEmail request
func (c *EmailController) SendBulkEmail(ctx context.Context, req *pb.SendBulkEmailRequest) (*pb.SendBulkEmailResponse, error) {
	if err := c.validateSendBulkEmailRequest(req); err != nil {
		c.logger.Warn("SendBulkEmail validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.SendBulkEmailResponse{
			Total:      0,
			Successful: 0,
			Failed:     0,
		}, nil
	}

	return c.service.SendBulkEmail(ctx, req)
}

// SendTemplatedEmail validates and processes SendTemplatedEmail request
func (c *EmailController) SendTemplatedEmail(ctx context.Context, req *pb.SendTemplatedEmailRequest) (*pb.SendTemplatedEmailResponse, error) {
	if err := c.validateSendTemplatedEmailRequest(req); err != nil {
		c.logger.Warn("SendTemplatedEmail validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.SendTemplatedEmailResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.SendTemplatedEmail(ctx, req)
}

// GetSMTPConfig validates and processes GetSMTPConfig request
func (c *EmailController) GetSMTPConfig(ctx context.Context, req *pb.GetSMTPConfigRequest) (*pb.GetSMTPConfigResponse, error) {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		c.logger.Warn("GetSMTPConfig validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.GetSMTPConfigResponse{Exists: false}, nil
	}

	return c.service.GetSMTPConfig(ctx, req)
}

// UpdateSMTPConfig validates and processes UpdateSMTPConfig request
func (c *EmailController) UpdateSMTPConfig(ctx context.Context, req *pb.UpdateSMTPConfigRequest) (*pb.UpdateSMTPConfigResponse, error) {
	if err := c.validateUpdateSMTPConfigRequest(req); err != nil {
		c.logger.Warn("UpdateSMTPConfig validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.UpdateSMTPConfigResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.UpdateSMTPConfig(ctx, req)
}

// DeleteSMTPConfig validates and processes DeleteSMTPConfig request
func (c *EmailController) DeleteSMTPConfig(ctx context.Context, req *pb.DeleteSMTPConfigRequest) (*pb.DeleteSMTPConfigResponse, error) {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		c.logger.Warn("DeleteSMTPConfig validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.DeleteSMTPConfigResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.DeleteSMTPConfig(ctx, req)
}

// GetTemplateCustomizations validates and processes GetTemplateCustomizations request
func (c *EmailController) GetTemplateCustomizations(ctx context.Context, req *pb.GetTemplateCustomizationsRequest) (*pb.GetTemplateCustomizationsResponse, error) {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		c.logger.Warn("GetTemplateCustomizations validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.GetTemplateCustomizationsResponse{Exists: false}, nil
	}

	return c.service.GetTemplateCustomizations(ctx, req)
}

// UpdateTemplateCustomizations validates and processes UpdateTemplateCustomizations request
func (c *EmailController) UpdateTemplateCustomizations(ctx context.Context, req *pb.UpdateTemplateCustomizationsRequest) (*pb.UpdateTemplateCustomizationsResponse, error) {
	if err := c.validateUpdateTemplateCustomizationsRequest(req); err != nil {
		c.logger.Warn("UpdateTemplateCustomizations validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.UpdateTemplateCustomizationsResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.UpdateTemplateCustomizations(ctx, req)
}

// DeleteTemplateCustomizations validates and processes DeleteTemplateCustomizations request
func (c *EmailController) DeleteTemplateCustomizations(ctx context.Context, req *pb.DeleteTemplateCustomizationsRequest) (*pb.DeleteTemplateCustomizationsResponse, error) {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		c.logger.Warn("DeleteTemplateCustomizations validation failed", "error", err.Error(), "company_id", req.CompanyId)
		return &pb.DeleteTemplateCustomizationsResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	return c.service.DeleteTemplateCustomizations(ctx, req)
}

// Validation methods

func (c *EmailController) validateCompanyID(companyID string) error {
	if companyID == "" {
		return middleware.NewValidationError("company_id", "company_id is required")
	}

	if _, err := uuid.Parse(companyID); err != nil {
		return middleware.NewValidationError("company_id", "company_id must be a valid UUID")
	}

	return nil
}

func (c *EmailController) validateEmailAddress(email string) error {
	if email == "" {
		return middleware.NewValidationError("email", "email address is required")
	}

	if _, err := mail.ParseAddress(email); err != nil {
		return middleware.NewValidationError("email", "invalid email address format")
	}

	return nil
}

func (c *EmailController) validateEmailAddresses(addresses []*pb.EmailAddress, fieldName string) error {
	if len(addresses) == 0 {
		return middleware.NewValidationError(fieldName, "at least one email address is required")
	}

	for i, addr := range addresses {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return middleware.NewValidationError(fieldName, err.Error())
		}
		// Sanitize email address
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
		if addr.Name != "" {
			addr.Name = strings.TrimSpace(addr.Name)
		}
		// Prevent duplicate emails
		for j := i + 1; j < len(addresses); j++ {
			if addresses[j].Email == addr.Email {
				return middleware.NewValidationError(fieldName, "duplicate email address: "+addr.Email)
			}
		}
	}

	return nil
}

func (c *EmailController) validateSendEmailRequest(req *pb.SendEmailRequest) error {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		return err
	}

	if req.From == nil {
		return middleware.NewValidationError("from", "from address is required")
	}

	if err := c.validateEmailAddress(req.From.Email); err != nil {
		return err
	}
	req.From.Email = strings.TrimSpace(strings.ToLower(req.From.Email))

	if err := c.validateEmailAddresses(req.To, "to"); err != nil {
		return err
	}

	// Validate CC and BCC if provided
	for _, addr := range req.Cc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	for _, addr := range req.Bcc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	if strings.TrimSpace(req.Subject) == "" {
		return middleware.NewValidationError("subject", "subject is required")
	}
	req.Subject = strings.TrimSpace(req.Subject)

	if strings.TrimSpace(req.BodyHtml) == "" && strings.TrimSpace(req.BodyText) == "" {
		return middleware.NewValidationError("body", "either body_html or body_text is required")
	}

	// Validate attachments
	for _, att := range req.Attachments {
		if strings.TrimSpace(att.Filename) == "" {
			return middleware.NewValidationError("attachment", "attachment filename is required")
		}
		if len(att.Content) == 0 {
			return middleware.NewValidationError("attachment", "attachment content is required")
		}
		if strings.TrimSpace(att.ContentType) == "" {
			return middleware.NewValidationError("attachment", "attachment content_type is required")
		}
	}

	return nil
}

func (c *EmailController) validateSendBulkEmailRequest(req *pb.SendBulkEmailRequest) error {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		return err
	}

	if req.From == nil {
		return middleware.NewValidationError("from", "from address is required")
	}

	if err := c.validateEmailAddress(req.From.Email); err != nil {
		return err
	}
	req.From.Email = strings.TrimSpace(strings.ToLower(req.From.Email))

	if err := c.validateEmailAddresses(req.To, "to"); err != nil {
		return err
	}

	// Validate CC and BCC if provided
	for _, addr := range req.Cc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	for _, addr := range req.Bcc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	if strings.TrimSpace(req.Subject) == "" {
		return middleware.NewValidationError("subject", "subject is required")
	}
	req.Subject = strings.TrimSpace(req.Subject)

	if strings.TrimSpace(req.BodyHtml) == "" && strings.TrimSpace(req.BodyText) == "" {
		return middleware.NewValidationError("body", "either body_html or body_text is required")
	}

	// Validate attachments
	for _, att := range req.Attachments {
		if strings.TrimSpace(att.Filename) == "" {
			return middleware.NewValidationError("attachment", "attachment filename is required")
		}
		if len(att.Content) == 0 {
			return middleware.NewValidationError("attachment", "attachment content is required")
		}
		if strings.TrimSpace(att.ContentType) == "" {
			return middleware.NewValidationError("attachment", "attachment content_type is required")
		}
	}

	return nil
}

func (c *EmailController) validateSendTemplatedEmailRequest(req *pb.SendTemplatedEmailRequest) error {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		return err
	}

	if strings.TrimSpace(req.TemplateName) == "" {
		return middleware.NewValidationError("template_name", "template_name is required")
	}
	req.TemplateName = strings.TrimSpace(req.TemplateName)

	// Validate template name format (alphanumeric, dash, underscore)
	templateNameRegex := regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)
	if !templateNameRegex.MatchString(req.TemplateName) {
		return middleware.NewValidationError("template_name", "template_name must contain only alphanumeric characters, dashes, and underscores")
	}

	if err := c.validateEmailAddresses(req.To, "to"); err != nil {
		return err
	}

	// Validate CC and BCC if provided
	for _, addr := range req.Cc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	for _, addr := range req.Bcc {
		if err := c.validateEmailAddress(addr.Email); err != nil {
			return err
		}
		addr.Email = strings.TrimSpace(strings.ToLower(addr.Email))
	}

	return nil
}

func (c *EmailController) validateUpdateSMTPConfigRequest(req *pb.UpdateSMTPConfigRequest) error {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		return err
	}

	if req.Config == nil {
		return middleware.NewValidationError("config", "config is required")
	}

	if strings.TrimSpace(req.Config.ServerAddress) == "" {
		return middleware.NewValidationError("server_address", "server_address is required")
	}

	if req.Config.Port <= 0 || req.Config.Port > 65535 {
		return middleware.NewValidationError("port", "port must be between 1 and 65535")
	}

	validEncryptionMethods := map[string]bool{
		"none":     true,
		"starttls": true,
		"ssl_tls":  true,
	}
	if !validEncryptionMethods[req.Config.EncryptionMethod] {
		return middleware.NewValidationError("encryption_method", "encryption_method must be one of: none, starttls, ssl_tls")
	}

	if strings.TrimSpace(req.Config.FromAddress) == "" {
		return middleware.NewValidationError("from_address", "from_address is required")
	}

	if err := c.validateEmailAddress(req.Config.FromAddress); err != nil {
		return err
	}
	req.Config.FromAddress = strings.TrimSpace(strings.ToLower(req.Config.FromAddress))

	if strings.TrimSpace(req.Config.Username) == "" {
		return middleware.NewValidationError("username", "username is required")
	}

	if strings.TrimSpace(req.Config.Password) == "" {
		return middleware.NewValidationError("password", "password is required")
	}

	return nil
}

func (c *EmailController) validateUpdateTemplateCustomizationsRequest(req *pb.UpdateTemplateCustomizationsRequest) error {
	if err := c.validateCompanyID(req.CompanyId); err != nil {
		return err
	}

	if req.Customizations == nil {
		return middleware.NewValidationError("customizations", "customizations is required")
	}

	// Validate LinkedIn URL if enabled
	if req.Customizations.LinkedinEnabled {
		if strings.TrimSpace(req.Customizations.LinkedinPageUrl) == "" {
			return middleware.NewValidationError("linkedin_page_url", "linkedin_page_url is required when linkedin_enabled is true")
		}
		// Basic URL validation
		if !strings.HasPrefix(req.Customizations.LinkedinPageUrl, "http://") &&
			!strings.HasPrefix(req.Customizations.LinkedinPageUrl, "https://") {
			return middleware.NewValidationError("linkedin_page_url", "linkedin_page_url must be a valid URL")
		}
	}

	return nil
}








