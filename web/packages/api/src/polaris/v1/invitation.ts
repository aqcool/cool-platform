import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  AcceptInvitationResponse,
  CreateInvitationRequest,
  CreateInvitationResponse,
  GetInvitationInfoResponse,
  ListInvitationsResponse,
} from '../../types/polaris/v1/invitation';

export function createInvitation(data: Partial<CreateInvitationRequest>) {
  return polarisAlova.Post<CreateInvitationResponse>('/v1/invitations', data);
}

export function listInvitations(params?: {
  page?: number;
  page_size?: number;
  status?: string;
  email?: string;
}) {
  return polarisAlova.Get<ListInvitationsResponse>('/v1/invitations', { params });
}

export function revokeInvitation(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/invitations/${id}/revoke`, {});
}

export function getInvitationInfo(token: string) {
  return polarisAlova.Get<GetInvitationInfoResponse>(
    `/v1/public/invitations/${encodeURIComponent(token)}`,
    { meta: { auth: 'none' } }
  );
}

export function acceptInvitation(token: string) {
  return polarisAlova.Post<AcceptInvitationResponse>('/v1/invitations/accept', { token });
}
