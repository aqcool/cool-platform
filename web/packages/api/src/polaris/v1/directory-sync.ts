import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateScimTokenRequest,
  CreateScimTokenResponse,
  DirectorySyncLogItem,
  ListDirectorySyncLogsResponse,
  ListScimTokensResponse,
} from '../../types/polaris/v1/directory_sync';

export function listScimTokens() {
  return polarisAlova.Get<ListScimTokensResponse>('/v1/scim/tokens');
}

export function createScimToken(data: Partial<CreateScimTokenRequest>) {
  return polarisAlova.Post<CreateScimTokenResponse>('/v1/scim/tokens', data);
}

export function revokeScimToken(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/scim/tokens/${id}/revoke`, {});
}

export function triggerDirectorySync(providerId: ApiIdInput) {
  return polarisAlova.Post<DirectorySyncLogItem>('/v1/directory-sync/trigger', {
    provider_id: providerId,
  });
}

export function listDirectorySyncLogs(params?: {
  provider_id?: ApiIdInput;
  page?: number;
  page_size?: number;
}) {
  return polarisAlova.Get<ListDirectorySyncLogsResponse>('/v1/directory-sync/logs', { params });
}
