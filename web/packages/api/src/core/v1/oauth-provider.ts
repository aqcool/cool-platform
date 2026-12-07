import { coreAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateOAuthProviderConfigRequest,
  ListOAuthProviderConfigsResponse,
  OAuthProviderConfig,
  TestOAuthProviderResponse,
  UpdateOAuthProviderConfigRequest,
} from '../../types/core/v1/oauth';

export type { OAuthProviderConfig, ListOAuthProviderConfigsResponse, TestOAuthProviderResponse };

export function listOAuthProviderConfigs() {
  return coreAlova.Get<ListOAuthProviderConfigsResponse>('/core/v1/oauth-provider/list');
}

export function getOAuthProviderConfig(id: ApiIdInput) {
  return coreAlova.Get<OAuthProviderConfig>('/core/v1/oauth-provider/detail', {
    params: { id },
  });
}

export function createOAuthProvider(data: CreateOAuthProviderConfigRequest) {
  return coreAlova.Post<OAuthProviderConfig>('/core/v1/oauth-provider/create', data);
}

export function updateOAuthProvider(
  id: ApiIdInput,
  data: Omit<UpdateOAuthProviderConfigRequest, 'id'>
) {
  return coreAlova.Post<OAuthProviderConfig>('/core/v1/oauth-provider/update', {
    id,
    ...data,
  });
}

export function deleteOAuthProvider(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/oauth-provider/delete', { id });
}

export function testOAuthProvider(
  id: ApiIdInput,
  options?: { redirect_uri?: string; code?: string; state?: string }
) {
  return coreAlova.Post<TestOAuthProviderResponse>('/core/v1/oauth-provider/test', {
    id,
    redirect_uri: options?.redirect_uri || '',
    code: options?.code || '',
    state: options?.state || '',
  });
}
