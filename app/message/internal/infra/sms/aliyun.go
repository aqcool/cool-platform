package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	openapi "github.com/alibabacloud-go/darabonba-openapi/v2/client"
	dysmsapi "github.com/alibabacloud-go/dysmsapi-20170525/v3/client"
	"github.com/alibabacloud-go/tea/tea"
)

// AliyunConfig is the Aliyun SMS configuration.
type AliyunConfig struct {
	AccessKeyID     string
	AccessKeySecret string
	Region          string
	SignName        string
}

// AliyunProvider implements Provider using Aliyun SMS.
type AliyunProvider struct {
	config   AliyunConfig
	client   *dysmsapi.Client
	signName string
}

// NewAliyunProvider creates a new Aliyun SMS provider.
func NewAliyunProvider(config AliyunConfig) (*AliyunProvider, error) {
	c := &openapi.Config{
		AccessKeyId:     tea.String(config.AccessKeyID),
		AccessKeySecret: tea.String(config.AccessKeySecret),
	}
	// Set endpoint
	endpoint := fmt.Sprintf("dysmsapi.%s.aliyuncs.com", config.Region)
	c.Endpoint = tea.String(endpoint)

	client, err := dysmsapi.NewClient(c)
	if err != nil {
		return nil, fmt.Errorf("failed to create aliyun sms client: %w", err)
	}

	return &AliyunProvider{
		config:   config,
		client:   client,
		signName: config.SignName,
	}, nil
}

// GetProviderName returns the provider name.
func (p *AliyunProvider) GetProviderName() string {
	return "aliyun"
}

// Send sends an SMS.
func (p *AliyunProvider) Send(ctx context.Context, sms *SMS) error {
	for _, phone := range sms.Phones {
		if err := p.sendSingle(ctx, phone, sms.Content, sms.SignName); err != nil {
			return err
		}
	}
	return nil
}

// SendBatch sends multiple SMS.
func (p *AliyunProvider) SendBatch(ctx context.Context, sms []*SMS) error {
	for _, s := range sms {
		if err := p.Send(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// SendTemplate sends a template SMS.
func (p *AliyunProvider) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	// Convert params to JSON string
	var templateParamJSON string
	if len(params) > 0 {
		jsonBytes, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("failed to marshal template params: %w", err)
		}
		templateParamJSON = string(jsonBytes)
	}

	// Join phone numbers
	phoneNumbers := strings.Join(phones, ",")

	// Create request
	request := &dysmsapi.SendSmsRequest{
		PhoneNumbers:  tea.String(phoneNumbers),
		SignName:      tea.String(p.signName),
		TemplateCode:  tea.String(templateCode),
		TemplateParam: tea.String(templateParamJSON),
	}

	// Send SMS
	response, err := p.client.SendSms(request)
	if err != nil {
		return fmt.Errorf("failed to send sms: %w", err)
	}

	// Check response
	if *response.Body.Code != "OK" {
		return fmt.Errorf("aliyun sms error: %s - %s", *response.Body.Code, *response.Body.Message)
	}

	return nil
}

// sendSingle sends a single SMS.
func (p *AliyunProvider) sendSingle(ctx context.Context, phone, content, signName string) error {
	if signName == "" {
		signName = p.signName
	}

	// Note: Aliyun doesn't support direct content sending, must use template
	// This is a placeholder for template-based sending
	return fmt.Errorf("direct content sending not supported, please use SendTemplate")
}

// SimpleAliyunProvider is a simplified Aliyun provider using HTTP API.
type SimpleAliyunProvider struct {
	config   AliyunConfig
	client   *http.Client
	signName string
}

// NewSimpleAliyunProvider creates a new simplified Aliyun SMS provider.
func NewSimpleAliyunProvider(config AliyunConfig) *SimpleAliyunProvider {
	return &SimpleAliyunProvider{
		config:   config,
		client:   &http.Client{Timeout: 30 * time.Second},
		signName: config.SignName,
	}
}

// GetProviderName returns the provider name.
func (p *SimpleAliyunProvider) GetProviderName() string {
	return "aliyun"
}

// Send sends an SMS.
func (p *SimpleAliyunProvider) Send(ctx context.Context, sms *SMS) error {
	return fmt.Errorf("direct content sending not supported, please use SendTemplate")
}

// SendBatch sends multiple SMS.
func (p *SimpleAliyunProvider) SendBatch(ctx context.Context, sms []*SMS) error {
	for _, s := range sms {
		if err := p.Send(ctx, s); err != nil {
			return err
		}
	}
	return nil
}

// SendTemplate sends a template SMS.
func (p *SimpleAliyunProvider) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	// Build request URL
	endpoint := fmt.Sprintf("https://dysmsapi.%s.aliyuncs.com", p.config.Region)

	// Build parameters
	formData := url.Values{}
	formData.Set("Action", "SendSms")
	formData.Set("Version", "2017-05-25")
	formData.Set("PhoneNumbers", strings.Join(phones, ","))
	formData.Set("SignName", p.signName)
	formData.Set("TemplateCode", templateCode)

	if len(params) > 0 {
		jsonBytes, _ := json.Marshal(params)
		formData.Set("TemplateParam", string(jsonBytes))
	}

	// Note: Full implementation requires proper signature calculation
	// This is a simplified version

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(formData.Encode()))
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
		return fmt.Errorf("aliyun API error: status %d", resp.StatusCode)
	}

	return nil
}
