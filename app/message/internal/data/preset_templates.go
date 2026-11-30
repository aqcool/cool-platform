package data

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	deliverybiz "github.com/aqcool/cool-platform/app/message/internal/biz/delivery"
	"github.com/aqcool/cool-platform/app/message/internal/data/ent"
)

// PresetTemplate defines a preset template configuration.
type PresetTemplate struct {
	Code        string
	Name        string
	Channel     deliverybiz.TemplateChannel
	Subject     string
	Content     string
	Variables   string
	Description string
}

// DefaultPresetTemplates returns the list of default preset templates.
func DefaultPresetTemplates() []PresetTemplate {
	return []PresetTemplate{
		// 验证码邮件
		{
			Code:        "verify_code",
			Name:        "验证码邮件",
			Channel:     deliverybiz.TemplateChannelEmail,
			Subject:     "您的验证码",
			Content:     "尊敬的 {{.username}}：\n\n您的验证码是：{{.code}}\n\n验证码将在 {{.expire_minutes}} 分钟后失效，请尽快使用。\n\n如有疑问，请联系客服。",
			Variables:   "[username,code,expire_minutes]",
			Description: "用于发送验证码的邮件模板",
		},
		// 验证码短信
		{
			Code:        "verify_code",
			Name:        "验证码短信",
			Channel:     deliverybiz.TemplateChannelSMS,
			Content:     "【酷平台】您的验证码是{{.code}}，{{.expire_minutes}}分钟内有效，请勿泄露给他人。",
			Variables:   "[code,expire_minutes]",
			Description: "用于发送验证码的短信模板",
		},
		// 欢迎邮件
		{
			Code:        "welcome",
			Name:        "欢迎邮件",
			Channel:     deliverybiz.TemplateChannelEmail,
			Subject:     "欢迎加入酷平台",
			Content:     "尊敬的 {{.username}}：\n\n欢迎加入酷平台！我们很高兴您的到来。\n\n立即开始探索平台功能吧。\n\n祝您使用愉快！\n酷平台团队",
			Variables:   "[username]",
			Description: "新用户注册后的欢迎邮件",
		},
		// 密码重置邮件
		{
			Code:        "password_reset",
			Name:        "密码重置邮件",
			Channel:     deliverybiz.TemplateChannelEmail,
			Subject:     "重置您的密码",
			Content:     "尊敬的 {{.username}}：\n\n您收到这封邮件是因为您申请了密码重置。\n\n请点击以下链接重置密码：\n{{.reset_link}}\n\n链接将在30分钟后失效。如果您没有申请密码重置，请忽略此邮件。\n\n酷平台团队",
			Variables:   "[username,reset_link]",
			Description: "用户忘记密码时的重置邮件",
		},
		// 订单确认邮件
		{
			Code:        "order_confirm",
			Name:        "订单确认邮件",
			Channel:     deliverybiz.TemplateChannelEmail,
			Subject:     "订单确认 - {{.order_id}}",
			Content:     "尊敬的 {{.username}}：\n\n您的订单已确认！\n\n订单号：{{.order_id}}\n订单金额：¥{{.amount}}\n\n感谢您的购买！\n\n酷平台团队",
			Variables:   "[username,order_id,amount]",
			Description: "用户下单后的确认邮件",
		},
		// 系统告警通知
		{
			Code:        "system_alert",
			Name:        "系统告警通知",
			Channel:     deliverybiz.TemplateChannelNotification,
			Content:     "【系统告警】{{.title}}\n\n{{.message}}\n\n告警级别：{{.level}}\n时间：{{.time}}",
			Variables:   "[title,message,level,time]",
			Description: "系统告警的站内信通知",
		},
		// 密码重置成功通知
		{
			Code:        "password_reset_success",
			Name:        "密码重置成功通知",
			Channel:     deliverybiz.TemplateChannelNotification,
			Content:     "您的密码已成功重置。如果这不是您本人的操作，请立即联系客服。",
			Variables:   "[]",
			Description: "密码重置成功后的站内信通知",
		},
		// 账号安全提醒
		{
			Code:        "security_alert",
			Name:        "账号安全提醒",
			Channel:     deliverybiz.TemplateChannelNotification,
			Content:     "【安全提醒】检测到您的账号在新的设备上登录。\n\n设备：{{.device}}\n位置：{{.location}}\n时间：{{.time}}\n\n如果这不是您本人的操作，请立即修改密码。",
			Variables:   "[device,location,time]",
			Description: "账号异地登录安全提醒",
		},
	}
}

// InitPresetTemplates initializes preset templates for a tenant.
func InitPresetTemplates(ctx context.Context, repo deliverybiz.TemplateRepo, tenantID int64, logger *slog.Logger) error {
	logHelper := logger

	templates := DefaultPresetTemplates()
	for _, t := range templates {
		// Check if template already exists
		exists, err := repo.ExistsByCode(ctx, tenantID, t.Code+"_"+getChannelSuffix(t.Channel))
		if err != nil {
			logHelper.Warn(fmt.Sprintf("failed to check template existence: %v", err))
			continue
		}
		if exists {
			continue
		}

		// Create template
		var subject *string
		if t.Subject != "" {
			subject = &t.Subject
		}
		var variables *string
		if t.Variables != "" {
			variables = &t.Variables
		}
		var description *string
		if t.Description != "" {
			description = &t.Description
		}

		template := &ent.Template{
			TenantID:    tenantID,
			Code:        t.Code + "_" + getChannelSuffix(t.Channel),
			Name:        t.Name,
			Channel:     int(t.Channel),
			Subject:     subject,
			Content:     t.Content,
			Variables:   variables,
			Description: description,
			IsBuiltin:   true,
			Status:      int(deliverybiz.TemplateStatusEnabled),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		_, err = repo.Create(ctx, template)
		if err != nil {
			logHelper.Warn(fmt.Sprintf("failed to create preset template %s: %v", t.Code, err))
			continue
		}

		logHelper.Info(fmt.Sprintf("created preset template: %s", t.Code))
	}

	return nil
}

// getChannelSuffix returns the suffix for a channel type.
func getChannelSuffix(channel deliverybiz.TemplateChannel) string {
	switch channel {
	case deliverybiz.TemplateChannelEmail:
		return "email"
	case deliverybiz.TemplateChannelSMS:
		return "sms"
	case deliverybiz.TemplateChannelNotification:
		return "notification"
	default:
		return "unknown"
	}
}
