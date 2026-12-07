package sms

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// HuaweiConfig is the Huawei SMS configuration.
type HuaweiConfig struct {
	AppKey    string
	AppSecret string
	Region    string
	Sender    string
}

// HuaweiProvider implements Provider using Huawei Cloud SMS.
type HuaweiProvider struct {
	config HuaweiConfig
	client *http.Client
}

// NewHuaweiProvider creates a new Huawei SMS provider.
func NewHuaweiProvider(config HuaweiConfig) *HuaweiProvider {
	return &HuaweiProvider{
		config: config,
		client: &http.Client{Timeout: 30 * time.Second},
	}
}

// GetProviderName returns the provider name.
func (p *HuaweiProvider) GetProviderName() string {
	return "huawei"
}

// Send sends an SMS.
func (p *HuaweiProvider) Send(ctx context.Context, sms *SMS) error {
	if sms == nil || len(sms.Phones) == 0 {
		return ErrNoRecipients
	}
	if strings.TrimSpace(sms.TemplateCode) != "" {
		return p.SendTemplate(ctx, sms.Phones, sms.TemplateCode, sms.TemplateParams)
	}
	for _, phone := range sms.Phones {
		if err := p.sendSingle(ctx, phone, sms.Content, sms.SignName); err != nil {
			return err
		}
	}
	return nil
}

// SendBatch sends multiple SMS.
func (p *HuaweiProvider) SendBatch(ctx context.Context, items []*SMS) error {
	for _, item := range items {
		if err := p.Send(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

// SendTemplate sends a template SMS.
func (p *HuaweiProvider) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	if len(phones) == 0 {
		return ErrNoRecipients
	}
	for _, phone := range phones {
		if err := p.sendTemplateSingle(ctx, phone, templateCode, params); err != nil {
			return err
		}
	}
	return nil
}

func (p *HuaweiProvider) sendSingle(ctx context.Context, phone, content, signName string) error {
	region := strings.TrimSpace(p.config.Region)
	if region == "" {
		region = "cn-north-4"
	}
	endpoint := fmt.Sprintf("https://smsapi.%s.myhuaweicloud.com:443/sms/batchSendSms/v1", region)
	body := map[string]string{
		"from":          p.config.Sender,
		"to":            phone,
		"templateId":    "",
		"templateParas": "[]",
		"signature":     signName,
		"content":       content,
	}
	return p.sendRequest(ctx, endpoint, body)
}

func (p *HuaweiProvider) sendTemplateSingle(ctx context.Context, phone, templateCode string, params map[string]string) error {
	region := strings.TrimSpace(p.config.Region)
	if region == "" {
		region = "cn-north-4"
	}
	endpoint := fmt.Sprintf("https://smsapi.%s.myhuaweicloud.com:443/sms/batchSendSms/v1", region)
	templateParas, _ := json.Marshal(params)
	body := map[string]string{
		"from":          p.config.Sender,
		"to":            phone,
		"templateId":    templateCode,
		"templateParas": string(templateParas),
		"signature":     "",
	}
	return p.sendRequest(ctx, endpoint, body)
}

func (p *HuaweiProvider) sendRequest(ctx context.Context, endpoint string, body map[string]string) error {
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(jsonBody)))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	timestamp := time.Now().Format("20060102T150405Z")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Sdk-Date", timestamp)

	signature := p.calculateSignature(timestamp, string(jsonBody))
	req.Header.Set("Authorization", fmt.Sprintf("SDK-HMAC-SHA256 Credential=%s,SignedHeaders=content-type;host;x-sdk-date,Signature=%s", p.config.AppKey, signature))

	resp, err := p.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var errResp map[string]any
		_ = json.NewDecoder(resp.Body).Decode(&errResp)
		return fmt.Errorf("huawei API error: %v", errResp)
	}
	return nil
}

func (p *HuaweiProvider) calculateSignature(_ string, body string) string {
	h := hmac.New(sha256.New, []byte(p.config.AppSecret))
	h.Write([]byte(body))
	return hex.EncodeToString(h.Sum(nil))
}
