<script setup lang="ts">
import { computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import ChatPanel from '@/components/im/ChatPanel.vue'
import { useImStore } from '@/store/modules/im'

const route = useRoute()
const imStore = useImStore()

const selectedConversationId = computed(() => {
  const raw = route.query.conversation_id
  if (typeof raw !== 'string') {
    return null
  }

  const parsed = Number(raw)
  return Number.isFinite(parsed) ? parsed : null
})

async function resolveConversationSelection() {
  if (!imStore.conversations.length) {
    return
  }

  if (selectedConversationId.value) {
    await imStore.selectConversationById(selectedConversationId.value)
    return
  }

  if (!imStore.currentConversation) {
    await imStore.selectConversation(imStore.sortedConversations[0])
  }
}

onMounted(async () => {
  imStore.initWebSocket()
  await Promise.all([imStore.fetchConversations(), imStore.ensureAccountDirectory()])
  await resolveConversationSelection()
})

watch(
  () => route.query.conversation_id,
  async () => {
    await resolveConversationSelection()
  }
)
</script>

<template>
  <div class="h-full min-h-0 overflow-hidden rounded-lg border bg-background">
    <ChatPanel />
  </div>
</template>
