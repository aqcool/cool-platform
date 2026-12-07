package sms

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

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
	if strings.TrimSpace(config.AccessKeyID) == "" || strings.TrimSpace(config.AccessKeySecret) == "" {
		return nil, ErrInvalidConfig
	}
	region := strings.TrimSpace(config.Region)
	if region == "" {
		region = "cn-hangzhou"
	}
	c := &openapi.Config{
		AccessKeyId:     tea.String(config.AccessKeyID),
		AccessKeySecret: tea.String(config.AccessKeySecret),
		Endpoint:        tea.String(fmt.Sprintf("dysmsapi.%s.aliyuncs.com", region)),
	}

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

// Send sends an SMS. If TemplateCode is set, delegates to SendTemplate.
func (p *AliyunProvider) Send(ctx context.Context, sms *SMS) error {
	if sms == nil || len(sms.Phones) == 0 {
		return ErrNoRecipients
	}
	if strings.TrimSpace(sms.TemplateCode) != "" {
		return p.SendTemplate(ctx, sms.Phones, sms.TemplateCode, sms.TemplateParams)
	}
	return fmt.Errorf("aliyun direct content sending not supported, please provide template_code")
}

// SendBatch sends multiple SMS.
func (p *AliyunProvider) SendBatch(ctx context.Context, items []*SMS) error {
	for _, item := range items {
		if err := p.Send(ctx, item); err != nil {
			return err
		}
	}
	return nil
}

// SendTemplate sends a template SMS.
func (p *AliyunProvider) SendTemplate(ctx context.Context, phones []string, templateCode string, params map[string]string) error {
	if len(phones) == 0 {
		return ErrNoRecipients
	}
	if strings.TrimSpace(templateCode) == "" || strings.TrimSpace(p.signName) == "" {
		return ErrInvalidConfig
	}

	var templateParamJSON string
	if len(params) > 0 {
		jsonBytes, err := json.Marshal(params)
		if err != nil {
			return fmt.Errorf("failed to marshal template params: %w", err)
		}
		templateParamJSON = string(jsonBytes)
	}

	request := &dysmsapi.SendSmsRequest{
		PhoneNumbers:  tea.String(strings.Join(phones, ",")),
		SignName:      tea.String(p.signName),
		TemplateCode:  tea.String(templateCode),
		TemplateParam: tea.String(templateParamJSON),
	}

	response, err := p.client.SendSms(request)
	if err != nil {
		return fmt.Errorf("failed to send sms: %w", err)
	}
	if response == nil || response.Body == nil || tea.StringValue(response.Body.Code) != "OK" {
		code := ""
		msg := ""
		if response != nil && response.Body != nil {
			code = tea.StringValue(response.Body.Code)
			msg = tea.StringValue(response.Body.Message)
		}
		return fmt.Errorf("aliyun sms error: %s - %s", code, msg)
	}

	return nil
}
