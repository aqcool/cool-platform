<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { Users } from 'lucide-vue-next'
import { Separator } from '@/components/ui/separator'
import { useImStore } from '@/store/modules/im'
import { useUserStore } from '@/store/modules/user'
import { getInitials } from './utils'
import ConversationList from './ConversationList.vue'
import ConversationDetails from './ConversationDetails.vue'
import MessageInput from './MessageInput.vue'
import MessageList from './MessageList.vue'
import PresenceIndicator from './PresenceIndicator.vue'
import TypingIndicator from './TypingIndicator.vue'

const imStore = useImStore()
const userStore = useUserStore()
const conversationMeta = computed(() => imStore.currentConversationMeta)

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

          <div class="flex items-center gap-1 rounded-md border bg-background px-2 py-1 text-xs text-muted-foreground">
            <Users class="h-3.5 w-3.5" />
            {{ conversationMeta.memberCount }} 位成员
          </div>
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
  </div>
</template>
