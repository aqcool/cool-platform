import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  AuthHookConfig,
  CreateAuthHookRequest,
  CreateAuthHookResponse,
  ListAuthHooksResponse,
  TestAuthHookResponse,
  UpdateAuthHookRequest,
} from '../../types/polaris/v1/hook';

export function listAuthHooks() {
  return polarisAlova.Get<ListAuthHooksResponse>('/v1/auth-hooks');
}

export function createAuthHook(data: Partial<CreateAuthHookRequest>) {
  return polarisAlova.Post<CreateAuthHookResponse>('/v1/auth-hooks', data);
}

export function updateAuthHook(id: ApiIdInput, data: Partial<UpdateAuthHookRequest>) {
  return polarisAlova.Post<AuthHookConfig>(`/v1/auth-hooks/${id}`, data);
}

export function deleteAuthHook(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/auth-hooks/${id}/delete`, {});
}

export function testAuthHook(id: ApiIdInput) {
  return polarisAlova.Post<TestAuthHookResponse>(`/v1/auth-hooks/${id}/test`, {});
}
