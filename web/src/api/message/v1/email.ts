import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/api/shared/types';

export interface SendLog {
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

export interface SendLogSet {
  items: SendLog[];
  total?: number;
}

export interface Attachment {
  name: string;
  content_type: string;
  data?: string;
  file_id?: number;
}

export interface SendEmailRequest {
  to: string[];
  subject: string;
  content: string;
  attachments?: Attachment[];
  is_html?: boolean;
}

export interface SendTemplateEmailRequest {
  to: string[];
  template_code: string;
  variables?: Record<string, string>;
}

export interface SendBatchEmailRequest {
  emails: SendEmailRequest[];
}

/**
 * 发送邮件
 * POST /v1/email/send
 */
export function sendEmail(data: SendEmailRequest) {
  return messageAlova.Post<SendLog>('/v1/email/send', data);
}

/**
 * 发送模板邮件
 * POST /v1/email/send-template
 */
export function sendTemplateEmail(data: SendTemplateEmailRequest) {
  return messageAlova.Post<SendLog>('/v1/email/send-template', data);
}

/**
 * 批量发送邮件
 * POST /v1/email/send-batch
 */
export function sendBatchEmail(data: SendBatchEmailRequest) {
  return messageAlova.Post<SendLogSet>('/v1/email/send-batch', data);
}

/**
 * 获取邮件状态
 * GET /v1/email/detail
 */
export function getEmailStatus(id: number) {
  return messageAlova.Get<SendLog>('/v1/email/detail', { params: { id } });
}

/**
 * 列出发送记录
 * GET /v1/send-log/list
 */
export function listSendLogs(params?: PageRequest) {
  return messageAlova.Get<SendLogSet>('/v1/send-log/list', { params });
}
