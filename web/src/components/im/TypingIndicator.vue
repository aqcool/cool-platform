<script setup lang="ts">
import { useImStore } from '@/store/modules/im'

const imStore = useImStore()
</script>

<template>
  <div v-if="imStore.currentTypingUsers.length > 0" class="flex items-center gap-1 text-xs text-gray-500">
    <div class="flex gap-0.5">
      <span class="h-1 w-1 animate-bounce rounded-full bg-gray-400" style="animation-delay: 0ms" />
      <span class="h-1 w-1 animate-bounce rounded-full bg-gray-400" style="animation-delay: 150ms" />
      <span class="h-1 w-1 animate-bounce rounded-full bg-gray-400" style="animation-delay: 300ms" />
    </div>
    <span>正在输入...</span>
  </div>
</template>
