import { mindcoreAlova } from '@/api/shared/alova';

export interface MemoryVariable {
  id: string;
  tenant_id: string;
  folder_id: string;
  agent_id: string;
  variable_name: string;
  variable_type: string;
  content_json: string;
  created_at: string;
  updated_at: string;
}

export interface MemoryVariableSet {
  items: MemoryVariable[];
  total: number;
}

export function CreateMemoryVariable(params: {
  folder_id: number;
  agent_id: number;
  variable_name: string;
  variable_type?: string;
  content_json?: string;
}) {
  return mindcoreAlova.Post<MemoryVariable>('/v1/memory-variable/create', params);
}

export function GetMemoryVariable(id: string | number) {
  return mindcoreAlova.Get<MemoryVariable>('/v1/memory-variable/detail', { params: { id } });
}

export function UpdateMemoryVariable(
  id: string | number,
  params: { variable_name?: string; variable_type?: string; content_json?: string }
) {
  return mindcoreAlova.Post<MemoryVariable>('/v1/memory-variable/update', { id, ...params });
}

export function ListMemoryVariables(params?: {
  agent_id?: number;
  folder_id?: number;
  page?: number;
  page_size?: number;
  filter?: string;
}) {
  return mindcoreAlova.Get<MemoryVariableSet>('/v1/memory-variable/list', { params });
}

export function DeleteMemoryVariable(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/memory-variable/delete', { id });
}

// ==================== VariablesMeta ====================

export interface VariablesMeta {
  id: string;
  tenant_id: string;
  biz_type: number;
  biz_id: string;
  version: string;
  creator_id: string;
  variable_list: string;
  created_at: string;
  updated_at: string;
}

export function ListVariablesMeta(params?: {
  biz_type?: number;
  biz_id?: string;
  version?: string;
  page?: number;
  page_size?: number;
  filter?: string;
}) {
  return mindcoreAlova.Get<{ items: VariablesMeta[]; total: number }>('/v1/variables-meta/list', {
    params,
  });
}

export function CreateVariablesMeta(params: {
  biz_type: number;
  biz_id: string;
  version?: string;
  creator_id?: number;
  variable_list?: string;
}) {
  return mindcoreAlova.Post<VariablesMeta>('/v1/variables-meta/create', params);
}

export function UpdateVariablesMeta(
  id: string | number,
  params: { variable_list?: string; version?: string },
) {
  return mindcoreAlova.Post<VariablesMeta>('/v1/variables-meta/update', { id, ...params });
}

export function DeleteVariablesMeta(id: string | number) {
  return mindcoreAlova.Post<VariablesMeta>('/v1/variables-meta/delete', { id });
}
