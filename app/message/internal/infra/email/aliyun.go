package email

import (
	"context"
	"errors"
	"net/http"
)

// ErrAliyunProviderNotImplemented 表示阿里云 DirectMail 尚未实现请求签名。
var ErrAliyunProviderNotImplemented = errors.New("aliyun email provider is not implemented: missing request signing")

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
	// 避免发出未签名的阿里云 DirectMail 请求产生误导，待接入官方 SDK 或完成签名后启用。
	return ErrAliyunProviderNotImplemented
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
