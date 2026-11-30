package server

import (
	"log/slog"

	"github.com/aqcool/cool-platform/app/message/internal/conf"
	"github.com/aqcool/cool-platform/app/message/internal/infra/email"
	"github.com/aqcool/cool-platform/app/message/internal/infra/sms"
)

// NewEmailManager creates the configured email provider manager.
func NewEmailManager(c *conf.Email, logger *slog.Logger) *email.Manager {
	manager := email.NewManager()
	if c == nil {
		logger.Warn("email configuration is missing")
		return manager
	}

	if c.Smtp != nil && c.Smtp.Host != "" {
		manager.RegisterProvider("smtp", email.NewSMTPProvider(email.SMTPConfig{
			Host: c.Smtp.Host, Port: int(c.Smtp.Port),
			Username: c.Smtp.Username, Password: c.Smtp.Password,
			FromAddress: c.Smtp.FromAddress, FromName: c.Smtp.FromName,
			UseTLS: c.Smtp.UseTls,
		}))
	}
	if c.Sendgrid != nil && c.Sendgrid.ApiKey != "" {
		manager.RegisterProvider("sendgrid", email.NewSendGridProvider(email.SendGridConfig{
			APIKey: c.Sendgrid.ApiKey, FromAddress: c.Sendgrid.FromAddress,
			FromName: c.Sendgrid.FromName,
		}))
	}
	if c.Aliyun != nil && c.Aliyun.AccessKeyId != "" {
		manager.RegisterProvider("aliyun", email.NewAliyunProvider(email.AliyunEmailConfig{
			AccessKeyID: c.Aliyun.AccessKeyId, AccessKeySecret: c.Aliyun.AccessKeySecret,
			Region: c.Aliyun.Region, FromAddress: c.Aliyun.FromAddress,
			FromName: c.Aliyun.FromName,
		}))
	}
	if c.Provider != "" {
		manager.SetDefaultProvider(c.Provider)
	}
	return manager
}

// NewSMSManager creates the configured SMS provider manager.
func NewSMSManager(c *conf.SMS, logger *slog.Logger) *sms.Manager {
	manager := sms.NewManager()
	if c == nil {
		logger.Warn("SMS configuration is missing")
		return manager
	}

	if c.Aliyun != nil && c.Aliyun.AccessKeyId != "" {
		provider, err := sms.NewAliyunProvider(sms.AliyunConfig{
			AccessKeyID: c.Aliyun.AccessKeyId, AccessKeySecret: c.Aliyun.AccessKeySecret,
			Region: c.Aliyun.Region, SignName: c.Aliyun.SignName,
		})
		if err != nil {
			logger.Error("failed to initialize aliyun sms provider", "err", err)
		} else {
			manager.RegisterProvider("aliyun", provider)
		}
	}
	if c.Tencent != nil && c.Tencent.SecretId != "" {
		manager.RegisterProvider("tencent", sms.NewTencentProvider(sms.TencentConfig{
			SecretID: c.Tencent.SecretId, SecretKey: c.Tencent.SecretKey,
			Region: c.Tencent.Region, AppID: c.Tencent.AppId, SignName: c.Tencent.SignName,
		}))
	}
	if c.Huawei != nil && c.Huawei.AppKey != "" {
		manager.RegisterProvider("huawei", sms.NewHuaweiProvider(sms.HuaweiConfig{
			AppKey: c.Huawei.AppKey, AppSecret: c.Huawei.AppSecret,
			Region: c.Huawei.Region, Sender: c.Huawei.Sender,
		}))
	}
	if c.Provider != "" {
		manager.SetDefaultProvider(c.Provider)
	}
	return manager
}
