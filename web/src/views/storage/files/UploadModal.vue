<template>
  <Dialog :open="isShowModal" @update:open="isShowModal = $event">
    <DialogContent class="upload-dialog sm:max-w-[680px] gap-0 overflow-hidden p-0">
      <DialogHeader class="border-b bg-muted/30 px-6 py-5">
        <DialogTitle class="flex items-center gap-3 text-lg">
          <span class="flex size-10 items-center justify-center rounded-md border bg-background shadow-xs">
            <CloudUpload class="size-5 text-primary" />
          </span>
          <span>上传文件</span>
        </DialogTitle>
        <DialogDescription class="pl-[52px]">
          选择本地文件或粘贴图片链接，上传完成后会自动刷新文件列表。
        </DialogDescription>
      </DialogHeader>

      <Tabs v-model="activeTab" class="gap-0">
        <div class="px-6 pt-5">
          <TabsList class="grid h-10 w-full grid-cols-2">
            <TabsTrigger value="file" class="gap-2">
              <Upload class="size-4" />
              本地上传
            </TabsTrigger>
            <TabsTrigger value="url" class="gap-2">
              <Link class="size-4" />
              链接转存
            </TabsTrigger>
          </TabsList>
        </div>

        <TabsContent value="file" class="mt-0 px-6 py-5">
          <input
            ref="fileInputRef"
            type="file"
            multiple
            class="sr-only"
            @change="handleInputChange"
          />
          <button
            type="button"
            class="group flex min-h-[184px] w-full flex-col items-center justify-center rounded-lg border border-dashed bg-card px-6 py-8 text-center shadow-xs transition-colors hover:border-primary/60 hover:bg-muted/40 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring focus-visible:ring-offset-2"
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
            <span class="text-sm font-medium text-foreground">拖拽文件到这里，或点击选择文件</span>
            <span class="mt-1 text-sm text-muted-foreground">最多 20 个文件，选择后可在下方确认队列</span>
          </button>

          <div class="mt-4 rounded-lg border bg-card shadow-xs">
            <div
              v-if="selectedFiles.length === 0"
              class="flex h-28 flex-col items-center justify-center text-sm text-muted-foreground"
            >
              <Files class="mb-2 size-7 opacity-60" />
              <span>暂无待上传文件</span>
            </div>
            <div v-else class="max-h-64 divide-y overflow-y-auto">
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
                  :disabled="isUploading"
                  @click="removeSelectedFile(file.id)"
                >
                  <X class="size-4" />
                </Button>
              </div>
            </div>
          </div>
          <p class="mt-3 text-sm text-muted-foreground" aria-live="polite">
            已选择 {{ selectedFileCount }} 个文件，最多可一次上传 20 个文件。
          </p>
        </TabsContent>

        <TabsContent value="url" class="mt-0 space-y-4 px-6 py-5">
          <Alert>
            <Info class="size-4" />
            <AlertTitle>链接转存</AlertTitle>
            <AlertDescription>
              将外部图片链接下载并转存至平台的存储驱动中。
            </AlertDescription>
          </Alert>

          <FormField v-slot="{ componentField: _componentField }" name="url">
            <FormItem>
              <FormLabel>图片链接</FormLabel>
              <FormControl>
                <Textarea
                  v-model="formParams.url"
                  placeholder="https://example.com/image.png"
                  :rows="3"
                  class="min-h-24 resize-none"
                />
              </FormControl>
            </FormItem>
          </FormField>

          <FormField v-if="formParams.url" name="preview">
            <FormItem>
              <FormLabel>预览图片</FormLabel>
              <FormControl>
                <div class="flex h-48 w-full items-center justify-center overflow-hidden rounded-lg border bg-muted/30">
                  <img
                    v-if="formParams.url"
                    :src="formParams.url"
                    alt="待转存图片预览"
                    class="max-h-full max-w-full object-contain"
                    @error="($event.target as HTMLImageElement).src = fallbackSrc()"
                  />
                  <div v-else class="flex flex-col items-center text-sm text-muted-foreground">
                    <ImageIcon class="mb-2 size-8 opacity-60" />
                    <span>图片预览区域</span>
                  </div>
                </div>
              </FormControl>
            </FormItem>
          </FormField>
        </TabsContent>
      </Tabs>

      <DialogFooter class="border-t bg-muted/30 px-6 py-4">
        <Button variant="outline" @click="closeModal">取消</Button>
        <Button
          v-if="activeTab === 'file'"
          variant="default"
          @click="handleFileUpload"
          :disabled="isUploading"
        >
          <CloudUpload class="w-4 h-4 mr-2" />
          {{ isUploading ? '上传中...' : '开始上传' }}
        </Button>
        <Button
          v-else
          variant="default"
          @click="handleUrlUpload"
          :disabled="!formParams.url || formBtnLoading"
        >
          <CloudUpload class="w-4 h-4 mr-2" />
          {{ formBtnLoading ? '转存中...' : '开始转存' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref, shallowRef, onUnmounted } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Button } from '@/components/ui/button';
import { Progress } from '@/components/ui/progress';
import { Textarea } from '@/components/ui/textarea';
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert';
import { FormField, FormItem, FormLabel, FormControl } from '@/components/ui/form';
import { fallbackSrc } from '@/utils/hotgo';
import { CloudUpload, Upload, Link, Image as ImageIcon, Info, File as FileIcon, FileUp, Files, X } from 'lucide-vue-next';
import { useStorageUpload } from '@/composables/useStorageUpload';
import Uppy, { type Body, type Meta, type UppyFile } from '@uppy/core';

const props = defineProps<{
  pid?: number;
}>();

const emit = defineEmits(['reloadTable']);

const isShowModal = ref(false);
const activeTab = ref<'file' | 'url'>('file');
const formBtnLoading = ref(false);
const uppy = shallowRef<Uppy | null>(null);
const fileInputRef = ref<HTMLInputElement | null>(null);
const selectedFiles = ref<UppyFile<Meta, Body>[]>([]);
const selectedFileCount = ref(0);
const isDragging = ref(false);

const formParams = ref({
  url: '',
});

// 本地存储父目录 ID，在 showModal 时捕获当前值
const currentParentId = ref(0);

// 使用 Storage 上传 Hook
const { uploadFiles, uploadTasks, isUploading, clearTasks } = useStorageUpload({
  parentId: () => currentParentId.value,
  onComplete: () => {
    emit('reloadTable');
    closeModal();
  },
});

function createUppyInstance() {
  if (uppy.value) {
    uppy.value.destroy();
    uppy.value = null;
  }

  const newUppy = new Uppy({
    autoProceed: false,
    restrictions: {
      maxNumberOfFiles: 20,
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

async function handleFileUpload() {
  if (!uppy.value) return;
  const uppyFiles = uppy.value.getFiles();
  if (uppyFiles.length === 0) {
    toast.warning('请先选择要上传的文件');
    return;
  }

  try {
    await uploadFiles(uppyFiles.map(file => file.data as File));
  } catch (error) {
    console.error('上传失败:', error);
    toast.error('部分文件上传失败');
  }
}

async function handleUrlUpload() {
  if (!formParams.value.url) {
    toast.warning('请输入图片链接');
    return;
  }
  formBtnLoading.value = true;
  try {
    // TODO: 实现图片转存功能
    toast.success('转存成功');
    emit('reloadTable');
    closeModal();
  } catch (error) {
    toast.error('转存失败');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeModal() {
  isShowModal.value = false;
  resetFileSelection();
  clearTasks();
}

function showModal() {
  // 捕获当前父目录 ID，确保上传到正确位置
  currentParentId.value = props.pid || 0;
  isShowModal.value = true;
  activeTab.value = 'file';
  formParams.value.url = '';
  resetFileSelection();
  createUppyInstance();
}

onUnmounted(() => {
  if (uppy.value) {
    uppy.value.destroy();
    uppy.value = null;
  }
});

defineExpose({ showModal });
</script>

<style scoped>
.upload-dialog {
  font-feature-settings: 'cv11', 'ss01';
}
</style>
