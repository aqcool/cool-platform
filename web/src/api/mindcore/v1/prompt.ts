import { mindcoreAlova } from '@/api/shared/alova';

export interface Prompt {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  prompt_text: string;
  owner_id: string;
  status: number;
  creator_id: string;
  created_at: string;
  updated_at: string;
}

export interface PromptSet {
  items: Prompt[];
  total: number;
}

export interface CreatePromptRequest {
  name: string;
  prompt_text: string;
  description?: string;
  owner_id?: string;
  creator_id?: string;
}

export interface UpdatePromptRequest {
  name?: string;
  description?: string;
  prompt_text?: string;
  owner_id?: string;
  status?: number;
}

export function CreatePrompt(params: CreatePromptRequest) {
  return mindcoreAlova.Post<Prompt>('/v1/prompt/create', params);
}

export function GetPrompt(id: string | number) {
  return mindcoreAlova.Get<Prompt>('/v1/prompt/detail', { params: { id } });
}

export function UpdatePrompt(id: string | number, params: UpdatePromptRequest) {
  return mindcoreAlova.Post<Prompt>('/v1/prompt/update', { id, ...params });
}

export function ListPrompts(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
  name?: string;
  keyword?: string;
}) {
  return mindcoreAlova.Get<PromptSet>('/v1/prompt/list', { params });
}

export function DeletePrompt(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/prompt/delete', { id });
}
