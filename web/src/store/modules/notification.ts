import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { Notification } from '@/api/message/v1/notification'
import { listNotifications, markNotificationRead, markAllNotificationsRead, deleteNotification as deleteNotificationApi, getUnreadCount } from '@/api/message/v1/notification'
import { toast } from 'vue-sonner'

export const useNotificationStore = defineStore('notification', () => {
  // 状态
  const notifications = ref<Notification[]>([])
  const unreadCount = ref(0)
  const countByType = ref<Map<string, number>>(new Map())
  const isLoading = ref(false)
  const hasMore = ref(true)
  const currentPage = ref(1)
  const pageSize = 20

  /**
   * 获取通知列表
   */
  async function fetchNotifications(refresh = false) {
    if (isLoading.value) return

    try {
      isLoading.value = true

      if (refresh) {
        currentPage.value = 1
        notifications.value = []
        hasMore.value = true
      }

      const response = await listNotifications({
        page: currentPage.value,
        page_size: pageSize,
      }).send()

      const newNotifications = response.items || []
      if (newNotifications.length < pageSize) {
        hasMore.value = false
      }

      if (refresh) {
        notifications.value = newNotifications
      } else {
        notifications.value = [...notifications.value, ...newNotifications]
      }
      currentPage.value++
    } catch (error) {
      console.error('Failed to fetch notifications:', error)
      toast.error('获取通知列表失败')
    } finally {
      isLoading.value = false
    }
  }

  /**
   * 获取未读数量
   */
  async function fetchUnreadCount() {
    try {
      const response = await getUnreadCount().send()
      unreadCount.value = response.count || 0
    } catch (error) {
      console.error('Failed to fetch unread count:', error)
    }
  }

  /**
   * 标记单个通知已读
   */
  async function markAsRead(notificationId: number) {
    try {
      await markNotificationRead(notificationId).send()

      // 更新本地状态
      const notification = notifications.value.find((n) => n.id === notificationId)
      if (notification && !notification.is_read) {
        notification.is_read = true
        unreadCount.value = Math.max(0, unreadCount.value - 1)
      }
    } catch (error) {
      console.error('Failed to mark notification as read:', error)
      toast.error('标记已读失败')
    }
  }

  /**
   * 标记全部已读
   */
  async function markAllAsReadAction() {
    try {
      await markAllNotificationsRead().send()

      // 更新本地状态
      notifications.value.forEach((n) => {
        n.is_read = true
      })
      unreadCount.value = 0
      countByType.value = new Map()

      toast.success('已全部标记为已读')
    } catch (error) {
      console.error('Failed to mark all as read:', error)
      toast.error('标记全部已读失败')
    }
  }

  /**
   * 删除通知
   */
  async function deleteNotificationById(notificationId: number) {
    try {
      await deleteNotificationApi(notificationId).send()

      // 更新本地状态
      const index = notifications.value.findIndex((n) => n.id === notificationId)
      if (index !== -1) {
        const notification = notifications.value[index]
        notifications.value.splice(index, 1)

        if (!notification.is_read) {
          unreadCount.value = Math.max(0, unreadCount.value - 1)
        }
      }

      toast.success('已删除通知')
    } catch (error) {
      console.error('Failed to delete notification:', error)
      toast.error('删除通知失败')
    }
  }

  /**
   * 点击通知
   */
  async function handleNotificationClick(notification: Notification) {
    if (!notification.is_read) {
      await markAsRead(notification.id)
    }
  }

  return {
    // 状态
    notifications,
    unreadCount,
    countByType,
    isLoading,
    hasMore,

    // 方法
    fetchNotifications,
    fetchUnreadCount,
    markAsRead,
    markAllAsRead: markAllAsReadAction,
    deleteNotificationById,
    handleNotificationClick,
  }
})
