import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/types/api';

export interface Notification {
  id: number;
  tenant_id: number;
  user_id: number;
  title: string;
  content: string;
  type: string;
  link: string;
  is_read: boolean;
  read_at?: string;
  created_at?: string;
  updated_at?: string;
}

export interface NotificationSet {
  items: Notification[];
  total?: number;
}

/**
 * 通知列表
 * GET /v1/notification/list
 */
export function listNotifications(params?: PageRequest & { is_read?: boolean }) {
  return messageAlova.Get<NotificationSet>('/message/v1/notification/list', { params });
}

/**
 * 获取通知详情
 * GET /v1/notification/detail
 */
export function getNotification(id: number) {
  return messageAlova.Get<Notification>('/message/v1/notification/detail', { params: { id } });
}

/**
 * 标记通知已读
 * POST /v1/notification/mark-read
 */
export function markNotificationRead(id: number) {
  return messageAlova.Post<Notification>('/message/v1/notification/mark-read', { id });
}

/**
 * 标记全部已读
 * POST /v1/notification/mark-all-read
 */
export function markAllNotificationsRead() {
  return messageAlova.Post<void>('/message/v1/notification/mark-all-read', {});
}

/**
 * 删除通知
 * POST /v1/notification/delete
 */
export function deleteNotification(id: number) {
  return messageAlova.Post<void>('/message/v1/notification/delete', { id });
}

/**
 * 获取未读数量
 * GET /v1/notification/unread-count
 */
export function getUnreadCount() {
  return messageAlova.Get<{ count: number }>('/message/v1/notification/unread-count');
}

export interface CreateNotificationPayload {
  receiver_id: number | string;
  sender_id?: number | string;
  type: number;
  title: string;
  content: string;
  data?: string;
  priority?: number;
}

export interface CreateBroadcastNotificationPayload {
  receiver_ids: Array<number | string>;
  type: number;
  title: string;
  content: string;
  data?: string;
  priority?: number;
}

/**
 * 创建通知
 * POST /v1/notification/create
 */
export function createNotification(payload: CreateNotificationPayload) {
  return messageAlova.Post<Notification>('/message/v1/notification/create', payload);
}

/**
 * 广播通知（批量创建）
 * POST /v1/notification/broadcast
 */
export function createBroadcastNotification(payload: CreateBroadcastNotificationPayload) {
  return messageAlova.Post<NotificationSet>('/message/v1/notification/broadcast', payload);
}
