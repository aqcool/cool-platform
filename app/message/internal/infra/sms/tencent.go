package sms

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// ErrTencentProviderNotImplemented 表示腾讯云 SMS 尚未实现 TC3-HMAC-SHA256 请求签名。
var ErrTencentProviderNotImplemented = errors.New("tencent sms provider is not implemented: missing TC3-HMAC-SHA256 signing")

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
	return ErrTencentProviderNotImplemented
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
	// 避免发出未签名的腾讯云 API 请求产生误导，待接入官方 SDK 或完成 TC3-HMAC-SHA256 签名后启用。
	return ErrTencentProviderNotImplemented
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
