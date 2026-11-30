import { computed } from 'vue'
import { useImStore } from '@/store/modules/im'
import { useNotificationStore } from '@/store/modules/notification'

export type InboxTab = 'messages' | 'notifications'

export function useInbox() {
  const imStore = useImStore()
  const notificationStore = useNotificationStore()

  const totalUnread = computed(() => imStore.unreadCount + notificationStore.unreadCount)

  async function initInbox() {
    imStore.initWebSocket()
    await Promise.all([
      imStore.fetchConversations(),
      imStore.ensureAccountDirectory(),
      notificationStore.fetchUnreadCount(),
    ])
  }

  function getDefaultTab(): InboxTab {
    const hasMessageUnread = imStore.unreadCount > 0
    const hasNotificationUnread = notificationStore.unreadCount > 0
    if (hasNotificationUnread && !hasMessageUnread) {
      return 'notifications'
    }
    return 'messages'
  }

  async function refreshTab(tab: InboxTab) {
    if (tab === 'messages') {
      imStore.initWebSocket()
      await Promise.all([imStore.fetchConversations(), imStore.ensureAccountDirectory()])
      return
    }

    await notificationStore.fetchUnreadCount()
    await notificationStore.fetchNotifications(true)
  }

  return {
    imStore,
    notificationStore,
    totalUnread,
    initInbox,
    getDefaultTab,
    refreshTab,
  }
}
