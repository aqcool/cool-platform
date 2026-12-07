/**
 * Frontend-only types (not generated from proto).
 * These types complement the generated service API types.
 */

// ============================================================
// Common utility types
// ============================================================

/** Protobuf int64 fields are encoded as strings in JSON responses. */
export type ApiId = string;

/** Request path/body IDs may come from form state or response data. */
export type ApiIdInput = string | number;

/** 通用分页请求参数 */
export interface PageRequest {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
  type?: number | string;
}

/** 通用分页响应 */
export interface PageResponse {
  total?: number;
}

// ============================================================
// Account / Auth (frontend composite types)
// ============================================================

import type { Account } from './types/polaris/v1/account';

export interface LoginResponse {
  account: Account;
  token: string;
}

// ============================================================
// Auth - OAuth (frontend-only, no proto equivalent)
// ============================================================

export type IdentityType = 'email' | 'username' | 'mobile';

export interface OAuthProvider {
  id: ApiIdInput;
  name: string;
  display_name: string;
  enabled: boolean;
  provider_type?: string;
}

export interface OAuthLoginRequest {
  provider: string;
  code: string;
  state: string;
  redirect_uri?: string;
}

export interface OAuthBindRequest {
  provider: string;
  code: string;
  state: string;
  redirect_uri?: string;
  identity?: string;
  password?: string;
  create_new?: boolean;
}

export interface OAuthLoginResponse {
  bound: boolean;
  created?: boolean;
  access_token?: string;
  refresh_token?: string;
  expires_in?: number;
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
