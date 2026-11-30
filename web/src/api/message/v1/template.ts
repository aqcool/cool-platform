import { messageAlova } from '@/api/shared/alova';
import type { ApiIdInput, PageRequest } from '@/types/api';

export interface Template {
  id: number | string;
  tenant_id: number | string;
  code: string;
  name: string;
  channel: number;
  subject: string;
  content: string;
  variables: string;
  description?: string;
  is_builtin?: boolean;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface TemplateSet {
  items: Template[];
  total?: number;
}

export interface ListTemplatesRequest extends PageRequest {
  filter?: string;
  order_by?: string;
}

export interface PreviewTemplateResponse {
  rendered_content: string;
  subject?: string;
}

/**
 * 消息模板列表
 * GET /v1/template/list
 */
export function listTemplates(params?: ListTemplatesRequest) {
  return messageAlova.Get<TemplateSet>('/message/v1/template/list', { params });
}

/**
 * 获取消息模板详情
 * GET /v1/template/detail
 */
export function getTemplate(id: ApiIdInput) {
  return messageAlova.Get<Template>('/message/v1/template/detail', { params: { id } });
}

/**
 * 按代码获取模板
 * GET /v1/template/by-code
 */
export function getTemplateByCode(code: string) {
  return messageAlova.Get<Template>('/message/v1/template/by-code', { params: { code } });
}

/**
 * 创建消息模板
 * POST /v1/template/create
 */
export function createTemplate(template: Partial<Template>) {
  return messageAlova.Post<Template>('/message/v1/template/create', {
    code: template.code,
    name: template.name,
    channel: template.channel,
    subject: template.subject,
    content: template.content,
    variables: template.variables,
    description: template.description,
  });
}

/**
 * 更新消息模板
 * POST /v1/template/update
 */
export function updateTemplate(id: ApiIdInput, template: Partial<Template>) {
  return messageAlova.Post<Template>('/message/v1/template/update', {
    template: {
      id,
      tenant_id: template.tenant_id,
      code: template.code,
      name: template.name,
      channel: template.channel,
      subject: template.subject,
      content: template.content,
      variables: template.variables,
      description: template.description,
      status: template.status,
    },
  });
}

/**
 * 删除消息模板
 * POST /v1/template/delete
 */
export function deleteTemplate(id: ApiIdInput) {
  return messageAlova.Post<void>('/message/v1/template/delete', { id });
}

/**
 * 预览消息模板渲染效果
 * POST /v1/template/preview
 */
export function previewTemplate(code: string, variables: Record<string, string>) {
  return messageAlova.Post<PreviewTemplateResponse>('/message/v1/template/preview', {
    code,
    variables,
  });
}
