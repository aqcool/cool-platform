
package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TencentConfig is the Tencent SMS configuration.
type TencentConfig struct {
	SecretID  string
	SecretKey string
	Region    string
	AppID     string
	SignName  string
}

// TencentProvider implements Provider using Tencent Cloud SMS.
type TencentProvider struct {
	config   TencentConfig
	client   *http.Client
	signName string
}

// NewTencentProvider creates a new Tencent SMS provider.
func NewTencentProvider(config TencentConfig) *TencentProvider {
	return &TencentProvider{
		config:   config,
		client:   &http.Client{Timeout: 30 * time.Second},
		signName: config.SignName,
	}
}

// GetProviderName returns the provider name.
func (p *TencentProvider) GetProviderName() string {
	return "tencent"
}

// Send sends an SMS.
func (p *TencentProvider) Send(ctx context.Context, sms *SMS) error {
	return fmt.Errorf("direct content sending not supported, please use SendTemplate")
}

// SendBatch sends multiple SMS.
func (p *TencentProvider) SendBatch(ctx context.Context, sms []*SMS) error {
	for _, s := range sms {
		if err := p.Send(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// SendTemplate sends a template SMS.
func (p *TencentProvider) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	// Build request URL
	host := fmt.Sprintf("sms.tencentcloudapi.com")
	endpoint := fmt.Sprintf("https://%s", host)

	// Build parameters
	body := map[string]interface{}{
		"SmsSdkAppId":   p.config.AppID,
		"SignName":      p.signName,
		"TemplateId":    templateCode,
		"PhoneNumberSet": phones,
	}

	// Convert params to array format for Tencent
	if len(params) > 0 {
		templateParamSet := make([]string, 0, len(params))
		for _, v := range params {
			templateParamSet = append(templateParamSet, v)
		}
		body["TemplateParamSet"] = templateParamSet
	}

	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(string(jsonBody)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Host", host)
	req.Header.Set("X-TC-Action", "SendSms")
	req.Header.Set("X-TC-Version", "2021-01-11")
	req.Header.Set("X-TC-Region", p.config.Region)

	// Note: Full implementation requires proper signature calculation with TC3-HMAC-SHA256

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("tencent API error: status %d", resp.StatusCode)
	}

	return nil
}

// buildFormData builds the form data for Tencent API.
func (p *TencentProvider) buildFormData(phones []string, templateCode string, params map[string]string) url.Values {
	formData := url.Values{}
	formData.Set("SmsSdkAppId", p.config.AppID)
	formData.Set("SignName", p.signName)
	formData.Set("TemplateId", templateCode)

	for i, phone := range phones {
		formData.Add(fmt.Sprintf("PhoneNumberSet.%d", i), phone)
	}

	i := 0
	for _, v := range params {
		formData.Set(fmt.Sprintf("TemplateParamSet.%d", i), v)
		i++
	}

	return formData
}