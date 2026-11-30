import { messageAlova } from '@/api/shared/alova';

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

export interface SendSmsRequest {
  phones: string[];
  content: string;
  sign_name?: string;
}

export interface SendTemplateSmsRequest {
  phones: string[];
  template_code: string;
  template_params?: Record<string, string>;
  sign_name?: string;
}

/**
 * 发送短信
 * POST /v1/sms/send
 */
export function sendSms(data: SendSmsRequest) {
  return messageAlova.Post<SmsSendLog>('/message/v1/sms/send', data);
}

/**
 * 发送模板短信
 * POST /v1/sms/send-template
 */
export function sendTemplateSms(data: SendTemplateSmsRequest) {
  return messageAlova.Post<SmsSendLog>('/message/v1/sms/send-template', data);
}

/**
 * 获取短信状态
 * GET /v1/sms/detail
 */
export function getSmsStatus(id: number) {
  return messageAlova.Get<SmsSendLog>('/message/v1/sms/detail', { params: { id } });
}
