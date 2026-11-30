/**
 * 风险等级
 */
export enum RiskLevel {
  RISK_LOW = 0,      // 低风险
  RISK_MEDIUM = 1,   // 中风险
  RISK_HIGH = 2,     // 高风险
}

/**
 * 验证步骤
 */
export enum VerificationStep {
  STEP_PASSWORD = 0,        // 输入密码
  STEP_CAPTCHA = 1,         // 行为验证码
  STEP_EMAIL_CODE = 2,      // 邮箱验证码
  STEP_SMS_CODE = 3,        // 短信验证码
  STEP_2FA = 4,             // 2FA验证
}

/**
 * 验证码类型
 */
export enum VerificationCodeType {
  VERIFICATION_CODE_TYPE_UNSPECIFIED = 0,
  VERIFICATION_CODE_TYPE_SMS = 1,         // 短信验证码
  VERIFICATION_CODE_TYPE_EMAIL = 2,       // 邮箱验证码
  VERIFICATION_CODE_TYPE_TOTP = 3,        // TOTP验证码
  VERIFICATION_CODE_TYPE_BACKUP_CODE = 4, // 备用码
}

/**
 * 标识类型
 */
export type IdentityType = 'email' | 'username' | 'mobile';

/**
 * 检查账号请求
 */
export interface CheckIdentityRequest {
  identity: string;
  captcha_key?: string;
  captcha_value?: string;
  /** 浏览器指纹，用于设备识别和风险评估 */
  device_fingerprint?: string;
}

/**
 * 检查账号响应
 * 安全设计：仅返回 session_token 和 next_step，不暴露任何身份关联信息，
 * 防止攻击者枚举账号是否存在。身份关联信息在密码验证成功后才返回。
 */
export interface CheckIdentityResponse {
  session_token: string;
  next_step: VerificationStep;
}

/**
 * 2FA启用请求
 */
export interface Enable2FARequest {
  method: 'totp' | 'sms' | 'email';
}

/**
 * 2FA启用响应（第一阶段：生成临时密钥和QR码）
 * 注意: secret 是临时密钥，仅在此步骤返回一次
 */
export interface Enable2FAResponse {
  /** TOTP临时密钥（用于VerifyAndEnable2FA） */
  secret: string;
  /** QR码PNG图片（base64编码） */
  qr_code_png: string;
}

/**
 * 验证并启用2FA请求（第二阶段）
 */
export interface VerifyAndEnable2FARequest {
  /** TOTP验证码（6位数字） */
  totp_code: string;
  /** 临时TOTP密钥（来自Enable2FA响应） */
  temp_secret: string;
}

/**
 * 验证并启用2FA响应
 * 注意: backup_codes 仅返回一次，需提示用户保存
 */
export interface VerifyAndEnable2FAResponse {
  /** 备用码列表 */
  backup_codes: string[];
}

/**
 * 2FA验证请求
 */
export interface Verify2FARequest {
  totp_code?: string;
  backup_code?: string;
  sms_code?: string;
  email_code?: string;
}

/**
 * 2FA验证响应
 */
export interface Verify2FAResponse {
  success: boolean;
}

/**
 * 2FA禁用请求
 */
export interface Disable2FARequest {
  code: string;                        // 验证码确认
}

/**
 * 备用码响应
 */
export interface BackupCodesResponse {
  backup_codes: string[];
}

/**
 * OAuth提供商信息
 */
export interface OAuthProvider {
  id: number;
  name: string;                        // dingtalk/wecom/feishu/wechat/qq
  display_name: string;                // 显示名称
  enabled: boolean;                    // 是否启用
}

/**
 * OAuth登录请求
 */
export interface OAuthLoginRequest {
  provider: string;                    // 提供商名称
  code: string;                        // 授权码
  state: string;                       // 状态码
  redirect_uri?: string;
}

/**
 * OAuth绑定请求
 */
export interface OAuthBindRequest {
  provider: string;
  code: string;
  state: string;
  redirect_uri?: string;
  identity?: string;                   // 要绑定的已有账号
  password?: string;                   // 已有账号密码
  create_new?: boolean;                // 是否创建新账号
}

/**
 * OAuth登录响应
 */
export interface OAuthLoginResponse {
  /** 是否已绑定 */
  bound: boolean;
  /** 是否新创建账号 */
  created?: boolean;
  /** 访问令牌 */
  access_token?: string;
  /** 刷新令牌 */
  refresh_token?: string;
  /** 过期时间（秒） */
  expires_in?: number;
  /** 会话 ID */
  session_id?: string;
}

export interface OAuthBindingInfo {
  provider: string;
  nickname?: string;
  created_at?: string;
  updated_at?: string;
  oauth_openid?: string;
}

export interface OAuthBindingsResponse {
  providers: OAuthProvider[];
  bindings: Record<string, OAuthBindingInfo>;
}
