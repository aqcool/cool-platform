import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  ListDomainsResponse,
  ResolveHomeRealmResponse,
  TenantDomain,
  VerifyDomainResponse,
} from '../../types/polaris/v1/domain';

export function listDomains() {
  return polarisAlova.Get<ListDomainsResponse>('/v1/domains');
}

export function createDomain(data: { domain: string; provider_id?: ApiIdInput }) {
  return polarisAlova.Post<TenantDomain>('/v1/domains', data);
}

export function verifyDomain(id: ApiIdInput) {
  return polarisAlova.Post<VerifyDomainResponse>(`/v1/domains/${id}/verify`, {});
}

export function bindDomainProvider(id: ApiIdInput, providerId: ApiIdInput) {
  return polarisAlova.Post<TenantDomain>(`/v1/domains/${id}/bind-provider`, {
    provider_id: providerId,
  });
}

export function deleteDomain(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/domains/${id}/delete`, {});
}

export function resolveHomeRealm(email: string) {
  return polarisAlova.Post<ResolveHomeRealmResponse>(
    '/v1/public/hrd/resolve',
    { email },
    { meta: { auth: 'none' } }
  );
}
