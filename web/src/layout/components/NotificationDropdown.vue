<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import NotificationList from '@/components/notification/NotificationList.vue'
import { useNotificationStore } from '@/store/modules/notification'
import type { Notification } from '@/api/message/v1/notification'

const notificationStore = useNotificationStore()
const router = useRouter()

async function handleOpenChange(open: boolean) {
  if (!open) {
    return
  }

  await notificationStore.fetchUnreadCount()
  await notificationStore.fetchNotifications(true)
}

async function openNotification(notification: Notification) {
  await notificationStore.handleNotificationClick(notification)
  if (notification.link) {
    if (/^https?:\/\//.test(notification.link)) {
      window.open(notification.link, '_blank', 'noopener,noreferrer')
      return
    }
    await router.push(notification.link)
  }
}

async function openNotificationCenter() {
  await router.push('/notification-center')
}
</script>

<template>
  <DropdownMenu @update:open="handleOpenChange">
    <DropdownMenuTrigger as-child>
      <slot />
    </DropdownMenuTrigger>

    <DropdownMenuContent align="end" class="w-[420px] overflow-hidden rounded-xl p-0">
      <NotificationList
        compact
        :items="notificationStore.notifications.slice(0, 8)"
        :loading="notificationStore.isLoading"
        :unread-count="notificationStore.unreadCount"
        @delete="notificationStore.deleteNotificationById($event.id)"
        @read-all="notificationStore.markAllAsRead()"
        @select="openNotification"
      />

      <div class="border-t bg-muted/20 px-4 py-3">
        <Button variant="outline" class="w-full justify-between" @click="openNotificationCenter">
          查看全部通知
          <span class="text-xs text-muted-foreground">{{ notificationStore.unreadCount }} 条未读</span>
        </Button>
      </div>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
