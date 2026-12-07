import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  AuthorizeRequest,
  AuthorizeResponse,
  OAuthAuthorization,
  OAuthAuthorizationsResponse,
  OAuthConsentDecision,
  OAuthConsentPreview,
} from '../../types/polaris/v1/oauth';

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
  is_third_party?: boolean;
  token_lifetime: number;
  refresh_token_lifetime: number;
  require_pkce?: boolean;
  cors_origins?: string[];
  id_token_lifetime?: number;
  require_mfa?: boolean;
  allowed_audiences?: string[];
  post_logout_redirect_uris?: string[];
  backchannel_logout_uri?: string;
  backchannel_logout_session_required?: boolean;
  claims_mapping?: string;
  login_override?: string;
  custom_data?: string;
  access_policy?: string;
  description?: string;
  logo_url?: string;
  homepage_url?: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface UpdateOAuthClientPayload extends Partial<OAuthClient> {
  update_redirect_uris?: boolean;
  update_cors_origins?: boolean;
  update_post_logout_redirect_uris?: boolean;
  update_allowed_audiences?: boolean;
  update_homepage_url?: boolean;
  update_description?: boolean;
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
  is_third_party?: boolean;
}) {
  return polarisAlova.Get<OAuthClientSet>('/v1/oauth-client/list', { params });
}

export function getOAuthClient(id: ApiIdInput) {
  return polarisAlova.Get<OAuthClient>('/v1/oauth-client/detail', { params: { id } });
}

export function createOAuthClient(data: Partial<OAuthClient>) {
  return polarisAlova.Post<CreateOAuthClientResponse>('/v1/oauth-client/create', data);
}

export function updateOAuthClient(id: ApiIdInput, data: UpdateOAuthClientPayload) {
  return polarisAlova.Post<UpdateOAuthClientResponse>('/v1/oauth-client/update', {
    id,
    ...data,
  });
}

export function deleteOAuthClient(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/oauth-client/delete', { id });
}

export function regenerateOAuthClientSecret(id: ApiIdInput) {
  // 后端 Proto 未配置 body: "*"，Kratos HTTP Handler 通过 BindQuery 解析 id。
  return polarisAlova.Post<RegenerateClientSecretResponse>(
    '/v1/oauth-client/regenerate-secret',
    {},
    { params: { id } }
  );
}

export function previewAuthorization(data: AuthorizeRequest) {
  return polarisAlova.Post<OAuthConsentPreview>('/v1/oauth/authorize/preview', data);
}

export function decideAuthorization(data: OAuthConsentDecision) {
  return polarisAlova.Post<AuthorizeResponse>('/v1/oauth/authorize/decision', data);
}

export function listOwnAuthorizations() {
  return polarisAlova.Get<OAuthAuthorizationsResponse>('/v1/oauth/authorizations');
}

export function revokeOwnAuthorization(client_id: string) {
  return polarisAlova.Post<void>('/v1/oauth/authorizations/revoke', { client_id });
}

export function listClientAuthorizations(client_id: string) {
  return polarisAlova.Get<OAuthAuthorizationsResponse>('/v1/oauth-client/authorizations', {
    params: { client_id },
  });
}

export function revokeClientAuthorization(client_id: string, user_id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/oauth-client/revoke-authorization', {
    client_id,
    user_id,
  });
}
