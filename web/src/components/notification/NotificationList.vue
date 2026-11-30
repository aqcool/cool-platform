<script setup lang="ts">
import { computed } from 'vue'
import { Bell, CheckCheck, ChevronRight, Trash2 } from 'lucide-vue-next'
import type { Notification } from '@/api/message/v1/notification'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    items: Notification[]
    loading?: boolean
    compact?: boolean
    unreadCount?: number
    emptyText?: string
  }>(),
  {
    loading: false,
    compact: false,
    unreadCount: 0,
    emptyText: '暂无通知',
  }
)

const emit = defineEmits<{
  select: [notification: Notification]
  delete: [notification: Notification]
  readAll: []
}>()

const listHeightClass = computed(() => (props.compact ? 'h-[320px]' : 'h-[calc(100vh-18rem)]'))

function formatTime(value?: string) {
  if (!value) {
    return ''
  }

  const date = new Date(value)
  const now = new Date()
  const diff = now.getTime() - date.getTime()

  if (diff < 60_000) return '刚刚'
  if (diff < 3_600_000) return `${Math.floor(diff / 60_000)} 分钟前`
  if (diff < 86_400_000) return `${Math.floor(diff / 3_600_000)} 小时前`
  if (diff < 604_800_000) return `${Math.floor(diff / 86_400_000)} 天前`

  return date.toLocaleDateString('zh-CN', {
    month: 'numeric',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  })
}

function getTypeLabel(type: string) {
  switch (type) {
    case 'urgent':
      return '紧急'
    case 'important':
      return '重要'
    case 'system':
      return '系统'
    default:
      return '通知'
  }
}

function getTypeClass(type: string) {
  switch (type) {
    case 'urgent':
      return 'bg-red-50 text-red-600 border-red-200'
    case 'important':
      return 'bg-amber-50 text-amber-700 border-amber-200'
    case 'system':
      return 'bg-slate-100 text-slate-700 border-slate-200'
    default:
      return 'bg-blue-50 text-blue-700 border-blue-200'
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <div class="flex items-center justify-between border-b px-4 py-3">
      <div>
        <h3 class="text-sm font-semibold text-foreground">通知</h3>
        <p class="text-xs text-muted-foreground">聚合系统提醒与待处理事项</p>
      </div>

      <Button
        v-if="unreadCount > 0"
        variant="ghost"
        size="sm"
        class="h-8 gap-1.5 px-2 text-xs"
        @click="emit('readAll')"
      >
        <CheckCheck class="h-3.5 w-3.5" />
        全部已读
      </Button>
    </div>

    <ScrollArea :class="cn('flex-1', listHeightClass)">
      <div v-if="loading" class="flex h-48 items-center justify-center text-sm text-muted-foreground">
        正在加载通知...
      </div>

      <div v-else-if="items.length === 0" class="flex h-48 flex-col items-center justify-center gap-3 text-center">
        <div class="flex h-12 w-12 items-center justify-center rounded-full bg-muted">
          <Bell class="h-5 w-5 text-muted-foreground" />
        </div>
        <div>
          <p class="text-sm font-medium text-foreground">{{ emptyText }}</p>
          <p class="text-xs text-muted-foreground">新的事件会在这里持续更新</p>
        </div>
      </div>

      <div v-else class="divide-y">
        <button
          v-for="notification in items"
          :key="notification.id"
          type="button"
          :class="
            cn(
              'group flex w-full items-start gap-3 px-4 py-3 text-left transition-colors',
              notification.is_read ? 'bg-background hover:bg-muted/40' : 'bg-primary/5 hover:bg-primary/10'
            )
          "
          @click="emit('select', notification)"
        >
          <div
            :class="
              cn(
                'mt-1 h-2.5 w-2.5 shrink-0 rounded-full',
                notification.is_read ? 'bg-transparent' : 'bg-primary'
              )
            "
          />

          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-center gap-2">
              <span class="truncate text-sm font-medium text-foreground">{{ notification.title }}</span>
              <Badge variant="outline" :class="cn('text-[10px]', getTypeClass(notification.type))">
                {{ getTypeLabel(notification.type) }}
              </Badge>
            </div>
            <p class="line-clamp-2 text-xs leading-5 text-muted-foreground">{{ notification.content }}</p>
            <div class="flex items-center justify-between gap-2">
              <span class="text-[11px] text-muted-foreground">{{ formatTime(notification.created_at) }}</span>
              <ChevronRight class="h-3.5 w-3.5 text-muted-foreground transition-transform group-hover:translate-x-0.5" />
            </div>
          </div>

          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 shrink-0 opacity-0 transition-opacity group-hover:opacity-100"
            @click.stop="emit('delete', notification)"
          >
            <Trash2 class="h-4 w-4" />
          </Button>
        </button>
      </div>
    </ScrollArea>
  </div>
</template>
