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
	if strings.TrimSpace(p.config.Host) == "" || p.config.Port <= 0 || strings.TrimSpace(p.config.FromAddress) == "" {
		return ErrInvalidConfig
	}

	message := p.buildMessage(email)

	var auth smtp.Auth
	if p.config.Username != "" && p.config.Password != "" {
		auth = smtp.PlainAuth("", p.config.Username, p.config.Password, p.config.Host)
	}

	addr := fmt.Sprintf("%s:%d", p.config.Host, p.config.Port)
	if p.config.UseTLS {
		return p.sendWithTLS(ctx, addr, auth, email.To, []byte(message))
	}

	return smtp.SendMail(addr, auth, p.config.FromAddress, email.To, []byte(message))
}

// SendBatch sends multiple emails.
func (p *SMTPProvider) SendBatch(ctx context.Context, emails []*Email) error {
	for _, em := range emails {
		if err := p.Send(ctx, em); err != nil {
			return err
		}
	}
	return nil
}

func (p *SMTPProvider) sendWithTLS(ctx context.Context, addr string, auth smtp.Auth, to []string, msg []byte) error {
	dialer := &tls.Dialer{
		Config: &tls.Config{
			InsecureSkipVerify: false,
			ServerName:         p.config.Host,
		},
	}
	conn, err := dialer.DialContext(ctx, "tcp", addr)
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

	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("failed to set recipient: %w", err)
		}
	}

	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("failed to get data writer: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		_ = w.Close()
		return fmt.Errorf("failed to write message: %w", err)
	}
	// 必须先关闭 DATA 写入器（发送结束符并读取 250 响应），再发送 QUIT。
	if err := w.Close(); err != nil {
		return fmt.Errorf("failed to finish message: %w", err)
	}

	return client.Quit()
}

func (p *SMTPProvider) buildMessage(email *Email) string {
	if len(email.Attachments) > 0 {
		return p.buildMultipartMessage(email)
	}

	var sb strings.Builder
	from := p.config.FromAddress
	if p.config.FromName != "" {
		from = fmt.Sprintf("%s <%s>", p.config.FromName, p.config.FromAddress)
	}
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))
	sb.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(email.To, ", ")))
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))

	for k, v := range email.Headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}

	contentType := "text/plain"
	if email.IsHTML {
		contentType = "text/html"
	}
	sb.WriteString(fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", contentType))
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(email.Content)
	return sb.String()
}

func (p *SMTPProvider) buildMultipartMessage(email *Email) string {
	var sb strings.Builder
	from := p.config.FromAddress
	if p.config.FromName != "" {
		from = fmt.Sprintf("%s <%s>", p.config.FromName, p.config.FromAddress)
	}
	sb.WriteString(fmt.Sprintf("From: %s\r\n", from))
	sb.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(email.To, ", ")))
	sb.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))

	for k, v := range email.Headers {
		sb.WriteString(fmt.Sprintf("%s: %s\r\n", k, v))
	}

	boundary := fmt.Sprintf("----=_Part_%d", len(email.Attachments))
	contentType := "text/plain"
	if email.IsHTML {
		contentType = "text/html"
	}
	sb.WriteString(fmt.Sprintf("Content-Type: multipart/mixed; boundary=\"%s\"\r\n", boundary))
	sb.WriteString("MIME-Version: 1.0\r\n")
	sb.WriteString("\r\n")

	sb.WriteString(fmt.Sprintf("--%s\r\n", boundary))
	sb.WriteString(fmt.Sprintf("Content-Type: %s; charset=UTF-8\r\n", contentType))
	sb.WriteString("Content-Transfer-Encoding: quoted-printable\r\n")
	sb.WriteString("\r\n")
	sb.WriteString(email.Content)
	sb.WriteString("\r\n")

	for _, attachment := range email.Attachments {
		sb.WriteString(fmt.Sprintf("--%s\r\n", boundary))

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

		encoded := base64.StdEncoding.EncodeToString(attachment.Data)
		for i := 0; i < len(encoded); i += 76 {
			end := i + 76
			if end > len(encoded) {
				end = len(encoded)
			}
			sb.WriteString(encoded[i:end])
			sb.WriteString("\r\n")
		}
	}

	sb.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	return sb.String()
}
