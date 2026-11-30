import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/types/api';

// ==================== 类型定义 ====================

/**
 * 会话类型
 * 1单聊 2群聊 3广播
 */
export interface Conversation {
  id: number;
  tenant_id: number;
  type: number;
  name: string;
  avatar: string;
  owner_id: number;
  last_message_id: number;
  last_message_at: string;
  last_message_preview?: string;
  display_name?: string;
  display_avatar?: string;
  participant_summary?: string;
  unread_count: number;
  status: number;
  created_at: string;
  updated_at: string;
  participant_ids: number[];
}

/**
 * 会话集合
 */
export interface ConversationSet {
  items: Conversation[];
  total: number;
}

/**
 * IM 消息类型
 * 1文本 2图片 3文件 4音频 5视频 6位置 7系统
 */
export interface ImMessage {
  id: number;
  tenant_id: number;
  conversation_id: number;
  sender_id: number;
  type: number;
  content: string;
  extra: string;
  reply_to_id: number;
  recalled_at: string;
  edited_at: string;
  status: number;
  created_at: string;
  updated_at: string;
}

/**
 * 消息集合
 */
export interface ImMessageSet {
  items: ImMessage[];
  total: number;
}

/**
 * 输入状态指示器
 */
export interface TypingIndicator {
  conversation_id: number;
  user_id: number;
  is_typing: boolean;
  timestamp: string;
}

/**
 * 已读回执
 */
export interface ReadReceipt {
  message_id: number;
  user_id: number;
  conversation_id: number;
  read_at: string;
}

/**
 * 已读回执集合
 */
export interface ReadReceiptSet {
  receipts: ReadReceipt[];
}

/**
 * 消息已读状态
 */
export interface MessageReadStatus {
  message_id: number;
  total_recipients: number;
  read_count: number;
  read_by_user_ids: number[];
  unread_by_user_ids: number[];
}

/**
 * 在线状态信息
 */
export interface PresenceInfo {
  user_id: string;
  channel: string;
  joined_at: string;
}

/**
 * 用户在线状态
 */
export interface UserPresence {
  user_id: number;
  status: string; // online, offline, away, busy
  last_seen: string;
  device: string;
}

/**
 * 文件信息
 */
export interface FileInfo {
  file_id: string;
  filename: string;
  content_type: string;
  size: number;
  url: string;
  uploader_id: number;
  conversation_id: number;
  uploaded_at: string;
}

/**
 * 文件上传响应
 */
export interface FileUploadResponse {
  upload_url: string;
  file_id: string;
  expires_at: number;
}

/**
 * IM Token 响应
 */
export interface GenerateImTokenResponse {
  token: string;
  expires_at: number;
}

// ==================== 请求类型 ====================

export interface CreateConversationRequest {
  type: number;
  name?: string;
  avatar?: string;
  participant_ids: Array<string | number>;
}

export interface GetConversationRequest {
  id: number;
}

export interface GetConversationsRequest extends PageRequest {
  filter?: string;
  order_by?: string;
}

export interface GetHistoryRequest {
  conversation_id: number;
  page_size?: number;
  page?: number;
  before_id?: number;
  ascending?: boolean;
}

export interface MarkMessagesAsReadRequest {
  conversation_id: number;
  last_message_id: number;
}

export interface RecallMessageRequest {
  message_id: number;
}

export interface JoinConversationRequest {
  conversation_id: number;
}

export interface LeaveConversationRequest {
  conversation_id: number;
}

export interface SendTypingRequest {
  conversation_id: number;
  is_typing: boolean;
}

export interface GetMessageReadStatusRequest {
  message_id: number;
}

export interface SearchMessagesRequest extends PageRequest {
  query: string;
  conversation_id?: number;
  sender_id?: number;
  message_type?: number;
  start_time?: string;
  end_time?: string;
}

export interface FileUploadRequest {
  filename: string;
  content_type: string;
  size: number;
  conversation_id: number;
}

export interface GetFileInfoRequest {
  file_id: string;
}

export interface DeleteFileRequest {
  file_id: string;
}

export interface UpdatePresenceRequest {
  status: string;
  device?: string;
}

export interface GetUserPresenceRequest {
  user_id: number;
}

export interface EditMessageRequest {
  message_id: number;
  content: string;
}

export interface PinMessageRequest {
  message_id: number;
  pin: boolean;
}

export interface GetPinnedMessagesRequest {
  conversation_id: number;
}

export interface GetPresenceRequest {
  conversation_id: number;
}

// ==================== API 方法 ====================

/**
 * 创建会话
 * POST /v1/conversation/create
 */
export function createConversation(params: CreateConversationRequest) {
  return messageAlova.Post<Conversation>('/message/v1/conversation/create', params);
}

/**
 * 获取会话详情
 * GET /v1/conversation/detail
 */
export function getConversation(id: number) {
  return messageAlova.Get<Conversation>('/message/v1/conversation/detail', { params: { id } });
}

/**
 * 获取会话列表
 * GET /v1/conversation/list
 */
export function getConversations(params?: GetConversationsRequest) {
  return messageAlova.Get<ConversationSet>('/message/v1/conversation/list', { params });
}

/**
 * 获取历史消息
 * GET /v1/message/list
 */
export function getHistory(params: GetHistoryRequest) {
  return messageAlova.Get<ImMessageSet>('/message/v1/message/list', { params });
}

/**
 * 标记消息已读
 * POST /v1/conversation/mark-read
 */
export function markMessagesAsRead(params: MarkMessagesAsReadRequest) {
  return messageAlova.Post<void>('/message/v1/conversation/mark-read', params);
}

/**
 * 撤回消息
 * POST /v1/message/recall
 */
export function recallMessage(params: RecallMessageRequest) {
  return messageAlova.Post<ImMessage>('/message/v1/message/recall', params);
}

/**
 * 加入会话
 * POST /v1/conversation/join
 */
export function joinConversation(params: JoinConversationRequest) {
  return messageAlova.Post<Conversation>('/message/v1/conversation/join', params);
}

/**
 * 离开会话
 * POST /v1/conversation/leave
 */
export function leaveConversation(params: LeaveConversationRequest) {
  return messageAlova.Post<void>('/message/v1/conversation/leave', params);
}

/**
 * 生成 IM Token
 * POST /v1/im/token
 */
export function generateImToken(userId?: number) {
  return messageAlova.Post<GenerateImTokenResponse>('/message/v1/im/token', { user_id: userId });
}

/**
 * 获取在线状态
 * GET /v1/conversation/presence
 */
export function getPresence(params: GetPresenceRequest) {
  return messageAlova.Get<PresenceInfo[]>('/message/v1/conversation/presence', { params });
}

/**
 * 发送输入状态
 * 内部调用
 */
export function sendTyping(params: SendTypingRequest) {
  // 此方法通过 WebSocket 发送，不使用 HTTP
  return params;
}

/**
 * 获取消息已读状态
 * GET /v1/message/read-status
 */
export function getMessageReadStatus(params: GetMessageReadStatusRequest) {
  return messageAlova.Get<MessageReadStatus>('/message/v1/message/read-status', { params });
}

/**
 * 搜索消息
 * GET /v1/message/search
 */
export function searchMessages(params: SearchMessagesRequest) {
  return messageAlova.Get<ImMessageSet>('/message/v1/message/search', { params });
}

/**
 * 创建文件上传
 * POST /v1/im-file/upload
 */
export function createFileUpload(params: FileUploadRequest) {
  return messageAlova.Post<FileUploadResponse>('/message/v1/im-file/upload', params);
}

/**
 * 获取文件信息
 * GET /v1/im-file/detail
 */
export function getFileInfo(params: GetFileInfoRequest) {
  return messageAlova.Get<FileInfo>('/message/v1/im-file/detail', { params });
}

/**
 * 删除文件
 * POST /v1/im-file/delete
 */
export function deleteFile(params: DeleteFileRequest) {
  return messageAlova.Post<void>('/message/v1/im-file/delete', params);
}

/**
 * 更新用户在线状态
 * 内部调用
 */
export function updateUserPresence(params: UpdatePresenceRequest) {
  // 此方法通过 WebSocket 发送，不使用 HTTP
  return params;
}

/**
 * 获取用户在线状态
 * GET /v1/user/presence
 */
export function getUserPresence(params: GetUserPresenceRequest) {
  return messageAlova.Get<UserPresence>('/message/v1/user/presence', { params });
}

/**
 * 编辑消息
 * POST /v1/message/edit
 */
export function editMessage(params: EditMessageRequest) {
  return messageAlova.Post<ImMessage>('/message/v1/message/edit', params);
}

/**
 * 固定/取消固定消息
 * POST /v1/message/pin
 */
export function pinMessage(params: PinMessageRequest) {
  return messageAlova.Post<ImMessage>('/message/v1/message/pin', params);
}

/**
 * 获取固定消息
 * GET /v1/conversation/pinned
 */
export function getPinnedMessages(params: GetPinnedMessagesRequest) {
  return messageAlova.Get<{ items?: ImMessage[] }>('/message/v1/conversation/pinned', { params });
}
