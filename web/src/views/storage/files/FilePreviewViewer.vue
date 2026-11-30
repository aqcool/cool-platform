<template>
  <div class="file-preview-viewer">
    <OpenFileViewer
      v-if="fileUrl"
      :file="fileUrl"
      :file-name="fileName"
      :mime-type="mimeType"
      :width="width"
      :height="height"
      :fit="fit"
      :toolbar="toolbar"
      :theme="theme"
      :plugins="plugins"
      :on-load="handleLoad"
      :on-error="handleError"
      :on-unsupported="handleUnsupported"
    />
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { OpenFileViewer } from '@open-file-viewer/vue';
import {
  imagePlugin,
  videoPlugin,
  audioPlugin,
  pdfPlugin,
  officePlugin,
  textPlugin,
  archivePlugin,
  fallbackPlugin,
} from '@open-file-viewer/core';
import '@open-file-viewer/core/style.css';
// 本地加载 PDF worker，避免依赖外网 CDN（内网环境可用）
import pdfWorkerUrl from 'pdfjs-dist/build/pdf.worker.min.mjs?url';

interface Props {
  fileUrl: string;
  fileName: string;
  mimeType?: string;
  width?: string;
  height?: string;
  fit?: 'contain' | 'cover' | 'width' | 'height' | 'actual' | 'scale-down';
  toolbar?: boolean;
  theme?: 'light' | 'dark' | 'auto';
}

withDefaults(defineProps<Props>(), {
  width: '100%',
  height: '80vh',
  fit: 'contain',
  toolbar: true,
  theme: 'auto',
});

const emit = defineEmits<{
  load: [file: any];
  error: [error: any, file: any];
  unsupported: [file: any];
}>();

// 配置插件列表（PDF worker 走本地资源）
const plugins = computed(() => [
  imagePlugin(),
  videoPlugin(),
  audioPlugin(),
  pdfPlugin({ workerSrc: pdfWorkerUrl }),
  officePlugin(),
  textPlugin(),
  archivePlugin(),
  fallbackPlugin(),
]);

// 事件处理
const handleLoad = (file: any) => {
  emit('load', file);
};

const handleError = (error: any, file: any) => {
  emit('error', error, file);
};

const handleUnsupported = (file: any) => {
  emit('unsupported', file);
};
</script>

<style scoped>
.file-preview-viewer {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
