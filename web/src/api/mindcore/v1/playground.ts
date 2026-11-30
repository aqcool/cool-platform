import { mindcoreAlova } from '@/api/shared/alova';

export interface DraftBotInfo {
  bot_id: string | number;
  name?: string;
  description?: string;
  icon_uri?: string;
  model_info?: string;
  prompt_info?: string;
  plugin_info_list?: string;
  workflow_info_list?: string;
  onboarding_info?: string;
  knowledge?: string;
  variable_list?: string;
  database_list?: string;
  suggest_reply_info?: string;
  status?: number;
}

/** Playground：草稿 Bot 全量配置 */
export async function GetDraftBotInfo(botId: string | number): Promise<DraftBotInfo> {
  const res = await mindcoreAlova.Post<{ data: DraftBotInfo }>(
    '/v1/playground_api/draftbot/get_draft_bot_info',
    { bot_id: Number(botId) },
  );
  return res?.data ?? (res as unknown as DraftBotInfo);
}

/** Playground：更新草稿 Bot 全量配置 */
export async function UpdateDraftBotInfo(botInfo: DraftBotInfo): Promise<DraftBotInfo> {
  const res = await mindcoreAlova.Post<{ data: DraftBotInfo }>(
    '/v1/playground_api/draftbot/update_draft_bot_info',
    { bot_info: { ...botInfo, bot_id: Number(botInfo.bot_id) } },
  );
  return res?.data ?? (res as unknown as DraftBotInfo);
}

export function GetOnboarding(botId: string | number) {
  return mindcoreAlova.Post<{
    data: { prologue?: string; suggested_questions?: string[] };
  }>('/v1/playground/get_onboarding', { bot_id: Number(botId) });
}
