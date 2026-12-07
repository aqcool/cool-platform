import { coreAlova } from '../../shared/alova';
import type { PageRequest } from '../../common-types';

export interface APIKey {
  id: number;
  tenant_id: number;
  name: string;
  key: string;
  secret?: string;
  scopes: string[];
  rate_limit: number;
  allowed_ips: string[];
  allowed_origins: string[];
  expires_at?: string;
  last_used_at?: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface CreateAPIKeyResponse {
  api_key: APIKey;
  secret: string;
}

export interface RegenerateSecretResponse {
  secret: string;
}

export interface ValidateAPIKeyRequest {
  key: string;
  secret?: string;
  required_scope?: string;
}

export interface ValidateAPIKeyResponse {
  valid: boolean;
  tenant_id?: number;
  scopes?: string[];
  error?: string;
}

export interface APIKeySet {
  items: APIKey[];
  total?: number;
}

/**
 * API Key 列表
 * GET /v1/apikey/list
 */
export function listAPIKeys(params?: PageRequest) {
  return coreAlova.Get<APIKeySet>('/core/v1/apikey/list', { params });
}

/**
 * 获取 API Key 详情
 * GET /v1/apikey/detail
 */
export function getAPIKey(id: number) {
  return coreAlova.Get<APIKey>('/core/v1/apikey/detail', { params: { id } });
}

/**
 * 创建 API Key
 * POST /v1/apikey/create
 */
export function createAPIKey(apikey: Partial<APIKey>) {
  return coreAlova.Post<CreateAPIKeyResponse>('/core/v1/apikey/create', {
    name: apikey.name,
    scopes: apikey.scopes,
    rate_limit: apikey.rate_limit,
    allowed_ips: apikey.allowed_ips,
    allowed_origins: apikey.allowed_origins,
    expires_at: apikey.expires_at,
  });
}

/**
 * 更新 API Key
 * POST /v1/apikey/update
 */
export function updateAPIKey(id: number, apikey: Partial<APIKey>) {
  return coreAlova.Post<APIKey>('/core/v1/apikey/update', {
    id,
    name: apikey.name,
    scopes: apikey.scopes,
    rate_limit: apikey.rate_limit,
    allowed_ips: apikey.allowed_ips,
    allowed_origins: apikey.allowed_origins,
    expires_at: apikey.expires_at,
    status: apikey.status,
  });
}

/**
 * 删除 API Key
 * POST /v1/apikey/delete
 */
export function deleteAPIKey(id: number) {
  return coreAlova.Post<void>('/core/v1/apikey/delete', { id });
}

/**
 * 重新生成 API Key Secret
 * POST /v1/apikey/regenerate-secret
 */
export function regenerateAPIKeySecret(id: number) {
  return coreAlova.Post<RegenerateSecretResponse>('/core/v1/apikey/regenerate-secret', { id });
}

/**
 * 验证 API Key
 * POST /v1/apikey/validate
 */
export function validateAPIKey(data: ValidateAPIKeyRequest) {
  return coreAlova.Post<ValidateAPIKeyResponse>('/core/v1/apikey/validate', {
    key: data.key,
    secret: data.secret,
    required_scope: data.required_scope,
  });
}
