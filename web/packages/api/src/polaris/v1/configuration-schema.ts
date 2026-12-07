import { z } from 'zod';

import {
  CONFIG_GROUP_BASIC,
  CONFIG_GROUP_EMAIL,
  CONFIG_GROUP_LOGIN,
  CONFIG_GROUP_SECURITY,
  CONFIG_GROUP_SMS,
  CONFIG_GROUP_STORAGE,
  type ConfigGroup,
} from '../../constants/configuration';

type ConfigValueType = 'string' | 'int' | 'bool' | 'array' | 'json';

type NormalizedConfigurationItem = {
  id: number;
  group: string;
  name: string;
  type: string;
  key: string;
  config_value: string;
  default_value: string;
  sort: number;
  tip: string;
  is_default: boolean;
  status: number;
  created_at?: string;
  updated_at?: string;
};

type ConfigEntry = {
  field: string;
  key: string;
  type: ConfigValueType;
  defaultValue: unknown;
  name: string;
  tip: string;
  sort: number;
};

type BatchUpdateItem = {
  group: string;
  name: string;
  type: string;
  key: string;
  config_value: string;
  default_value: string;
  sort: number;
  tip: string;
  is_default: boolean;
  status: number;
};

const NumberLikeSchema = z.union([
  z.number(),
  z.string().transform((value, ctx) => {
    const parsed = Number(value);
    if (Number.isNaN(parsed)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, message: 'Expected number' });
      return z.NEVER;
    }
    return parsed;
  }),
]);

const IntegerLikeSchema = NumberLikeSchema.transform((value) => Math.trunc(value));

const BooleanLikeSchema = z.union([
  z.boolean(),
  z.number().transform((value) => value === 1),
  z.string().transform((value) => {
    const normalized = value.trim().toLowerCase();
    return normalized === 'true' || normalized === '1';
  }),
]);

const StringArrayLikeSchema = z.union([
  z.array(z.string()),
  z.string().transform((value) => parseArrayValue(value)),
]);

export const ConfigurationItemSchema = z
  .object({
    id: IntegerLikeSchema.default(0),
    group: z.string(),
    name: z.string().default(''),
    type: z.string().default('string'),
    key: z.string(),
    config_value: z.string().optional(),
    default_value: z.string().optional(),
    sort: IntegerLikeSchema.default(0),
    tip: z.string().default(''),
    is_default: BooleanLikeSchema.optional(),
    status: IntegerLikeSchema.default(1),
    created_at: z.string().optional(),
    updated_at: z.string().optional(),
  })
  .transform(
    (item): NormalizedConfigurationItem => ({
      id: item.id,
      group: item.group,
      name: item.name,
      type: item.type,
      key: item.key,
      config_value: item.config_value ?? '',
      default_value: item.default_value ?? '',
      sort: item.sort,
      tip: item.tip,
      is_default: item.is_default ?? false,
      status: item.status,
      created_at: item.created_at,
      updated_at: item.updated_at,
    })
  );

export const ConfigurationListSchema = z.object({
  items: z.array(ConfigurationItemSchema).default([]),
  total: IntegerLikeSchema.optional(),
});

export const BasicConfigSchema = z.object({
  basicName: z.string().default(''),
  basicLogo: z.string().default(''),
  basicDomain: z.string().default(''),
  basicCopyright: z.string().default(''),
  basicIcpCode: z.string().default(''),
});

export const SignInMethodItemSchema = z.object({
  identifier: z.enum(['username', 'email', 'mobile']),
  password: z.boolean().default(true),
  verification_code: z.boolean().default(false),
});

export type SignInMethodItem = z.infer<typeof SignInMethodItemSchema>;

export const DEFAULT_SIGNIN_METHODS: SignInMethodItem[] = [
  { identifier: 'username', password: true, verification_code: false },
  { identifier: 'email', password: true, verification_code: true },
  { identifier: 'mobile', password: false, verification_code: true },
];

export const UsernamePolicySchema = z.object({
  min_length: IntegerLikeSchema.default(3),
  max_length: IntegerLikeSchema.default(32),
  allow_uppercase: BooleanLikeSchema.default(true),
  allow_lowercase: BooleanLikeSchema.default(true),
  allow_numbers: BooleanLikeSchema.default(true),
  allow_underscore: BooleanLikeSchema.default(true),
  case_sensitive: BooleanLikeSchema.default(false),
});

export type UsernamePolicy = z.infer<typeof UsernamePolicySchema>;

export const DEFAULT_USERNAME_POLICY: UsernamePolicy = {
  min_length: 3,
  max_length: 32,
  allow_uppercase: true,
  allow_lowercase: true,
  allow_numbers: true,
  allow_underscore: true,
  case_sensitive: false,
};

export const AgreeToTermsPolicySchema = z.enum(['automatic', 'manual_registration', 'manual']);
export type AgreeToTermsPolicy = z.infer<typeof AgreeToTermsPolicySchema>;

function parseJsonFallback<T>(raw: unknown, fallback: T): T {
  if (raw === undefined || raw === null || raw === '') return fallback;
  if (typeof raw === 'string') {
    try {
      return JSON.parse(raw) as T;
    } catch {
      return fallback;
    }
  }
  return raw as T;
}

const SignInMethodsFieldSchema = z.preprocess((raw) => {
  const parsed = parseJsonFallback(raw, DEFAULT_SIGNIN_METHODS);
  return Array.isArray(parsed) && parsed.length > 0 ? parsed : DEFAULT_SIGNIN_METHODS;
}, z.array(SignInMethodItemSchema));

const UsernamePolicyFieldSchema = z.preprocess(
  (raw) => parseJsonFallback(raw, DEFAULT_USERNAME_POLICY),
  UsernamePolicySchema
);

export const LoginConfigSchema = z.object({
  register_enable: IntegerLikeSchema.default(1),
  captcha_enable: IntegerLikeSchema.default(1),
  captcha_type: IntegerLikeSchema.default(0),
  avatar: z.string().default(''),
  role_id: z.union([IntegerLikeSchema, z.null()]).default(null),
  group_ids: StringArrayLikeSchema.default([]),
  i18n_switch: BooleanLikeSchema.default(false),
  default_language: z.string().default('zh-CN'),
  projectName: z.string().default('Cool Platform'),
  // 品牌定制
  brand_color: z.string().default('#18181B'),
  logo_url: z.string().default(''),
  favicon_url: z.string().default(''),
  dark_mode_enable: BooleanLikeSchema.default(true),
  custom_css: z.string().default(''),
  // 注册与登录策略
  signup_identifiers: StringArrayLikeSchema.default(['username']),
  signup_require_password: BooleanLikeSchema.default(true),
  signup_verify_required: BooleanLikeSchema.default(false),
  signin_methods: SignInMethodsFieldSchema.default(DEFAULT_SIGNIN_METHODS),
  forgot_password_methods: StringArrayLikeSchema.default(['email']),
  social_login_enable: BooleanLikeSchema.default(true),
  passkey_enable: BooleanLikeSchema.default(false),
  sso_enable: BooleanLikeSchema.default(false),
  username_policy: UsernamePolicyFieldSchema.default(DEFAULT_USERNAME_POLICY),
  unknown_session_redirect_url: z.string().default(''),
  // 内容与合规
  terms_of_use_url: z.string().default(''),
  privacy_policy_url: z.string().default(''),
  agree_to_terms_policy: AgreeToTermsPolicySchema.catch('manual').default('manual'),
  support_email: z.string().default(''),
  support_website_url: z.string().default(''),
  auto_detect_language: BooleanLikeSchema.default(true),
  // MFA 配置
  mfa_enable: IntegerLikeSchema.default(2),
  mfa_trigger_new_device: IntegerLikeSchema.default(1),
  mfa_trigger_new_ip: IntegerLikeSchema.default(0),
  mfa_trigger_blacklist: IntegerLikeSchema.default(1),
  mfa_risk_threshold: IntegerLikeSchema.default(50),
  mfa_sensitive_actions: StringArrayLikeSchema.default(['transfer', 'delete_account']),
  mfa_methods: StringArrayLikeSchema.default(['totp', 'backup_code']),
  mfa_trust_days: IntegerLikeSchema.default(30),
});

export const StorageConfigSchema = z.object({
  access_key: z.string().default(''),
  secret_key: z.string().default(''),
  endpoint: z.string().default(''),
  use_ssl: IntegerLikeSchema.default(2),
  bucket: z.string().default(''),
  region: z.string().default(''),
});

export const SecurityConfigSchema = z.object({
  ip_blacklist: z.array(z.string()).default([]),
  ip_whitelist: z.array(z.string()).default([]),
  max_login_attempts: IntegerLikeSchema.default(5),
  lockout_duration: IntegerLikeSchema.default(30),
  session_timeout: IntegerLikeSchema.default(120),
  password_min_length: IntegerLikeSchema.default(8),
  password_require_special: BooleanLikeSchema.default(false),
  password_history_count: IntegerLikeSchema.default(5),
  password_max_age_days: IntegerLikeSchema.default(90),
  password_reminder_days: IntegerLikeSchema.default(14),
  password_expire_action: z.enum(['enforce', 'remind']).catch('enforce').default('enforce'),
});

export const EmailTemplateItemSchema = z.object({
  code: z.string(),
  name: z.string(),
  subject: z.string().default(''),
  content: z.string().default(''),
  enabled: BooleanLikeSchema.default(true),
  variables: z.string().default(''),
  description: z.string().default(''),
});

export type EmailTemplateItem = z.infer<typeof EmailTemplateItemSchema>;

function iamHtmlMail(headerTitle: string, bodyHtml: string): string {
  return (
    `<div style="background:#f8fafc;padding:24px 16px;font-family:-apple-system,BlinkMacSystemFont,'Segoe UI',Roboto,sans-serif;color:#1e293b;">` +
    `<div style="max-width:560px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:10px;overflow:hidden;">` +
    `<div style="background:#1e293b;padding:18px 24px;color:#ffffff;font-size:16px;font-weight:600;">{{.client_name}}` +
    `<span style="font-weight:400;font-size:13px;color:#cbd5e1;margin-left:8px;">· ${headerTitle}</span></div>` +
    `<div style="padding:24px;font-size:14px;line-height:1.7;color:#334155;">${bodyHtml}` +
    `<div style="margin-top:24px;padding-top:16px;border-top:1px solid #e2e8f0;font-size:12px;color:#64748b;text-align:right;">` +
    `<div>{{.client_name}}</div><div>{{.now_time}}</div></div></div></div></div>`
  );
}

const IAM_CODE_BLOCK =
  `<div style="margin:16px 0;padding:14px 18px;background:#f1f5f9;border-radius:8px;text-align:center;font-family:ui-monospace,SFMono-Regular,Menlo,monospace;font-size:24px;font-weight:700;letter-spacing:4px;color:#0f172a;">{{.code}}</div>`;

export const DEFAULT_EMAIL_TEMPLATES: EmailTemplateItem[] = [
  {
    code: 'verify_code',
    name: '登录验证',
    subject: '{{.client_name}} 登录验证码：{{.code}}',
    content: iamHtmlMail(
      '登录验证',
      `<p>尊敬的 {{.username}}：</p><p>您正在使用邮箱验证码登录 {{.client_name}}，本次验证码为：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请勿泄露给他人。如非本人操作，请忽略此邮件。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '当用户选择邮箱验证码登录时，都会发送此电子邮件。',
  },
  {
    code: 'bind_email',
    name: '绑定邮箱',
    subject: '{{.client_name}} 绑定邮箱验证',
    content: iamHtmlMail(
      '绑定邮箱',
      `<p>尊敬的 {{.username}}：</p><p>您正在将此邮箱绑定至 {{.client_name}} 账号，请填写以下验证码完成绑定：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请妥善保管并尽快验证。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '每当用户绑定邮箱时，都会发送此电子邮件。',
  },
  {
    code: 'change_email',
    name: '修改绑定邮箱',
    subject: '{{.client_name}} 更换绑定邮箱验证',
    content: iamHtmlMail(
      '修改绑定邮箱',
      `<p>尊敬的 {{.username}}：</p><p>您正在修改账号绑定邮箱，请使用以下验证码确认本次变更：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效。若非本人操作，请立即检查账号安全。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '每当用户需要修改绑定邮箱、发送验证码时，都会发送此电子邮件。',
  },
  {
    code: 'forgot_password',
    name: '忘记密码',
    subject: '{{.client_name}} 找回密码验证码',
    content: iamHtmlMail(
      '找回密码',
      `<p>尊敬的 {{.username}}：</p><p>您申请重置登录密码，请使用以下验证码继续操作：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，如非本人发起请忽略本邮件。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '每当用户忘记密码需要重置时，都会发送此电子邮件。',
  },
  {
    code: 'password_reset',
    name: '重置密码链接',
    subject: '重置您在 {{.client_name}} 的密码',
    content: iamHtmlMail(
      '重置密码',
      `<p>尊敬的 {{.username}}：</p><p>您申请通过邮件链接重置登录密码，请点击下方按钮继续：</p><p style="margin:20px 0;"><a href="{{.reset_link}}" style="display:inline-block;padding:10px 20px;background:#2563eb;color:#ffffff;text-decoration:none;border-radius:6px;font-weight:500;">立即重置密码</a></p><p style="color:#64748b;font-size:12px;word-break:break-all;">如按钮无法点击，请复制链接到浏览器打开：{{.reset_link}}</p>`
    ),
    enabled: true,
    variables: '[client_name,username,reset_link,now_time]',
    description: '当通过重置链接找回密码时，都会发送此电子邮件。',
  },
  {
    code: 'change_password',
    name: '修改密码',
    subject: '{{.client_name}} 修改密码安全验证',
    content: iamHtmlMail(
      '修改密码',
      `<p>尊敬的 {{.username}}：</p><p>您正在修改当前账号的登录密码，请填写以下验证码完成身份确认：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请勿转告他人。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '每当用户要求更改密码时，都会发送此电子邮件。',
  },
  {
    code: 'password_reset_success',
    name: '重置密码成功',
    subject: '{{.client_name}} 密码修改成功通知',
    content: iamHtmlMail(
      '安全通知',
      `<p>尊敬的 {{.username}}：</p><p>您的账号密码已重置或修改成功。</p><p style="color:#64748b;font-size:13px;">如果这不是您本人的操作，请立即联系租户管理员并重新设置强密码。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,now_time]',
    description: '每当管理员或用户重置密码成功时，都会发送此电子邮件。',
  },
  {
    code: 'password_expire',
    name: '密码即将到期提醒',
    subject: '{{.client_name}} 密码即将过期提醒',
    content: iamHtmlMail(
      '密码有效期提醒',
      `<p>尊敬的 {{.username}}：</p><p>您的登录密码将于 <strong>{{.expire_days}} 天</strong> 后过期。为保障账号正常使用与安全，请尽快登录系统更新密码。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,expire_days,now_time]',
    description: '用户距离上次修改密码有效期即将过期时，都会发送此电子邮件。',
  },
  {
    code: 'welcome',
    name: '欢迎邮件',
    subject: '欢迎加入 {{.client_name}}',
    content: iamHtmlMail(
      '欢迎加入',
      `<p>尊敬的 {{.username}}：</p><p>欢迎加入 {{.client_name}}！您的企业身份账号已就绪，现在即可登录使用平台应用与服务。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,now_time]',
    description: '一旦用户验证其电子邮件地址或首次注册登录时，将发送此电子邮件。',
  },
  {
    code: 'mfa_verify',
    name: '多因素认证验证',
    subject: '{{.client_name}} 多因素安全验证码',
    content: iamHtmlMail(
      '多因素认证',
      `<p>尊敬的 {{.username}}：</p><p>您正在执行高风险操作或新设备登录二次验证，一次性验证码如下：</p>${IAM_CODE_BLOCK}<p style="color:#64748b;font-size:13px;">验证码 {{.expire_minutes}} 分钟内有效，请确保当前操作由本人发起。</p>`
    ),
    enabled: true,
    variables: '[client_name,username,code,expire_minutes,now_time]',
    description: '每当触发多因素认证或敏感操作二次校验时，都会发送此电子邮件。',
  },
];

const EmailTemplatesFieldSchema = z.preprocess((raw) => {
  const parsed = parseJsonFallback<EmailTemplateItem[]>(raw, DEFAULT_EMAIL_TEMPLATES);
  return Array.isArray(parsed) && parsed.length > 0 ? parsed : DEFAULT_EMAIL_TEMPLATES;
}, z.array(EmailTemplateItemSchema));

export const EmailConfigSchema = z.object({
  provider: z.enum(['smtp']).default('smtp'),
  from_address: z.string().default(''),
  from_name: z.string().default(''),
  smtp_host: z.string().default(''),
  smtp_port: IntegerLikeSchema.default(465),
  smtp_username: z.string().default(''),
  smtp_password: z.string().default(''),
  smtp_use_tls: BooleanLikeSchema.default(true),
  templates: EmailTemplatesFieldSchema.default(() => DEFAULT_EMAIL_TEMPLATES),
});

export const SmsConfigSchema = z.object({
  provider: z.enum(['aliyun', 'tencent', 'huawei']).default('aliyun'),
  aliyun_access_key_id: z.string().default(''),
  aliyun_access_key_secret: z.string().default(''),
  aliyun_region: z.string().default('cn-hangzhou'),
  aliyun_sign_name: z.string().default(''),
  tencent_secret_id: z.string().default(''),
  tencent_secret_key: z.string().default(''),
  tencent_region: z.string().default('ap-guangzhou'),
  tencent_app_id: z.string().default(''),
  tencent_sign_name: z.string().default(''),
  huawei_app_key: z.string().default(''),
  huawei_app_secret: z.string().default(''),
  huawei_region: z.string().default('cn-north-4'),
  huawei_sender: z.string().default(''),
  code_length: IntegerLikeSchema.default(6),
  expire_minutes: IntegerLikeSchema.default(5),
  max_send_per_hour: IntegerLikeSchema.default(3),
  max_verify_per_day: IntegerLikeSchema.default(10),
  scene_codes: z.record(z.string(), z.string()).default({}),
});

export type BasicConfig = z.infer<typeof BasicConfigSchema>;
export type LoginConfig = z.infer<typeof LoginConfigSchema>;
export type StorageConfig = z.infer<typeof StorageConfigSchema>;
export type SecurityConfig = z.infer<typeof SecurityConfigSchema>;
export type EmailConfig = z.infer<typeof EmailConfigSchema>;
export type SmsConfig = z.infer<typeof SmsConfigSchema>;

type GroupConfigMap = {
  [CONFIG_GROUP_BASIC]: BasicConfig;
  [CONFIG_GROUP_LOGIN]: LoginConfig;
  [CONFIG_GROUP_STORAGE]: StorageConfig;
  [CONFIG_GROUP_SECURITY]: SecurityConfig;
  [CONFIG_GROUP_EMAIL]: EmailConfig;
  [CONFIG_GROUP_SMS]: SmsConfig;
};

const basicEntries: ConfigEntry[] = [
  {
    field: 'basicName',
    key: 'basic.basic_name',
    type: 'string',
    defaultValue: '',
    name: '网站名称',
    tip: '网站名称将显示在浏览器标签页和登录页面。',
    sort: 1,
  },
  {
    field: 'basicLogo',
    key: 'basic.basic_logo',
    type: 'string',
    defaultValue: '',
    name: '网站 Logo',
    tip: '网站 Logo 图片地址。',
    sort: 2,
  },
  {
    field: 'basicDomain',
    key: 'basic.basic_domain',
    type: 'string',
    defaultValue: '',
    name: '网站域名',
    tip: '完整的网站访问地址。',
    sort: 3,
  },
  {
    field: 'basicCopyright',
    key: 'basic.basic_copyright',
    type: 'string',
    defaultValue: '',
    name: '版权信息',
    tip: '显示在页面底部的版权信息。',
    sort: 4,
  },
  {
    field: 'basicIcpCode',
    key: 'basic.basic_icp_code',
    type: 'string',
    defaultValue: '',
    name: '备案编号',
    tip: '网站 ICP 备案号。',
    sort: 5,
  },
];

const loginEntries: ConfigEntry[] = [
  {
    field: 'register_enable',
    key: 'login.register_enable',
    type: 'int',
    defaultValue: 1,
    name: '注册开关',
    tip: '控制用户是否可以自助注册。',
    sort: 1,
  },
  {
    field: 'captcha_enable',
    key: 'login.captcha_enable',
    type: 'int',
    defaultValue: 1,
    name: '登录验证码',
    tip: '登录流程是否启用验证码校验。',
    sort: 2,
  },
  {
    field: 'captcha_type',
    key: 'login.captcha_type',
    type: 'int',
    defaultValue: 0,
    name: '验证码方式',
    tip: '选择固定验证码类型，或随机从全部类型中选取。',
    sort: 3,
  },
  {
    field: 'avatar',
    key: 'login.avatar',
    type: 'string',
    defaultValue: '',
    name: '默认注册头像',
    tip: '新注册用户默认使用的头像。',
    sort: 4,
  },
  {
    field: 'role_id',
    key: 'login.role_id',
    type: 'int',
    defaultValue: null,
    name: '默认注册角色',
    tip: '新用户会自动绑定到选定角色。',
    sort: 5,
  },
  {
    field: 'group_ids',
    key: 'login.group_ids',
    type: 'array',
    defaultValue: [],
    name: '默认注册用户组',
    tip: '新用户会自动加入选定的用户组。',
    sort: 7,
  },
  {
    field: 'i18n_switch',
    key: 'login.i18n_switch',
    type: 'bool',
    defaultValue: false,
    name: '国际化开关',
    tip: '是否显示语言切换入口。',
    sort: 8,
  },
  {
    field: 'default_language',
    key: 'login.default_language',
    type: 'string',
    defaultValue: 'zh-CN',
    name: '默认语言',
    tip: '默认界面语言。',
    sort: 11,
  },
  {
    field: 'projectName',
    key: 'login.project_name',
    type: 'string',
    defaultValue: 'Cool Platform',
    name: '项目名称',
    tip: '登录页和导航中显示的项目名。',
    sort: 12,
  },
  // MFA 配置
  {
    field: 'mfa_enable',
    key: 'login.mfa_enable',
    type: 'int',
    defaultValue: 2,
    name: 'MFA 策略开关',
    tip: '是否启用自适应 MFA 策略评估。',
    sort: 17,
  },
  {
    field: 'mfa_trigger_new_device',
    key: 'login.mfa_trigger_new_device',
    type: 'int',
    defaultValue: 1,
    name: '新设备触发',
    tip: '检测到新设备时触发 MFA。',
    sort: 18,
  },
  {
    field: 'mfa_trigger_new_ip',
    key: 'login.mfa_trigger_new_ip',
    type: 'int',
    defaultValue: 0,
    name: '新 IP 触发',
    tip: '检测到新 IP 地址时触发 MFA。',
    sort: 19,
  },
  {
    field: 'mfa_trigger_blacklist',
    key: 'login.mfa_trigger_blacklist',
    type: 'int',
    defaultValue: 1,
    name: '黑名单触发',
    tip: 'IP 在黑名单时强制触发 MFA。',
    sort: 20,
  },
  {
    field: 'mfa_risk_threshold',
    key: 'login.mfa_risk_threshold',
    type: 'int',
    defaultValue: 50,
    name: '风险评分阈值',
    tip: '风险评分超过阈值时触发 MFA（0-100）。',
    sort: 21,
  },
  {
    field: 'mfa_sensitive_actions',
    key: 'login.mfa_sensitive_actions',
    type: 'array',
    defaultValue: ['transfer', 'delete_account'],
    name: '敏感操作列表',
    tip: '执行敏感操作时强制触发 MFA。',
    sort: 22,
  },
  {
    field: 'mfa_methods',
    key: 'login.mfa_methods',
    type: 'array',
    defaultValue: ['totp'],
    name: '验证方式',
    tip: '允许的 MFA 验证方式。',
    sort: 23,
  },
  {
    field: 'mfa_trust_days',
    key: 'login.mfa_trust_days',
    type: 'int',
    defaultValue: 30,
    name: '信任天数',
    tip: '可信设备有效期（天）。',
    sort: 24,
  },
  // 品牌定制
  {
    field: 'brand_color',
    key: 'login.brand_color',
    type: 'string',
    defaultValue: '#18181B',
    name: '品牌颜色',
    tip: '登录页主按钮与强调元素主题色。',
    sort: 25,
  },
  {
    field: 'logo_url',
    key: 'login.logo_url',
    type: 'string',
    defaultValue: '',
    name: '登录页 Logo URL',
    tip: '自定义登录与注册页展示的品牌 Logo URL。',
    sort: 26,
  },
  {
    field: 'favicon_url',
    key: 'login.favicon_url',
    type: 'string',
    defaultValue: '',
    name: 'Favicon URL',
    tip: '登录页浏览器标签页图标 URL。',
    sort: 27,
  },
  {
    field: 'dark_mode_enable',
    key: 'login.dark_mode_enable',
    type: 'bool',
    defaultValue: true,
    name: '开启深色模式',
    tip: '是否允许用户在登录页切换深色外观。',
    sort: 28,
  },
  {
    field: 'custom_css',
    key: 'login.custom_css',
    type: 'string',
    defaultValue: '',
    name: '自定义 CSS',
    tip: '用于覆盖登录页界面样式的自定义 CSS 规则。',
    sort: 29,
  },
  // 注册与登录策略
  {
    field: 'signup_identifiers',
    key: 'login.signup_identifiers',
    type: 'array',
    defaultValue: ['username'],
    name: '注册标识',
    tip: '创建新账号时要求填写的注册标识列表。',
    sort: 30,
  },
  {
    field: 'signup_require_password',
    key: 'login.signup_require_password',
    type: 'bool',
    defaultValue: true,
    name: '注册时创建密码',
    tip: '用户自助注册时是否必须设置密码。',
    sort: 31,
  },
  {
    field: 'signup_verify_required',
    key: 'login.signup_verify_required',
    type: 'bool',
    defaultValue: false,
    name: '注册验证标识',
    tip: '使用邮箱或手机号注册时是否要求验证。',
    sort: 32,
  },
  {
    field: 'signin_methods',
    key: 'login.signin_methods',
    type: 'json',
    defaultValue: DEFAULT_SIGNIN_METHODS,
    name: '登录标识与认证方式',
    tip: '配置允许的登录标识及对应的密码/验证码认证方式。',
    sort: 33,
  },
  {
    field: 'forgot_password_methods',
    key: 'login.forgot_password_methods',
    type: 'array',
    defaultValue: ['email'],
    name: '忘记密码验证方式',
    tip: '用户重置密码时可用的验证码渠道。',
    sort: 34,
  },
  {
    field: 'social_login_enable',
    key: 'login.social_login_enable',
    type: 'bool',
    defaultValue: true,
    name: '社交登录开关',
    tip: '是否在登录页展示第三方社交登录入口。',
    sort: 35,
  },
  {
    field: 'passkey_enable',
    key: 'login.passkey_enable',
    type: 'bool',
    defaultValue: false,
    name: '通行密钥登录',
    tip: '是否允许通过 WebAuthn / Passkeys 免密登录。',
    sort: 36,
  },
  {
    field: 'sso_enable',
    key: 'login.sso_enable',
    type: 'bool',
    defaultValue: false,
    name: '启用企业单点登录（SSO）',
    tip: '是否允许企业用户通过 SAML/OIDC 连接器单点登录。',
    sort: 37,
  },
  {
    field: 'username_policy',
    key: 'login.username_policy',
    type: 'json',
    defaultValue: DEFAULT_USERNAME_POLICY,
    name: '用户名策略',
    tip: '定义用户名长度、字符集与大小写规则。',
    sort: 38,
  },
  {
    field: 'unknown_session_redirect_url',
    key: 'login.unknown_session_redirect_url',
    type: 'string',
    defaultValue: '',
    name: '未知会话重定向 URL',
    tip: '登录会话缺失或过期时引导用户返回的地址。',
    sort: 39,
  },
  // 内容与合规
  {
    field: 'terms_of_use_url',
    key: 'login.terms_of_use_url',
    type: 'string',
    defaultValue: '',
    name: '使用条款 URL',
    tip: '登录与注册页展示的使用条款链接地址。',
    sort: 40,
  },
  {
    field: 'privacy_policy_url',
    key: 'login.privacy_policy_url',
    type: 'string',
    defaultValue: '',
    name: '隐私政策 URL',
    tip: '登录与注册页展示的隐私政策链接地址。',
    sort: 41,
  },
  {
    field: 'agree_to_terms_policy',
    key: 'login.agree_to_terms_policy',
    type: 'string',
    defaultValue: 'manual',
    name: '同意条款策略',
    tip: '控制登录和注册流程中用户同意条款的交互策略。',
    sort: 42,
  },
  {
    field: 'support_email',
    key: 'login.support_email',
    type: 'string',
    defaultValue: '',
    name: '支持电子邮箱',
    tip: '在登录页与异常提示中展示的支持联系邮箱。',
    sort: 43,
  },
  {
    field: 'support_website_url',
    key: 'login.support_website_url',
    type: 'string',
    defaultValue: '',
    name: '支持网站 URL',
    tip: '帮助中心或工单支持页面的链接地址。',
    sort: 44,
  },
  {
    field: 'auto_detect_language',
    key: 'login.auto_detect_language',
    type: 'bool',
    defaultValue: true,
    name: '自动检测语言',
    tip: '是否根据终端用户浏览器首选语言自动匹配界面语言。',
    sort: 45,
  },
];

const storageEntries: ConfigEntry[] = [
  {
    field: 'access_key',
    key: 'storage.access_key',
    type: 'string',
    defaultValue: '',
    name: 'AccessKey ID',
    tip: '对象存储 AccessKey ID。',
    sort: 1,
  },
  {
    field: 'secret_key',
    key: 'storage.secret_key',
    type: 'string',
    defaultValue: '',
    name: 'AccessKey Secret',
    tip: '对象存储 AccessKey Secret。',
    sort: 2,
  },
  {
    field: 'endpoint',
    key: 'storage.endpoint',
    type: 'string',
    defaultValue: '',
    name: 'Endpoint',
    tip: '对象存储服务地址。',
    sort: 3,
  },
  {
    field: 'use_ssl',
    key: 'storage.use_ssl',
    type: 'int',
    defaultValue: 2,
    name: 'SSL',
    tip: '对象存储是否启用 SSL。',
    sort: 4,
  },
  {
    field: 'bucket',
    key: 'storage.bucket',
    type: 'string',
    defaultValue: '',
    name: '存储桶名称',
    tip: '对象存储 Bucket 名称。',
    sort: 5,
  },
  {
    field: 'region',
    key: 'storage.region',
    type: 'string',
    defaultValue: '',
    name: '区域',
    tip: '对象存储区域，如 us-east-1。',
    sort: 6,
  },
];

const securityEntries: ConfigEntry[] = [
  {
    field: 'ip_blacklist',
    key: 'security.ip_blacklist',
    type: 'array',
    defaultValue: [],
    name: 'IP 黑名单',
    tip: '被封禁的 IP 地址列表，每行一个 IP 或 CIDR。',
    sort: 1,
  },
  {
    field: 'ip_whitelist',
    key: 'security.ip_whitelist',
    type: 'array',
    defaultValue: [],
    name: 'IP 白名单',
    tip: '免于安全检查的 IP 地址列表，每行一个 IP 或 CIDR。',
    sort: 2,
  },
  {
    field: 'max_login_attempts',
    key: 'security.max_login_attempts',
    type: 'int',
    defaultValue: 5,
    name: '最大登录尝试',
    tip: '连续登录失败超过此次数后锁定账户。',
    sort: 3,
  },
  {
    field: 'lockout_duration',
    key: 'security.lockout_duration',
    type: 'int',
    defaultValue: 30,
    name: '锁定时长',
    tip: '账户锁定持续时间（分钟）。',
    sort: 4,
  },
  {
    field: 'session_timeout',
    key: 'security.session_timeout',
    type: 'int',
    defaultValue: 120,
    name: '会话超时',
    tip: '会话空闲超时时间（分钟）。',
    sort: 5,
  },
  {
    field: 'password_min_length',
    key: 'security.password_min_length',
    type: 'int',
    defaultValue: 8,
    name: '密码最小长度',
    tip: '用户密码的最小字符数。',
    sort: 6,
  },
  {
    field: 'password_require_special',
    key: 'security.password_require_special',
    type: 'bool',
    defaultValue: false,
    name: '密码需含特殊字符',
    tip: '密码是否必须包含特殊字符。',
    sort: 7,
  },
  {
    field: 'password_history_count',
    key: 'security.password_history_count',
    type: 'int',
    defaultValue: 5,
    name: '密码历史数量',
    tip: '禁止用户复用的近期密码数量，0 表示关闭历史检查。',
    sort: 8,
  },
  {
    field: 'password_max_age_days',
    key: 'security.password_max_age_days',
    type: 'int',
    defaultValue: 90,
    name: '密码有效期',
    tip: '密码最长使用天数，0 表示关闭到期提醒。',
    sort: 9,
  },
  {
    field: 'password_reminder_days',
    key: 'security.password_reminder_days',
    type: 'int',
    defaultValue: 14,
    name: '到期提醒',
    tip: '密码到期前多少天开始提醒用户。',
    sort: 10,
  },
  {
    field: 'password_expire_action',
    key: 'security.password_expire_action',
    type: 'string',
    defaultValue: 'enforce',
    name: '密码到期处理方式',
    tip: '密码到期后的处理方式：enforce（登录时强制修改密码）或 remind（仅登录后提醒）。',
    sort: 11,
  },
];

const emailEntries: ConfigEntry[] = [
  {
    field: 'provider',
    key: 'email.provider',
    type: 'string',
    defaultValue: 'smtp',
    name: '邮件服务商',
    tip: '邮件发送渠道：smtp。',
    sort: 2,
  },
  {
    field: 'from_address',
    key: 'email.from_address',
    type: 'string',
    defaultValue: '',
    name: '发件邮箱',
    tip: '发件人邮箱地址。',
    sort: 3,
  },
  {
    field: 'from_name',
    key: 'email.from_name',
    type: 'string',
    defaultValue: '',
    name: '发件人名称',
    tip: '收件方显示的发件人名称。',
    sort: 4,
  },
  {
    field: 'smtp_host',
    key: 'email.smtp_host',
    type: 'string',
    defaultValue: '',
    name: 'SMTP 服务器',
    tip: 'SMTP 主机地址。',
    sort: 5,
  },
  {
    field: 'smtp_port',
    key: 'email.smtp_port',
    type: 'int',
    defaultValue: 465,
    name: 'SMTP 端口',
    tip: 'SMTP 服务端口。',
    sort: 6,
  },
  {
    field: 'smtp_username',
    key: 'email.smtp_username',
    type: 'string',
    defaultValue: '',
    name: 'SMTP 用户名',
    tip: 'SMTP 登录用户名。',
    sort: 7,
  },
  {
    field: 'smtp_password',
    key: 'email.smtp_password',
    type: 'string',
    defaultValue: '',
    name: 'SMTP 密码/授权码',
    tip: 'SMTP 登录密码或客户端授权码。',
    sort: 8,
  },
  {
    field: 'smtp_use_tls',
    key: 'email.smtp_use_tls',
    type: 'bool',
    defaultValue: true,
    name: '启用 TLS',
    tip: '是否启用 SSL/TLS 加密连接。',
    sort: 9,
  },
  {
    field: 'templates',
    key: 'email.templates',
    type: 'json',
    defaultValue: DEFAULT_EMAIL_TEMPLATES,
    name: '邮件场景模板',
    tip: '固定 IAM 业务场景的 HTML 邮件模板配置。',
    sort: 10,
  },
];

const smsEntries: ConfigEntry[] = [
  {
    field: 'provider',
    key: 'sms.provider',
    type: 'string',
    defaultValue: 'aliyun',
    name: '短信服务商',
    tip: '短信发送渠道：aliyun、tencent 或 huawei。',
    sort: 2,
  },
  {
    field: 'aliyun_access_key_id',
    key: 'sms.aliyun_access_key_id',
    type: 'string',
    defaultValue: '',
    name: '阿里云 AccessKey ID',
    tip: '阿里云短信 AccessKey ID。',
    sort: 3,
  },
  {
    field: 'aliyun_access_key_secret',
    key: 'sms.aliyun_access_key_secret',
    type: 'string',
    defaultValue: '',
    name: '阿里云 AccessKey Secret',
    tip: '阿里云短信 AccessKey Secret。',
    sort: 4,
  },
  {
    field: 'aliyun_region',
    key: 'sms.aliyun_region',
    type: 'string',
    defaultValue: 'cn-hangzhou',
    name: '阿里云地域',
    tip: '阿里云短信服务地域。',
    sort: 5,
  },
  {
    field: 'aliyun_sign_name',
    key: 'sms.aliyun_sign_name',
    type: 'string',
    defaultValue: '',
    name: '阿里云短信签名',
    tip: '阿里云审核通过的短信签名名称。',
    sort: 6,
  },
  {
    field: 'tencent_secret_id',
    key: 'sms.tencent_secret_id',
    type: 'string',
    defaultValue: '',
    name: '腾讯云 SecretId',
    tip: '腾讯云短信 SecretId。',
    sort: 7,
  },
  {
    field: 'tencent_secret_key',
    key: 'sms.tencent_secret_key',
    type: 'string',
    defaultValue: '',
    name: '腾讯云 SecretKey',
    tip: '腾讯云短信 SecretKey。',
    sort: 8,
  },
  {
    field: 'tencent_region',
    key: 'sms.tencent_region',
    type: 'string',
    defaultValue: 'ap-guangzhou',
    name: '腾讯云地域',
    tip: '腾讯云短信服务地域。',
    sort: 9,
  },
  {
    field: 'tencent_app_id',
    key: 'sms.tencent_app_id',
    type: 'string',
    defaultValue: '',
    name: '腾讯云 SdkAppId',
    tip: '腾讯云短信应用 ID。',
    sort: 10,
  },
  {
    field: 'tencent_sign_name',
    key: 'sms.tencent_sign_name',
    type: 'string',
    defaultValue: '',
    name: '腾讯云短信签名',
    tip: '腾讯云审核通过的短信签名内容。',
    sort: 11,
  },
  {
    field: 'huawei_app_key',
    key: 'sms.huawei_app_key',
    type: 'string',
    defaultValue: '',
    name: '华为云 AppKey',
    tip: '华为云短信应用 AppKey。',
    sort: 12,
  },
  {
    field: 'huawei_app_secret',
    key: 'sms.huawei_app_secret',
    type: 'string',
    defaultValue: '',
    name: '华为云 AppSecret',
    tip: '华为云短信应用 AppSecret。',
    sort: 13,
  },
  {
    field: 'huawei_region',
    key: 'sms.huawei_region',
    type: 'string',
    defaultValue: 'cn-north-4',
    name: '华为云地域',
    tip: '华为云短信服务地域。',
    sort: 14,
  },
  {
    field: 'huawei_sender',
    key: 'sms.huawei_sender',
    type: 'string',
    defaultValue: '',
    name: '华为云通道号',
    tip: '华为云短信国内签名通道号。',
    sort: 15,
  },
  {
    field: 'code_length',
    key: 'sms.code_length',
    type: 'int',
    defaultValue: 6,
    name: '验证码长度',
    tip: '短信验证码位数。',
    sort: 16,
  },
  {
    field: 'expire_minutes',
    key: 'sms.expire_minutes',
    type: 'int',
    defaultValue: 5,
    name: '有效期（分钟）',
    tip: '短信验证码有效时长（分钟）。',
    sort: 17,
  },
  {
    field: 'max_send_per_hour',
    key: 'sms.max_send_per_hour',
    type: 'int',
    defaultValue: 3,
    name: '每小时发送上限',
    tip: '单个手机号每小时最多发送验证码次数。',
    sort: 18,
  },
  {
    field: 'max_verify_per_day',
    key: 'sms.max_verify_per_day',
    type: 'int',
    defaultValue: 10,
    name: '每日验证上限',
    tip: '单个手机号每天最多尝试校验次数。',
    sort: 19,
  },
  {
    field: 'scene_codes',
    key: 'sms.scene_codes',
    type: 'json',
    defaultValue: {},
    name: '发送场景模板编码',
    tip: '各业务场景对应的短信服务商模板 ID / CODE 映射。',
    sort: 20,
  },
];

function normalizeConfigValue(item?: NormalizedConfigurationItem) {
  if (!item) return '';
  return item.config_value || item.default_value || '';
}

function parseArrayValue(value: string): string[] {
  if (!value) return [];
  try {
    const parsed = JSON.parse(value);
    if (Array.isArray(parsed)) {
      return parsed.map((item) => String(item));
    }
  } catch {
    return value
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean);
  }
  return [];
}

function parseByType(type: ConfigValueType, value: string, fallback: unknown) {
  if (value === '') return fallback;

  switch (type) {
    case 'int': {
      const parsed = Number(value);
      return Number.isNaN(parsed) ? fallback : Math.trunc(parsed);
    }
    case 'bool': {
      const normalized = value.trim().toLowerCase();
      return normalized === 'true' || normalized === '1';
    }
    case 'array':
      return parseArrayValue(value);
    case 'json':
      try {
        return JSON.parse(value);
      } catch {
        return fallback;
      }
    default:
      return value;
  }
}

function serializeByType(type: ConfigValueType, value: unknown) {
  switch (type) {
    case 'int':
      return value == null ? '' : String(value);
    case 'bool':
      return String(Boolean(value));
    case 'array':
      return JSON.stringify(Array.isArray(value) ? value : []);
    case 'json':
      return JSON.stringify(value ?? {});
    default:
      return value == null ? '' : String(value);
  }
}

function indexItems(items: NormalizedConfigurationItem[]) {
  return new Map(items.map((item) => [item.key, item]));
}

function parseSimpleGroup<T>(
  items: NormalizedConfigurationItem[],
  entries: ConfigEntry[],
  schema: z.ZodType<T>
) {
  const indexed = indexItems(items);
  const values: Record<string, unknown> = {};
  for (const entry of entries) {
    const rawValue = normalizeConfigValue(indexed.get(entry.key));
    values[entry.field] = parseByType(entry.type, rawValue, entry.defaultValue);
  }
  return schema.parse(values);
}

function buildSimpleGroupBatch(
  group: ConfigGroup,
  values: Record<string, unknown>,
  entries: ConfigEntry[]
) {
  return entries.map(
    (entry): BatchUpdateItem => ({
      group,
      name: entry.name,
      type: entry.type,
      key: entry.key,
      config_value: serializeByType(entry.type, values[entry.field]),
      default_value: serializeByType(entry.type, entry.defaultValue),
      sort: entry.sort,
      tip: entry.tip,
      is_default: true,
      status: 1,
    })
  );
}

export function parseGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup,
  items: unknown
): GroupConfigMap[TGroup] {
  const parsed = ConfigurationListSchema.parse(items);
  const list = parsed.items;

  switch (group) {
    case CONFIG_GROUP_BASIC:
      return parseSimpleGroup(list, basicEntries, BasicConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_LOGIN:
      return parseSimpleGroup(list, loginEntries, LoginConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_STORAGE:
      return parseSimpleGroup(list, storageEntries, StorageConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_SECURITY:
      return parseSimpleGroup(
        list,
        securityEntries,
        SecurityConfigSchema
      ) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_EMAIL:
      return parseSimpleGroup(list, emailEntries, EmailConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_SMS:
      return parseSimpleGroup(list, smsEntries, SmsConfigSchema) as GroupConfigMap[TGroup];
    default:
      throw new Error(`Unsupported config group: ${String(group)}`);
  }
}

export function buildGroupBatchUpdate<TGroup extends ConfigGroup>(
  group: TGroup,
  values: GroupConfigMap[TGroup]
) {
  switch (group) {
    case CONFIG_GROUP_BASIC:
      return { items: buildSimpleGroupBatch(group, BasicConfigSchema.parse(values), basicEntries) };
    case CONFIG_GROUP_LOGIN:
      return { items: buildSimpleGroupBatch(group, LoginConfigSchema.parse(values), loginEntries) };
    case CONFIG_GROUP_STORAGE:
      return {
        items: buildSimpleGroupBatch(group, StorageConfigSchema.parse(values), storageEntries),
      };
    case CONFIG_GROUP_SECURITY:
      return {
        items: buildSimpleGroupBatch(group, SecurityConfigSchema.parse(values), securityEntries),
      };
    case CONFIG_GROUP_EMAIL:
      return {
        items: buildSimpleGroupBatch(group, EmailConfigSchema.parse(values), emailEntries),
      };
    case CONFIG_GROUP_SMS:
      return {
        items: buildSimpleGroupBatch(group, SmsConfigSchema.parse(values), smsEntries),
      };
    default:
      throw new Error(`Unsupported config group: ${String(group)}`);
  }
}
