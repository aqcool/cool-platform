<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { MessageSquarePlus, Search, SlidersHorizontal } from 'lucide-vue-next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { useImStore } from '@/store/modules/im'
import type { ConversationViewModel } from '@/store/modules/im'
import { formatConversationTime, getInitials } from './utils'
import PresenceIndicator from './PresenceIndicator.vue'
import CreateConversationDialog from './CreateConversationDialog.vue'

const emit = defineEmits<{
  select: []
}>()

const imStore = useImStore()
const searchQuery = ref('')
const filterMode = ref<'all' | 'unread'>('all')
const showCreateDialog = ref(false)

const filteredConversations = computed(() => {
  const keyword = searchQuery.value.trim().toLowerCase()

  return imStore.conversationViewModels.filter((item) => {
    if (filterMode.value === 'unread' && item.unreadCount === 0) {
      return false
    }

    if (!keyword) {
      return true
    }

    return [item.title, item.subtitle, item.participantLabel, item.lastMessageLabel]
      .filter(Boolean)
      .some((value) => value.toLowerCase().includes(keyword))
  })
})

function selectConversation(item: ConversationViewModel) {
  void imStore.selectConversation(item.conversation)
  emit('select')
}

onMounted(() => {
  void imStore.ensureAccountDirectory()
})
</script>

<template>
  <div class="flex h-full flex-col bg-background">
    <div class="space-y-3 border-b px-4 py-4">
      <div class="flex items-center justify-between gap-3">
        <div class="min-w-0">
          <h2 class="text-sm font-semibold text-foreground">消息中心</h2>
          <p class="truncate text-xs text-muted-foreground">
            {{ imStore.unreadCount > 0 ? `${imStore.unreadCount} 条未读消息` : '实时会话与历史记录' }}
          </p>
        </div>

        <Button variant="outline" size="icon" class="h-9 w-9" @click="showCreateDialog = true">
          <MessageSquarePlus class="h-4 w-4" />
        </Button>
      </div>

      <div class="relative">
        <Search class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
        <Input v-model="searchQuery" class="h-9 pl-9" placeholder="搜索会话、成员或摘要" />
      </div>

      <div class="flex items-center gap-2">
        <Button
          size="sm"
          :variant="filterMode === 'all' ? 'default' : 'outline'"
          class="h-7 rounded-md px-2 text-xs"
          @click="filterMode = 'all'"
        >
          全部
        </Button>
        <Button
          size="sm"
          :variant="filterMode === 'unread' ? 'default' : 'outline'"
          class="h-7 rounded-md px-2 text-xs"
          @click="filterMode = 'unread'"
        >
          未读
        </Button>
        <div class="ml-auto flex items-center gap-1 text-xs text-muted-foreground">
          <SlidersHorizontal class="h-3.5 w-3.5" />
          {{ filteredConversations.length }}
        </div>
      </div>
    </div>

    <ScrollArea class="flex-1">
      <div v-if="imStore.isLoading" class="space-y-2 p-3">
        <div v-for="index in 6" :key="index" class="flex gap-3 rounded-md px-2 py-3">
          <div class="h-10 w-10 animate-pulse rounded-md bg-muted" />
          <div class="min-w-0 flex-1 space-y-2">
            <div class="h-3 w-2/3 animate-pulse rounded bg-muted" />
            <div class="h-3 w-5/6 animate-pulse rounded bg-muted" />
          </div>
        </div>
      </div>

      <div
        v-else-if="filteredConversations.length === 0"
        class="flex h-52 flex-col items-center justify-center gap-2 px-8 text-center"
      >
        <div class="flex h-10 w-10 items-center justify-center rounded-md bg-muted text-muted-foreground">
          <Search class="h-4 w-4" />
        </div>
        <p class="text-sm font-medium text-foreground">
          {{ searchQuery || filterMode === 'unread' ? '没有匹配的会话' : '还没有会话' }}
        </p>
        <p class="text-xs leading-5 text-muted-foreground">新建单聊或群聊后，会话会出现在这里。</p>
      </div>

      <div v-else class="space-y-1 p-2">
        <button
          v-for="item in filteredConversations"
          :key="item.id"
          type="button"
          :class="
            cn(
              'flex w-full items-center gap-3 rounded-md px-3 py-3 text-left transition-colors',
              item.isActive ? 'bg-primary/10 text-foreground' : 'hover:bg-muted/70'
            )
          "
          @click="selectConversation(item)"
        >
          <div class="relative shrink-0">
            <Avatar class="h-10 w-10 rounded-md">
              <AvatarImage v-if="item.avatar" :src="item.avatar" :alt="item.title" />
              <AvatarFallback class="rounded-md">{{ getInitials(item.title) }}</AvatarFallback>
            </Avatar>
            <PresenceIndicator v-if="item.peerUserId" :user-id="item.peerUserId" />
          </div>

          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-center justify-between gap-2">
              <span class="truncate text-sm font-medium text-foreground">{{ item.title }}</span>
              <span class="shrink-0 text-[11px] text-muted-foreground">
                {{ formatConversationTime(item.lastMessageAt) }}
              </span>
            </div>

            <div class="flex items-center gap-2">
              <p class="min-w-0 flex-1 truncate text-xs text-muted-foreground">
                {{ item.lastMessageLabel || item.subtitle }}
              </p>

              <Badge
                v-if="item.unreadCount > 0"
                class="h-5 min-w-5 justify-center rounded-full px-1.5 text-[10px]"
              >
                {{ item.unreadCount > 99 ? '99+' : item.unreadCount }}
              </Badge>
            </div>
          </div>
        </button>
      </div>
    </ScrollArea>

    <CreateConversationDialog v-model:open="showCreateDialog" @created="emit('select')" />
  </div>
</template>
