<script setup lang="ts">
import { ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import NotificationList from '@/components/notification/NotificationList.vue'
import { useInbox, type InboxTab } from '@/composables/useInbox'
import type { Conversation } from '@/api/message/v1/im'
import type { Notification } from '@/api/message/v1/notification'

const router = useRouter()
const { imStore, notificationStore, totalUnread, getDefaultTab, refreshTab } = useInbox()

const activeTab = ref<InboxTab>('messages')
let isOpening = false

async function handleOpenChange(open: boolean) {
  if (!open) {
    return
  }

  isOpening = true
  activeTab.value = getDefaultTab()
  await refreshTab(activeTab.value)
  isOpening = false
}

watch(activeTab, async (tab) => {
  if (isOpening) {
    return
  }
  await refreshTab(tab)
})

function formatTime(value: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  const now = new Date()
  const diff = now.getTime() - date.getTime()

  if (diff < 60_000) return '刚刚'
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)} 小时前`
  if (diff < 604_800_000) return `${Math.floor(diff / 86_400_000)} 天前`

  return date.toLocaleDateString('zh-CN', { month: 'numeric', day: 'numeric' })
}

async function openConversation(conversation: Conversation) {
  await router.push({
    path: '/message-center/index',
    query: { conversation_id: String(conversation.id) },
  })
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

async function openFullPage() {
  if (activeTab.value === 'messages') {
    await router.push('/message-center/index')
    return
  }
  await router.push({ path: '/message-center/index', query: { tab: 'notifications' } })
}
</script>

<template>
  <DropdownMenu @update:open="handleOpenChange">
    <DropdownMenuTrigger as-child>
      <slot />
    </DropdownMenuTrigger>

    <DropdownMenuContent align="end" class="w-[420px] overflow-hidden rounded-xl p-0">
      <div class="flex items-center justify-between border-b px-4 py-3">
        <div>
          <h3 class="text-sm font-semibold text-foreground">收件箱</h3>
          <p class="text-xs text-muted-foreground">消息与系统通知</p>
        </div>
        <div
          v-if="totalUnread > 0"
          class="rounded-full bg-primary px-2 py-0.5 text-[10px] font-semibold text-primary-foreground"
        >
          {{ totalUnread > 99 ? '99+' : totalUnread }} 未读
        </div>
      </div>

      <Tabs v-model="activeTab" class="gap-0">
        <TabsList class="mx-4 mt-3 grid h-9 w-auto grid-cols-2">
          <TabsTrigger value="messages" class="text-xs">
            消息
            <span
              v-if="imStore.unreadCount > 0"
              class="ml-1 rounded-full bg-primary px-1.5 py-0.5 text-[10px] font-semibold text-primary-foreground"
            >
              {{ imStore.unreadCount > 99 ? '99+' : imStore.unreadCount }}
            </span>
          </TabsTrigger>
          <TabsTrigger value="notifications" class="text-xs">
            通知
            <span
              v-if="notificationStore.unreadCount > 0"
              class="ml-1 rounded-full bg-primary px-1.5 py-0.5 text-[10px] font-semibold text-primary-foreground"
            >
              {{ notificationStore.unreadCount > 99 ? '99+' : notificationStore.unreadCount }}
            </span>
          </TabsTrigger>
        </TabsList>

        <TabsContent value="messages" class="mt-0">
          <ScrollArea class="h-[320px]">
            <div
              v-if="imStore.isLoading"
              class="flex h-40 items-center justify-center text-sm text-muted-foreground"
            >
              正在加载会话...
            </div>

            <div
              v-else-if="imStore.sortedConversations.length === 0"
              class="flex h-40 items-center justify-center text-sm text-muted-foreground"
            >
              暂无会话
            </div>

            <div v-else class="divide-y">
              <Button
                v-for="conversation in imStore.sortedConversations.slice(0, 8)"
                :key="conversation.id"
                variant="ghost"
                class="h-auto w-full justify-start gap-3 rounded-none px-4 py-3 text-left"
                @click="openConversation(conversation)"
              >
                <div class="flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-full bg-muted">
                  <img
                    v-if="imStore.getConversationDisplayMeta(conversation).avatar"
                    :src="imStore.getConversationDisplayMeta(conversation).avatar"
                    :alt="imStore.getConversationDisplayMeta(conversation).title"
                    class="h-full w-full object-cover"
                  />
                  <span v-else class="text-sm font-semibold text-muted-foreground">
                    {{ imStore.getConversationDisplayMeta(conversation).title.slice(0, 1) }}
                  </span>
                </div>

                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2">
                    <span class="truncate text-sm font-medium text-foreground">
                      {{ imStore.getConversationDisplayMeta(conversation).title }}
                    </span>
                    <span class="shrink-0 text-[11px] text-muted-foreground">
                      {{ formatTime(conversation.last_message_at) }}
                    </span>
                  </div>
                  <div class="mt-1 flex items-center justify-between gap-2">
                    <span class="truncate text-xs text-muted-foreground">
                      {{ imStore.getConversationDisplayMeta(conversation).subtitle }}
                    </span>
                    <span
                      v-if="conversation.unread_count > 0"
                      class="rounded-full bg-primary px-1.5 py-0.5 text-[10px] font-semibold text-primary-foreground"
                    >
                      {{ conversation.unread_count > 99 ? '99+' : conversation.unread_count }}
                    </span>
                  </div>
                </div>
              </Button>
            </div>
          </ScrollArea>
        </TabsContent>

        <TabsContent value="notifications" class="mt-0">
          <NotificationList
            compact
            :items="notificationStore.notifications.slice(0, 8)"
            :loading="notificationStore.isLoading"
            :unread-count="notificationStore.unreadCount"
            @delete="notificationStore.deleteNotificationById($event.id)"
            @read-all="notificationStore.markAllAsRead()"
            @select="openNotification"
          />
        </TabsContent>
      </Tabs>

      <div class="border-t bg-muted/20 px-4 py-3">
        <Button variant="outline" class="w-full justify-between" @click="openFullPage">
          {{ activeTab === 'messages' ? '查看全部消息' : '查看全部通知' }}
          <span class="text-xs text-muted-foreground">
            {{
              activeTab === 'messages'
                ? `${imStore.sortedConversations.length} 个会话`
                : `${notificationStore.unreadCount} 条未读`
            }}
          </span>
        </Button>
      </div>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
