import type { ImMessage } from '@/api/message/v1/im'

export interface MessageAttachmentMeta {
  file_id?: number | string
  name?: string
  size?: number
  mime_type?: string
  url?: string
}

export function formatConversationTime(value?: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  const now = new Date()
  const isToday = date.toDateString() === now.toDateString()
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)

  if (isToday) {
    return date.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }

  if (date.toDateString() === yesterday.toDateString()) {
    return '昨天'
  }

  return date.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
}

export function formatMessageTime(value?: string) {
  if (!value) {
    return ''
  }

  return new Date(value).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

export function formatDateSeparator(value?: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  const now = new Date()
  const yesterday = new Date(now)
  yesterday.setDate(now.getDate() - 1)

  if (date.toDateString() === now.toDateString()) {
    return '今天'
  }

  if (date.toDateString() === yesterday.toDateString()) {
    return '昨天'
  }

  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'short',
  })
}

export function formatFileSize(size?: number) {
  if (!size) {
    return '0 B'
  }

  const units = ['B', 'KB', 'MB', 'GB']
  let value = size
  let index = 0
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024
    index += 1
  }

  return `${value.toFixed(index === 0 ? 0 : 1)} ${units[index]}`
}

export function parseMessageExtra(extra?: string): MessageAttachmentMeta | null {
  if (!extra) {
    return null
  }

  try {
    const parsed = JSON.parse(extra) as MessageAttachmentMeta
    return parsed && typeof parsed === 'object' ? parsed : null
  } catch {
    return null
  }
}

export function isImageMime(mimeType?: string) {
  return Boolean(mimeType?.startsWith('image/'))
}

export function isImageMessage(message: ImMessage, meta?: MessageAttachmentMeta | null) {
  return message.type === 2 || isImageMime(meta?.mime_type)
}

export function getDisplayName(item?: { real_name?: string; name?: string; username?: string }) {
  return item?.real_name || item?.name || item?.username || '未知成员'
}

export function getInitials(name?: string) {
  const normalized = name?.trim()
  if (!normalized) {
    return '?'
  }

  return normalized.slice(0, 2).toUpperCase()
}
