<script setup lang="ts">
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { ArrowDown, Loader2, MessageSquare } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import type { ImMessage } from '@/api/message/v1/im'
import { useImStore } from '@/store/modules/im'
import { useUserStore } from '@/store/modules/user'
import { formatDateSeparator } from './utils'
import MessageBubble from './MessageBubble.vue'

type RenderItem =
  | { key: string; kind: 'date'; label: string }
  | { key: string; kind: 'message'; message: ImMessage }

const imStore = useImStore()
const userStore = useUserStore()
const messageContainer = ref<HTMLElement | null>(null)
const isLoadingMore = ref(false)
const shouldStickToBottom = ref(true)
const hasHiddenNewMessages = ref(false)

const renderItems = computed<RenderItem[]>(() => {
  const items: RenderItem[] = []
  let lastDate = ''

  for (const message of imStore.messages) {
    const dateKey = message.created_at ? new Date(message.created_at).toDateString() : ''
    if (dateKey && dateKey !== lastDate) {
      lastDate = dateKey
      items.push({
        key: `date-${dateKey}`,
        kind: 'date',
        label: formatDateSeparator(message.created_at),
      })
    }

    items.push({
      key: `message-${message.id}`,
      kind: 'message',
      message,
    })
  }

  return items
})

const messageIdsSignature = computed(() => imStore.messages.map((message) => message.id).join(','))

function scrollToBottom(smooth = false) {
  nextTick(() => {
    if (!messageContainer.value) {
      return
    }

    messageContainer.value.scrollTo({
      top: messageContainer.value.scrollHeight,
      behavior: smooth ? 'smooth' : 'auto',
    })
    hasHiddenNewMessages.value = false
  })
}

function handleScroll() {
  if (!messageContainer.value) {
    return
  }

  const { scrollTop, scrollHeight, clientHeight } = messageContainer.value
  shouldStickToBottom.value = scrollHeight - (scrollTop + clientHeight) < 96

  if (shouldStickToBottom.value) {
    hasHiddenNewMessages.value = false
  }

  if (scrollTop < 96 && !isLoadingMore.value && imStore.hasMoreHistory) {
    void loadMoreHistory()
  }
}

async function loadMoreHistory() {
  if (!imStore.currentConversation || !messageContainer.value) {
    return
  }

  isLoadingMore.value = true
  const previousHeight = messageContainer.value.scrollHeight
  await imStore.loadHistory(imStore.currentConversation.id)
  await nextTick()

  if (messageContainer.value) {
    const newHeight = messageContainer.value.scrollHeight
    messageContainer.value.scrollTop = newHeight - previousHeight
  }

  isLoadingMore.value = false
}

function isCurrentUser(message: ImMessage) {
  return message.sender_id === userStore.info?.id
}

function getSender(message: ImMessage) {
  return imStore.accountDirectory.get(message.sender_id)
}

async function handleRecall(messageId: number) {
  await imStore.recallMessageById(messageId)
}

watch(
  () => imStore.currentConversation?.id,
  () => {
    shouldStickToBottom.value = true
    hasHiddenNewMessages.value = false
    scrollToBottom()
  }
)

watch(messageIdsSignature, (current, previous) => {
  const previousCount = previous ? previous.split(',').filter(Boolean).length : 0
  const currentCount = current ? current.split(',').filter(Boolean).length : 0

  if (currentCount <= previousCount) {
    return
  }

  if (shouldStickToBottom.value) {
    scrollToBottom()
    return
  }

  hasHiddenNewMessages.value = true
})

onMounted(() => {
  scrollToBottom()
})
</script>

<template>
  <div class="relative h-full min-h-0">
    <div ref="messageContainer" class="h-full overflow-y-auto px-5 py-4" @scroll="handleScroll">
      <div v-if="isLoadingMore" class="flex justify-center py-2 text-xs text-muted-foreground">
        <Loader2 class="mr-2 h-3.5 w-3.5 animate-spin" />
        正在加载更早的消息
      </div>

      <div v-if="imStore.messages.length === 0" class="flex h-full min-h-[360px] items-center justify-center">
        <div class="text-center">
          <div class="mx-auto flex h-12 w-12 items-center justify-center rounded-md bg-muted text-muted-foreground">
            <MessageSquare class="h-5 w-5" />
          </div>
          <p class="mt-3 text-sm font-medium text-foreground">还没有消息</p>
          <p class="mt-1 text-xs text-muted-foreground">发送文本、图片或文件开始这段会话。</p>
        </div>
      </div>

      <div v-else class="space-y-4">
        <template v-for="item in renderItems" :key="item.key">
          <div v-if="item.kind === 'date'" class="flex justify-center">
            <span class="rounded-md bg-muted px-2 py-1 text-[11px] text-muted-foreground">
              {{ item.label }}
            </span>
          </div>

          <MessageBubble
            v-else
            :message="item.message"
            :sender="getSender(item.message)"
            :own="isCurrentUser(item.message)"
            @recall="handleRecall"
          />
        </template>
      </div>
    </div>

    <Button
      v-if="hasHiddenNewMessages || !shouldStickToBottom"
      size="sm"
      class="absolute bottom-4 left-1/2 h-8 -translate-x-1/2 rounded-full px-3 text-xs shadow-md"
      @click="scrollToBottom(true)"
    >
      <ArrowDown class="mr-1 h-3.5 w-3.5" />
      {{ hasHiddenNewMessages ? '新消息' : '回到底部' }}
    </Button>
  </div>
</template>
