<template>
  <div class="inline-block">
    <div @click="showModal = true" v-if="$slots.default">
      <slot></slot>
    </div>
    <Button v-else @click="showModal = true" size="sm">
      <Plus class="w-4 h-4 mr-2" />
      选择{{ buttonText }}
    </Button>

    <div class="w-full mt-2" v-if="showPreview">
      <div class="upload">
        <div class="upload-card" v-if="fileList.length > 0">
          <div
            class="upload-card-item"
            :style="getCSSProperties"
            v-for="(item, index) in fileList"
            :key="`img_${index}`"
          >
            <div class="upload-card-item-info">
              <div class="img-box">
                <template v-if="fileType === 'image'">
                  <img :src="getCachedUrl(item)" @error="errorImg($event)" alt="" />
                </template>
                <template v-else>
                  <Avatar :style="fileAvatarCSS">
                    <AvatarFallback>{{ getFileExt(item) }}</AvatarFallback>
                  </Avatar>
                </template>
              </div>
              <div class="img-box-actions">
                <template v-if="fileType === 'image'">
                  <Eye
                    :size="18"
                    class="mx-2 action-icon text-white cursor-pointer"
                    @click="handlePreview(item)"
                  />
                </template>
                <template v-else>
                  <Download
                    :size="18"
                    class="mx-2 action-icon text-white cursor-pointer"
                    @click="handleDownload(item)"
                  />
                </template>
                <Trash2
                  :size="18"
                  class="mx-2 action-icon text-white cursor-pointer"
                  @click="handleRemove(index)"
                />
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>

  <Dialog v-model:open="showModal">
    <DialogContent
      class="file-chooser-dialog gap-0 overflow-hidden p-0"
      style="width: min(1280px, calc(100vw - 32px)); max-width: none"
    >
      <DialogHeader>
        <DialogTitle class="px-6 pt-5">文件选择</DialogTitle>
      </DialogHeader>
      <div class="flex h-[min(760px,calc(100vh-160px))] min-h-0 min-w-0 flex-col px-6 pb-6 pt-4">
        <div class="min-h-0 min-w-0 flex-1 overflow-hidden rounded-lg border">
          <Chooser
            ref="chooserRef"
            :mode="mode"
            :file-type="fileType"
            :maxNumber="maxNumber"
            :fileList="fileList"
            @save-change="saveChange"
            @upload="handleUpload"
            @cancel="handleCancel"
            @confirm="handleSelectFile"
          />
        </div>
      </div>
    </DialogContent>
  </Dialog>

  <FileUpload
    ref="fileUploadRef"
    :width="`${dialogWidth}px`"
    :finish-call="handleFinishCall"
    :max-upload="20"
  />

  <Preview ref="previewRef" />

  <!-- 删除确认对话框 -->
  <Dialog v-model:open="showDeleteDialog">
    <DialogContent>
      <DialogHeader>
        <DialogTitle>提示</DialogTitle>
      </DialogHeader>
      <div class="py-4">
        <p class="text-sm text-gray-600 dark:text-gray-400">你确定要删除吗？</p>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="showDeleteDialog = false">取消</Button>
        <Button variant="destructive" @click="confirmDelete">确定</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Avatar, AvatarFallback } from '@/components/ui/avatar';
import { Plus, Eye, Download, Trash2 } from 'lucide-vue-next';
import { cloneDeep } from 'lodash-es';
import FileUpload from '@/components/FileChooser/src/Upload.vue';
import Chooser from '@/components/FileChooser/src/Chooser.vue';
import Preview from '@/components/FileChooser/src/Preview.vue';
import { computed, reactive, ref, watch } from 'vue';
import { adaModalWidth, errorImg } from '@/utils/hotgo';
import { getFileExt } from '@/utils/urlUtils';
import { FileType, getFileType } from '@/components/FileChooser/src/model';
import { isArrayString, isString } from '@/utils/is';
import { getDownloadUrl } from '@/api/storage';

export interface Props {
  value: string | string[] | number | number[] | null;
  mode?: 'asset' | 'private';
  maxNumber?: number;
  fileType?: FileType;
  width?: number;
  height?: number;
  showPreview?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  value: '',
  mode: 'asset',
  maxNumber: 1,
  fileType: 'default',
  width: 100,
  height: 100,
  showPreview: true,
});

const emit = defineEmits(['update:value']);
const fileUploadRef = ref();
const showModal = ref(false);
const chooserRef = ref();
const previewRef = ref();
const showDeleteDialog = ref(false);
const pendingDeleteIndex = ref<number | null>(null);
const fileList = ref<string[]>([]);

// URL 缓存（响应式，用于模板缩略图）
const urlCache = reactive(new Map<string, string>());

function getCachedUrl(objectKey: string): string {
  return urlCache.get(objectKey) || '';
}

async function resolveUrl(objectKey: string): Promise<string> {
  if (!objectKey) return '';
  const cached = urlCache.get(objectKey);
  if (cached) return cached;
  try {
    const res = await getDownloadUrl(objectKey);
    urlCache.set(objectKey, res.download_url);
    return res.download_url;
  } catch {
    return '';
  }
}
const dialogWidth = computed(() => {
  return adaModalWidth(1080);
});

const getCSSProperties = computed(() => {
  return {
    width: `${props.width}px`,
    height: `${props.height}px`,
  };
});

const fileAvatarCSS = computed(() => {
  return {
    width: `${props.width * 0.8}px`,
    height: `${props.width * 0.8}px`,
    fontSize: '18px',
  };
});

const buttonText = computed(() => {
  return getFileType(props.fileType);
});

// 预览
async function handlePreview(objectKey: string) {
  const url = await resolveUrl(objectKey);
  if (url) previewRef.value.openPreview(url);
}

// 下载
async function handleDownload(objectKey: string) {
  const url = await resolveUrl(objectKey);
  if (url) window.open(url);
}

// 删除
function handleRemove(index: number) {
  pendingDeleteIndex.value = index;
  showDeleteDialog.value = true;
}

function confirmDelete() {
  if (pendingDeleteIndex.value === null) return;
  fileList.value.splice(pendingDeleteIndex.value, 1);
  if (props.maxNumber === 1) {
    emit('update:value', '');
  } else {
    emit('update:value', fileList.value);
  }
  showDeleteDialog.value = false;
  pendingDeleteIndex.value = null;
}

function handleCancel() {
  showModal.value = false;
}

function handleSelectFile(values: string[] | number[]) {
  showModal.value = false;
  if (props.maxNumber === 1) {
    emit('update:value', values.length > 0 ? values[0] : '');
  } else {
    emit('update:value', values);
  }
}

function saveChange(data: string[] | number[]) {
  fileList.value = data.filter((item): item is string => typeof item === 'string');
  resolveUrlsForList(fileList.value);
}

function handleUpload() {
  fileUploadRef.value.openUpload();
}

function handleFinishCall() {
  chooserRef.value.reloadTable();
}

watch(
  () => props.value,
  (val) => {
    if (isArrayString(val)) {
      fileList.value = cloneDeep(val as string[]);
    } else if (isString(val)) {
      if (val === '') {
        fileList.value = [];
      } else {
        fileList.value = [val as string];
      }
    } else if (Array.isArray(val) || typeof val === 'number') {
      fileList.value = [];
    }
    resolveUrlsForList(fileList.value);
  },
  { immediate: true }
);

function resolveUrlsForList(keys: string[]) {
  keys.forEach((key) => resolveUrl(key));
}
</script>

<style lang="less" scoped>
:deep(.file-chooser-dialog) {
  width: min(1280px, calc(100vw - 32px));
  max-width: none;
}

.upload {
  width: 100%;
  overflow: hidden;

  &-card {
    width: 100%;
    display: flex;
    flex-wrap: wrap;

    &-item {
      margin: 0 8px 8px 0;
      position: relative;
      padding: 8px;
      border: 1px solid #d9d9d9;
      border-radius: 2px;
      display: flex;
      justify-content: center;
      flex-direction: column;
      align-items: center;

      &:hover {
        border: 1px solid #1890ff;

        .upload-card-item-info {
          &::before {
            opacity: 1;
          }

          .img-box-actions {
            opacity: 1;
          }
        }
      }

      &-info {
        position: relative;
        height: 100%;
        padding: 0;
        overflow: hidden;

        &::before {
          position: absolute;
          z-index: 1;
          width: 100%;
          height: 100%;
          background-color: rgba(0, 0, 0, 0.5);
          opacity: 0;
          transition: all 0.3s;
          content: ' ';
        }

        .img-box {
          position: relative;
          height: 100%;
          padding: 0;
          overflow: hidden;
          display: flex;
          justify-content: center;
          align-items: center;

          img {
            width: 100%;
            height: 100%;
            object-fit: contain;
          }
        }

        .img-box-actions {
          position: absolute;
          top: 50%;
          left: 50%;
          z-index: 10;
          white-space: nowrap;
          transform: translate(-50%, -50%);
          opacity: 0;
          transition: all 0.3s;
          display: flex;
          align-items: center;

          .action-icon {
            color: rgba(255, 255, 255, 0.85);

            &:hover {
              cursor: pointer;
              color: #fff;
            }
          }
        }
      }
    }
  }
}
</style>
