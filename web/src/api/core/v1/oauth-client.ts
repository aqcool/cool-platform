import { coreAlova } from '@/api/shared/alova';
import type { ApiIdInput } from '@/types/api';
import type {
  AuthorizeRequest,
  AuthorizeResponse,
  OAuthAuthorization,
  OAuthAuthorizationsResponse,
  OAuthConsentDecision,
  OAuthConsentPreview,
} from '@/api/types/core/v1/oauth';

export type {
  AuthorizeRequest,
  AuthorizeResponse,
  OAuthAuthorization,
  OAuthAuthorizationsResponse,
  OAuthConsentDecision,
  OAuthConsentPreview,
};

export interface OAuthClient {
  id: string | number;
  tenant_id: string | number;
  client_id: string;
  client_secret?: string;
  name: string;
  redirect_uris: string[];
  grant_types: string[];
  scopes: string[];
  is_confidential: boolean;
  token_lifetime: number;
  refresh_token_lifetime: number;
  description?: string;
  logo_url?: string;
  homepage_url?: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface OAuthClientSet {
  items: OAuthClient[];
  total?: number;
}

export interface CreateOAuthClientResponse {
  client?: OAuthClient;
  client_secret?: string;
}

export interface UpdateOAuthClientResponse {
  client?: OAuthClient;
}

export interface RegenerateClientSecretResponse {
  client_secret: string;
}

export function listOAuthClients(params?: {
  tenant_id?: ApiIdInput;
  page?: number;
  page_size?: number;
}) {
  return coreAlova.Get<OAuthClientSet>('/core/v1/oauth-client/list', { params });
}

export function getOAuthClient(id: ApiIdInput) {
  return coreAlova.Get<OAuthClient>('/core/v1/oauth-client/detail', { params: { id } });
}

export function createOAuthClient(data: Partial<OAuthClient>) {
  return coreAlova.Post<CreateOAuthClientResponse>('/core/v1/oauth-client/create', data);
}

export function updateOAuthClient(id: ApiIdInput, data: Partial<OAuthClient>) {
  return coreAlova.Post<UpdateOAuthClientResponse>('/core/v1/oauth-client/update', {
    id,
    ...data,
  });
}

export function deleteOAuthClient(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/oauth-client/delete', { id });
}

export function regenerateOAuthClientSecret(id: ApiIdInput) {
  // 后端 Proto 未配置 body: "*"，Kratos HTTP Handler 通过 BindQuery 解析 id。
  return coreAlova.Post<RegenerateClientSecretResponse>(
    '/core/v1/oauth-client/regenerate-secret',
    {},
    { params: { id } }
  );
}

export function previewAuthorization(data: AuthorizeRequest) {
  return coreAlova.Post<OAuthConsentPreview>('/core/v1/oauth/authorize/preview', data);
}

export function decideAuthorization(data: OAuthConsentDecision) {
  return coreAlova.Post<AuthorizeResponse>('/core/v1/oauth/authorize/decision', data);
}

export function listOwnAuthorizations() {
  return coreAlova.Get<OAuthAuthorizationsResponse>('/core/v1/oauth/authorizations');
}

export function revokeOwnAuthorization(client_id: string) {
  return coreAlova.Post<void>('/core/v1/oauth/authorizations/revoke', { client_id });
}

export function listClientAuthorizations(client_id: string) {
  return coreAlova.Get<OAuthAuthorizationsResponse>('/core/v1/oauth-client/authorizations', {
    params: { client_id },
  });
}

export function revokeClientAuthorization(client_id: string, user_id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/oauth-client/revoke-authorization', {
    client_id,
    user_id,
  });
}
