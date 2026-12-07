import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateSamlAppRequest,
  ListSamlAppsResponse,
  SamlApplication,
  SamlIdpMetadataResponse,
  UpdateSamlAppRequest,
} from '../../types/polaris/v1/saml';

export function listSamlApps() {
  return polarisAlova.Get<ListSamlAppsResponse>('/v1/saml/apps');
}

export function createSamlApp(data: Partial<CreateSamlAppRequest>) {
  return polarisAlova.Post<SamlApplication>('/v1/saml/apps', data);
}

export function updateSamlApp(id: ApiIdInput, data: Partial<UpdateSamlAppRequest>) {
  return polarisAlova.Post<SamlApplication>(`/v1/saml/apps/${id}`, data);
}

export function deleteSamlApp(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/saml/apps/${id}/delete`, {});
}

export function getSamlIdpMetadata() {
  return polarisAlova.Get<SamlIdpMetadataResponse>('/v1/saml/idp-metadata');
}
