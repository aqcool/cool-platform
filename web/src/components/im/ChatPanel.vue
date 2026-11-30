<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { Forward, Pin, Search, Users, X } from 'lucide-vue-next'
import { toast } from 'vue-sonner'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Separator } from '@/components/ui/separator'
import type { ImMessage } from '@/api/message/v1/im'
import { useImStore } from '@/store/modules/im'
import { useUserStore } from '@/store/modules/user'
import { formatMessageTime, getDisplayName, getInitials } from './utils'
import ConversationList from './ConversationList.vue'
import ConversationDetails from './ConversationDetails.vue'
import MessageInput from './MessageInput.vue'
import MessageList from './MessageList.vue'
import PresenceIndicator from './PresenceIndicator.vue'
import TypingIndicator from './TypingIndicator.vue'

const imStore = useImStore()
const userStore = useUserStore()
const conversationMeta = computed(() => imStore.currentConversationMeta)

const searchOpen = ref(false)
const searchMode = ref<'text' | 'images' | 'files'>('text')
const searchKeyword = ref('')
const searching = ref(false)
const searchResults = ref<ImMessage[]>([])
const hasSearched = ref(false)

const forwardOpen = computed({
  get: () => Boolean(imStore.forwardingMessage),
  set: (val) => {
    if (!val) imStore.forwardingMessage = null
  },
})
const forwarding = ref(false)

async function handleRunSearch() {
  if (!imStore.currentConversation) return
  const messageType = searchMode.value === 'images' ? 2 : searchMode.value === 'files' ? 3 : 0
  const q = searchKeyword.value.trim()
  if (searchMode.value === 'text' && !q) {
    searchResults.value = []
    hasSearched.value = false
    return
  }
  searching.value = true
  hasSearched.value = true
  try {
    searchResults.value = await imStore.searchConversationMessages(
      q,
      imStore.currentConversation.id,
      messageType
    )
  } finally {
    searching.value = false
  }
}

function switchSearchMode(mode: 'text' | 'images' | 'files') {
  searchMode.value = mode
  if (mode !== 'text') {
    void handleRunSearch()
  } else {
    searchResults.value = []
    hasSearched.value = false
  }
}

function closeSearch() {
  searchOpen.value = false
  searchMode.value = 'text'
  searchKeyword.value = ''
  searchResults.value = []
  hasSearched.value = false
}

async function handleForwardTo(targetConversationId: number) {
  const source = imStore.forwardingMessage
  if (!source || forwarding.value) return
  forwarding.value = true
  try {
    const sent = await imStore.sendNewMessage(
      source.content,
      source.type,
      source.extra || undefined,
      undefined,
      targetConversationId
    )
    if (sent) {
      imStore.forwardingMessage = null
      toast.success('消息已转发')
    }
  } finally {
    forwarding.value = false
  }
}

watch(
  () => imStore.currentConversation?.id,
  (convId) => {
    closeSearch()
    imStore.replyingTo = null
    if (convId) {
      void imStore.fetchPinnedMessages(convId)
    } else {
      imStore.pinnedMessages = []
    }
  },
  { immediate: true }
)

onMounted(async () => {
  if (userStore.getToken) {
    await Promise.all([imStore.fetchConversations(), imStore.ensureAccountDirectory()])
  }
})
</script>

<template>
  <div class="grid h-full min-h-0 w-full grid-cols-[340px_minmax(0,1fr)_300px] bg-background">
    <div class="min-h-0 border-r">
      <ConversationList class="h-full w-full" />
    </div>

    <div class="flex min-w-0 flex-col bg-muted/10">
      <template v-if="imStore.currentConversation && conversationMeta">
        <div class="flex h-16 items-center justify-between gap-3 bg-background px-5">
          <div class="flex min-w-0 items-center gap-3">
            <div class="relative flex h-10 w-10 shrink-0 items-center justify-center overflow-hidden rounded-md bg-muted">
              <img
                v-if="conversationMeta.avatar"
                :src="conversationMeta.avatar"
                :alt="conversationMeta.title"
                class="h-full w-full object-cover"
              />
              <span v-else class="text-sm font-semibold text-muted-foreground">
                {{ getInitials(conversationMeta.title) }}
              </span>
              <PresenceIndicator v-if="conversationMeta.peerUserId" :user-id="conversationMeta.peerUserId" />
            </div>

            <div class="min-w-0">
              <div class="truncate text-sm font-semibold text-foreground">{{ conversationMeta.title }}</div>
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <span class="truncate">{{ conversationMeta.participantLabel }}</span>
                <TypingIndicator v-if="imStore.currentTypingUsers.length > 0" />
              </div>
            </div>
          </div>

          <div class="flex items-center gap-2">
            <Button
              variant="ghost"
              size="icon"
              class="h-8 w-8"
              title="搜索当前会话消息"
              @click="searchOpen = !searchOpen"
            >
              <Search class="h-4 w-4" />
            </Button>
            <div class="flex items-center gap-1 rounded-md border bg-background px-2 py-1 text-xs text-muted-foreground">
              <Users class="h-3.5 w-3.5" />
              {{ conversationMeta.memberCount }} 位成员
            </div>
          </div>
        </div>

        <!-- 会话内消息搜索条 -->
        <div v-if="searchOpen" class="border-t bg-background px-5 py-2.5 space-y-2">
          <div class="flex flex-wrap items-center gap-2">
            <div class="flex items-center gap-1">
              <Button
                size="sm"
                class="h-7 px-2.5 text-xs"
                :variant="searchMode === 'text' ? 'default' : 'outline'"
                @click="switchSearchMode('text')"
              >
                文本
              </Button>
              <Button
                size="sm"
                class="h-7 px-2.5 text-xs"
                :variant="searchMode === 'images' ? 'default' : 'outline'"
                @click="switchSearchMode('images')"
              >
                图片
              </Button>
              <Button
                size="sm"
                class="h-7 px-2.5 text-xs"
                :variant="searchMode === 'files' ? 'default' : 'outline'"
                @click="switchSearchMode('files')"
              >
                文件
              </Button>
            </div>
            <Input
              v-model="searchKeyword"
              :placeholder="searchMode === 'text' ? '输入关键词搜索历史消息...' : '可选：按文件名过滤'"
              class="h-8 flex-1 min-w-[160px] text-xs"
              @keyup.enter="handleRunSearch"
            />
            <Button size="sm" class="h-8" :disabled="searching" @click="handleRunSearch">
              {{ searching ? '搜索中' : '搜索' }}
            </Button>
            <Button variant="ghost" size="icon" class="h-8 w-8" @click="closeSearch">
              <X class="h-4 w-4" />
            </Button>
          </div>
          <div v-if="hasSearched" class="max-h-44 overflow-y-auto rounded-md border bg-muted/20 p-2 text-xs">
            <div v-if="searchResults.length === 0" class="py-2 text-center text-muted-foreground">
              未找到匹配的消息
            </div>
            <div v-else class="space-y-1.5">
              <div
                v-for="msg in searchResults"
                :key="msg.id"
                class="rounded bg-background px-2.5 py-1.5 shadow-xs"
              >
                <div class="flex items-center justify-between text-[11px] text-muted-foreground">
                  <span>{{ getDisplayName(imStore.accountDirectory.get(String(msg.sender_id))) }}</span>
                  <span>{{ formatMessageTime(msg.created_at) }}</span>
                </div>
                <div class="mt-0.5 line-clamp-2 text-foreground">
                  {{ msg.type === 2 ? '[图片] ' + msg.content : msg.content }}
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 置顶消息横幅 -->
        <div
          v-if="imStore.pinnedMessages.length > 0"
          class="flex items-center justify-between gap-2 border-t bg-amber-500/5 px-5 py-2 text-xs"
        >
          <div class="flex min-w-0 items-center gap-2">
            <Pin class="h-3.5 w-3.5 shrink-0 text-amber-600" />
            <span class="shrink-0 font-medium text-amber-700 dark:text-amber-400">
              置顶 ({{ imStore.pinnedMessages.length }})：
            </span>
            <span class="truncate text-muted-foreground">
              {{ imStore.pinnedMessages[0].content }}
            </span>
          </div>
          <Button
            variant="ghost"
            size="sm"
            class="h-6 px-2 text-[11px] text-muted-foreground hover:text-foreground"
            @click="imStore.pinMessageById(imStore.pinnedMessages[0].id, false)"
          >
            取消置顶
          </Button>
        </div>

        <Separator />

        <div class="min-h-0 flex-1">
          <MessageList />
        </div>

        <Separator />

        <MessageInput />
      </template>

      <div v-else class="flex flex-1 items-center justify-center px-6">
        <div class="space-y-2 text-center">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-full bg-muted">
            <Users class="h-5 w-5 text-muted-foreground" />
          </div>
          <p class="text-sm font-medium text-foreground">选择一个会话开始协作</p>
          <p class="text-xs text-muted-foreground">支持单聊与群聊，新消息会实时刷新。</p>
        </div>
      </div>
    </div>

    <ConversationDetails class="min-h-0 border-l" />

    <!-- 转发消息弹窗 -->
    <Dialog v-model:open="forwardOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2">
            <Forward class="h-4 w-4 text-primary" />
            转发消息
          </DialogTitle>
          <DialogDescription>选择要转发到的目标会话</DialogDescription>
        </DialogHeader>
        <div class="max-h-72 space-y-1 overflow-y-auto py-2">
          <button
            v-for="vm in imStore.conversationViewModels"
            :key="vm.id"
            type="button"
            :disabled="forwarding"
            class="flex w-full items-center justify-between rounded-md border px-3 py-2 text-left text-sm transition-colors hover:bg-muted/60"
            @click="handleForwardTo(vm.id)"
          >
            <div class="min-w-0">
              <div class="truncate font-medium">{{ vm.title }}</div>
              <div class="truncate text-xs text-muted-foreground">{{ vm.participantLabel }}</div>
            </div>
            <span class="shrink-0 text-xs text-primary">发送</span>
          </button>
          <div
            v-if="imStore.conversationViewModels.length === 0"
            class="py-8 text-center text-xs text-muted-foreground"
          >
            暂无可选会话
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
