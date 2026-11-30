import { mindcoreAlova } from '@/api/shared/alova';

export interface APIKey {
  id: string;
  tenant_id: string;
  key_prefix: string;
  permissions_json: string;
  expires_at: string;
  last_used_at: string;
  status: number;
  owner_id: string;
  created_at: string;
  updated_at: string;
}

export interface APIKeySet {
  items: APIKey[];
  total: number;
}

export interface CreateAPIKeyResponse {
  api_key: APIKey;
  key: string;
}

export function CreateAPIKey(params: { permissions_json?: string; expires_at?: string }) {
  return mindcoreAlova.Post<CreateAPIKeyResponse>('/v1/api-key/create', params);
}

export function GetAPIKey(id: string | number) {
  return mindcoreAlova.Get<APIKey>('/v1/api-key/detail', { params: { id } });
}

export function ListAPIKeys(params?: { page?: number; page_size?: number; filter?: string }) {
  return mindcoreAlova.Get<APIKeySet>('/v1/api-key/list', { params });
}

export function DeleteAPIKey(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/api-key/delete', { id });
}
