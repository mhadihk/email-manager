package email

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"email-manager/internal/database"
	"email-manager/internal/database/models"
	pb "email-manager/proto/email"
	"github.com/google/uuid"
)

// EmailService implements the gRPC EmailServiceServer interface

type emailService struct {
	pb.UnimplementedEmailServiceServer
	repo           database.Repository
	smtpClient     SMTPClient
	templateEngine TemplateEngine
	defaultConfig  SMTPConfig
}

// NewEmailService creates a new email service with dependency injection
func NewEmailService(repo database.Repository, smtpClient SMTPClient, templateEngine TemplateEngine, defaultConfig SMTPConfig) pb.EmailServiceServer {
	return &emailService{
		repo:           repo,
		smtpClient:     smtpClient,
		templateEngine: templateEngine,
		defaultConfig:  defaultConfig,
	}
}

func (s *emailService) getSMTPConfigForCompany(companyID uuid.UUID) (*SMTPConfig, error) {
	dbConfig, err := s.repo.GetSMTPConfig(companyID)
	if err != nil {
		return nil, err
	}

	if dbConfig != nil {
		return &SMTPConfig{
			ServerAddress:    dbConfig.ServerAddress,
			Port:             dbConfig.Port,
			EncryptionMethod: dbConfig.EncryptionMethod,
			FromAddress:      dbConfig.FromAddress,
			Username:         dbConfig.Username,
			Password:         dbConfig.Password,
		}, nil
	}

	// Fall back to default config
	return &s.defaultConfig, nil
}

func (s *emailService) SendEmail(ctx context.Context, req *pb.SendEmailRequest) (*pb.SendEmailResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.SendEmailResponse{Success: false, Error: "invalid company_id"}, nil
	}

	config, err := s.getSMTPConfigForCompany(companyID)
	if err != nil {
		return &pb.SendEmailResponse{Success: false, Error: err.Error()}, nil
	}

	to := make([]string, len(req.To))
	for i, addr := range req.To {
		to[i] = addr.Email
	}

	cc := make([]string, len(req.Cc))
	for i, addr := range req.Cc {
		cc[i] = addr.Email
	}

	bcc := make([]string, len(req.Bcc))
	for i, addr := range req.Bcc {
		bcc[i] = addr.Email
	}

	attachments := make([]Attachment, len(req.Attachments))
	for i, att := range req.Attachments {
		attachments[i] = Attachment{
			Filename:    att.Filename,
			Content:     att.Content,
			ContentType: att.ContentType,
		}
	}

	err = s.smtpClient.SendEmail(config, req.From.Email, to, cc, bcc, req.Subject, req.BodyHtml, req.BodyText, attachments)
	if err != nil {
		return &pb.SendEmailResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.SendEmailResponse{Success: true, MessageId: uuid.New().String()}, nil
}

func (s *emailService) SendBulkEmail(ctx context.Context, req *pb.SendBulkEmailRequest) (*pb.SendBulkEmailResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.SendBulkEmailResponse{Total: 0, Successful: 0, Failed: 0}, nil
	}

	config, err := s.getSMTPConfigForCompany(companyID)
	if err != nil {
		return &pb.SendBulkEmailResponse{Total: 0, Successful: 0, Failed: 0}, nil
	}

	to := make([]string, len(req.To))
	for i, addr := range req.To {
		to[i] = addr.Email
	}

	cc := make([]string, len(req.Cc))
	for i, addr := range req.Cc {
		cc[i] = addr.Email
	}

	bcc := make([]string, len(req.Bcc))
	for i, addr := range req.Bcc {
		bcc[i] = addr.Email
	}

	attachments := make([]Attachment, len(req.Attachments))
	for i, att := range req.Attachments {
		attachments[i] = Attachment{
			Filename:    att.Filename,
			Content:     att.Content,
			ContentType: att.ContentType,
		}
	}

	results := make([]*pb.BulkEmailResult, 0, len(to))
	successful := 0
	failed := 0

	for _, addr := range to {
		err := s.smtpClient.SendEmail(config, req.From.Email, []string{addr}, cc, bcc, req.Subject, req.BodyHtml, req.BodyText, attachments)
		if err != nil {
			results = append(results, &pb.BulkEmailResult{
				Email:   addr,
				Success: false,
				Error:   err.Error(),
			})
			failed++
		} else {
			results = append(results, &pb.BulkEmailResult{
				Email:     addr,
				Success:   true,
				MessageId: uuid.New().String(),
			})
			successful++
		}
	}

	return &pb.SendBulkEmailResponse{
		Total:      int32(len(to)),
		Successful: int32(successful),
		Failed:     int32(failed),
		Results:    results,
	}, nil
}

func (s *emailService) SendTemplatedEmail(ctx context.Context, req *pb.SendTemplatedEmailRequest) (*pb.SendTemplatedEmailResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.SendTemplatedEmailResponse{Success: false, Error: "invalid company_id"}, nil
	}

	// Get SMTP config first to get from_address
	config, err := s.getSMTPConfigForCompany(companyID)
	if err != nil {
		fmt.Printf("%s", err.Error())
		return &pb.SendTemplatedEmailResponse{Success: false, Error: err.Error()}, nil
	}

	// Get template customizations
	customizations, err := s.repo.GetTemplateCustomizations(companyID)
	if err != nil {
		return &pb.SendTemplatedEmailResponse{Success: false, Error: err.Error()}, nil
	}

	// Convert template_data map
	templateData := make(map[string]interface{})
	for k, v := range req.TemplateData {
		// Special handling for out_of_compliance_devices template
		if req.TemplateName == "out_of_compliance_devices" {
			if k == "count" {
				// Parse count as integer
				if count, err := strconv.Atoi(v); err == nil {
					templateData[k] = count
				} else {
					templateData[k] = v // Fallback to string if parsing fails
				}
			} else if k == "devices" {
				// Parse devices JSON string into array
				var devices []map[string]interface{}
				if err := json.Unmarshal([]byte(v), &devices); err == nil {
					templateData[k] = devices
				} else {
					// If parsing fails, try empty array
					templateData[k] = []map[string]interface{}{}
				}
			} else {
				templateData[k] = v
			}
		} else {
			templateData[k] = v
		}
	}
	fmt.Printf("%v", templateData);

	// Render template (returns subject, html, text)
	subject, bodyHTML, bodyText, err := s.templateEngine.RenderTemplate(companyID, req.TemplateName, templateData, customizations)
	if err != nil {
		return &pb.SendTemplatedEmailResponse{Success: false, Error: err.Error()}, nil
	}

	// Get from_address from SMTP config
	fromAddress := config.FromAddress
	if fromAddress == "" {
		// Fallback to default config
		fromAddress = s.defaultConfig.FromAddress
		if fromAddress == "" {
			fromAddress = "noreply@example.com" // Final fallback
		}
	}

	to := make([]string, len(req.To))
	for i, addr := range req.To {
		to[i] = addr.Email
	}

	cc := make([]string, len(req.Cc))
	for i, addr := range req.Cc {
		cc[i] = addr.Email
	}

	bcc := make([]string, len(req.Bcc))
	for i, addr := range req.Bcc {
		bcc[i] = addr.Email
	}

	// No attachments in simplified API
	attachments := []Attachment{}

	err = s.smtpClient.SendEmail(config, fromAddress, to, cc, bcc, subject, bodyHTML, bodyText, attachments)
	if err != nil {
		fmt.Printf("%s", err.Error())
		return &pb.SendTemplatedEmailResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.SendTemplatedEmailResponse{Success: true, MessageId: uuid.New().String()}, nil
}

func (s *emailService) GetSMTPConfig(ctx context.Context, req *pb.GetSMTPConfigRequest) (*pb.GetSMTPConfigResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.GetSMTPConfigResponse{Exists: false}, nil
	}

	dbConfig, err := s.repo.GetSMTPConfig(companyID)
	if err != nil {
		return &pb.GetSMTPConfigResponse{Exists: false}, nil
	}

	if dbConfig == nil {
		return &pb.GetSMTPConfigResponse{Exists: false}, nil
	}

	return &pb.GetSMTPConfigResponse{
		Exists: true,
		Config: &pb.SMTPConfig{
			ServerAddress:    dbConfig.ServerAddress,
			Port:             int32(dbConfig.Port),
			EncryptionMethod: dbConfig.EncryptionMethod,
			FromAddress:      dbConfig.FromAddress,
			Username:         dbConfig.Username,
			Password:         dbConfig.Password,
		},
	}, nil
}

func (s *emailService) UpdateSMTPConfig(ctx context.Context, req *pb.UpdateSMTPConfigRequest) (*pb.UpdateSMTPConfigResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.UpdateSMTPConfigResponse{Success: false, Error: "invalid company_id"}, nil
	}

	dbConfig := &models.SMTPConfig{
		ServerAddress:    req.Config.ServerAddress,
		Port:             int(req.Config.Port),
		EncryptionMethod: req.Config.EncryptionMethod,
		FromAddress:      req.Config.FromAddress,
		Username:         req.Config.Username,
		Password:         req.Config.Password,
	}

	// Check if exists
	existing, err := s.repo.GetSMTPConfig(companyID)
	if err != nil {
		return &pb.UpdateSMTPConfigResponse{Success: false, Error: err.Error()}, nil
	}

	if existing == nil {
		err = s.repo.CreateSMTPConfig(companyID, dbConfig)
	} else {
		err = s.repo.UpdateSMTPConfig(companyID, dbConfig)
	}

	if err != nil {
		return &pb.UpdateSMTPConfigResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.UpdateSMTPConfigResponse{Success: true}, nil
}

func (s *emailService) DeleteSMTPConfig(ctx context.Context, req *pb.DeleteSMTPConfigRequest) (*pb.DeleteSMTPConfigResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.DeleteSMTPConfigResponse{Success: false, Error: "invalid company_id"}, nil
	}

	err = s.repo.DeleteSMTPConfig(companyID)
	if err != nil {
		return &pb.DeleteSMTPConfigResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.DeleteSMTPConfigResponse{Success: true}, nil
}

func (s *emailService) GetTemplateCustomizations(ctx context.Context, req *pb.GetTemplateCustomizationsRequest) (*pb.GetTemplateCustomizationsResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.GetTemplateCustomizationsResponse{Exists: false}, nil
	}

	customizations, err := s.repo.GetTemplateCustomizations(companyID)
	if err != nil {
		return &pb.GetTemplateCustomizationsResponse{Exists: false}, nil
	}

	if customizations == nil {
		return &pb.GetTemplateCustomizationsResponse{Exists: false}, nil
	}

	otherLinks := make(map[string]string)
	for k, v := range customizations.OtherLinks {
		if str, ok := v.(string); ok {
			otherLinks[k] = str
		} else {
			otherLinks[k] = fmt.Sprintf("%v", v)
		}
	}

	return &pb.GetTemplateCustomizationsResponse{
		Exists: true,
		Customizations: &pb.TemplateCustomizations{
			ContentDescription: customizations.ContentDescription,
			LinkedinPageUrl:    customizations.LinkedInPageURL,
			LinkedinEnabled:    customizations.LinkedInEnabled,
			OtherLinks:         otherLinks,
			LogoBase64:         customizations.LogoBase64,
		},
	}, nil
}

func (s *emailService) UpdateTemplateCustomizations(ctx context.Context, req *pb.UpdateTemplateCustomizationsRequest) (*pb.UpdateTemplateCustomizationsResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.UpdateTemplateCustomizationsResponse{Success: false, Error: "invalid company_id"}, nil
	}

	otherLinks := make(map[string]interface{})
	for k, v := range req.Customizations.OtherLinks {
		otherLinks[k] = v
	}

	customizations := &models.TemplateCustomizations{
		ContentDescription: req.Customizations.ContentDescription,
		LinkedInPageURL:    req.Customizations.LinkedinPageUrl,
		LinkedInEnabled:    req.Customizations.LinkedinEnabled,
		OtherLinks:         otherLinks,
		LogoBase64:         req.Customizations.LogoBase64,
	}

	// Check if exists
	existing, err := s.repo.GetTemplateCustomizations(companyID)
	if err != nil {
		return &pb.UpdateTemplateCustomizationsResponse{Success: false, Error: err.Error()}, nil
	}

	if existing == nil {
		err = s.repo.CreateTemplateCustomizations(companyID, customizations)
	} else {
		err = s.repo.UpdateTemplateCustomizations(companyID, customizations)
	}

	if err != nil {
		return &pb.UpdateTemplateCustomizationsResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.UpdateTemplateCustomizationsResponse{Success: true}, nil
}

func (s *emailService) DeleteTemplateCustomizations(ctx context.Context, req *pb.DeleteTemplateCustomizationsRequest) (*pb.DeleteTemplateCustomizationsResponse, error) {
	companyID, err := uuid.Parse(req.CompanyId)
	if err != nil {
		return &pb.DeleteTemplateCustomizationsResponse{Success: false, Error: "invalid company_id"}, nil
	}

	err = s.repo.DeleteTemplateCustomizations(companyID)
	if err != nil {
		return &pb.DeleteTemplateCustomizationsResponse{Success: false, Error: err.Error()}, nil
	}

	return &pb.DeleteTemplateCustomizationsResponse{Success: true}, nil
}
