import type { DynamicToolUIPart, ReasoningUIPart, TextUIPart, UIMessage, UIMessagePart } from 'ai';
import { computed, onUnmounted, ref } from 'vue';
import type {
  ChatUIMessage,
  ReferenceItem,
  SendChatMessageOptions,
  SendMessageStreamRequest,
  StreamEvent,
  ToolCallPayload,
  ToolResultPayload,
} from '../types';
import { dedupeReferences, normalizeReferences } from './useMessageReferences';

export type ChatStatus = 'ready' | 'streaming' | 'error';

export interface UseChatStreamOptions {
  baseUrl?: string;
}

function generateId(): string {
  return `${Date.now()}_${Math.random().toString(36).slice(2, 11)}`;
}

function safeParseJson<T>(text: string): T | null {
  try {
    return JSON.parse(text) as T;
  } catch {
    return null;
  }
}

function createUserMessage(text: string): UIMessage {
  return {
    id: generateId(),
    role: 'user',
    parts: [{ type: 'text', text }],
  };
}

function createEmptyAssistantMessage(): ChatUIMessage {
  return {
    id: generateId(),
    role: 'assistant',
    parts: [],
    metadata: {
      isCompleted: true,
      references: [],
    },
  };
}

function findOrCreateReasoningPart(parts: UIMessagePart<any, any>[]): ReasoningUIPart {
  const existing = parts.find((part) => part.type === 'reasoning') as ReasoningUIPart | undefined;
  if (existing) return existing;
  const part: ReasoningUIPart = { type: 'reasoning', text: '', state: 'streaming' };
  parts.unshift(part);
  return part;
}

function findOrCreateTextPart(parts: UIMessagePart<any, any>[]): TextUIPart {
  const existing = parts.find((part) => part.type === 'text') as TextUIPart | undefined;
  if (existing) return existing;
  const part: TextUIPart = { type: 'text', text: '', state: 'streaming' };
  parts.push(part);
  return part;
}

function normalizeToolInput(input: Record<string, unknown> | string): Record<string, unknown> {
  if (typeof input !== 'string') return input || {};
  return safeParseJson<Record<string, unknown>>(input) || {};
}

function normalizeToolResultPayload(payload: ToolResultPayload): Record<string, unknown> {
  const parsedContent =
    typeof payload.content === 'string'
      ? safeParseJson<Record<string, unknown>>(payload.content) || { content: payload.content }
      : payload.content || {};
  const nestedReferences = normalizeReferences(parsedContent.references);
  const topLevelReferences = normalizeReferences(payload.references);

  return {
    ...parsedContent,
    content:
      typeof parsedContent.content === 'string'
        ? parsedContent.content
        : typeof payload.content === 'string'
          ? payload.content
          : '',
    summary: typeof parsedContent.summary === 'string' ? parsedContent.summary : payload.summary,
    hit_count:
      typeof parsedContent.hit_count === 'number' ? parsedContent.hit_count : payload.hit_count,
    document_count:
      typeof parsedContent.document_count === 'number'
        ? parsedContent.document_count
        : payload.document_count,
    search_mode:
      typeof parsedContent.search_mode === 'string'
        ? parsedContent.search_mode
        : payload.search_mode,
    references: dedupeReferences([...nestedReferences, ...topLevelReferences]),
  };
}

function toRequestBody(options: SendChatMessageOptions): SendMessageStreamRequest {
  return {
    session_id: Number.parseInt(options.sessionId, 10) || undefined,
    content: options.text,
    content_type: 'text',
    model: options.model || 'default',
    think: options.think,
    search: options.search,
    knowledge_bases: options.knowledgeBases,
    type: options.type,
  };
}

function buildBaseUrl(baseUrl?: string): string {
  if (baseUrl) return baseUrl;
  return import.meta.env.DEV ? '/mindcore' : import.meta.env.VITE_MINDCORE_API_URL || '';
}

export function useChatStream(options: UseChatStreamOptions = {}) {
  const messages = ref<UIMessage[]>([]);
  const status = ref<ChatStatus>('ready');
  const error = ref<string | null>(null);
  const currentAssistantMessage = ref<ChatUIMessage | null>(null);
  const toolCallsMap = new Map<string, { toolName: string; input: Record<string, unknown> }>();
  let abortController: AbortController | null = null;

  function finishCurrentAssistant(isCompleted: boolean): void {
    if (!currentAssistantMessage.value) return;
    currentAssistantMessage.value.parts.forEach((part) => {
      if (part.type === 'text' || part.type === 'reasoning') {
        part.state = 'done';
      }
    });
    currentAssistantMessage.value.metadata = {
      ...currentAssistantMessage.value.metadata,
      isCompleted,
    };
    if (currentAssistantMessage.value.parts.length > 0) {
      messages.value = [...messages.value, currentAssistantMessage.value];
    }
    currentAssistantMessage.value = null;
  }

  function handleToolCall(message: string): void {
    if (!currentAssistantMessage.value) return;
    const payload = safeParseJson<ToolCallPayload>(message);
    if (!payload) return;

    const toolCallId = payload.tool_call_id || generateId();
    const toolName = payload.tool_name || 'unknown';
    const input = normalizeToolInput(payload.tool_args);
    toolCallsMap.set(toolCallId, { toolName, input });

    const toolPart: DynamicToolUIPart = {
      type: 'dynamic-tool',
      toolName,
      toolCallId,
      state: 'input-available',
      input,
    };
    const reasoningIndex = currentAssistantMessage.value.parts.findIndex(
      (part) => part.type === 'reasoning'
    );
    if (reasoningIndex >= 0) {
      currentAssistantMessage.value.parts.splice(reasoningIndex + 1, 0, toolPart);
      return;
    }
    currentAssistantMessage.value.parts.push(toolPart);
  }

  function handleToolResult(message: string): void {
    if (!currentAssistantMessage.value) return;
    const payload = safeParseJson<ToolResultPayload>(message);
    if (!payload?.tool_call_id) return;

    const toolPart = currentAssistantMessage.value.parts.find(
      (part) =>
        part.type === 'dynamic-tool' &&
        (part as DynamicToolUIPart).toolCallId === payload.tool_call_id
    ) as DynamicToolUIPart | undefined;
    if (!toolPart) return;

    const resultContent = normalizeToolResultPayload(payload);
    toolPart.state = 'output-available';
    toolPart.output = resultContent;

    const refs = Array.isArray(resultContent.references)
      ? (resultContent.references as ReferenceItem[])
      : [];
    const metadata = (currentAssistantMessage.value.metadata ||= {});
    metadata.references = dedupeReferences([...(metadata.references || []), ...refs]);
    toolCallsMap.delete(payload.tool_call_id);
  }

  function processStreamEvent(eventType: string, data: string): void {
    if (data === '[DONE]' || eventType === 'done') {
      finishCurrentAssistant(true);
      status.value = 'ready';
      return;
    }

    const response = safeParseJson<StreamEvent>(data);
    if (!response) return;
    const message = response.content?.message || '';

    switch (response.type) {
      case 'thinking':
        findOrCreateReasoningPart(currentAssistantMessage.value?.parts || []).text += message;
        break;
      case 'content':
        findOrCreateTextPart(currentAssistantMessage.value?.parts || []).text += message;
        break;
      case 'tool_call':
        handleToolCall(message);
        break;
      case 'tool_result':
        handleToolResult(message);
        break;
      case 'error':
        error.value = message || 'Unknown error';
        status.value = 'error';
        abortController?.abort();
        abortController = null;
        break;
      case 'complete':
        finishCurrentAssistant(true);
        status.value = 'ready';
        break;
      default:
        break;
    }
  }

  async function parseSSEStream(reader: ReadableStreamDefaultReader<Uint8Array>): Promise<void> {
    const decoder = new TextDecoder();
    let buffer = '';
    let currentEvent = '';

    while (true) {
      // SSE chunks must be consumed sequentially from the reader.
      // eslint-disable-next-line no-await-in-loop
      const { done, value } = await reader.read();
      if (done) {
        if (buffer.trim()) processStreamEvent(currentEvent, buffer.trim());
        break;
      }

      buffer += decoder.decode(value, { stream: true });
      const lines = buffer.split('\n');
      buffer = lines.pop() || '';

      for (const line of lines) {
        if (!line.trim()) continue;
        const eventMatch = line.match(/^event:\s*(.+)$/);
        const dataMatch = line.match(/^data:\s*(.+)$/);
        if (eventMatch) {
          currentEvent = eventMatch[1].trim();
        } else if (dataMatch) {
          processStreamEvent(currentEvent, dataMatch[1].trim());
          currentEvent = '';
        }
      }
    }
  }

  async function sendMessage(sendOptions: SendChatMessageOptions): Promise<void> {
    if (status.value === 'streaming') return;
    error.value = null;
    messages.value = [...messages.value, createUserMessage(sendOptions.text)];
    currentAssistantMessage.value = createEmptyAssistantMessage();
    status.value = 'streaming';
    abortController = new AbortController();

    const baseUrl = buildBaseUrl(options.baseUrl);
    const endpoint = `${baseUrl}/v1/conversations/${sendOptions.sessionId}/messages/stream`;

    try {
      const response = await fetch(endpoint, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          Accept: 'text/event-stream',
          ...(sendOptions.token ? { Authorization: sendOptions.token } : {}),
        },
        body: JSON.stringify(toRequestBody(sendOptions)),
        signal: abortController.signal,
      });

      if (!response.ok) {
        const detail = await response.text().catch(() => '');
        throw new Error(detail || `HTTP error! status: ${response.status}`);
      }
      if (!response.body) throw new Error('Response body is null');

      await parseSSEStream(response.body.getReader());
      if (currentAssistantMessage.value) {
        finishCurrentAssistant(false);
        status.value = 'ready';
      }
    } catch (err) {
      if (err instanceof Error && err.name === 'AbortError') {
        finishCurrentAssistant(false);
        status.value = 'ready';
        return;
      }
      error.value = err instanceof Error ? err.message : 'Unknown error';
      status.value = 'error';
      finishCurrentAssistant(false);
    }
  }

  function stop(): void {
    abortController?.abort();
    abortController = null;
    finishCurrentAssistant(false);
    status.value = 'ready';
  }

  function clearMessages(): void {
    messages.value = [];
    currentAssistantMessage.value = null;
    toolCallsMap.clear();
  }

  onUnmounted(() => {
    stop();
  });

  return {
    messages,
    status,
    error,
    isStreaming: computed(() => status.value === 'streaming'),
    isReady: computed(() => status.value === 'ready'),
    hasError: computed(() => status.value === 'error' && error.value !== null),
    streamingMessage: computed(() => currentAssistantMessage.value),
    sendMessage,
    stop,
    clearMessages,
  };
}
