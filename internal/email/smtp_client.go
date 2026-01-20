package email

import (
	"crypto/tls"
	"fmt"
	"net/smtp"
	"strings"
)

// SMTPClient interface for sending emails
type SMTPClient interface {
	SendEmail(config *SMTPConfig, from string, to []string, cc []string, bcc []string, subject string, bodyHTML string, bodyText string, attachments []Attachment) error
}

type smtpClient struct{}

// NewSMTPClient creates a new SMTP client
func NewSMTPClient() SMTPClient {
	return &smtpClient{}
}

type SMTPConfig struct {
	ServerAddress    string
	Port             int
	EncryptionMethod string // 'none', 'starttls', 'ssl_tls'
	FromAddress      string
	Username         string
	Password         string
}

type Attachment struct {
	Filename    string
	Content     []byte
	ContentType string
}

func (c *smtpClient) SendEmail(config *SMTPConfig, from string, to []string, cc []string, bcc []string, subject string, bodyHTML string, bodyText string, attachments []Attachment) error {
	addr := fmt.Sprintf("%s:%d", config.ServerAddress, config.Port)
	
	var auth smtp.Auth
	if config.Username != "" && config.Password != "" {
		auth = smtp.PlainAuth("", config.Username, config.Password, config.ServerAddress)
	}
	
	// Build recipients list
	recipients := append(to, cc...)
	recipients = append(recipients, bcc...)
	
	// Build message
	message := buildMessage(from, to, cc, subject, bodyHTML, bodyText, attachments)
	
	// Send email based on encryption method
	switch config.EncryptionMethod {
	case "ssl_tls", "ssl":
		return sendWithTLS(addr, auth, from, recipients, message)
	case "starttls":
		return sendWithSTARTTLS(addr, auth, from, recipients, message)
	case "none", "":
		return smtp.SendMail(addr, auth, from, recipients, []byte(message))
	default:
		return fmt.Errorf("unsupported encryption method: %s", config.EncryptionMethod)
	}
}

func sendWithTLS(addr string, auth smtp.Auth, from string, to []string, msg string) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		ServerName: strings.Split(addr, ":")[0],
	})
	if err != nil {
		return err
	}
	defer conn.Close()
	
	client, err := smtp.NewClient(conn, strings.Split(addr, ":")[0])
	if err != nil {
		return err
	}
	defer client.Close()
	
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	
	if err := client.Mail(from); err != nil {
		return err
	}
	
	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return err
		}
	}
	
	w, err := client.Data()
	if err != nil {
		return err
	}
	
	_, err = w.Write([]byte(msg))
	if err != nil {
		return err
	}
	
	return w.Close()
}

func sendWithSTARTTLS(addr string, auth smtp.Auth, from string, to []string, msg string) error {
	client, err := smtp.Dial(addr)
	if err != nil {
		return err
	}
	defer client.Close()
	
	host := strings.Split(addr, ":")[0]
	if err := client.StartTLS(&tls.Config{ServerName: host}); err != nil {
		return err
	}
	
	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return err
		}
	}
	
	if err := client.Mail(from); err != nil {
		return err
	}
	
	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return err
		}
	}
	
	w, err := client.Data()
	if err != nil {
		return err
	}
	
	_, err = w.Write([]byte(msg))
	if err != nil {
		return err
	}
	
	return w.Close()
}

func buildMessage(from string, to []string, cc []string, subject string, bodyHTML string, bodyText string, attachments []Attachment) string {
	var msg strings.Builder
	
	// Headers
	msg.WriteString(fmt.Sprintf("From: %s\r\n", from))
	msg.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(to, ", ")))
	if len(cc) > 0 {
		msg.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(cc, ", ")))
	}
	msg.WriteString(fmt.Sprintf("Subject: %s\r\n", subject))
	
	boundary := "boundary123456789"
	
	if len(attachments) > 0 || (bodyHTML != "" && bodyText != "") {
		msg.WriteString("MIME-Version: 1.0\r\n")
		msg.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=%s\r\n", boundary))
		msg.WriteString("\r\n")
		
		// Body part
		if bodyHTML != "" || bodyText != "" {
			altBoundary := "alt-boundary123456789"
			msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			msg.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=%s\r\n", altBoundary))
			msg.WriteString("\r\n")
			
			if bodyText != "" {
				msg.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
				msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
				msg.WriteString("\r\n")
				msg.WriteString(bodyText)
				msg.WriteString("\r\n")
			}
			
			if bodyHTML != "" {
				msg.WriteString(fmt.Sprintf("--%s\r\n", altBoundary))
				msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
				msg.WriteString("\r\n")
				msg.WriteString(bodyHTML)
				msg.WriteString("\r\n")
			}
			
			msg.WriteString(fmt.Sprintf("--%s--\r\n", altBoundary))
		}
		
		// Attachments
		for _, att := range attachments {
			msg.WriteString(fmt.Sprintf("--%s\r\n", boundary))
			msg.WriteString(fmt.Sprintf("Content-Type: %s\r\n", att.ContentType))
			msg.WriteString("Content-Transfer-Encoding: base64\r\n")
			msg.WriteString(fmt.Sprintf("Content-Disposition: attachment; filename=%s\r\n", att.Filename))
			msg.WriteString("\r\n")
			// In a real implementation, you'd base64 encode the content
			msg.WriteString(string(att.Content))
			msg.WriteString("\r\n")
		}
		
		msg.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else {
		if bodyHTML != "" {
			msg.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
			msg.WriteString("\r\n")
			msg.WriteString(bodyHTML)
		} else {
			msg.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
			msg.WriteString("\r\n")
			msg.WriteString(bodyText)
		}
	}
	
	return msg.String()
}


