import type { UIMessage } from 'ai';
import type { AttachmentData } from '@/components/ai-elements/attachments/types';

export type ChatMode = 'normal' | 'agent';
export type StreamEventType =
  | 'thinking'
  | 'content'
  | 'tool_call'
  | 'tool_result'
  | 'error'
  | 'complete';
export type StreamContentType = 'text' | 'image' | 'audio';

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

export interface ConversationContext {
  model: string;
  thinking_enabled: boolean;
  web_search_enabled: boolean;
  deep_research_enabled: boolean;
  knowledge_base_ids: string[];
  chat_mode: ChatMode;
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

export interface SendMessageStreamRequest {
  session_id?: number;
  content: string;
  content_type?: 'text';
  model: string;
  think: boolean;
  search: boolean;
  knowledge_bases: number[];
  type: ChatMode;
}

export interface StreamEvent {
  id: string;
  type: StreamEventType;
  content: {
    type: StreamContentType;
    message: string;
  };
}

export interface ToolCallPayload {
  tool_name: string;
  tool_args: Record<string, unknown> | string;
  tool_call_id: string;
}

export interface ReferenceItem {
  index: number;
  title: string;
  content: string;
  snippet?: string;
  url?: string;
  knowledge_id?: string;
  knowledgeId?: string;
  document_id?: string;
  documentId?: string;
  chunk_id?: string;
  chunkId?: string;
  siteName?: string;
  favicon?: string;
  displayDate?: string;
}

export interface ToolResultPayload {
  tool_call_id: string;
  references?: ReferenceItem[];
  summary?: string;
  hit_count?: number;
  document_count?: number;
  search_mode?: string;
  content:
    | {
        content?: string;
        references?: ReferenceItem[];
        summary?: string;
        hit_count?: number;
        document_count?: number;
        search_mode?: string;
      }
    | string;
}

export interface SendChatMessageOptions {
  text: string;
  sessionId: string;
  model: string;
  think: boolean;
  search: boolean;
  knowledgeBases: number[];
  token?: string;
  type: ChatMode;
}

export interface ChatSubmitPayload {
  text: string;
  attachments: AttachmentData[];
}

export type ChatUIMessage = UIMessage & {
  metadata?: {
    isCompleted?: boolean;
    references?: ReferenceItem[];
  };
};

export interface ParsedCitation {
  index: number;
  title: string;
  summary: string;
  url: string;
  knowledge_id?: string;
  document_id?: string;
}
