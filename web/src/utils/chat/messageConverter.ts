import type { UIMessage } from 'ai';

/**
 * 本地定义的消息基础类型（替代 @tdesign-vue-next/chat 的 ChatMessagesData）
 */
interface ChatMessagesDataBase {
  id?: string | number;
  role?: 'user' | 'assistant';
  createdAt?: Date | string;
}

/**
 * 本地定义的 AI 消息内容类型（替代 @tdesign-vue-next/chat 的 AIMessageContent）
 */
export interface AIMessageContent {
  type: 'image' | 'file' | 'audio';
  mediaType?: string;
  name?: string;
  url?: string;
}

export type ExistingMessageContentItem =
  | TextContentItem
  | ImageContentItem
  | AudioContentItem
  | ThinkingContentItem
  | ToolCallContentItem
  | ToolResultContentItem
  | SearchContentItem;

export interface TextContentItem {
  type: 'text';
  status: 'complete' | 'streaming';
  data: string;
}

export interface ImageContentItem {
  type: 'image';
  status: 'complete' | 'streaming';
  data: {
    url?: string;
    mediaType?: string;
    filename?: string;
  };
}

export interface AudioContentItem {
  type: 'audio';
  status: 'complete' | 'streaming';
  data: {
    url?: string;
    mediaType?: string;
    filename?: string;
  };
}

export interface ThinkingContentItem {
  type: 'thinking';
  status: 'complete' | 'streaming';
  data: {
    title?: string;
    text: string;
  };
}

export interface ToolCallContentItem {
  type: 'tool_call';
  status: 'complete' | 'streaming';
  data: {
    tool_name: string;
    args?: Record<string, unknown>;
  };
}

export interface ToolResultContentItem {
  type: 'tool_result';
  status: 'complete' | 'streaming';
  data: {
    summary?: string;
    hit_count?: number;
    error?: string;
  };
}

export interface SearchContentItem {
  type: 'search';
  status: 'complete' | 'streaming';
  data: {
    references: Array<{
      source_id?: string;
      title?: string;
      url?: string;
      score?: number;
      filename?: string;
    }>;
  };
}

export interface ExistingMessage extends Omit<ChatMessagesDataBase, 'content'> {
  id: number | string;
  role: 'user' | 'assistant';
  content: ExistingMessageContentItem[];
  created_at?: string;
  updated_at?: string;
  requestId?: string;
}

/**
 * 转换后端消息为 UIMessage
 * @param message 后端存储的消息
 * @returns AI SDK UIMessage
 */
export function convertToUIMessage(message: ExistingMessage): UIMessage {
  const parts = convertContentItemsToUIMessageParts(message.content);

  return {
    id: String(message.id),
    role: message.role,
    parts,
  };
}

/**
 * 转换后端消息内容项数组为 UIMessagePart 数组
 * @param contentItems 后端消息内容项数组
 * @returns UIMessagePart 数组
 */
export function convertContentItemsToUIMessageParts(
  contentItems: ExistingMessageContentItem[]
): UIMessage['parts'] {
  const parts: UIMessage['parts'] = [];
  const toolCalls = new Map<string, ToolCallContentItem>();
  const toolResults = new Map<string, ToolResultContentItem>();

  for (const item of contentItems) {
    switch (item.type) {
      case 'text':
        parts.push({
          type: 'text',
          text: item.data,
          state: item.status === 'complete' ? 'done' : 'streaming',
        });
        break;

      case 'thinking':
        parts.push({
          type: 'reasoning',
          text: item.data.text,
          state: item.status === 'complete' ? 'done' : 'streaming',
        });
        break;

      case 'image':
      case 'audio':
        parts.push({
          type: 'file',
          mediaType: item.data.mediaType || getDefaultMediaType(item.type),
          filename: item.data.filename,
          url: item.data.url || '',
          state: item.status === 'complete' ? 'done' : 'streaming',
        });
        break;

      case 'tool_call':
        const toolCallId = generateToolCallId(item.data.tool_name);
        toolCalls.set(toolCallId, item);
        break;

      case 'tool_result':
        const toolResultId = findMatchingToolCallId(toolCalls, item);
        if (toolResultId) {
          toolResults.set(toolResultId, item);
        }
        break;

      case 'search':
        if (item.data.references && item.data.references.length > 0) {
          item.data.references.forEach((ref, index) => {
            if (ref.url) {
              parts.push({
                type: 'source-url',
                sourceId: ref.source_id || `search-${index}`,
                url: ref.url,
                title: ref.title,
              });
            }
          });
        }
        break;
    }
  }

  toolCalls.forEach((toolCall, toolCallId) => {
    const toolResult = toolResults.get(toolCallId);

    const toolUIPart: UIMessage['parts'][number] = {
      type: 'dynamic-tool',
      toolName: toolCall.data.tool_name,
      toolCallId,
      title: toolCall.data.tool_name,
      state: toolCall.status === 'complete' ? 'input-available' : 'input-streaming',
      input: toolCall.data.args || {},
    };

    if (toolResult) {
      const partWithResult = toolUIPart as UIMessage['parts'][number] & {
        output: unknown;
      };

      if (toolResult.data.error) {
        (toolUIPart as UIMessage['parts'][number] & { errorText: string }).errorText =
          toolResult.data.error;
        (toolUIPart as UIMessage['parts'][number] & { state: string }).state = 'output-error';
      } else {
        partWithResult.output = {
          summary: toolResult.data.summary,
          hit_count: toolResult.data.hit_count,
        };
        (toolUIPart as UIMessage['parts'][number] & { state: string }).state = 'output-available';
      }
    }

    parts.push(toolUIPart);
  });

  return parts;
}

/**
 * 转换发送消息为 AIMessage
 * @param message 用户发送的消息
 * @returns AI SDK 兼容的消息格式
 */
export function convertToAIMessage(message: {
  text: string;
  attachments?: AIMessageContent[];
}): UIMessage {
  const parts: UIMessage['parts'] = [];

  if (message.text) {
    parts.push({
      type: 'text',
      text: message.text,
      state: 'done',
    });
  }

  if (message.attachments && message.attachments.length > 0) {
    message.attachments.forEach((attachment) => {
      if (attachment.type === 'image') {
        parts.push({
          type: 'file',
          mediaType: attachment.mediaType || 'image/jpeg',
          filename: attachment.name,
          url: attachment.url || '',
          state: 'done',
        });
      } else if (attachment.type === 'audio') {
        parts.push({
          type: 'file',
          mediaType: attachment.mediaType || 'audio/mp3',
          filename: attachment.name,
          url: attachment.url || '',
          state: 'done',
        });
      }
    });
  }

  return {
    id: generateMessageId(),
    role: 'user',
    parts,
  };
}

function generateToolCallId(toolName: string): string {
  return `${toolName}-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
}

function findMatchingToolCallId(
  toolCalls: Map<string, ToolCallContentItem>,
  toolResult: ToolResultContentItem
): string | undefined {
  for (const [id] of toolCalls.entries()) {
    if (!toolResultsMapHasToolCallId(toolResult, id)) {
      return id;
    }
  }
  return undefined;
}

function toolResultsMapHasToolCallId(_toolResult: ToolResultContentItem, _id: string): boolean {
  return false;
}

function getDefaultMediaType(contentType: string): string {
  switch (contentType) {
    case 'image':
      return 'image/jpeg';
    case 'audio':
      return 'audio/mp3';
    default:
      return 'application/octet-stream';
  }
}

function generateMessageId(): string {
  return `msg-${Date.now()}-${Math.random().toString(36).substring(2, 9)}`;
}
