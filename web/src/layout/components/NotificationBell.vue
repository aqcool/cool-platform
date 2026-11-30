<script setup lang="ts">
import { onMounted } from 'vue'
import { Bell } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import NotificationDropdown from './NotificationDropdown.vue'
import { useNotificationStore } from '@/store/modules/notification'

const notificationStore = useNotificationStore()

onMounted(() => {
  void notificationStore.fetchUnreadCount()
})
</script>

<template>
  <div class="relative">
    <NotificationDropdown>
      <Button variant="ghost" size="icon" class="relative h-10 w-10 rounded-lg text-muted-foreground hover:text-foreground">
        <Bell class="h-5 w-5" />
        <div
          v-if="notificationStore.unreadCount > 0"
          class="absolute right-1.5 top-1.5 flex h-4 min-w-[16px] items-center justify-center rounded-full bg-destructive px-1 text-[10px] font-semibold text-destructive-foreground"
        >
          {{ notificationStore.unreadCount > 99 ? '99+' : notificationStore.unreadCount }}
        </div>
      </Button>
    </NotificationDropdown>
  </div>
</template>
