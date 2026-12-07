import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  AuthLoginRequest,
  AuthLoginResponse,
  RefreshTokenRequest,
  RefreshTokenResponse,
  ListSessionsResponse,
  LoginSession,
  ListTrustedDevicesResponse,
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
} from '../../types/polaris/v1/auth';
import type {
  OAuthLoginRequest,
  OAuthLoginResponse,
  OAuthBindRequest,
  OAuthBindingsResponse,
  OAuthProvider,
} from '../../common-types';

/**
 * 用户登录
 * POST /v1/auth/login
 */
export function login(data: Pick<AuthLoginRequest, 'identity'> & Partial<AuthLoginRequest>) {
  return polarisAlova.Post<AuthLoginResponse>('/v1/auth/login', data, { meta: { auth: 'none' } });
}

/**
 * 检查账号（登录前探测）
 * POST /v1/auth/check-identity
 */
export function checkIdentity(data: CheckIdentityRequest) {
  return polarisAlova.Post<CheckIdentityResponse>('/v1/auth/check-identity', data, {
    meta: { auth: 'none' },
  });
}

/**
 * 用户登出
 * POST /v1/auth/logout
 */
export function logout() {
  return polarisAlova.Post<void>(
    '/v1/auth/logout',
    {},
    { meta: { refreshOnUnauthorized: false } }
  );
}

/**
 * 登出所有设备
 * POST /v1/auth/logout-all
 */
export function logoutAll() {
  return polarisAlova.Post<void>(
    '/v1/auth/logout-all',
    {},
    {
      meta: { refreshOnUnauthorized: false },
    }
  );
}

/**
 * 刷新Token
 * POST /v1/auth/refresh
 */
export function refreshToken(data: RefreshTokenRequest) {
  return polarisAlova.Post<RefreshTokenResponse>('/v1/auth/refresh', data, {
    meta: { auth: 'none' },
  });
}

export interface SwitchTenantResponse {
  access_token?: string;
  refresh_token?: string;
  expires_in?: number | string;
  accessToken?: string;
  refreshToken?: string;
  expiresIn?: number | string;
}

/**
 * 平台超管切换租户视角并换发新 Token
 * POST /v1/auth/switch-tenant
 */
export function switchTenant(tenantId: number) {
  return polarisAlova.Post<SwitchTenantResponse>('/v1/auth/switch-tenant', {
    tenant_id: tenantId,
  });
}

export type { LoginSession };

export interface ListOnlineSessionsParams {
  group_id?: ApiIdInput;
  keyword?: string;
  page?: number;
  page_size?: number;
}

/**
 * 获取会话列表
 * GET /v1/auth/sessions
 */
export function listSessions(userId?: ApiIdInput) {
  return polarisAlova.Get<ListSessionsResponse>('/v1/auth/sessions', {
    params: userId ? { user_id: userId } : undefined,
  });
}

/**
 * 获取租户在线用户会话列表（超管或具备 core.auth.list_sessions 权限的租户管理员可用）
 * GET /v1/auth/sessions?all_users=true
 */
export function listOnlineSessions(params: ListOnlineSessionsParams = {}) {
  const query: Record<string, string | number | boolean> = {
    all_users: true,
  };
  if (params.group_id) query.group_id = params.group_id;
  if (params.keyword) query.keyword = params.keyword;
  if (params.page) query.page = params.page;
  if (params.page_size) query.page_size = params.page_size;
  return polarisAlova.Get<ListSessionsResponse>('/v1/auth/sessions', {
    params: query,
  });
}

/**
 * 撤销会话
 * POST /v1/auth/sessions/delete
 */
export function revokeSession(sessionId: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/auth/sessions/delete', { session_id: sessionId });
}

// ==================== 2FA相关API ====================

/**
 * 启用2FA（第一阶段）
 * POST /v1/auth/2fa/enable
 */
export function enable2FA(data: Enable2FARequest) {
  return polarisAlova.Post<Enable2FAResponse>('/v1/auth/2fa/enable', data);
}

/**
 * 验证并启用2FA（第二阶段）
 * POST /v1/auth/2fa/verify-and-enable
 */
export function verifyAndEnable2FA(data: VerifyAndEnable2FARequest) {
  return polarisAlova.Post<VerifyAndEnable2FAResponse>('/v1/auth/2fa/verify-and-enable', data);
}

/**
 * 验证2FA
 * POST /v1/auth/2fa/verify
 */
export function verify2FA(data: Verify2FARequest) {
  return polarisAlova.Post<Verify2FAResponse>('/v1/auth/2fa/verify', data);
}

/**
 * 禁用2FA
 * POST /v1/auth/2fa/disable
 */
export function disable2FA(data: Disable2FARequest) {
  return polarisAlova.Post<void>('/v1/auth/2fa/disable', data);
}

/**
 * 生成备用码
 * POST /v1/auth/2fa/backup-codes
 */
export function generateBackupCodes() {
  return polarisAlova.Post<BackupCodesResponse>('/v1/auth/2fa/backup-codes', {});
}

// ==================== OAuth相关API ====================

/**
 * 获取OAuth提供商列表
 * GET /v1/oauth/providers
 */
export function listOAuthProviders() {
  return polarisAlova.Get<{ providers: OAuthProvider[] }>('/v1/oauth/providers', {
    meta: { auth: 'none' },
  });
}

/**
 * 获取OAuth授权URL
 * GET /v1/oauth/auth-url/{provider}
 */
export function getOAuthAuthUrl(provider: string, redirectUri?: string) {
  return polarisAlova.Get<{ auth_url: string }>(`/v1/oauth/auth-url/${provider}`, {
    params: redirectUri ? { redirect_uri: redirectUri } : undefined,
    meta: { auth: 'none' },
  });
}

/**
 * OAuth登录/回调
 * POST /v1/oauth/login
 */
export function oauthLogin(data: OAuthLoginRequest) {
  return polarisAlova.Post<OAuthLoginResponse>('/v1/oauth/login', data, {
    meta: { auth: 'none' },
  });
}

// ==================== 验证码相关API ====================

/**
 * 发送短信验证码
 * POST /v1/auth/send-sms-code
 */
export function sendSmsCode(data: { mobile: string; event: string; session_token?: string }) {
  return polarisAlova.Post<{ expires_in: number; masked_mobile: string }>(
    '/v1/auth/send-sms-code',
    data,
    {
      meta: { auth: 'none' },
    }
  );
}

/**
 * 发送邮箱验证码
 * POST /v1/auth/send-email-code
 */
export function sendEmailCode(data: { email: string; event: string; session_token?: string }) {
  return polarisAlova.Post<{ expires_in: number; masked_email: string }>(
    '/v1/auth/send-email-code',
    data,
    {
      meta: { auth: 'none' },
    }
  );
}

// 兼容旧调用方式
export function sendVerificationCode(data: {
  identity: string;
  type: 'sms' | 'email';
  session_token?: string;
}) {
  if (data.type === 'sms') {
    return sendSmsCode({
      mobile: data.identity,
      event: 'login',
      session_token: data.session_token,
    });
  }
  return sendEmailCode({ email: data.identity, event: 'login', session_token: data.session_token });
}

/**
 * 获取信任设备列表
 * GET /v1/auth/trusted-devices
 */
export function listTrustedDevices() {
  return polarisAlova.Get<ListTrustedDevicesResponse>('/v1/auth/trusted-devices');
}

/**
 * 移除信任设备
 * POST /v1/auth/trusted-devices/delete
 */
export function removeTrustedDevice(deviceId: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/auth/trusted-devices/delete', { device_id: deviceId });
}

export function sendResetCode(data: {
  identity: string;
  captcha_key?: string;
  captcha_value?: string;
}) {
  return polarisAlova.Post<void>('/v1/auth/send-reset-code', data, { meta: { auth: 'none' } });
}

export function resetPassword(data: { identity: string; code: string; new_password: string }) {
  return polarisAlova.Post<void>('/v1/auth/reset-password', data, { meta: { auth: 'none' } });
}

export function register(data: {
  identity: string;
  code_type?: number;
  verification_code: string;
  password: string;
  username?: string;
  real_name?: string;
  captcha_key?: string;
  captcha_value?: string;
}) {
  return polarisAlova.Post<{
    account_id: ApiIdInput;
    username: string;
    access_token: string;
    token_type: string;
    expires_in: number;
    refresh_token: string;
  }>('/v1/auth/register', data, { meta: { auth: 'none' } });
}

export function sendRegisterCode(data: {
  identity: string;
  captcha_type?: string;
  captcha_key?: string;
  captcha_value?: string;
}) {
  return polarisAlova.Post<void>('/v1/auth/send-register-code', data, { meta: { auth: 'none' } });
}

export interface ActivationInfo {
  username?: string;
  real_name?: string;
  masked_email?: string;
  valid?: boolean;
  expires_at?: number;
}

export function getActivationInfo(token: string) {
  return polarisAlova.Get<ActivationInfo>('/v1/auth/activate/info', {
    params: { token },
    meta: { auth: 'none' },
  });
}

export function activateAccount(data: {
  token: string;
  password: string;
  device_info?: string;
  device_fingerprint?: string;
}) {
  return polarisAlova.Post<AuthLoginResponse>('/v1/auth/activate', data, {
    meta: { auth: 'none' },
  });
}

/**
 * OAuth账号绑定
 * POST /v1/oauth/bind
 */
export function oauthBind(data: OAuthBindRequest) {
  return polarisAlova.Post<OAuthLoginResponse>('/v1/oauth/bind', data);
}

/**
 * 获取当前账号 OAuth 绑定状态
 * GET /v1/oauth/bindings
 */
export function listOAuthBindings() {
  return polarisAlova.Get<OAuthBindingsResponse>('/v1/oauth/bindings');
}

/**
 * 解绑 OAuth 账号
 * DELETE /v1/oauth/bindings/{provider}
 */
export function unbindOAuthProvider(provider: string) {
  return polarisAlova.Delete<void>(`/v1/oauth/bindings/${provider}`);
}

/**
 * 管理员身份模拟（签发带 act 的短期受限 Token）
 * POST /v1/auth/impersonate
 */
export function impersonateAccount(data: {
  target_account_id: ApiIdInput;
  reason?: string;
  ttl_minutes?: number;
}) {
  return polarisAlova.Post<{
    access_token: string;
    expires_in: number;
    target_account_id: string | number;
    target_username: string;
    actor_account_id: string | number;
  }>('/v1/auth/impersonate', data);
}
