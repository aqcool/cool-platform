<template>
  <Dialog v-model:open="isOpen" @update:open="handleClose">
    <DialogContent
      :show-close-button="false"
      class="flex flex-col gap-0 p-0 max-w-[95vw] md:max-w-[90vw] lg:max-w-[85vw] h-[95vh] md:h-[90vh]"
      :class="{ 'max-w-full h-full': isFullscreen }"
    >
      <DialogHeader class="sr-only">
        <DialogTitle>{{ fileName || '文件预览' }}</DialogTitle>
        <DialogDescription>预览文件内容，可下载或切换全屏显示。</DialogDescription>
      </DialogHeader>
      <!-- 工具栏 -->
      <div class="flex items-center justify-between px-4 py-3 border-b bg-muted/30">
        <div class="flex items-center gap-2 min-w-0 flex-1">
          <FileText class="h-5 w-5 shrink-0 text-muted-foreground" />
          <span class="truncate text-sm font-medium" :title="fileName">
            {{ fileName }}
          </span>
          <span v-if="fileSize" class="text-xs text-muted-foreground shrink-0">
            ({{ fileSize }})
          </span>
        </div>

        <div class="flex items-center gap-1">
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="h-8 w-8"
                @click="handleDownload"
                :disabled="!fileUrl"
              >
                <Download class="h-4 w-4" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>下载文件</TooltipContent>
          </Tooltip>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="h-8 w-8"
                @click="toggleFullscreen"
              >
                <Maximize2 v-if="!isFullscreen" class="h-4 w-4" />
                <Minimize2 v-else class="h-4 w-4" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>{{ isFullscreen ? '退出全屏' : '全屏' }}</TooltipContent>
          </Tooltip>

          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="h-8 w-8"
                aria-label="关闭预览"
                @click="handleClose"
              >
                <X class="h-4 w-4" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>关闭预览</TooltipContent>
          </Tooltip>
        </div>
      </div>

      <!-- 预览区域 -->
      <div class="flex-1 min-h-0 overflow-hidden bg-gray-100 dark:bg-gray-900">
        <!-- 加载状态 -->
        <div
          v-if="loading"
          class="flex h-full items-center justify-center"
        >
          <div class="flex flex-col items-center gap-3">
            <Spinner class="h-8 w-8" />
            <span class="text-sm text-muted-foreground">加载中...</span>
          </div>
        </div>

        <!-- 错误状态 -->
        <div
          v-else-if="error"
          class="flex h-full items-center justify-center"
        >
          <div class="flex flex-col items-center gap-3 text-center px-4">
            <AlertCircle class="h-12 w-12 text-destructive" />
            <div>
              <p class="text-sm font-medium">预览失败</p>
              <p class="text-xs text-muted-foreground mt-1">{{ error }}</p>
            </div>
            <Button variant="outline" size="sm" @click="handleRetry">
              <RefreshCw class="h-4 w-4 mr-2" />
              重试
            </Button>
          </div>
        </div>

        <!-- 预览器 -->
        <FilePreviewViewer
          v-else-if="fileUrl"
          :file-url="fileUrl"
          :file-name="fileName"
          :mime-type="mimeType"
          :width="'100%'"
          :height="'100%'"
          :fit="'contain'"
          :toolbar="true"
          :theme="theme"
          @load="handleLoad"
          @error="handleError"
          @unsupported="handleUnsupported"
        />
      </div>

      <!-- 底部状态栏 -->
      <div class="flex items-center justify-between px-4 py-2 border-t bg-muted/30 text-xs text-muted-foreground">
        <div class="flex items-center gap-4">
          <span v-if="fileType">{{ fileType }}</span>
          <span v-if="mimeType">{{ mimeType }}</span>
        </div>
        <div class="flex items-center gap-2">
          <span v-if="loadTime">加载耗时: {{ loadTime }}ms</span>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Dialog, DialogContent, DialogDescription, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { Spinner } from '@/components/ui/spinner';
import { FileText, Download, Maximize2, Minimize2, AlertCircle, RefreshCw, X } from 'lucide-vue-next';
import FilePreviewViewer from './FilePreviewViewer.vue';

interface Props {
  open: boolean;
  fileUrl: string | null;
  fileName: string;
  mimeType?: string;
  fileSize?: string;
  loading?: boolean;
  error?: string | null;
}

const props = withDefaults(defineProps<Props>(), {
  open: false,
  fileUrl: null,
  fileName: '',
  mimeType: '',
  fileSize: '',
  loading: false,
  error: null,
});

const emit = defineEmits<{
  'update:open': [value: boolean];
  'update:loading': [value: boolean];
  download: [];
  retry: [];
}>();

const isFullscreen = ref(false);
const loadTime = ref<number | null>(null);
const loadStartTime = ref<number | null>(null);

// 计算属性
const isOpen = computed({
  get: () => props.open,
  set: (value) => emit('update:open', value),
});

const theme = 'auto';

const fileType = computed(() => {
  if (!props.fileName) return '';
  const ext = props.fileName.split('.').pop()?.toLowerCase() || '';
  return ext ? `.${ext}` : '';
});

// 方法
const handleClose = () => {
  isOpen.value = false;
  isFullscreen.value = false;
};

const toggleFullscreen = () => {
  isFullscreen.value = !isFullscreen.value;
};

const handleDownload = () => {
  emit('download');
};

const handleRetry = () => {
  emit('retry');
};

const handleLoad = (_file: any) => {
  if (loadStartTime.value) {
    loadTime.value = Date.now() - loadStartTime.value;
  }
  emit('update:loading', false);
};

const handleError = (_error: any, _file: any) => {
  loadTime.value = null;
  emit('update:loading', false);
};

const handleUnsupported = (_file: any) => {
  loadTime.value = null;
  emit('update:loading', false);
};

// 监听文件 URL 变化，重置加载时间
watch(() => props.fileUrl, () => {
  if (props.fileUrl) {
    loadStartTime.value = Date.now();
    loadTime.value = null;
  }
});

// 监听对话框打开状态
watch(isOpen, (open) => {
  if (!open) {
    isFullscreen.value = false;
  }
});
</script>

<style scoped>
/* 自定义滚动条样式 */
:deep(.file-preview-viewer) {
  scrollbar-width: thin;
  scrollbar-color: rgba(155, 155, 155, 0.5) transparent;
}

:deep(.file-preview-viewer::-webkit-scrollbar) {
  width: 8px;
  height: 8px;
}

:deep(.file-preview-viewer::-webkit-scrollbar-track) {
  background: transparent;
}

:deep(.file-preview-viewer::-webkit-scrollbar-thumb) {
  background-color: rgba(155, 155, 155, 0.5);
  border-radius: 4px;
}

:deep(.file-preview-viewer::-webkit-scrollbar-thumb:hover) {
  background-color: rgba(155, 155, 155, 0.7);
}
</style>
