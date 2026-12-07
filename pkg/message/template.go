package message

import (
	"strings"
	"text/template"
	"time"
)

// EmailTemplate 描述一个固定 IAM 场景的邮件模板。
type EmailTemplate struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Subject     string `json:"subject"`
	Content     string `json:"content"`
	Enabled     bool   `json:"enabled"`
	Variables   string `json:"variables,omitempty"`
	Description string `json:"description,omitempty"`
}

// RenderTemplate 渲染包含 {{.var}} 或 {{var}} 占位符的文本或 HTML 模板。
func RenderTemplate(raw string, variables map[string]string) string {
	merged := make(map[string]string, len(variables)+3)
	merged["client_name"] = "Cool Platform"
	merged["username"] = "用户"
	merged["now_time"] = time.Now().Format("2006-01-02 15:04:05")
	for k, v := range variables {
		merged[k] = v
	}

	result := raw
	for k, v := range merged {
		result = strings.ReplaceAll(result, "{{"+k+"}}", v)
	}

	tmpl, err := template.New("msg").Option("missingkey=zero").Parse(result)
	if err != nil {
		return result
	}
	var buf strings.Builder
	if err := tmpl.Execute(&buf, merged); err != nil {
		return result
	}
	return buf.String()
}

func buildIAMHTMLMail(headerTitle, bodyHTML string) string {
	var b strings.Builder
	b.WriteString(`<div style="background:#f8fafc;padding:24px 16px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#1e293b;">`)
	b.WriteString(`<div style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:10px;overflow:hidden;">`)
	b.WriteString(`<div style="background:#1e293b;padding:18px 24px;color:#ffffff;font-size:16px;font-weight:600;">{{.client_name}}`)
	if headerTitle != "" {
		b.WriteString(`<span style="font-weight:400;font-size:13px;color:#cbd5e1;margin-left:8px;">· `)
		b.WriteString(headerTitle)
		b.WriteString(`</span>`)
	}
	b.WriteString(`</div>`)
	b.WriteString(`<div style="padding:24px;font-size:14px;line-height:1.7;color:#334155;">`)
	b.WriteString(bodyHTML)
	b.WriteString(`<div style="margin-top:24px;padding-top:16px;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;text-align:right;">`)
	b.WriteString(`<div>{{.client_name}}</div><div>{{.now_time}}</div>`)
	b.WriteString(`</div></div></div></div>`)
	return b.String()
}

func codeBlockHTML() string {
	return `<div style="margin:16px 0;padding:14px 18px;background:#f1f5f9;border-radius:8px;text-align:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:24px;font-weight:700;letter-spacing:4px;color:#0f172a;">{{.code}}</div>`
}

// DefaultEmailTemplates 返回固定 IAM 场景的默认邮件模板集合。
func DefaultEmailTemplates() []EmailTemplate {
	return []EmailTemplate{
		{
			Code:    "verify_code",
			Name:    "登录验证",
			Subject: "{{.client_name}} 登录验证码：{{.code}}",
			Content: buildIAMHTMLMail(
				"登录验证",
				`<p>尊敬的 {{.username}}：</p><p>您正在使用邮箱验证码登录 {{.client_name}}，本次验证码为：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请勿泄露给他人。如非本人操作，请忽略此邮件。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "当用户选择邮箱验证码登录时，都会发送此电子邮件。",
		},
		{
			Code:    "bind_email",
			Name:    "绑定邮箱",
			Subject: "{{.client_name}} 绑定邮箱验证",
			Content: buildIAMHTMLMail(
				"绑定邮箱",
				`<p>尊敬的 {{.username}}：</p><p>您正在将此邮箱绑定至 {{.client_name}} 账号，请填写以下验证码完成绑定：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请妥善保管并尽快验证。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "每当用户绑定邮箱时，都会发送此电子邮件。",
		},
		{
			Code:    "change_email",
			Name:    "修改绑定邮箱",
			Subject: "{{.client_name}} 更换绑定邮箱验证",
			Content: buildIAMHTMLMail(
				"修改绑定邮箱",
				`<p>尊敬的 {{.username}}：</p><p>您正在修改账号绑定邮箱，请使用以下验证码确认本次变更：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效。若非本人操作，请立即检查账号安全。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "每当用户需要修改绑定邮箱、发送验证码时，都会发送此电子邮件。",
		},
		{
			Code:    "forgot_password",
			Name:    "忘记密码",
			Subject: "{{.client_name}} 找回密码验证码",
			Content: buildIAMHTMLMail(
				"找回密码",
				`<p>尊敬的 {{.username}}：</p><p>您申请重置登录密码，请使用以下验证码继续操作：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，如非本人发起请忽略本邮件。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "每当用户忘记密码需要重置时，都会发送此电子邮件。",
		},
		{
			Code:    "password_reset",
			Name:    "重置密码链接",
			Subject: "重置您在 {{.client_name}} 的密码",
			Content: buildIAMHTMLMail(
				"重置密码",
				`<p>尊敬的 {{.username}}：</p><p>您申请通过邮件链接重置登录密码，请点击下方按钮继续：</p>`+
					`<p style="margin:20px 0;"><a href="{{.reset_link}}" style="display:inline-block;padding:10px 20px;background:#2563eb;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:500;">立即重置密码</a></p>`+
					`<p style="color:#64748b;font-size:12px;word-break:break-all;">如按钮无法点击，请复制链接到浏览器打开：{{.reset_link}}</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,reset_link,now_time]",
			Description: "当通过重置链接找回密码时，都会发送此电子邮件。",
		},
		{
			Code:    "change_password",
			Name:    "修改密码",
			Subject: "{{.client_name}} 修改密码安全验证",
			Content: buildIAMHTMLMail(
				"修改密码",
				`<p>尊敬的 {{.username}}：</p><p>您正在修改当前账号的登录密码，请填写以下验证码完成身份确认：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请勿转告他人。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "每当用户要求更改密码时，都会发送此电子邮件。",
		},
		{
			Code:    "password_reset_success",
			Name:    "重置密码成功",
			Subject: "{{.client_name}} 密码修改成功通知",
			Content: buildIAMHTMLMail(
				"安全通知",
				`<p>尊敬的 {{.username}}：</p><p>您的账号密码已重置或修改成功。</p>`+
					`<p style="color:#64748b;font-size:13px;">如果这不是您本人的操作，请立即联系租户管理员并重新设置强密码。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,now_time]",
			Description: "每当管理员或用户重置密码成功时，都会发送此电子邮件。",
		},
		{
			Code:    "password_expire",
			Name:    "密码即将到期提醒",
			Subject: "{{.client_name}} 密码即将过期提醒",
			Content: buildIAMHTMLMail(
				"密码有效期提醒",
				`<p>尊敬的 {{.username}}：</p><p>您的登录密码将于 <strong>{{.expire_days}} 天</strong> 后过期。为保障账号正常使用与安全，请尽快登录系统更新密码。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,expire_days,now_time]",
			Description: "用户距离上次修改密码有效期即将过期时，都会发送此电子邮件。",
		},
		{
			Code:    "welcome",
			Name:    "欢迎邮件",
			Subject: "欢迎加入 {{.client_name}}",
			Content: buildIAMHTMLMail(
				"欢迎加入",
				`<p>尊敬的 {{.username}}：</p><p>欢迎加入 {{.client_name}}！您的企业身份账号已就绪，现在即可登录使用平台应用与服务。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,now_time]",
			Description: "一旦用户验证其电子邮件地址或首次注册登录时，将发送此电子邮件。",
		},
		{
			Code:    "mfa_verify",
			Name:    "多因素认证验证",
			Subject: "{{.client_name}} 多因素安全验证码",
			Content: buildIAMHTMLMail(
				"多因素认证",
				`<p>尊敬的 {{.username}}：</p><p>您正在执行高风险操作或新设备登录二次验证，一次性验证码如下：</p>`+
					codeBlockHTML()+
					`<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请确保当前操作由本人发起。</p>`,
			),
			Enabled:     true,
			Variables:   "[client_name,username,code,expire_minutes,now_time]",
			Description: "每当触发多因素认证或敏感操作二次校验时，都会发送此电子邮件。",
		},
	}
}
