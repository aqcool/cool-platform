<script setup lang="ts">
import { onMounted } from 'vue'
import { Bell } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import InboxDropdown from './InboxDropdown.vue'
import { useInbox } from '@/composables/useInbox'

const { totalUnread, initInbox } = useInbox()

onMounted(async () => {
  await initInbox()
})
</script>

<template>
  <div class="relative">
    <InboxDropdown>
      <Button variant="ghost" size="icon" class="relative h-9 w-9 rounded-md text-foreground">
        <Bell class="h-[18px] w-[18px]" />
        <span
          v-if="totalUnread > 0"
          class="absolute right-2 top-1.5 h-2 w-2 rounded-full bg-red-500 ring-2 ring-background"
          aria-hidden="true"
        />
      </Button>
    </InboxDropdown>
  </div>
</template>
