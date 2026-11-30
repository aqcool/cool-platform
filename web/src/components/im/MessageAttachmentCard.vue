<script setup lang="ts">
import { computed } from 'vue'
import { Download, FileText, ImageIcon } from 'lucide-vue-next'
import { formatFileSize, isImageMime, type MessageAttachmentMeta } from './utils'

const props = defineProps<{
  content: string
  meta?: MessageAttachmentMeta | null
}>()

const fileName = computed(() => props.meta?.name || props.content || '未命名文件')
const fileUrl = computed(() => props.meta?.url || props.content)
const isImage = computed(() => isImageMime(props.meta?.mime_type) || /\.(png|jpe?g|gif|webp|avif)(\?.*)?$/i.test(fileUrl.value))
</script>

<template>
  <div v-if="isImage" class="overflow-hidden rounded-md border bg-background/80">
    <a :href="fileUrl" target="_blank" rel="noreferrer">
      <img :src="fileUrl" :alt="fileName" class="max-h-[320px] w-full max-w-[420px] object-contain" />
    </a>
    <div class="flex items-center gap-2 px-3 py-2 text-xs text-muted-foreground">
      <ImageIcon class="h-3.5 w-3.5" />
      <span class="min-w-0 flex-1 truncate">{{ fileName }}</span>
      <span v-if="meta?.size">{{ formatFileSize(meta.size) }}</span>
    </div>
  </div>

  <a
    v-else
    :href="fileUrl"
    target="_blank"
    rel="noreferrer"
    class="flex min-w-[260px] max-w-[360px] items-center gap-3 rounded-md border bg-background/90 p-3 text-foreground transition-colors hover:bg-muted/70"
  >
    <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-md bg-muted text-muted-foreground">
      <FileText class="h-4 w-4" />
    </div>
    <div class="min-w-0 flex-1">
      <div class="truncate text-sm font-medium">{{ fileName }}</div>
      <div class="mt-0.5 text-xs text-muted-foreground">{{ formatFileSize(meta?.size) }}</div>
    </div>
    <span class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md text-muted-foreground">
      <Download class="h-4 w-4" />
    </span>
  </a>
</template>
