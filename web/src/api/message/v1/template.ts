import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/api/shared/types';

export interface Template {
  id: number;
  tenant_id: number;
  code: string;
  name: string;
  channel: number;
  subject: string;
  content: string;
  variables: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface TemplateSet {
  items: Template[];
  total?: number;
}

export interface ListTemplatesRequest extends PageRequest {
  channel?: number;
}

/**
 * 消息模板列表
 * GET /v1/template/list
 */
export function listTemplates(params?: ListTemplatesRequest) {
  return messageAlova.Get<TemplateSet>('/v1/template/list', { params });
}

/**
 * 获取消息模板详情
 * GET /v1/template/detail
 */
export function getTemplate(id: number) {
  return messageAlova.Get<Template>('/v1/template/detail', { params: { id } });
}

/**
 * 按代码获取模板
 * GET /v1/template/by-code
 */
export function getTemplateByCode(code: string) {
  return messageAlova.Get<Template>('/v1/template/by-code', { params: { code } });
}

/**
 * 创建消息模板
 * POST /v1/template/create
 */
export function createTemplate(template: Partial<Template>) {
  return messageAlova.Post<Template>('/v1/template/create', {
    code: template.code,
    name: template.name,
    channel: template.channel,
    subject: template.subject,
    content: template.content,
    variables: template.variables,
  });
}

/**
 * 更新消息模板
 * POST /v1/template/update
 */
export function updateTemplate(id: number, template: Partial<Template>) {
  return messageAlova.Post<Template>('/v1/template/update', {
    id,
    tenant_id: template.tenant_id,
    code: template.code,
    name: template.name,
    channel: template.channel,
    subject: template.subject,
    content: template.content,
    variables: template.variables,
    status: template.status,
  });
}

/**
 * 删除消息模板
 * POST /v1/template/delete
 */
export function deleteTemplate(id: number) {
  return messageAlova.Post<void>('/v1/template/delete', { id });
}
