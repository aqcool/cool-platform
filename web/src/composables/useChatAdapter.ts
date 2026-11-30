export {
  useChatStream as useChatAdapter,
  type ChatStatus,
  type UseChatStreamOptions as UseChatAdapterOptions,
} from '@/views/mindcore/chat/composables/useChatStream';
export type {
  ReferenceItem,
  SendChatMessageOptions as SendMessageOptions,
  StreamEvent as BackendSSEResponse,
  ToolCallPayload,
  ToolResultPayload,
} from '@/views/mindcore/chat/types';
