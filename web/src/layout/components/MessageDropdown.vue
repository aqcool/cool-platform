<script setup lang="ts">
import { useRouter } from 'vue-router'
import { Button } from '@/components/ui/button'
import { DropdownMenu, DropdownMenuContent, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { ScrollArea } from '@/components/ui/scroll-area'
import { useImStore } from '@/store/modules/im'
import type { Conversation } from '@/api/message/v1/im'

const imStore = useImStore()
const router = useRouter()

async function handleOpenChange(open: boolean) {
  if (!open) {
    return
  }

  imStore.initWebSocket()
  await Promise.all([imStore.fetchConversations(), imStore.ensureAccountDirectory()])
}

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

async function openMessageCenter() {
  await router.push('/message-center/index')
}
</script>

<template>
  <DropdownMenu @update:open="handleOpenChange">
    <DropdownMenuTrigger as-child>
      <slot />
    </DropdownMenuTrigger>

    <DropdownMenuContent align="end" class="w-[400px] overflow-hidden rounded-xl p-0">
      <div class="flex items-center justify-between border-b px-4 py-3">
        <div>
          <h3 class="text-sm font-semibold text-foreground">消息</h3>
          <p class="text-xs text-muted-foreground">最近会话和未读动态</p>
        </div>
        <div
          v-if="imStore.unreadCount > 0"
          class="rounded-full bg-primary px-2 py-0.5 text-[10px] font-semibold text-primary-foreground"
        >
          {{ imStore.unreadCount > 99 ? '99+' : imStore.unreadCount }} 未读
        </div>
      </div>

      <ScrollArea class="h-[320px]">
        <div v-if="imStore.isLoading" class="flex h-40 items-center justify-center text-sm text-muted-foreground">
          正在加载会话...
        </div>

        <div v-else-if="imStore.sortedConversations.length === 0" class="flex h-40 items-center justify-center text-sm text-muted-foreground">
          暂无会话
        </div>

        <div v-else class="divide-y">
          <button
            v-for="conversation in imStore.sortedConversations.slice(0, 8)"
            :key="conversation.id"
            type="button"
            class="flex w-full items-center gap-3 px-4 py-3 text-left transition-colors hover:bg-muted/50"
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
          </button>
        </div>
      </ScrollArea>

      <div class="border-t bg-muted/20 px-4 py-3">
        <Button variant="outline" class="w-full justify-between" @click="openMessageCenter">
          查看全部消息
          <span class="text-xs text-muted-foreground">{{ imStore.sortedConversations.length }} 个会话</span>
        </Button>
      </div>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
