<script setup lang="ts">
import { onMounted } from 'vue'
import { MessageSquare } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import MessageDropdown from './MessageDropdown.vue'
import { useImStore } from '@/store/modules/im'

const imStore = useImStore()

onMounted(async () => {
  imStore.initWebSocket()
  await Promise.all([imStore.fetchConversations(), imStore.ensureAccountDirectory()])
})
</script>

<template>
  <div class="relative">
    <MessageDropdown>
      <Button variant="ghost" size="icon" class="relative h-10 w-10 rounded-lg text-muted-foreground hover:text-foreground">
        <MessageSquare class="h-5 w-5" />
        <div
          v-if="imStore.unreadCount > 0"
          class="absolute right-1.5 top-1.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-primary px-1 text-[10px] font-semibold text-primary-foreground"
        >
          {{ imStore.unreadCount > 99 ? '99+' : imStore.unreadCount }}
        </div>
      </Button>
    </MessageDropdown>
  </div>
</template>
