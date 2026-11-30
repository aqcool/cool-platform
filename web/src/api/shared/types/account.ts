import type { Menu } from './menu';
import type { ApiId } from './common';

/**
 * 账号信息
 */
export interface Account {
  id: ApiId;
  tenant_id: ApiId;
  dept_id: ApiId;
  real_name: string;
  username: string;
  // 注意: password 字段已移除，密码修改应通过专门的接口进行
  avatar: string;
  sex: number;
  email: string;
  mobile: string;
  remark: string;
  status: number;
  access: string;
  last_active_at?: string;
  created_at?: string;
  updated_at?: string;
  name?: string;
}

/**
 * 账号集合
 */
export interface AccountSet {
  items: Account[];
  total: number;
}

/**
 * 登录响应（AccountService.Login）
 */
export interface LoginResponse {
  account: Account;
  token: string;
  menus: Menu[];
}

/**
 * 认证登录请求
 */
export interface AuthLoginRequest {
  identity: string;
  password: string;
  session_token?: string;
  device_info?: string;
  captcha_type?: string;
  captcha_key?: string;
  captcha_value?: string;
  verification_code_type?: number;
  verification_code?: string;
  remember_device?: boolean;
  /** 浏览器指纹，用于设备识别和风险评估 */
  device_fingerprint?: string;
}

/**
 * 认证登录响应（AuthService.Login）
 */
export interface AuthLoginResponse {
  status: string;
  next_step?: number;
  message?: string;
  access_token?: string;
  token_type?: string;
  refresh_token?: string;
  expires_in?: number;
  session_id?: ApiId;
}

/**
 * 刷新Token请求
 */
export interface RefreshTokenRequest {
  refresh_token: string;
}

/**
 * 刷新Token响应
 */
export interface RefreshTokenResponse {
  /** 访问令牌 */
  access_token: string;
  /** 令牌类型（如 Bearer） */
  token_type?: string;
  /** 过期时间（秒） */
  expires_in?: number;
  /** 刷新令牌 */
  refresh_token: string;
}

/**
 * 登录会话
 * 注意: session_token 是敏感字段，后端不返回，前端类型中已移除
 */
export interface LoginSession {
  id: ApiId;
  user_id: ApiId;
  tenant_id: ApiId;
  // session_token 已移除，后端不返回此敏感字段
  device_info: string;
  ip_address: string;
  user_agent: string;
  last_active_at?: string;
  expires_at?: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

/**
 * 登录会话集合
 */
export interface LoginSessionSet {
  items: LoginSession[];
  total?: number;
}
