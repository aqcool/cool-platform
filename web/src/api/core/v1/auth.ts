import { coreAlova } from '@/api/shared/alova';
import type {
  AuthLoginRequest,
  AuthLoginResponse,
  RefreshTokenRequest,
  RefreshTokenResponse,
  LoginSessionSet,
  CheckIdentityRequest,
  CheckIdentityResponse,
  Enable2FARequest,
  Enable2FAResponse,
  VerifyAndEnable2FARequest,
  VerifyAndEnable2FAResponse,
  Verify2FARequest,
  Verify2FAResponse,
  Disable2FARequest,
  BackupCodesResponse,
  OAuthLoginRequest,
  OAuthLoginResponse,
  OAuthBindRequest,
  OAuthBindingsResponse,
  OAuthProvider,
} from '@/api/shared/types';

/**
 * 用户登录
 * POST /v1/auth/login
 */
export function login(data: AuthLoginRequest) {
  return coreAlova.Post<AuthLoginResponse>('/v1/auth/login', data);
}

/**
 * 检查账号（登录前探测）
 * POST /v1/auth/check-identity
 */
export function checkIdentity(data: CheckIdentityRequest) {
  return coreAlova.Post<CheckIdentityResponse>('/v1/auth/check-identity', data);
}

/**
 * 用户登出
 * POST /v1/auth/logout
 */
export function logout() {
  return coreAlova.Post<void>('/v1/auth/logout', {});
}

/**
 * 登出所有设备
 * POST /v1/auth/logout-all
 */
export function logoutAll() {
  return coreAlova.Post<void>('/v1/auth/logout-all', {});
}

/**
 * 刷新Token
 * POST /v1/auth/refresh
 */
export function refreshToken(data: RefreshTokenRequest) {
  return coreAlova.Post<RefreshTokenResponse>('/v1/auth/refresh', data);
}

/**
 * 获取会话列表
 * GET /v1/auth/sessions
 */
export function listSessions(userId?: number) {
  return coreAlova.Get<LoginSessionSet>('/v1/auth/sessions', {
    params: userId ? { user_id: userId } : undefined,
  });
}

/**
 * 撤销会话
 * DELETE /v1/auth/sessions/{id}
 */
export function revokeSession(sessionId: number) {
  return coreAlova.Post<void>('/v1/auth/sessions/delete', { session_id: sessionId });
}

// ==================== 2FA相关API ====================

/**
 * 启用2FA（第一阶段）
 * POST /v1/auth/2fa/enable
 */
export function enable2FA(data: Enable2FARequest) {
  return coreAlova.Post<Enable2FAResponse>('/v1/auth/2fa/enable', data);
}

/**
 * 验证并启用2FA（第二阶段）
 * POST /v1/auth/2fa/verify-and-enable
 */
export function verifyAndEnable2FA(data: VerifyAndEnable2FARequest) {
  return coreAlova.Post<VerifyAndEnable2FAResponse>('/v1/auth/2fa/verify-and-enable', data);
}

/**
 * 验证2FA
 * POST /v1/auth/2fa/verify
 */
export function verify2FA(data: Verify2FARequest) {
  return coreAlova.Post<Verify2FAResponse>('/v1/auth/2fa/verify', data);
}

/**
 * 禁用2FA
 * POST /v1/auth/2fa/disable
 */
export function disable2FA(data: Disable2FARequest) {
  return coreAlova.Post<void>('/v1/auth/2fa/disable', data);
}

/**
 * 生成备用码
 * POST /v1/auth/2fa/backup-codes
 */
export function generateBackupCodes() {
  return coreAlova.Post<BackupCodesResponse>('/v1/auth/2fa/backup-codes', {});
}

// ==================== OAuth相关API ====================

/**
 * 获取OAuth提供商列表
 * GET /v1/oauth/providers
 */
export function listOAuthProviders() {
  return coreAlova.Get<{ providers: OAuthProvider[] }>('/v1/oauth/providers');
}

/**
 * 获取OAuth授权URL
 * GET /v1/oauth/auth-url/{provider}
 */
export function getOAuthAuthUrl(provider: string, redirectUri?: string) {
  return coreAlova.Get<{ auth_url: string }>(`/v1/oauth/auth-url/${provider}`, {
    params: redirectUri ? { redirect_uri: redirectUri } : undefined,
  });
}

/**
 * OAuth登录/回调
 * POST /v1/oauth/login
 */
export function oauthLogin(data: OAuthLoginRequest) {
  return coreAlova.Post<OAuthLoginResponse>('/v1/oauth/login', data);
}

// ==================== 验证码相关API ====================

/**
 * 发送短信验证码
 * POST /v1/auth/send-sms-code
 */
export function sendSmsCode(data: { mobile: string; event: string; session_token?: string }) {
  return coreAlova.Post<{ expires_in: number; masked_mobile: string }>('/v1/auth/send-sms-code', data);
}

/**
 * 发送邮箱验证码
 * POST /v1/auth/send-email-code
 */
export function sendEmailCode(data: { email: string; event: string; session_token?: string }) {
  return coreAlova.Post<{ expires_in: number; masked_email: string }>('/v1/auth/send-email-code', data);
}

// 兼容旧调用方式
export function sendVerificationCode(data: { identity: string; type: 'sms' | 'email'; session_token?: string }) {
  if (data.type === 'sms') {
    return sendSmsCode({ mobile: data.identity, event: 'login', session_token: data.session_token });
  }
  return sendEmailCode({ email: data.identity, event: 'login', session_token: data.session_token });
}

/**
 * 获取信任设备列表
 * GET /v1/auth/trusted-devices
 */
export function listTrustedDevices() {
  return coreAlova.Get<{ devices: Array<Record<string, unknown>> }>('/v1/auth/trusted-devices');
}

/**
 * 移除信任设备
 * DELETE /v1/auth/trusted-devices/{deviceId}
 */
export function removeTrustedDevice(deviceId: number) {
  return coreAlova.Post<void>('/v1/auth/trusted-devices/delete', { device_id: deviceId });
}

export function sendResetCode(data: { identity: string; captcha_key?: string; captcha_value?: string }) {
  return coreAlova.Post<void>('/v1/auth/send-reset-code', data);
}

export function resetPassword(data: { identity: string; code: string; new_password: string }) {
  return coreAlova.Post<void>('/v1/auth/reset-password', data);
}

export function register(data: {
  identity: string;
  code_type: number;
  verification_code: string;
  password: string;
  username?: string;
  captcha_key?: string;
  captcha_value?: string;
}) {
  return coreAlova.Post<{
    account_id: number;
    username: string;
    access_token: string;
    token_type: string;
    expires_in: number;
    refresh_token: string;
  }>('/v1/auth/register', data);
}

export function sendRegisterCode(data: { identity: string; captcha_key?: string; captcha_value?: string }) {
  return coreAlova.Post<void>('/v1/auth/send-register-code', data);
}

/**
 * OAuth账号绑定
 * POST /v1/oauth/bind
 */
export function oauthBind(data: OAuthBindRequest) {
  return coreAlova.Post<OAuthLoginResponse>('/v1/oauth/bind', data);
}

/**
 * 获取当前账号 OAuth 绑定状态
 * GET /v1/oauth/bindings
 */
export function listOAuthBindings() {
  return coreAlova.Get<OAuthBindingsResponse>('/v1/oauth/bindings');
}

/**
 * 解绑 OAuth 账号
 * DELETE /v1/oauth/bindings/{provider}
 */
export function unbindOAuthProvider(provider: string) {
  return coreAlova.Delete<void>(`/v1/oauth/bindings/${provider}`);
}
