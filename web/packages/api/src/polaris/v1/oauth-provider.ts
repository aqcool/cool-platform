import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateOAuthProviderConfigRequest,
  ListOAuthProviderConfigsResponse,
  OAuthProviderConfig,
  TestOAuthProviderResponse,
  UpdateOAuthProviderConfigRequest,
} from '../../types/polaris/v1/oauth';

export type { OAuthProviderConfig, ListOAuthProviderConfigsResponse, TestOAuthProviderResponse };

export function listOAuthProviderConfigs() {
  return polarisAlova.Get<ListOAuthProviderConfigsResponse>('/v1/oauth-provider/list');
}

export function getOAuthProviderConfig(id: ApiIdInput) {
  return polarisAlova.Get<OAuthProviderConfig>('/v1/oauth-provider/detail', {
    params: { id },
  });
}

export function createOAuthProvider(data: CreateOAuthProviderConfigRequest) {
  return polarisAlova.Post<OAuthProviderConfig>('/v1/oauth-provider/create', data);
}

export function updateOAuthProvider(
  id: ApiIdInput,
  data: Omit<UpdateOAuthProviderConfigRequest, 'id'>
) {
  return polarisAlova.Post<OAuthProviderConfig>('/v1/oauth-provider/update', {
    id,
    ...data,
  });
}

export function deleteOAuthProvider(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/oauth-provider/delete', { id });
}

export function testOAuthProvider(
  id: ApiIdInput,
  options?: { redirect_uri?: string; code?: string; state?: string }
) {
  return polarisAlova.Post<TestOAuthProviderResponse>('/v1/oauth-provider/test', {
    id,
    redirect_uri: options?.redirect_uri || '',
    code: options?.code || '',
    state: options?.state || '',
  });
}
