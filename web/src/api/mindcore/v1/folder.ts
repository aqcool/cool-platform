import { mindcoreAlova } from '@/api/shared/alova';

export interface FolderItem {
  id: number;
  tenant_id: number;
  parent_id: number;
  name: string;
  status: number;
  icon_uri: string;
  description: string;
  created_at: string;
  updated_at: string;
}

export interface AgentSummary {
  id: number;
  tenant_id: number;
  folder_id: number;
  name: string;
  description: string;
  status: number;
  avatar_uri: string;
  model: string;
  workflow_id: number;
  created_at: string;
  updated_at: string;
}

export interface AppSummary {
  id: number;
  tenant_id: number;
  folder_id: number;
  name: string;
  description: string;
  status: number;
  icon_uri: string;
  owner_id: number;
  published_version: number;
  created_at: string;
  updated_at: string;
}

export interface ListFolderResponse {
  folders: FolderItem[];
  agents: AgentSummary[];
  apps: AppSummary[];
  total: number;
}

export function ListFolder(params: {
  folder_id?: number;
  status?: number;
  name?: string;
  page?: number;
  page_size?: number;
  order_by?: string;
}) {
  const searchParams = new URLSearchParams();

  if (params.folder_id !== undefined) {
    searchParams.append('folder_id', String(params.folder_id));
  }
  if (params.status !== undefined) {
    searchParams.append('status', String(params.status));
  }
  if (params.name) {
    searchParams.append('name', params.name);
  }
  if (params.page !== undefined) {
    searchParams.append('page', String(params.page));
  }
  if (params.page_size !== undefined) {
    searchParams.append('page_size', String(params.page_size));
  }
  if (params.order_by) {
    searchParams.append('order_by', params.order_by);
  }

  const queryString = searchParams.toString();
  const url = queryString ? `/v1/folder/list?${queryString}` : '/v1/folder/list';

  return mindcoreAlova.Get<ListFolderResponse>(url);
}

export function CreateFolder(params: {
  parent_id: number;
  name: string;
  description?: string;
}) {
  return mindcoreAlova.Post<FolderItem>('/v1/folder/create', params);
}

export function UpdateFolder(
  id: number,
  params: {
    name?: string;
    description?: string;
  }
) {
  return mindcoreAlova.Post<FolderItem>('/v1/folder/update', { id, ...params });
}

export function DeleteFolder(id: number) {
  return mindcoreAlova.Post<{ success: boolean; message: string }>('/v1/folder/delete', { id });
}

export function GetFolder(id: number) {
  return mindcoreAlova.Get<FolderItem>('/v1/folder/detail', { params: { id } });
}

export interface ChatFlowRoleConfig {
  id: number;
  workflow_id: number;
  avatar_uri: string;
  opening_message: string;
  suggested_questions_json: string;
  background_image_uri: string;
  audio_config_json: string;
  user_input_config_json: string;
  created_at: string;
  updated_at: string;
}

export function GetChatFlowRole(workflowId: number) {
  return mindcoreAlova.Get<ChatFlowRoleConfig>('/v1/workflow/chatflow-role', {
    params: { workflow_id: workflowId },
  });
}

export function CreateChatFlowRole(
  workflowId: number,
  params: {
    avatar_uri?: string;
    opening_message?: string;
    suggested_questions_json?: string;
    background_image_uri?: string;
    audio_config_json?: string;
    user_input_config_json?: string;
  }
) {
  return mindcoreAlova.Post<ChatFlowRoleConfig>('/v1/workflow/chatflow-role/create', {
    workflow_id: workflowId,
    ...params,
  });
}

export function UpdateChatFlowRole(
  workflowId: number,
  params: {
    avatar_uri?: string;
    opening_message?: string;
    suggested_questions_json?: string;
    background_image_uri?: string;
    audio_config_json?: string;
    user_input_config_json?: string;
  }
) {
  return mindcoreAlova.Post<ChatFlowRoleConfig>('/v1/workflow/chatflow-role/update', {
    workflow_id: workflowId,
    ...params,
  });
}