package email

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"net/smtp"
	"net/textproto"
	"strings"
)

// SMTPConfig is the SMTP configuration.
type SMTPConfig struct {
	Host        string
	Port        int
	Username    string
	Password    string
	FromAddress string
	FromName    string
	UseTLS      bool
}

// SMTPProvider implements Provider using SMTP.
type SMTPProvider struct {
	config SMTPConfig
}

// NewSMTPProvider creates a new SMTP provider.
func NewSMTPProvider(config SMTPConfig) *SMTPProvider {
	return &SMTPProvider{config: config}
}

// GetProviderName returns the provider name.
func (p *SMTPProvider) GetProviderName() string {
	return "smtp"
}

// Send sends an email.
func (p *SMTPProvider) Send(ctx context.Context, email *Email) error {
	if len(email.To) == 0 {
		return ErrNoRecipients
	}

	// Build the message
	message := p.buildMessage(email)

	// Get the auth
	var auth smtp.Auth
	if p.config.Username != "" && p.config.Password != "" {
		auth = smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
	}

	// Build the address
	addr := fmt.Sprintf("%s:%d", p.config.Host, p.config.Port)

	// Send the email
	if p.config.UseTLS {
		return p.sendWithTLS(addr, auth, email.To, []byte(message))
	}

	return smtp.SendMail(addr, auth, p.config.FromAddress, email.To, []byte(message))
}

// SendBatch sends multiple emails.
func (p *SMTPProvider) SendBatch(ctx context.Context, emails []*Email) error {
	for _, email := range emails {
		if err := p.Send(ctx, email); err != nil {
			return err
		}
	}
	return nil
}

// sendWithTLS sends an email with TLS.
func (p *SMTPProvider) sendWithTLS(addr string, auth smtp.Auth, to []string, msg []byte) error {
	conn, err := tls.Dial("tcp", addr, &tls.Config{
		InsecureSkipVerify: false,
		ServerName:         p.config.Host,
	})
	if err != nil {
		return fmt.Errorf("failed to connect: %w", err)
	}
	defer conn.Close()

	client, err := smtp.NewClient(conn, p.config.Host)
	if err != nil {
		return fmt.Errorf("failed to create client: %w", err)
	}
	defer client.Close()

	if auth != nil {
		if err := client.Auth(auth); err != nil {
			return fmt.Errorf("failed to authenticate: %w", err)
		}
	}

	if err := client.Mail(p.config.FromAddress); err != nil {
		return fmt.Errorf("failed to set sender: %w", err)
	}

	for _, addr := range to {
		if err := client.Rcpt(addr); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}
	defer w.Close()

	_, err = w.Write(msg)
	if err != nil {
		return fmt.Errorf("failed to write message: %w", err)
	}

	return client.Quit()
}

// buildMessage builds the email message.
func (p *SMTPProvider) buildMessage(email *Email) string {
	// 如果有附件,使用MIME multipart
	if len(email.Attachments) > 0 {
		return p.buildMultipartMessage(email)
	}

	var sb strings.Builder

	// From header
	from := p.config.FromAddress
	if p.config.FromName != "" {
		from = fmt.Sprintf("%s <%s>", p.config.FromName, p.config.FromAddress)
	}
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))

	// To header
	sb.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(email.To, ", ")))

	// Subject header
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))

	// Custom headers
	for k, v := range email.Headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}

	// Content-Type
	contentType := "text/plain"
	if email.IsHTML {
		contentType = "text/html"
	}
	sb.WriteString(fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", contentType))

	// MIME version
	sb.WriteString("MIME-Version: 1.0\r\n")

	// Empty line before body
	sb.WriteString("\r\n")

	// Body
	sb.WriteString(email.Content)

	return sb.String()
}

// buildMultipartMessage 构建带附件的MIME消息
func (p *SMTPProvider) buildMultipartMessage(email *Email) string {
	var sb strings.Builder

	// From header
	from := p.config.FromAddress
	if p.config.FromName != "" {
		from = fmt.Sprintf("%s <%s>", p.config.FromName, p.config.FromAddress)
	}
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))

	// To header
	sb.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(email.To, ", ")))

	// Subject header
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))

	// Custom headers
	for k, v := range email.Headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}

	// 生成boundary
	boundary := "----=_Part_" + fmt.Sprintf("%d", len(email.Attachments))

	// Content-Type with multipart
	contentType := "text/plain"
	if email.IsHTML {
		contentType = "text/html"
	}
	sb.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("\r\n")

	// 正文部分
	sb.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	sb.WriteString(fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", contentType))
	sb.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(email.Content)
	sb.WriteString("\r\n")

	// 附件部分
	for _, attachment := range email.Attachments {
		sb.WriteString(fmt.Sprintf("--%s\r\n", boundary))

		// 附件header
		h := make(textproto.MIMEHeader)
		h.Set("Content-Type", fmt.Sprintf("%s; name=\"%s\"", attachment.ContentType, attachment.Name))
		h.Set("Content-Transfer-Encoding", "base64")
		h.Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", attachment.Name))

		for key, vals := range h {
			for _, val := range vals {
				sb.WriteString(fmt.Sprintf("%s: %s\r\n", key, val))
			}
		}
		sb.WriteString("\r\n")

		// Base64编码附件
		encoded := base64.StdEncoding.EncodeToString(attachment.Data)
		// 每76字符换行
		for i := 0; i < len(encoded); i += 76 {
			end := i + 76
			if end > len(encoded) {
				end = len(encoded)
			}
			sb.WriteString(encoded[i:end])
			sb.WriteString("\r\n")
		}
	}

	// 结束boundary
	sb.WriteString(fmt.Sprintf("--%s--\r\n", boundary))

	return sb.String()
}
