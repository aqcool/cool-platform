<template>
  <div
    v-if="files.length > 0"
    class="grid grid-cols-2 sm:grid-cols-3 lg:grid-cols-4 gap-4"
  >
    <div
      v-for="(file, index) in files"
      :key="index"
      class="relative group cursor-pointer"
      @click="$emit('preview', file)"
    >
      <div
        class="aspect-square rounded-lg border border-gray-200 overflow-hidden bg-gray-50 flex items-center justify-center"
      >
        <component
          :is="getFileIcon(file.type)"
          class="h-8 w-8 text-gray-400"
        />
      </div>
      <div class="mt-1 text-xs text-gray-500 truncate">
        {{ file.name }}
      </div>
    </div>
  </div>
  <EmptyState
    v-else
    :icon="FileText"
    message="暂无文件"
  />
</template>

<script setup lang="ts">
import { FileText, Image, Film, Music, File } from 'lucide-vue-next';
import type { Component } from 'vue';
import EmptyState from './EmptyState.vue';

interface FileItem {
  name: string;
  type: string;
  url?: string;
}

interface Props {
  files: FileItem[];
}

defineProps<Props>();

defineEmits<{
  preview: [file: FileItem];
}>();

function getFileIcon(type: string): Component {
  if (type.startsWith('image/')) return Image;
  if (type.startsWith('video/')) return Film;
  if (type.startsWith('audio/')) return Music;
  return File;
}
</script>
