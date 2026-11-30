import { mindcoreAlova } from '@/api/shared/alova';

export interface Conversation {
  id: string;
  tenant_id: string;
  app_id: string;
  agent_id: string;
  user_id: string;
  title: string;
  status: number;
  context_json: string;
  created_at: string;
  updated_at: string;
}

export interface ConversationSet {
  items: Conversation[];
  total: number;
}

export interface Message {
  id: string;
  tenant_id: string;
  conversation_id: string;
  role: string;
  type: number;
  content: string;
  tool_call_json: string;
  token_usage_json: string;
  created_at: string;
}

export interface MessageSet {
  items: Message[];
  total: number;
}

export interface SendMessageResponse {
  user_message: Message;
  assistant_message: Message;
  run_id: string;
}

export function CreateConversation(params: {
  app_id?: number;
  agent_id?: number;
  workflow_id?: number;
  title?: string;
  context_json?: string;
}) {
  return mindcoreAlova.Post<Conversation>('/v1/conversation/create', params);
}

export function GetConversation(id: string | number) {
  return mindcoreAlova.Get<Conversation>('/v1/conversation/detail', { params: { id } });
}

export function UpdateConversation(
  id: string | number,
  params: { title?: string; context_json?: string }
) {
  return mindcoreAlova.Post<Conversation>('/v1/conversation/update', { id, ...params });
}

export function ListConversations(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<ConversationSet>('/v1/conversation/list', { params });
}

export function DeleteConversation(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/conversation/delete', { id });
}

export function SendMessage(
  conversationId: string | number,
  params: { content: string; content_type?: string }
) {
  return mindcoreAlova.Post<SendMessageResponse>('/v1/conversation/send-message', {
    conversation_id: conversationId,
    ...params,
  });
}

export function ListMessages(
  conversationId: string | number,
  params?: { page?: number; page_size?: number; order_by?: string }
) {
  return mindcoreAlova.Get<MessageSet>('/v1/conversation/messages', {
    params: { conversation_id: conversationId, ...params },
  });
}

export interface ClearConversationResponse {
  conversation_id: string;
  new_section_id: string;
}

export function ClearConversation(conversationId: string | number) {
  return mindcoreAlova.Post<ClearConversationResponse>('/v1/conversation/clear', {
    conversation_id: conversationId,
  });
}
