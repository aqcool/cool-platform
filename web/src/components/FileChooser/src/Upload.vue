<template>
  <Dialog v-model:open="showFileModal">
    <DialogContent class="upload-dialog sm:max-w-[640px] gap-0 overflow-hidden p-0">
      <DialogHeader class="border-b bg-muted/30 px-6 py-5">
        <DialogTitle class="flex items-center gap-3 text-lg">
          <span class="flex size-10 items-center justify-center rounded-md border bg-background shadow-xs">
            <UploadCloud class="size-5 text-primary" />
          </span>
          <span>上传{{ typeTag }}</span>
        </DialogTitle>
        <DialogDescription class="pl-[52px]">
          从本地选择文件，上传完成后会回填到当前选择器。
        </DialogDescription>
      </DialogHeader>
      <div class="space-y-3 px-6 py-5">
        <input
          ref="fileInputRef"
          type="file"
          multiple
          class="sr-only"
          @change="handleInputChange"
        />
        <button
          type="button"
          class="group flex min-h-[176px] w-full flex-col items-center justify-center rounded-lg border border-dashed bg-card px-6 py-8 text-center shadow-xs transition-colors hover:border-primary/60 hover:bg-muted/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
          :class="{ 'border-primary bg-muted/50': isDragging }"
          @click="openFilePicker"
          @dragenter.prevent="handleDragEnter"
          @dragover.prevent="handleDragEnter"
          @dragleave.prevent="handleDragLeave"
          @drop.prevent="handleDrop"
        >
          <span class="mb-4 flex size-12 items-center justify-center rounded-md border bg-background shadow-xs transition-colors group-hover:border-primary/50">
            <FileUp class="size-5 text-primary" />
          </span>
          <span class="text-sm font-medium text-foreground">拖拽{{ typeTag }}到这里，或点击选择</span>
          <span class="mt-1 text-sm text-muted-foreground">最多 {{ props.maxUpload }} 个文件，上传成功后自动回填</span>
        </button>

        <div class="rounded-lg border bg-card shadow-xs">
          <div
            v-if="selectedFiles.length === 0"
            class="flex h-24 flex-col items-center justify-center text-sm text-muted-foreground"
          >
            <Files class="mb-2 size-7 opacity-60" />
            <span>暂无待上传文件</span>
          </div>
          <div v-else class="max-h-56 divide-y overflow-y-auto">
            <div
              v-for="file in selectedFiles"
              :key="file.id"
              class="flex items-center gap-3 px-4 py-3"
            >
              <div class="flex size-10 shrink-0 items-center justify-center rounded-md bg-muted">
                <FileIcon class="size-5 text-muted-foreground" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center justify-between gap-3">
                  <p class="truncate text-sm font-medium text-foreground">{{ file.name }}</p>
                  <span class="shrink-0 text-xs text-muted-foreground">{{ formatFileSize(file.size || 0) }}</span>
                </div>
                <div class="mt-2 flex items-center gap-2">
                  <Progress class="h-1.5 flex-1" :model-value="getFileProgress(file)" />
                  <span class="w-10 text-right text-xs text-muted-foreground">{{ getFileProgress(file) }}%</span>
                </div>
              </div>
              <Button
                variant="ghost"
                size="icon"
                class="size-8 shrink-0"
                :disabled="uploading || isUploading"
                @click="removeSelectedFile(file.id)"
              >
                <X class="size-4" />
              </Button>
            </div>
          </div>
        </div>
        <p class="text-sm text-muted-foreground" aria-live="polite">
          已选择 {{ selectedFileCount }} 个文件，最多可一次上传 {{ props.maxUpload }} 个文件。
        </p>
      </div>
      <div class="flex justify-end gap-3 border-t bg-muted/30 px-6 py-4">
        <Button variant="outline" @click="handleCancel">取消</Button>
        <Button variant="default" @click="handleStartUpload" :disabled="uploading || isUploading">
          <UploadCloud class="w-4 h-4 mr-2" />
          {{ uploading || isUploading ? '上传中...' : '开始上传' }}
        </Button>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, onUnmounted, ref, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import Uppy, { type Body, type Meta, type UppyFile } from '@uppy/core';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { File as FileIcon, FileUp, Files, UploadCloud, X } from 'lucide-vue-next';
import { useStorageUpload } from '@/composables/useStorageUpload';
import { useAccessUrl } from '@/composables/useAccessUrl';
import { Attachment, FileType, getFileType } from '@/components/FileChooser/src/model';

export type FinishCallFn = (result: Attachment | null, success: boolean) => void;

export interface Props {
  width?: string;
  maxUpload?: number;
  finishCall?: FinishCallFn | null;
  uploadType?: FileType;
  pid?: number;
}

const props = withDefaults(defineProps<Props>(), {
  width: '600px',
  maxUpload: 20,
  finishCall: null,
  uploadType: 'default',
  pid: 0,
});

const fileInputRef = ref<HTMLInputElement | null>(null);
const showFileModal = ref(false);
const uploading = ref(false);
const uppy = shallowRef<Uppy | null>(null);
const selectedFiles = ref<UppyFile<Meta, Body>[]>([]);
const selectedFileCount = ref(0);
const isDragging = ref(false);

const typeTag = computed(() => {
  return getFileType(props.uploadType);
});
const { buildStorageUri } = useAccessUrl();

// 使用 Storage 上传 Hook
const { uploadFiles, uploadTasks, isUploading, clearTasks } = useStorageUpload({
  parentId: props.pid || 0,
  onSuccess: (_taskId, file) => {
    toast.success(`上传 ${file.name} 成功`);
    if (props.finishCall) {
      // 将 Storage File 转换为 Attachment 格式
      const attachment: Attachment = {
        id: file.id,
        name: file.name,
        url: buildStorageUri(file),
        size: file.size,
        type: file.mime_type,
      } as any;
      props.finishCall(attachment, true);
    }
  },
  onError: (_taskId, error) => {
    toast.error(`上传失败: ${error.message}`);
    if (props.finishCall) {
      props.finishCall(null, false);
    }
  },
  onComplete: () => {
    uploading.value = false;
    resetFileSelection();
  },
});

function createUppyInstance() {
  // Clean up existing instance
  if (uppy.value) {
    uppy.value.destroy();
    uppy.value = null;
  }

  const newUppy = new Uppy({
    autoProceed: false,
    restrictions: {
      maxNumberOfFiles: props.maxUpload,
    },
  });

  const updateSelectedFileCount = () => {
    selectedFiles.value = newUppy.getFiles();
    selectedFileCount.value = selectedFiles.value.length;
  };

  newUppy.on('file-added', updateSelectedFileCount);
  newUppy.on('file-removed', updateSelectedFileCount);
  newUppy.on('cancel-all', updateSelectedFileCount);

  newUppy.on('restriction-failed', (_file, error) => {
    toast.warning(error.message);
  });

  uppy.value = newUppy;
}

function addFilesToQueue(files: File[]) {
  if (!uppy.value) {
    createUppyInstance();
  }

  files.forEach((file) => {
    try {
      uppy.value?.addFile({
        name: file.name,
        type: file.type,
        data: file,
        source: 'local',
      });
    } catch (error) {
      toast.warning(error instanceof Error ? error.message : '文件添加失败');
    }
  });
}

function openFilePicker() {
  fileInputRef.value?.click();
}

function handleInputChange(event: Event) {
  const input = event.target as HTMLInputElement;
  addFilesToQueue(Array.from(input.files || []));
  input.value = '';
}

function handleDragEnter() {
  isDragging.value = true;
}

function handleDragLeave(event: DragEvent) {
  const currentTarget = event.currentTarget as HTMLElement;
  const relatedTarget = event.relatedTarget as Node | null;
  if (!relatedTarget || !currentTarget.contains(relatedTarget)) {
    isDragging.value = false;
  }
}

function handleDrop(event: DragEvent) {
  isDragging.value = false;
  addFilesToQueue(Array.from(event.dataTransfer?.files || []));
}

function removeSelectedFile(fileId: string) {
  uppy.value?.removeFile(fileId);
}

function formatFileSize(bytes: number): string {
  if (bytes === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  const index = Math.min(Math.floor(Math.log(bytes) / Math.log(1024)), units.length - 1);
  return `${(bytes / 1024 ** index).toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
}

function getFileProgress(file: UppyFile<Meta, Body>) {
  const task = uploadTasks.value.find(item => item.file === file.data);
  return task?.progress || 0;
}

function resetFileSelection() {
  uppy.value?.cancelAll();
  selectedFiles.value = [];
  selectedFileCount.value = 0;
  isDragging.value = false;
}

async function handleStartUpload() {
  if (!uppy.value) return;

  const files = uppy.value.getFiles();
  if (files.length === 0) {
    toast.warning('请先选择要上传的文件');
    return;
  }

  uploading.value = true;
  try {
    await uploadFiles(files.map(file => file.data as File));
  } catch (error) {
    console.error('上传失败:', error);
    toast.error('部分文件上传失败');
  } finally {
    uploading.value = false;
  }
}

function handleCancel() {
  showFileModal.value = false;
  resetFileSelection();
  clearTasks();
}

function openUpload() {
  showFileModal.value = true;
  uploading.value = false;
  resetFileSelection();
  createUppyInstance();
}

// Cleanup on unmount
onUnmounted(() => {
  if (uppy.value) {
    uppy.value.destroy();
    uppy.value = null;
  }
});

defineExpose({
  openUpload,
});
</script>

<style scoped>
.upload-dialog {
  font-feature-settings: 'cv11', 'ss01';
}
</style>
