<script setup lang="ts">
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { AtSign, FileText, ImageIcon, Loader2, Paperclip, Reply, Send, Smile, X } from 'lucide-vue-next'
import { Button } from '@/components/ui/button'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Textarea } from '@/components/ui/textarea'
import { getDownloadUrl, BizType, FileVisibility } from '@/api/storage/v1/file'
import { useStorageUpload } from '@/composables/useStorageUpload'
import { useImStore } from '@/store/modules/im'
import { formatFileSize, getDisplayName, isImageMime } from './utils'
import { toast } from 'vue-sonner'

const TYPING_IDLE_MS = 1500
const EMOJI_OPTIONS = ['😀', '😂', '😊', '😍', '👍', '👏', '🙏', '💪', '🎉', '🔥', '✅', '❤️', '😅', '🤔', '😭', '😎']

const imStore = useImStore()
const fileInput = ref<HTMLInputElement | null>(null)
const messageText = ref('')
const cursorPosition = ref(0)
let typingTimer: number | null = null
let lastTypingConversationId: number | null = null
let hasSentTyping = false

const uploader = useStorageUpload({
  bizType: BizType.BIZ_TYPE_GENERAL,
  visibility: FileVisibility.FILE_VISIBILITY_TENANT,
})

const hasUploadingAttachments = computed(() =>
  imStore.draftAttachments.some((item) => item.status === 'pending' || item.status === 'uploading')
)
const uploadedAttachments = computed(() =>
  imStore.draftAttachments.filter((item) => item.status === 'uploaded' && item.storage_file_id && item.url)
)
const canSend = computed(() => {
  return Boolean(imStore.currentConversation && !imStore.isSending && !hasUploadingAttachments.value && (messageText.value.trim() || uploadedAttachments.value.length > 0))
})

function clearTypingTimer() {
  if (typingTimer) {
    window.clearTimeout(typingTimer)
    typingTimer = null
  }
}

function stopTyping(conversationId?: number) {
  const targetConversationId = conversationId || lastTypingConversationId
  if (!targetConversationId || !hasSentTyping) {
    return
  }

  imStore.sendTypingStatus(targetConversationId, false)
  hasSentTyping = false
  lastTypingConversationId = null
}

function scheduleTypingStop(conversationId: number) {
  clearTypingTimer()
  typingTimer = window.setTimeout(() => {
    stopTyping(conversationId)
  }, TYPING_IDLE_MS)
}

function handleTyping(value: string) {
  const conversationId = imStore.currentConversation?.id
  if (!conversationId) {
    return
  }

  if (!value.trim()) {
    clearTypingTimer()
    stopTyping(conversationId)
    return
  }

  if (!hasSentTyping || lastTypingConversationId !== conversationId) {
    imStore.sendTypingStatus(conversationId, true)
    hasSentTyping = true
    lastTypingConversationId = conversationId
  }

  scheduleTypingStop(conversationId)
}

function updateCursor(event: Event) {
  const target = event.target as HTMLTextAreaElement
  cursorPosition.value = target.selectionStart ?? messageText.value.length
}

function handleTextareaInput(event: Event) {
  const target = event.target as HTMLTextAreaElement
  messageText.value = target.value
  cursorPosition.value = target.selectionStart ?? target.value.length
}

function insertEmoji(emoji: string) {
  const start = cursorPosition.value
  messageText.value = `${messageText.value.slice(0, start)}${emoji}${messageText.value.slice(start)}`
  cursorPosition.value = start + emoji.length
}

function insertMention(name: string) {
  const token = `@${name} `
  const start = cursorPosition.value
  messageText.value = `${messageText.value.slice(0, start)}${token}${messageText.value.slice(start)}`
  cursorPosition.value = start + token.length
}

function openFilePicker() {
  fileInput.value?.click()
}

async function uploadDraftAttachment(id: string, file: File) {
  try {
    imStore.updateDraftAttachment(id, { status: 'uploading', progress: 30 })
    const storageFile = await uploader.uploadFile(file)
    imStore.updateDraftAttachment(id, { progress: 80 })
    const download = await getDownloadUrl(storageFile.object_key).send()
    imStore.updateDraftAttachment(id, {
      status: 'uploaded',
      progress: 100,
      storage_file_id: storageFile.id,
      url: download.download_url,
      mime_type: storageFile.mime_type || file.type || 'application/octet-stream',
      name: storageFile.name || file.name,
      size: storageFile.size || file.size,
    })
  } catch (error) {
    imStore.updateDraftAttachment(id, {
      status: 'failed',
      progress: 0,
      error: error instanceof Error ? error.message : '上传失败',
    })
    toast.error('附件上传失败')
  }
}

function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement
  const files = Array.from(target.files || [])
  target.value = ''

  if (files.length === 0) {
    return
  }

  const drafts = imStore.addDraftFiles(files)
  for (const draft of drafts) {
    void uploadDraftAttachment(draft.id, draft.file)
  }
}

async function sendUploadedAttachments() {
  await uploadedAttachments.value.reduce<Promise<void>>(async (previous, attachment) => {
    await previous
    const meta = {
      file_id: attachment.storage_file_id,
      name: attachment.name,
      size: attachment.size,
      mime_type: attachment.mime_type,
      url: attachment.url,
    }
    const type = isImageMime(attachment.mime_type) ? 2 : 3
    const content = type === 2 ? attachment.url || attachment.name : attachment.name
    await imStore.sendNewMessage(content, type, JSON.stringify(meta))
  }, Promise.resolve())
}

async function handleSendMessage() {
  const content = messageText.value.trim()
  const conversationId = imStore.currentConversation?.id
  if (!canSend.value || !conversationId) {
    return
  }

  clearTypingTimer()
  stopTyping(conversationId)

  const replyToId = imStore.replyingTo?.id
  if (content) {
    const sent = await imStore.sendNewMessage(content, 1, undefined, replyToId)
    if (!sent) {
      return
    }
  }

  if (uploadedAttachments.value.length > 0) {
    await sendUploadedAttachments()
  }

  messageText.value = ''
  imStore.replyingTo = null
  imStore.clearDraftAttachments()
}

function handleKeydown(event: KeyboardEvent) {
  updateCursor(event)
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault()
    void handleSendMessage()
  }
}

watch(messageText, (value) => {
  handleTyping(value)
})

watch(
  () => imStore.currentConversation?.id,
  (next, previous) => {
    if (previous) {
      clearTypingTimer()
      stopTyping(previous)
    }
    if (!next) {
      messageText.value = ''
      imStore.clearDraftAttachments()
    }
  }
)

onBeforeUnmount(() => {
  clearTypingTimer()
  stopTyping()
})
</script>

<template>
  <div class="border-t bg-background px-4 py-3">
    <input ref="fileInput" type="file" multiple class="hidden" @change="handleFileChange" />

    <div
      v-if="imStore.replyingTo"
      class="mb-2.5 flex items-center justify-between gap-2 rounded-md border bg-muted/40 px-3 py-1.5 text-xs"
    >
      <div class="flex min-w-0 items-center gap-2">
        <Reply class="h-3.5 w-3.5 shrink-0 text-primary" />
        <span class="shrink-0 font-medium text-foreground">
          回复 {{ getDisplayName(imStore.accountDirectory.get(String(imStore.replyingTo.sender_id))) }}：
        </span>
        <span class="truncate text-muted-foreground">{{ imStore.replyingTo.content }}</span>
      </div>
      <Button
        variant="ghost"
        size="icon"
        class="h-6 w-6 shrink-0"
        @click="imStore.replyingTo = null"
      >
        <X class="h-3.5 w-3.5" />
      </Button>
    </div>

    <div v-if="imStore.draftAttachments.length > 0" class="mb-3 flex flex-wrap gap-2">
      <div
        v-for="attachment in imStore.draftAttachments"
        :key="attachment.id"
        class="flex max-w-[260px] items-center gap-2 rounded-md border bg-muted/30 px-2 py-1.5"
      >
        <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md bg-background text-muted-foreground">
          <ImageIcon v-if="isImageMime(attachment.mime_type)" class="h-3.5 w-3.5" />
          <FileText v-else class="h-3.5 w-3.5" />
        </div>
        <div class="min-w-0 flex-1">
          <div class="truncate text-xs font-medium text-foreground">{{ attachment.name }}</div>
          <div class="text-[11px] text-muted-foreground">
            <span v-if="attachment.status === 'uploading'">上传中 {{ attachment.progress }}%</span>
            <span v-else-if="attachment.status === 'failed'" class="text-destructive">上传失败</span>
            <span v-else>{{ formatFileSize(attachment.size) }}</span>
          </div>
        </div>
        <Loader2 v-if="attachment.status === 'uploading'" class="h-3.5 w-3.5 animate-spin text-muted-foreground" />
        <Button
          variant="ghost"
          size="icon"
          class="h-6 w-6 shrink-0"
          @click="imStore.removeDraftAttachment(attachment.id)"
        >
          <X class="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>

    <div class="flex items-end gap-2">
      <div class="flex shrink-0 gap-1 pb-1">
        <Button variant="ghost" size="icon" class="h-9 w-9 rounded-md" @click="openFilePicker">
          <Paperclip class="h-4 w-4" />
        </Button>

        <Popover>
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon" class="h-9 w-9 rounded-md">
              <Smile class="h-4 w-4" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="start" class="w-64 p-2">
            <div class="grid grid-cols-8 gap-1">
              <Button
                v-for="emoji in EMOJI_OPTIONS"
                :key="emoji"
                variant="ghost"
                size="icon-sm"
                class="text-lg"
                @click="insertEmoji(emoji)"
              >
                {{ emoji }}
              </Button>
            </div>
          </PopoverContent>
        </Popover>

        <Popover v-if="imStore.currentConversationParticipants.length > 0">
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon" class="h-9 w-9 rounded-md" title="提及成员">
              <AtSign class="h-4 w-4" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="start" class="w-52 p-1.5">
            <div class="max-h-48 space-y-0.5 overflow-y-auto">
              <button
                v-for="member in imStore.currentConversationParticipants"
                :key="member.id"
                type="button"
                class="flex w-full items-center gap-2 rounded px-2 py-1.5 text-left text-xs hover:bg-muted"
                @click="insertMention(getDisplayName(member))"
              >
                <span class="truncate font-medium">{{ getDisplayName(member) }}</span>
              </button>
            </div>
          </PopoverContent>
        </Popover>
      </div>

      <Textarea
        :value="messageText"
        placeholder="输入消息，Enter 发送，Shift + Enter 换行"
        rows="2"
        class="min-h-[72px] flex-1 resize-none rounded-md bg-background"
        @input="handleTextareaInput"
        @click="updateCursor"
        @keyup="updateCursor"
        @keydown="handleKeydown"
      />

      <Button class="h-9 w-9 shrink-0 rounded-md" size="icon" :disabled="!canSend" @click="handleSendMessage">
        <Loader2 v-if="imStore.isSending || hasUploadingAttachments" class="h-4 w-4 animate-spin" />
        <Send v-else class="h-4 w-4" />
      </Button>
    </div>
  </div>
</template>
