import { coreAlova } from '@/api/shared/alova';

export interface OAuthClient {
  id: number;
  tenant_id: number;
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
  client: OAuthClient;
}

export interface UpdateOAuthClientResponse {
  client: OAuthClient;
}

export interface RegenerateClientSecretResponse {
  client_secret: string;
}

export function listOAuthClients(params: { tenant_id: number; page?: number; page_size?: number }) {
  return coreAlova.Get<OAuthClientSet>('/v1/oauth-client/list', { params });
}

export function getOAuthClient(id: number) {
  return coreAlova.Get<OAuthClient>('/v1/oauth-client/detail', { params: { id } });
}

export function createOAuthClient(data: Partial<OAuthClient>) {
  return coreAlova.Post<CreateOAuthClientResponse>('/v1/oauth-client/create', data);
}

export function updateOAuthClient(id: number, data: Partial<OAuthClient>) {
  return coreAlova.Post<UpdateOAuthClientResponse>('/v1/oauth-client/update', {
    id,
    ...data,
  });
}

export function deleteOAuthClient(id: number) {
  return coreAlova.Post<void>('/v1/oauth-client/delete', { id });
}

export function regenerateOAuthClientSecret(id: number) {
  return coreAlova.Post<RegenerateClientSecretResponse>('/v1/oauth-client/regenerate-secret', {
    id,
  });
}
