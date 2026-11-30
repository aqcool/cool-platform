package email

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// AliyunEmailConfig is the Aliyun email configuration.
type AliyunEmailConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	Region          string
	FromAddress     string
	FromName        string
}

// AliyunProvider implements Provider using Aliyun DirectMail.
type AliyunProvider struct {
	config AliyunEmailConfig
	client *http.Client
}

// NewAliyunProvider creates a new Aliyun email provider.
func NewAliyunProvider(config AliyunEmailConfig) *AliyunProvider {
	return &AliyunProvider{
		config: config,
		client: &http.Client{},
	}
}

// GetProviderName returns the provider name.
func (p *AliyunProvider) GetProviderName() string {
	return "aliyun"
}

// Send sends an email.
func (p *AliyunProvider) Send(ctx context.Context, email *Email) error {
	if len(email.To) == 0 {
		return ErrNoRecipients
	}

	// Build the request
	endpoint := fmt.Sprintf("https://dm.%s.aliyuncs.com", p.config.Region)

	params := url.Values{}
	params.Set("Action", "SingleSendMail")
	params.Set("AccountName", p.config.FromAddress)
	params.Set("ReplyToAddress", "false")
	params.Set("AddressType", "1")
	params.Set("ToAddress", strings.Join(email.To, ","))
	params.Set("FromAlias", p.config.FromName)
	params.Set("Subject", email.Subject)

	if email.IsHTML {
		params.Set("HtmlBody", email.Content)
	} else {
		params.Set("TextBody", email.Content)
	}

	// Sign the request
	// Note: Full implementation requires Aliyun SDK for proper signature
	// This is a simplified version

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(params.Encode()))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("aliyun API error: %v", errResp)
	}

	return nil
}

// SendBatch sends multiple emails.
func (p *AliyunProvider) SendBatch(ctx context.Context, emails []*Email) error {
	for _, email := range emails {
		if err := p.Send(ctx, email); err != nil {
			return err
		}
	}
	return nil
}
