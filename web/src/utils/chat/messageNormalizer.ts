import type { UIMessage, UIMessagePart, TextUIPart, ReasoningUIPart, DynamicToolUIPart } from 'ai';
import type { ChatUIMessage, ReferenceItem } from '@/views/mindcore/chat/types';
import {
  extractReferencesFromMessage,
  isMessageCompleted,
  normalizeReferences,
} from '@/views/mindcore/chat/composables/useMessageReferences';

export type { ReferenceItem };

export interface HistoryMessageRecord {
  id: string | number;
  role: string;
  content?: string;
  reasoningContent?: string;
  knowledgeReferences?: unknown;
  agentSteps?: unknown;
  isCompleted?: boolean;
}

function safeParseJson<T>(text: string): T | null {
  try {
    return JSON.parse(text) as T;
  } catch {
    return null;
  }
}

function normalizeJSONArray(value: unknown): any[] {
  if (!value) return [];
  if (Array.isArray(value)) return value;
  if (typeof value === 'string') {
    const parsed = safeParseJson<any[]>(value);
    return Array.isArray(parsed) ? parsed : [];
  }
  if (typeof value === 'object') {
    return [];
  }
  return [];
}

export { extractReferencesFromMessage, isMessageCompleted, normalizeReferences };

export function convertHistoryMessage(msg: HistoryMessageRecord): UIMessage {
  const parts: UIMessagePart<any, any>[] = [];
  const toolParts = new Map<string, DynamicToolUIPart>();
  const references = normalizeReferences(msg.knowledgeReferences);
  const agentSteps = normalizeJSONArray(msg.agentSteps);

  if (msg.reasoningContent) {
    parts.push({
      type: 'reasoning',
      text: msg.reasoningContent,
      state: 'done',
    } as ReasoningUIPart);
  }

  agentSteps.forEach((step: any) => {
    if (step.type === 'thinking' && step.content && !msg.reasoningContent) {
      parts.push({
        type: 'reasoning',
        text: step.content,
        state: 'done',
      } as ReasoningUIPart);
      return;
    }

    if (step.type === 'tool_call') {
      const toolCallId = step.tool_call_id || `tool-${Date.now()}-${Math.random()}`;
      const input =
        typeof step.tool_args === 'string'
          ? safeParseJson<Record<string, unknown>>(step.tool_args) || {}
          : step.tool_args || {};
      const toolPart: DynamicToolUIPart = {
        type: 'dynamic-tool',
        toolName: step.tool_name || 'unknown',
        toolCallId,
        state: 'input-available',
        input,
      };
      toolParts.set(toolCallId, toolPart);
      parts.push(toolPart);
      return;
    }

    if (step.type === 'tool_result') {
      const toolCallId = step.tool_call_id;
      if (!toolCallId) return;
      const target = toolParts.get(toolCallId);
      if (!target) return;

      let output: any = step.content;
      if (typeof output === 'string') {
        output = safeParseJson<any>(output) || { content: output };
      }

      target.state = 'output-available';
      target.output = {
        ...(typeof output === 'object' && output ? output : { content: output }),
        references:
          normalizeReferences(output?.references).length > 0
            ? normalizeReferences(output?.references)
            : references,
      };
    }
  });

  if (msg.content) {
    parts.push({
      type: 'text',
      text: msg.content,
      state: 'done',
    } as TextUIPart);
  }

  const uiMessage: ChatUIMessage = {
    id: String(msg.id),
    role: msg.role === 'user' ? 'user' : 'assistant',
    parts,
    metadata: {
      isCompleted: msg.isCompleted !== false,
      references,
    },
  };

  return uiMessage;
}
