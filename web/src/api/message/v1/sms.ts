import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/api/shared/types';

export interface SmsSendLog {
  id: number;
  tenant_id: number;
  channel: number;
  template_id: number;
  template_code: string;
  receiver: string;
  subject: string;
  content: string;
  variables: string;
  provider: string;
  provider_message_id: string;
  status: number;
  error_message: string;
  retry_count: number;
  sent_at?: string;
  delivered_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface SmsSendLogSet {
  items: SmsSendLog[];
  total?: number;
}

export interface SendSmsRequest {
  to: string[];
  template_code: string;
  variables?: Record<string, string>;
}

export interface SendBatchSmsRequest {
  sms: SendSmsRequest[];
}

/**
 * 发送短信
 * POST /v1/sms/send
 */
export function sendSms(data: SendSmsRequest) {
  return messageAlova.Post<SmsSendLog>('/v1/sms/send', data);
}

/**
 * 批量发送短信
 * POST /v1/sms/send-batch
 */
export function sendBatchSms(data: SendBatchSmsRequest) {
  return messageAlova.Post<SmsSendLogSet>('/v1/sms/send-batch', data);
}

/**
 * 获取短信状态
 * GET /v1/sms/detail
 */
export function getSmsStatus(id: number) {
  return messageAlova.Get<SmsSendLog>('/v1/sms/detail', { params: { id } });
}

/**
 * 列出短信发送记录
 * GET /v1/send-log/list
 */
export function listSmsSendLogs(params?: PageRequest) {
  return messageAlova.Get<SmsSendLogSet>('/v1/send-log/list', { params });
}
