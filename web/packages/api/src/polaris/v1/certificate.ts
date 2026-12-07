import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  ListCertificatesResponse,
  RotateCertificateRequest,
  RotateCertificateResponse,
} from '../../types/polaris/v1/certificate';

export function listCertificates(params?: { type?: string }) {
  return polarisAlova.Get<ListCertificatesResponse>('/v1/certificates', { params });
}

export function rotateCertificate(data?: Partial<RotateCertificateRequest>) {
  return polarisAlova.Post<RotateCertificateResponse>('/v1/certificates/rotate', data ?? {});
}

export function revokeCertificate(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/certificates/${id}/revoke`, {});
}
