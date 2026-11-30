
package email

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// SendGridConfig is the SendGrid configuration.
type SendGridConfig struct {
	APIKey      string
	FromAddress string
	FromName    string
}

// SendGridProvider implements Provider using SendGrid.
type SendGridProvider struct {
	config SendGridConfig
	client *http.Client
}

// NewSendGridProvider creates a new SendGrid provider.
func NewSendGridProvider(config SendGridConfig) *SendGridProvider {
	return &SendGridProvider{
		config: config,
		client: &http.Client{},
	}
}

// GetProviderName returns the provider name.
func (p *SendGridProvider) GetProviderName() string {
	return "sendgrid"
}

// Send sends an email.
func (p *SendGridProvider) Send(ctx context.Context, email *Email) error {
	if len(email.To) == 0 {
		return ErrNoRecipients
	}

	// Build the request body
	body := map[string]interface{}{
		"personalizations": []map[string]interface{}{
			{
				"to": p.buildRecipients(email.To),
			},
		},
		"from": map[string]string{
			"email": p.config.FromAddress,
			"name":  p.config.FromName,
		},
		"subject": email.Subject,
	}

	if email.IsHTML {
		body["content"] = []map[string]string{
			{
				"type":  "text/html",
				"value": email.Content,
			},
		}
	} else {
		body["content"] = []map[string]string{
			{
				"type":  "text/plain",
				"value": email.Content,
			},
		}
	}

	// Add attachments if any
	if len(email.Attachments) > 0 {
		body["attachments"] = p.buildAttachments(email.Attachments)
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create the request
	req, err := http.NewRequestWithContext(ctx, "POST", "https://api.sendgrid.com/v3/mail/send", bytes.NewReader(jsonBody))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+p.config.APIKey)
	req.Header.Set("Content-Type", "application/json")

	// Send the request
	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("sendgrid API error: %s", string(bodyBytes))
	}

	return nil
}

// SendBatch sends multiple emails.
func (p *SendGridProvider) SendBatch(ctx context.Context, emails []*Email) error {
	for _, email := range emails {
		if err := p.Send(ctx, email); err != nil {
			return err
		}
	}
	return nil
}

// buildRecipients builds the recipient list.
func (p *SendGridProvider) buildRecipients(to []string) []map[string]string {
	recipients := make([]map[string]string, len(to))
	for i, addr := range to {
		recipients[i] = map[string]string{
			"email": addr,
		}
	}
	return recipients
}

// buildAttachments builds the attachment list.
func (p *SendGridProvider) buildAttachments(attachments []*Attachment) []map[string]string {
	result := make([]map[string]string, len(attachments))
	for i, att := range attachments {
		result[i] = map[string]string{
			"content":      string(att.Data), // Should be base64 encoded
			"type":         att.ContentType,
			"filename":     att.Name,
			"disposition":  "attachment",
		}
	}
	return result
}