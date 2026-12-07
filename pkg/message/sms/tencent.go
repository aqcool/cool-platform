package sms

import (
	"context"
	"errors"
	"net/http"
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
	return ErrTencentProviderNotImplemented
}
