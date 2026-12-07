import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput } from '../../common-types';
import type {
  CreateWebhookRequest,
  CreateWebhookResponse,
  ListWebhookDeliveriesResponse,
  ListWebhooksResponse,
  UpdateWebhookRequest,
  WebhookConfig,
  WebhookDeliveryRecord,
} from '../../types/polaris/v1/webhook';

export function listWebhooks() {
  return polarisAlova.Get<ListWebhooksResponse>('/v1/webhooks');
}

export function createWebhook(data: Partial<CreateWebhookRequest>) {
  return polarisAlova.Post<CreateWebhookResponse>('/v1/webhooks', data);
}

export function updateWebhook(id: ApiIdInput, data: Partial<UpdateWebhookRequest>) {
  return polarisAlova.Post<WebhookConfig>(`/v1/webhooks/${id}`, data);
}

export function deleteWebhook(id: ApiIdInput) {
  return polarisAlova.Post<void>(`/v1/webhooks/${id}/delete`, {});
}

export function listWebhookDeliveries(webhookId: ApiIdInput, params?: { page?: number; page_size?: number }) {
  return polarisAlova.Get<ListWebhookDeliveriesResponse>(`/v1/webhooks/${webhookId}/deliveries`, { params });
}

export function replayWebhookDelivery(id: ApiIdInput) {
  return polarisAlova.Post<WebhookDeliveryRecord>(`/v1/webhook-deliveries/${id}/replay`, {});
}

export function testWebhook(id: ApiIdInput) {
  return polarisAlova.Post<WebhookDeliveryRecord>(`/v1/webhooks/${id}/test`, {});
}
