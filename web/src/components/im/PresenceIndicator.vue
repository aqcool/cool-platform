<script setup lang="ts">
import { computed } from 'vue'
import { useImStore } from '@/store/modules/im'

const props = defineProps<{
  userId: number
}>()

const imStore = useImStore()

const userPresence = computed(() => {
  return imStore.presence.get(props.userId)
})

const statusColor = computed(() => {
  if (!userPresence.value) return 'bg-gray-400'

  switch (userPresence.value.status) {
    case 'online':
      return 'bg-green-500'
    case 'busy':
      return 'bg-red-500'
    case 'away':
      return 'bg-yellow-500'
    default:
      return 'bg-gray-400'
  }
})
</script>

<template>
  <div
    :class="[
      'absolute bottom-0 right-0 h-3 w-3 rounded-full border-2 border-white',
      statusColor,
    ]"
  />
</template>
