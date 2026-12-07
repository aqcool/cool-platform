import { mindcoreAlova } from '../../shared/alova';

export interface PromptTemplate {
  id: string;
  tenant_id: string;
  name: string;
  content: string;
  status: number | string;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface PromptTemplateSet {
  items: PromptTemplate[];
  total: number;
}

type ListParams = { page?: number; page_size?: number; filter?: string; order_by?: string };

export function CreatePromptTemplate(params: Partial<PromptTemplate> & Pick<PromptTemplate, 'name' | 'content'>) {
  return mindcoreAlova.Post<PromptTemplate>('/mindcore/v1/prompt-template/create', params);
}

export function GetPromptTemplate(id: string | number) {
  return mindcoreAlova.Get<PromptTemplate>('/mindcore/v1/prompt-template/detail', { params: { id } });
}

export function UpdatePromptTemplate(id: string | number, params: Partial<PromptTemplate>) {
  return mindcoreAlova.Post<PromptTemplate>('/mindcore/v1/prompt-template/update', { id, ...params });
}

export function ListPromptTemplates(params?: ListParams) {
  return mindcoreAlova.Get<PromptTemplateSet>('/mindcore/v1/prompt-template/list', { params });
}

export function DeletePromptTemplate(id: string | number) {
  return mindcoreAlova.Post<PromptTemplate>('/mindcore/v1/prompt-template/delete', { id });
}
