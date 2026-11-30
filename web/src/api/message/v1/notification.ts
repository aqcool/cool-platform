import { messageAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/api/shared/types';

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
  return messageAlova.Get<NotificationSet>('/v1/notification/list', { params });
}

/**
 * 获取通知详情
 * GET /v1/notification/detail
 */
export function getNotification(id: number) {
  return messageAlova.Get<Notification>('/v1/notification/detail', { params: { id } });
}

/**
 * 标记通知已读
 * POST /v1/notification/mark-read
 */
export function markNotificationRead(id: number) {
  return messageAlova.Post<Notification>('/v1/notification/mark-read', { id });
}

/**
 * 标记全部已读
 * POST /v1/notification/mark-all-read
 */
export function markAllNotificationsRead() {
  return messageAlova.Post<void>('/v1/notification/mark-all-read', {});
}

/**
 * 删除通知
 * POST /v1/notification/delete
 */
export function deleteNotification(id: number) {
  return messageAlova.Post<void>('/v1/notification/delete', { id });
}

/**
 * 获取未读数量
 * GET /v1/notification/unread-count
 */
export function getUnreadCount() {
  return messageAlova.Get<{ count: number }>('/v1/notification/unread-count');
}

/**
 * 创建通知
 * POST /v1/notification/create
 */
export function createNotification(notification: Partial<Notification>) {
  return messageAlova.Post<Notification>('/v1/notification/create', {
    tenant_id: notification.tenant_id,
    user_id: notification.user_id,
    title: notification.title,
    content: notification.content,
    type: notification.type,
    link: notification.link,
    is_read: notification.is_read,
    read_at: notification.read_at,
  });
}

/**
 * 更新通知
 * POST /v1/notification/update
 */
export function updateNotification(id: number, notification: Partial<Notification>) {
  return messageAlova.Post<Notification>('/v1/notification/update', {
    id,
    tenant_id: notification.tenant_id,
    user_id: notification.user_id,
    title: notification.title,
    content: notification.content,
    type: notification.type,
    link: notification.link,
    is_read: notification.is_read,
    read_at: notification.read_at,
  });
}
