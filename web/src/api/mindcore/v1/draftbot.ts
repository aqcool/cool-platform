import type { Agent, AgentFormModel, AgentVersion, PublishConnector } from './agent';
import { mapAgentToForm, mapFormToAgentPayload } from './agent';
import { postEnvelope } from './envelope';
import type { DraftBotInfo } from './playground';

export function mapDraftBotToForm(info: DraftBotInfo): AgentFormModel {
  return mapAgentToForm({
    id: String(info.bot_id),
    tenant_id: '',
    folder_id: '',
    app_id: '',
    name: info.name || '',
    description: info.description || '',
    prompt_info: info.prompt_info || '',
    model_info: info.model_info || '',
    plugin_info_list: info.plugin_info_list || '[]',
    database_list: info.database_list || '[]',
    knowledge: info.knowledge || '{}',
    workflow_info_list: info.workflow_info_list || '',
    variable_list: info.variable_list || '[]',
    task_info: info.variable_list || '[]',
    icon_uri: info.icon_uri || '',
    onboarding_info: info.onboarding_info || '',
    suggest_reply_info: info.suggest_reply_info || '[]',
    status: info.status || 1,
    created_at: '',
    updated_at: '',
  } as Agent);
}

export function mapFormToDraftBot(botId: string | number, form: Partial<AgentFormModel>): DraftBotInfo {
  const payload = mapFormToAgentPayload(form);
  return {
    bot_id: Number(botId),
    name: payload.name as string | undefined,
    description: payload.description as string | undefined,
    icon_uri: payload.icon_uri as string | undefined,
    prompt_info: payload.prompt_info as string | undefined,
    model_info: payload.model_info as string | undefined,
    plugin_info_list: payload.plugin_info_list as string | undefined,
    database_list: payload.database_list as string | undefined,
    knowledge: payload.knowledge as string | undefined,
    workflow_info_list: payload.workflow_info_list as string | undefined,
    variable_list: payload.variable_list as string | undefined,
    onboarding_info: payload.onboarding_info as string | undefined,
    suggest_reply_info: payload.suggest_reply_info as string | undefined,
  };
}

/** POST /v1/draftbot/create */
export function CreateDraftBot(params: { name: string; description?: string; space_id?: number }) {
  return postEnvelope<{ bot_id: number }>('/v1/draftbot/create', params);
}

export function DeleteDraftBot(botId: string | number) {
  return postEnvelope<Record<string, never>>('/v1/draftbot/delete', { bot_id: Number(botId) });
}

export function DuplicateDraftBot(botId: string | number, name: string) {
  return postEnvelope<{ bot_id: number }>('/v1/draftbot/duplicate', { bot_id: Number(botId), name });
}

export function PublishDraftBot(
  botId: string | number,
  params: { connector_ids?: string[]; change_log?: string } = {},
) {
  return postEnvelope<{ version_id: number }>('/v1/draftbot/publish', {
    bot_id: Number(botId),
    connector_ids: params.connector_ids?.map(String),
    change_log: params.change_log || '手动发布',
  });
}

export function GetDraftBotDisplay(botId: string | number) {
  return postEnvelope<DraftBotInfo>('/v1/draftbot/get_display_info', { bot_id: Number(botId) });
}

export function UpdateDraftBotDisplay(botId: string | number, form: Partial<AgentFormModel>) {
  return postEnvelope<DraftBotInfo>('/v1/draftbot/update_display_info', {
    bot_id: Number(botId),
    name: form.name,
    description: form.description,
    icon_uri: form.avatar_uri,
  });
}

export function ListDraftBotHistory(botId: string | number) {
  return postEnvelope<{ history_list: AgentVersion[] }>('/v1/draftbot/list_draft_history', {
    bot_id: Number(botId),
  });
}

export function ListDraftBotPublishConnectors(botId: string | number) {
  return postEnvelope<{ connector_list: PublishConnector[] }>('/v1/draftbot/publish/connector/list', {
    bot_id: Number(botId),
  });
}

export function CheckDraftBotCommit(botId: string | number) {
  return postEnvelope<{
    status?: { code?: number };
    commit_version?: string;
    base_commit_version?: string;
    check_not_pass?: boolean;
    not_pass_reason?: string[];
  }>('/v1/draftbot/commit_check', { bot_id: Number(botId) });
}
