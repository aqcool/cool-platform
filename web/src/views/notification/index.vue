<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { Bell, Inbox } from 'lucide-vue-next'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Badge } from '@/components/ui/badge'
import NotificationList from '@/components/notification/NotificationList.vue'
import { useNotificationStore } from '@/store/modules/notification'
import type { Notification } from '@/api/message/v1/notification'

const router = useRouter()
const notificationStore = useNotificationStore()
const searchQuery = ref('')
const currentFilter = ref<'all' | 'unread' | 'read'>('all')

const filteredNotifications = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()

  return notificationStore.notifications.filter((notification) => {
    if (currentFilter.value === 'unread' && notification.is_read) {
      return false
    }
    if (currentFilter.value === 'read' && !notification.is_read) {
      return false
    }

    if (!keyword) {
      return true
    }

    return [notification.title, notification.content, notification.type]
      .filter(Boolean)
      .some((value) => value.toLowerCase().includes(keyword))
  })
})

const stats = computed(() => {
  const total = notificationStore.notifications.length
  const unread = notificationStore.notifications.filter((item) => !item.is_read).length
  const read = total - unread
  return { total, unread, read }
})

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

onMounted(async () => {
  await notificationStore.fetchNotifications(true)
  await notificationStore.fetchUnreadCount()
})
</script>

<template>
  <div class="space-y-4 p-4 md:p-6">
    <div class="flex flex-col gap-3 rounded-xl border bg-background p-5 shadow-sm md:flex-row md:items-center md:justify-between">
      <div class="space-y-1">
        <div class="flex items-center gap-2">
          <div class="flex h-9 w-9 items-center justify-center rounded-lg bg-primary/10 text-primary">
            <Bell class="h-4 w-4" />
          </div>
          <div>
            <h1 class="text-lg font-semibold text-foreground">通知中心</h1>
            <p class="text-sm text-muted-foreground">统一处理站内消息、系统提醒和待办触达。</p>
          </div>
        </div>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <Badge variant="secondary" class="h-8 rounded-md px-3 text-xs">总计 {{ stats.total }}</Badge>
        <Badge variant="secondary" class="h-8 rounded-md px-3 text-xs">未读 {{ stats.unread }}</Badge>
        <Button variant="outline" size="sm" @click="notificationStore.fetchNotifications(true)">刷新列表</Button>
      </div>
    </div>

    <div class="grid gap-4 lg:grid-cols-[260px_minmax(0,1fr)]">
      <Card class="rounded-xl border shadow-sm">
        <CardHeader class="pb-3">
          <CardTitle class="text-sm">筛选与概览</CardTitle>
        </CardHeader>
        <CardContent class="space-y-4">
          <Input v-model="searchQuery" placeholder="搜索标题或内容" />

          <div class="space-y-2">
            <button
              type="button"
              class="flex w-full items-center justify-between rounded-md border px-3 py-2 text-sm transition-colors"
              :class="currentFilter === 'all' ? 'border-primary bg-primary/5 text-primary' : 'hover:bg-muted'"
              @click="currentFilter = 'all'"
            >
              <span>全部通知</span>
              <span class="text-xs text-muted-foreground">{{ stats.total }}</span>
            </button>
            <button
              type="button"
              class="flex w-full items-center justify-between rounded-md border px-3 py-2 text-sm transition-colors"
              :class="currentFilter === 'unread' ? 'border-primary bg-primary/5 text-primary' : 'hover:bg-muted'"
              @click="currentFilter = 'unread'"
            >
              <span>仅看未读</span>
              <span class="text-xs text-muted-foreground">{{ stats.unread }}</span>
            </button>
            <button
              type="button"
              class="flex w-full items-center justify-between rounded-md border px-3 py-2 text-sm transition-colors"
              :class="currentFilter === 'read' ? 'border-primary bg-primary/5 text-primary' : 'hover:bg-muted'"
              @click="currentFilter = 'read'"
            >
              <span>已处理</span>
              <span class="text-xs text-muted-foreground">{{ stats.read }}</span>
            </button>
          </div>

          <div class="rounded-lg border bg-muted/20 p-3">
            <div class="flex items-start gap-2">
              <Inbox class="mt-0.5 h-4 w-4 text-muted-foreground" />
              <p class="text-xs leading-5 text-muted-foreground">
                打开某条通知后会自动标记为已读；如果通知带有业务链接，会直接跳到对应页面。
              </p>
            </div>
          </div>
        </CardContent>
      </Card>

      <Card class="rounded-xl border shadow-sm">
        <CardContent class="p-0">
          <NotificationList
            :items="filteredNotifications"
            :loading="notificationStore.isLoading"
            :unread-count="notificationStore.unreadCount"
            empty-text="当前筛选下没有通知"
            @delete="notificationStore.deleteNotificationById($event.id)"
            @read-all="notificationStore.markAllAsRead()"
            @select="openNotification"
          />
        </CardContent>
      </Card>
    </div>
  </div>
</template>
