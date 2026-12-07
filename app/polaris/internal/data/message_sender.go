package data

import (
	"context"
	stderrors "errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/aqcool/cool-platform/app/polaris/internal/biz"
	"github.com/aqcool/cool-platform/app/polaris/internal/data/ent"
	"github.com/aqcool/cool-platform/pkg/message/email"
	"github.com/aqcool/cool-platform/pkg/message/sms"
	"github.com/go-kratos/kratos/v3/errors"
)

type messageSender struct {
	configRepo biz.ConfigurationRepo
	log        *slog.Logger
}

// NewMessageSender 创建基于 pkg/message 的直连消息发送器。
func NewMessageSender(configRepo biz.ConfigurationRepo, logger *slog.Logger) biz.MessageSender {
	var log *slog.Logger
	if logger != nil {
		log = logger.With("module", "data/message_sender")
	}
	return &messageSender{
		configRepo: configRepo,
		log:        log,
	}
}

func (s *messageSender) SendSMS(ctx context.Context, tenantID int64, phone, content string) error {
	target := strings.TrimSpace(phone)
	if target == "" {
		return errors.BadRequest("SMS_RECIPIENT_EMPTY", "接收手机号不能为空")
	}
	cfgMap, err := s.resolveEffectiveGroup(ctx, tenantID, biz.ConfigurationGroupSMS)
	if err != nil {
		return err
	}
	providerName := strings.ToLower(strings.TrimSpace(cfgMap["sms.provider"]))
	if providerName == "" {
		providerName = "aliyun"
	}
	provider, signName, err := s.buildSMSProvider(providerName, cfgMap)
	if err != nil {
		return err
	}
	if err := provider.Send(ctx, &sms.SMS{
		Phones:   []string{target},
		Content:  content,
		SignName: signName,
	}); err != nil {
		return errors.BadRequest("SMS_SEND_FAILED", fmt.Sprintf("短信发送失败：%v", err))
	}
	return nil
}

func (s *messageSender) SendSMSTemplate(ctx context.Context, tenantID int64, phone, templateCode string, params map[string]string) error {
	target := strings.TrimSpace(phone)
	if target == "" {
		return errors.BadRequest("SMS_RECIPIENT_EMPTY", "接收手机号不能为空")
	}
	code := strings.TrimSpace(templateCode)
	if code == "" {
		return errors.BadRequest("SMS_TEMPLATE_EMPTY", "短信模板编码不能为空")
	}
	cfgMap, err := s.resolveEffectiveGroup(ctx, tenantID, biz.ConfigurationGroupSMS)
	if err != nil {
		return err
	}
	providerName := strings.ToLower(strings.TrimSpace(cfgMap["sms.provider"]))
	if providerName == "" {
		providerName = "aliyun"
	}
	provider, _, err := s.buildSMSProvider(providerName, cfgMap)
	if err != nil {
		return err
	}
	if err := provider.SendTemplate(ctx, []string{target}, code, params); err != nil {
		return errors.BadRequest("SMS_SEND_FAILED", fmt.Sprintf("模板短信发送失败：%v", err))
	}
	return nil
}

func (s *messageSender) SendEmail(ctx context.Context, tenantID int64, to, subject, content string) error {
	return s.sendEmail(ctx, tenantID, to, subject, content, false)
}

func (s *messageSender) SendEmailHTML(ctx context.Context, tenantID int64, to, subject, htmlContent string) error {
	return s.sendEmail(ctx, tenantID, to, subject, htmlContent, true)
}

func (s *messageSender) sendEmail(ctx context.Context, tenantID int64, to, subject, content string, isHTML bool) error {
	target := strings.TrimSpace(to)
	if target == "" {
		return errors.BadRequest("EMAIL_RECIPIENT_EMPTY", "收件人邮箱不能为空")
	}
	cfgMap, err := s.resolveEffectiveGroup(ctx, tenantID, biz.ConfigurationGroupEmail)
	if err != nil {
		return err
	}
	providerName := strings.ToLower(strings.TrimSpace(cfgMap["email.provider"]))
	if providerName == "" {
		providerName = "smtp"
	}
	if providerName != "smtp" {
		return errors.BadRequest("EMAIL_PROVIDER_UNSUPPORTED", fmt.Sprintf("当前仅支持 SMTP 邮件通道，不支持 %s", providerName))
	}

	host := strings.TrimSpace(cfgMap["email.smtp_host"])
	fromAddress := strings.TrimSpace(cfgMap["email.from_address"])
	if host == "" || fromAddress == "" {
		return errors.BadRequest("EMAIL_NOT_CONFIGURED", "邮件服务尚未配置，请先填写 SMTP 服务器与发件邮箱")
	}
	port, err := strconv.Atoi(strings.TrimSpace(cfgMap["email.smtp_port"]))
	if err != nil || port <= 0 {
		port = 465
	}
	useTLS := parseConfigBool(cfgMap["email.smtp_use_tls"], true)

	provider := email.NewSMTPProvider(email.SMTPConfig{
		Host:        host,
		Port:        port,
		Username:    strings.TrimSpace(cfgMap["email.smtp_username"]),
		Password:    cfgMap["email.smtp_password"],
		FromAddress: fromAddress,
		FromName:    strings.TrimSpace(cfgMap["email.from_name"]),
		UseTLS:      useTLS,
	})
	if err := provider.Send(ctx, &email.Email{
		To:      []string{target},
		Subject: subject,
		Content: content,
		IsHTML:  isHTML,
	}); err != nil {
		return errors.BadRequest("EMAIL_SEND_FAILED", fmt.Sprintf("邮件发送失败：%v", err))
	}
	return nil
}

func (s *messageSender) buildSMSProvider(providerName string, cfgMap map[string]string) (sms.Provider, string, error) {
	switch providerName {
	case "aliyun":
		keyID := strings.TrimSpace(cfgMap["sms.aliyun_access_key_id"])
		secret := strings.TrimSpace(cfgMap["sms.aliyun_access_key_secret"])
		signName := strings.TrimSpace(cfgMap["sms.aliyun_sign_name"])
		if keyID == "" || secret == "" || signName == "" {
			return nil, "", errors.BadRequest("SMS_NOT_CONFIGURED", "阿里云短信尚未配置完整（AccessKey 与短信签名必填）")
		}
		provider, err := sms.NewAliyunProvider(sms.AliyunConfig{
			AccessKeyID:     keyID,
			AccessKeySecret: secret,
			Region:          strings.TrimSpace(cfgMap["sms.aliyun_region"]),
			SignName:        signName,
		})
		if err != nil {
			return nil, "", errors.BadRequest("SMS_CONFIG_INVALID", fmt.Sprintf("初始化阿里云短信客户端失败：%v", err))
		}
		return provider, signName, nil
	case "tencent":
		signName := strings.TrimSpace(cfgMap["sms.tencent_sign_name"])
		return sms.NewTencentProvider(sms.TencentConfig{
			SecretID:  strings.TrimSpace(cfgMap["sms.tencent_secret_id"]),
			SecretKey: strings.TrimSpace(cfgMap["sms.tencent_secret_key"]),
			Region:    strings.TrimSpace(cfgMap["sms.tencent_region"]),
			AppID:     strings.TrimSpace(cfgMap["sms.tencent_app_id"]),
			SignName:  signName,
		}), signName, nil
	case "huawei":
		appKey := strings.TrimSpace(cfgMap["sms.huawei_app_key"])
		appSecret := strings.TrimSpace(cfgMap["sms.huawei_app_secret"])
		sender := strings.TrimSpace(cfgMap["sms.huawei_sender"])
		if appKey == "" || appSecret == "" || sender == "" {
			return nil, "", errors.BadRequest("SMS_NOT_CONFIGURED", "华为云短信尚未配置完整（AppKey、AppSecret 与通道号必填）")
		}
		return sms.NewHuaweiProvider(sms.HuaweiConfig{
			AppKey:    appKey,
			AppSecret: appSecret,
			Region:    strings.TrimSpace(cfgMap["sms.huawei_region"]),
			Sender:    sender,
		}), sender, nil
	default:
		return nil, "", errors.BadRequest("SMS_PROVIDER_UNSUPPORTED", fmt.Sprintf("不支持的短信服务商：%s", providerName))
	}
}

func (s *messageSender) resolveEffectiveGroup(ctx context.Context, tenantID int64, group string) (map[string]string, error) {
	if s.configRepo == nil {
		return nil, errors.InternalServer("CONFIG_REPO_UNAVAILABLE", "配置仓库不可用")
	}
	if tenantID <= 0 {
		return nil, errors.Forbidden("TENANT_REQUIRED", "缺少有效的租户上下文")
	}
	items, err := s.configRepo.FindByGroup(ctx, tenantID, group)
	if err != nil {
		if stderrors.Is(err, biz.ErrConfigurationNotFound) {
			return map[string]string{}, nil
		}
		return nil, err
	}
	return configItemsToValueMap(items), nil
}

func configItemsToValueMap(items []*ent.Configuration) map[string]string {
	result := make(map[string]string, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		val := strings.TrimSpace(item.ConfigValue)
		if val == "" {
			val = strings.TrimSpace(item.DefaultValue)
		}
		result[item.Key] = val
	}
	return result
}

func parseConfigBool(raw string, fallback bool) bool {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(trimmed)
	if err != nil {
		return fallback
	}
	return parsed
}
