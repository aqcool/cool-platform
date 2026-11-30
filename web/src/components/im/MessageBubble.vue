<script setup lang="ts">
import { computed } from 'vue'
import { MoreHorizontal, RotateCcw } from 'lucide-vue-next'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'
import type { Account } from '@/api/shared/types/account'
import type { ImMessage } from '@/api/message/v1/im'
import {
  formatMessageTime,
  getDisplayName,
  getInitials,
  isImageMessage,
  parseMessageExtra,
} from './utils'
import MessageAttachmentCard from './MessageAttachmentCard.vue'

const props = defineProps<{
  message: ImMessage
  sender?: Account
  own: boolean
}>()

const emit = defineEmits<{
  recall: [messageId: number]
}>()

const senderName = computed(() => getDisplayName(props.sender))
const extra = computed(() => parseMessageExtra(props.message.extra))
const isFileMessage = computed(() => props.message.type === 2 || props.message.type === 3 || Boolean(extra.value?.url))
</script>

<template>
  <div :class="cn('group flex gap-3', own ? 'justify-end' : 'justify-start')">
    <Avatar v-if="!own" class="mt-5 h-8 w-8 shrink-0">
      <AvatarImage v-if="sender?.avatar" :src="sender.avatar" :alt="senderName" />
      <AvatarFallback>{{ getInitials(senderName) }}</AvatarFallback>
    </Avatar>

    <div :class="cn('flex max-w-[72%] flex-col gap-1', own ? 'items-end' : 'items-start')">
      <div :class="cn('flex items-center gap-2 text-xs text-muted-foreground', own && 'flex-row-reverse')">
        <span v-if="!own" class="max-w-[180px] truncate">{{ senderName }}</span>
        <span>{{ formatMessageTime(message.created_at) }}</span>
        <span v-if="message.edited_at">已编辑</span>
      </div>

      <div class="flex items-start gap-1">
        <DropdownMenu v-if="own && !message.recalled_at">
          <DropdownMenuTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="mt-1 h-7 w-7 opacity-0 transition-opacity group-hover:opacity-100"
            >
              <MoreHorizontal class="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @click="emit('recall', message.id)">
              <RotateCcw class="mr-2 h-4 w-4" />
              撤回
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>

        <div
          :class="
            cn(
              'rounded-md border px-3 py-2 shadow-sm',
              own
                ? 'border-primary bg-primary text-primary-foreground'
                : 'border-border bg-background text-foreground',
              isFileMessage && 'bg-transparent p-0 shadow-none',
              message.recalled_at && 'bg-muted/70 text-muted-foreground'
            )
          "
        >
          <div v-if="message.recalled_at" class="text-sm italic">消息已撤回</div>

          <template v-else>
            <MessageAttachmentCard
              v-if="isFileMessage"
              :content="message.content"
              :meta="extra"
            />
            <div v-else-if="message.type === 1" class="whitespace-pre-wrap break-words text-sm leading-6">
              {{ message.content }}
            </div>
            <div v-else-if="isImageMessage(message, extra)" class="overflow-hidden rounded-md">
              <img :src="message.content" class="max-h-[320px] max-w-[420px] object-contain" />
            </div>
            <div v-else class="whitespace-pre-wrap break-words text-sm leading-6">{{ message.content }}</div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
