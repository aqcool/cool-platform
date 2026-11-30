<template>
  <div class="relative h-full min-w-0 overflow-hidden">
    <Spinner v-if="loading" class="absolute inset-0 z-10" />
    <div v-else class="flex h-full min-w-0 flex-col bg-white">
      <!-- Header / Toolbar -->
      <div class="flex min-w-0 flex-col gap-4 border-b border-gray-100 bg-white p-4">
        <div class="flex min-w-0 items-center gap-3">
          <!-- Breadcrumbs -->
          <div class="flex min-w-0 items-center gap-2">
            <Button
              variant="ghost"
              class="h-9 w-9 shrink-0 p-0"
              :disabled="currentPid === 0"
              aria-label="返回上级"
              @click="goUpOne"
            >
              <ChevronLeft class="h-4 w-4" />
            </Button>
            <Breadcrumb class="min-w-0">
              <BreadcrumbList>
                <BreadcrumbItem>
                  <BreadcrumbLink as-child>
                    <button
                      type="button"
                      class="cursor-pointer transition-colors hover:text-foreground"
                      aria-label="首页"
                      @click="goToBreadcrumb(0)"
                    >
                      <Home class="h-4 w-4" />
                    </button>
                  </BreadcrumbLink>
                </BreadcrumbItem>
                <template v-for="(item, index) in breadcrumbs" :key="item.id">
                  <BreadcrumbSeparator />
                  <BreadcrumbItem>
                    <BreadcrumbLink
                      v-if="index < breadcrumbs.length - 1"
                      as-child
                    >
                      <button
                        type="button"
                        class="transition-colors hover:text-foreground"
                        @click="goToBreadcrumb(item.id)"
                      >
                        {{ item.name }}
                      </button>
                    </BreadcrumbLink>
                    <BreadcrumbPage v-else class="max-w-40 truncate">
                      {{ item.name }}
                    </BreadcrumbPage>
                  </BreadcrumbItem>
                </template>
              </BreadcrumbList>
            </Breadcrumb>
          </div>

          <!-- Actions -->
          <div class="ml-auto flex min-w-0 items-center gap-2">
            <Button
              class="h-9 gap-1.5 bg-foreground text-background hover:bg-foreground/90"
              @click="handleShowUploadModal"
            >
              <Upload class="h-4 w-4" />
              上传
            </Button>
            <Button variant="outline" class="h-9 gap-1.5" @click="handleAddFolder">
              <FolderPlus class="h-4 w-4" />
              <span class="hidden md:inline">新建文件夹</span>
            </Button>

            <div class="h-6 w-px bg-border" />

            <Select v-model="searchParams.kind" @update:model-value="reloadTable">
              <SelectTrigger class="h-9 w-32">
                <SelectValue placeholder="文件类型" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem
                  v-for="opt in fileTypeOptions"
                  :key="String(opt.value)"
                  :value="opt.value"
                >
                  {{ opt.label }}
                </SelectItem>
              </SelectContent>
            </Select>
            <div class="relative w-44 min-w-0 xl:w-56">
              <Search class="pointer-events-none absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground/60" />
              <Input
                v-model="searchParams.name"
                placeholder="搜索文件名..."
                class="h-9 w-full rounded-md pl-8 pr-3 text-sm"
                @keyup.enter="handleSearch"
              />
            </div>

            <div class="flex items-center rounded-md border bg-background">
              <button
                type="button"
                class="flex h-8 w-8 items-center justify-center rounded-l-md transition-colors hover:bg-muted"
                :class="viewMode === 'list' ? 'bg-muted text-foreground' : 'text-muted-foreground'"
                aria-label="列表视图"
                @click="viewMode = 'list'"
              >
                <ListIcon class="h-4 w-4" />
              </button>
              <button
                type="button"
                class="flex h-8 w-8 items-center justify-center rounded-r-md transition-colors hover:bg-muted"
                :class="viewMode === 'grid' ? 'bg-muted text-foreground' : 'text-muted-foreground'"
                aria-label="宫格视图"
                @click="viewMode = 'grid'"
              >
                <LayoutGrid class="h-4 w-4" />
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Content -->
      <div class="min-h-0 min-w-0 flex-1 overflow-auto bg-gray-50 p-4">
        <div
          v-if="isEmptyDataSource()"
          class="flex flex-col items-center justify-center mt-10 text-gray-400"
        >
          <FolderOpen class="w-16 h-16 mb-4 opacity-50" />
          <p class="text-sm">暂无文件</p>
        </div>

        <!-- List View -->
        <div v-show="viewMode === 'list' && !isEmptyDataSource()" class="min-w-0">
          <!-- Header -->
          <div
            class="flex items-center rounded-lg bg-gray-100 px-4 py-3 text-sm font-medium text-gray-500"
          >
            <div class="min-w-0 flex-1">名称</div>
            <div class="hidden w-28 shrink-0 pr-6 text-right md:block">大小</div>
            <div class="hidden w-28 shrink-0 lg:block">类型</div>
            <div class="hidden w-44 shrink-0 xl:block">修改时间</div>
          </div>
          <!-- Rows -->
          <div
            v-for="item in visibleDataSource"
            :key="item.id"
            class="mt-3 flex min-h-16 items-center rounded-xl border border-gray-100 bg-white px-4 py-3 transition-all hover:shadow-sm"
            :class="{ 'ring-2 ring-primary border-primary': isSelected(item) }"
            @click="handleSelect(item)"
          >
            <div class="flex min-w-0 flex-1 items-center gap-3 overflow-hidden">
              <!-- Icon -->
              <div
                class="w-10 h-10 flex items-center justify-center bg-gray-50 rounded border border-gray-100 flex-shrink-0"
              >
                <img
                  v-if="isImageFile(item)"
                  :src="getFileAccessUrl(item)"
                  class="w-full h-full object-cover rounded"
                  alt=""
                  @error="errorImg"
                />
                <img v-else :src="getFileIconSrc(item)" class="w-6 h-6" alt="icon" />
              </div>
              <span class="truncate">{{ item.name }}</span>
            </div>
            <div class="hidden w-28 shrink-0 pr-6 text-right text-sm text-gray-500 md:block">
              {{ formatFileSize(item) }}
            </div>
            <div class="hidden w-28 shrink-0 text-sm text-gray-500 lg:block">
              {{ getKindLabel(getFileCategory(item)) }}
            </div>
            <div class="hidden w-44 shrink-0 text-sm text-gray-500 xl:block">{{ formatTime(item.updated_at) }}</div>
          </div>
        </div>

        <!-- Grid View -->
        <div v-show="viewMode === 'grid' && !isEmptyDataSource()">
          <!-- Using CSS Grid instead of n-grid, matching previous logic but with native div -->
          <div class="grid gap-4" :style="gridStyle">
            <div v-for="item in visibleDataSource" :key="item.id">
              <div
                class="relative p-3 bg-white rounded-xl border border-gray-100 cursor-pointer transition-all duration-200 hover:shadow-lg group flex flex-col items-center text-center h-full"
                :class="{
                  'ring-2 ring-primary bg-primary bg-opacity-5 border-primary': isSelected(item),
                  'hover:border-primary hover:border-opacity-30': !isSelected(item),
                }"
                @click="handleSelect(item)"
              >
                <!-- Icon Container -->
                <div
                  class="w-16 h-16 rounded-2xl flex items-center justify-center mb-3 transition-transform group-hover:scale-105"
                  :class="item.type === 'folder' ? 'bg-yellow-50' : 'bg-gray-50'"
                >
                  <img
                    v-if="isImageFile(item)"
                    :src="getFileAccessUrl(item)"
                    class="w-10 h-10 object-cover rounded-lg"
                    alt=""
                    @error="errorImg"
                  />
                  <img v-else :src="getFileIconSrc(item)" class="w-8 h-8" alt="icon" />
                </div>

                <!-- File Info -->
                <div class="w-full px-1 overflow-hidden">
                  <div
                    class="font-medium text-gray-700 text-sm mb-1 truncate leading-relaxed w-full block"
                    :title="item.name"
                  >
                    {{ item.name }}
                  </div>
                  <div class="text-xs text-gray-400 flex items-center justify-center gap-2 whitespace-nowrap">
                    <span>{{ formatFileSize(item) }}</span>
                  </div>
                </div>

                <!-- Checkmark -->
                <transition name="fade-scale">
                  <div
                    v-if="isSelected(item)"
                    class="absolute top-2 right-2 text-white bg-primary rounded-full p-0.5 shadow-md flex items-center justify-center"
                    style="width: 18px; height: 18px"
                  >
                    <Check class="w-3 h-3 text-white" />
                  </div>
                </transition>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Pagination Footer -->
      <div v-if="!isEmptyDataSource()" class="shrink-0 border-t bg-white">
        <div class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-4 p-4">
          <div class="flex min-w-0 items-center gap-3">
            <span class="whitespace-nowrap text-sm text-muted-foreground">共 {{ params.itemCount }} 条</span>
            <div class="flex items-center gap-2">
              <Select v-model="params.pageSize" @update:model-value="onPageSizeChange">
                <SelectTrigger class="h-8 w-20">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="size in [10, 20, 50, 100]" :key="size" :value="size">
                    {{ size }}
                  </SelectItem>
                </SelectContent>
              </Select>
              <span class="whitespace-nowrap text-sm text-muted-foreground">条/页</span>
            </div>
          </div>

          <Pagination
            :total="params.itemCount"
            :items-per-page="params.pageSize"
            :sibling-count="1"
            show-edges
            :page="params.page"
            @update:page="onPageChange"
          >
            <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
              <PaginationPrevious class="h-8 w-8 p-0">
                <ChevronLeft class="h-4 w-4" />
              </PaginationPrevious>
              <template v-for="(item, index) in items" :key="index">
                <PaginationItem
                  v-if="item.type === 'page'"
                  :value="item.value"
                  :is-active="params.page === item.value"
                  class="h-8 min-w-8 text-sm font-medium"
                >
                  {{ item.value }}
                </PaginationItem>
                <PaginationEllipsis v-else class="h-8 min-w-8" />
              </template>
              <PaginationNext class="h-8 w-8 p-0">
                <ChevronRight class="h-4 w-4" />
              </PaginationNext>
            </PaginationContent>
          </Pagination>

          <div class="flex min-w-0 justify-end gap-2">
            <div class="mr-4 hidden items-center gap-2 xl:flex">
              <span class="whitespace-nowrap text-sm text-muted-foreground">跳至</span>
              <NumberField
                v-model="jumpPage"
                :min="1"
                :max="totalPages"
                class="h-8 w-16"
              >
                <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
              </NumberField>
              <span class="whitespace-nowrap text-sm text-muted-foreground">页</span>
            </div>
            <Button variant="outline" @click="emit('cancel')">取消</Button>
            <Button variant="default" @click="handleConfirm">确定</Button>
          </div>
        </div>
      </div>

      <!-- 删除确认对话框 -->
      <Dialog v-model:open="showDeleteDialog">
        <DialogContent>
          <DialogHeader>
            <DialogTitle>警告</DialogTitle>
          </DialogHeader>
          <div class="py-4">
            <p class="text-sm text-gray-600 dark:text-gray-400">你确定要删除？</p>
          </div>
          <DialogFooter>
            <Button variant="outline" @click="showDeleteDialog = false">取消</Button>
            <Button variant="destructive" @click="confirmDelete">确定</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <!-- 上传和文件夹模态框 -->
      <UploadModal ref="uploadModalRef" :pid="currentPid" @reload-table="reloadTable" />
      <FolderModal ref="folderModalRef" @reload="reloadTable" />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, ref, reactive, watch } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import {
  List as ListIcon,
  LayoutGrid,
  Upload,
  Search,
  Check,
  FolderOpen,
  FolderPlus,
  Folder,
  FileImage,
  FileText,
  Video,
  Music,
  FileSpreadsheet,
  FileType2,
  Presentation,
  FileArchive,
  File,
  ChevronLeft,
  ChevronRight,
  Home,
} from 'lucide-vue-next';

import { errorImg } from '@/utils/hotgo';
import { FileType } from './model';
import Preview from './Preview.vue';
import { format } from 'date-fns';
import { listFiles, deleteFile, deleteFolder, getDownloadUrl, type File as StorageFile } from '@/api/storage';
import { useAccessUrl } from '@/composables/useAccessUrl';
import { usePreviewPrefix } from '@/composables/useAccessUrl';
import UploadModal from '@/views/storage/files/UploadModal.vue';
import FolderModal from '@/views/storage/files/FolderModal.vue';

type ChooserFile = StorageFile & {
  ext: string;
  mime_type: string;
  size: number;
  bucket: string;
  object_key: string;
};

export interface Props {
  fileList: string[] | null;
  maxNumber?: number;
  fileType?: FileType;
  mode?: 'asset' | 'private';
}

const props = withDefaults(defineProps<Props>(), {
  fileList: null,
  maxNumber: 1,
  fileType: 'default',
  mode: 'asset',
});

const emit = defineEmits(['saveChange', 'upload', 'cancel', 'confirm']);
const { buildAccessUrl, buildStorageUri } = useAccessUrl();
const { previewPrefix } = usePreviewPrefix();
const selectList = ref(props.fileList);
const selectedIds = ref<string[]>([]);
const selectedFileMap = new Map<string, ChooserFile>();
const loading = ref(false);
const previewRef = ref();
const dataSource = ref<ChooserFile[]>([]);
const currentPid = ref(0);
const breadcrumbs = ref<{ id: number; name: string }[]>([]);
const jumpPage = ref(1);
const showDeleteDialog = ref(false);
const pendingDeleteItem = ref<StorageFile | null>(null);
const uploadModalRef = ref();
const folderModalRef = ref();

// New state
const viewMode = ref<'list' | 'grid'>('list');
const searchParams = reactive<{
  name: string;
  kind: string | number | undefined;
}>({
  name: '',
  kind: props.fileType !== 'default' ? props.fileType : undefined,
});

const fileTypeOptions = [
  { label: '全部类型', value: undefined },
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '音频', value: 'audio' },
  { label: '文档', value: 'doc' },
  { label: '压缩包', value: 'zip' },
];

const gridStyle = computed(() => ({
  gridTemplateColumns: 'repeat(auto-fill, minmax(128px, 1fr))',
}));

const visibleDataSource = computed(() => {
  const keyword = searchParams.name.trim().toLowerCase();
  const kind = searchParams.kind;

  return dataSource.value.filter((item) => {
    const matchesKeyword = !keyword || item.name.toLowerCase().includes(keyword);
    const matchesKind = !kind || item.type === 'folder' || getFileCategory(item) === kind;
    return matchesKeyword && matchesKind;
  });
});

const getFileIconSrc = (item: ChooserFile) => {
  if (item.type === 'folder') {
    return new URL('../../../assets/svg/file/folder.svg', import.meta.url).href;
  }
  const ext = item.ext ? item.ext.toLowerCase().replace('.', '') : '';
  let iconName = 'file';

  const iconMap: Record<string, string> = {
    folder: 'folder',
    doc: 'microsoft-word',
    docx: 'microsoft-word',
    xls: 'microsoft-excel',
    xlsx: 'microsoft-excel',
    ppt: 'microsoft-powerpoint',
    pptx: 'microsoft-powerpoint',
    pdf: 'pdf',
    txt: 'txt',
    md: 'md',
    zip: 'zip',
    rar: 'rar',
    '7z': 'zip',
    tar: 'zip',
    gz: 'zip',
    mp3: 'mp3',
    wav: 'mp3',
    mp4: 'mp4',
    avi: 'video',
    mkv: 'video',
    mov: 'video',
    jpg: 'jpeg',
    jpeg: 'jpeg',
    png: 'png',
    gif: 'gif',
    svg: 'svg',
    js: 'js',
    ts: 'code',
    json: 'json',
    css: 'css',
    html: 'code',
    xml: 'code',
    exe: 'exe',
  };

  if (iconMap[ext]) {
    iconName = iconMap[ext];
  }

  return new URL(`../../../assets/svg/file/${iconName}.svg`, import.meta.url).href;
};

const params = ref({
  page: 1,
  pageSize: 10,
  pageCount: 0,
  itemCount: 0,
});

const totalPages = computed(() => Math.ceil(params.value.itemCount / params.value.pageSize) || 1);

function handleDelete(item: ChooserFile) {
  pendingDeleteItem.value = item;
  showDeleteDialog.value = true;
}

async function confirmDelete() {
  if (!pendingDeleteItem.value) return;
  try {
    const item = pendingDeleteItem.value;
    if (item.type === 'folder') {
      await deleteFolder(item.id);
    } else {
      await deleteFile(item.id);
    }
    toast.success('删除成功');
    reloadTable();
  } catch (error) {
    console.error(error);
    toast.error('删除失败');
  } finally {
    showDeleteDialog.value = false;
    pendingDeleteItem.value = null;
  }
}

async function getRuntimeAccessUrl(item: ChooserFile) {
  if (props.mode === 'private') {
    const res = await getDownloadUrl(item.id);
    return res.download_url;
  }
  return getFileAccessUrl(item);
}

async function handlePreview(item: ChooserFile) {
  try {
    const url = await getRuntimeAccessUrl(item);
    if (url) previewRef.value.openPreview(url);
  } catch (error) {
    console.error(error);
    toast.error('获取文件预览地址失败');
  }
}

async function handleDown(item: ChooserFile) {
  try {
    const url = await getRuntimeAccessUrl(item);
    if (url) window.open(url);
  } catch (error) {
    console.error(error);
    toast.error('获取文件下载地址失败');
  }
}

function enterFolder(item: ChooserFile) {
  if (item.type === 'folder') {
    breadcrumbs.value.push({ id: item.id, name: item.name });
    currentPid.value = item.id;
    params.value.page = 1;
    loadList();
  }
}

function goToBreadcrumb(id: number) {
  if (id === 0) {
    breadcrumbs.value = [];
  } else {
    const idx = breadcrumbs.value.findIndex((b) => b.id === id);
    if (idx >= 0) {
      breadcrumbs.value = breadcrumbs.value.slice(0, idx + 1);
    }
  }
  currentPid.value = id;
  params.value.page = 1;
  loadList();
}

function goUpOne() {
  breadcrumbs.value.pop();
  currentPid.value = breadcrumbs.value.at(-1)?.id ?? 0;
  params.value.page = 1;
  loadList();
}

function handleSelect(item: ChooserFile) {
  if (item.type === 'folder') {
    enterFolder(item);
    return;
  }

  if (!selectList.value) {
    selectList.value = [];
  }

  const id = String(item.id);
  const index = selectedIds.value.findIndex((selected) => selected === id);

  if (index !== -1) {
    // 已选中，则取消选中
    selectedIds.value.splice(index, 1);
    selectedFileMap.delete(id);
  } else {
    // 未选中
    if (props.maxNumber === 1) {
      // 单选模式，直接替换
      selectedIds.value = [id];
      selectedFileMap.clear();
      selectedFileMap.set(id, item);
    } else {
      // 多选模式，检查上限
      if (selectedIds.value.length >= props.maxNumber) {
        toast.error('已达最大允许选择上限' + props.maxNumber + '个');
        return;
      }
      selectedIds.value.push(id);
      selectedFileMap.set(id, item);
    }
  }
}

function isSelected(item: ChooserFile) {
  return selectedIds.value.some((selected) => selected === String(item.id));
}

function isImageFile(item: ChooserFile) {
  return item.mime_type?.startsWith('image/');
}

function getFileCategory(item: ChooserFile) {
  if (!item) return 'other';
  if (item.type === 'folder') return 'folder';
  
  const mime = (item.mime_type || '').toLowerCase();
  const ext = (item.ext || '').toLowerCase().replace('.', '');
  
  if (mime.startsWith('image/')) return 'image';
  if (mime.startsWith('video/')) return 'video';
  if (mime.startsWith('audio/')) return 'audio';
  if (mime === 'application/pdf' || ext === 'pdf') return 'pdf';
  if (['doc', 'docx'].includes(ext) || mime.includes('word')) return 'doc';
  if (['xls', 'xlsx'].includes(ext) || mime.includes('excel') || mime.includes('spreadsheet')) return 'excel';
  if (['ppt', 'pptx'].includes(ext) || mime.includes('powerpoint') || mime.includes('presentation')) return 'ppt';
  if (['zip', 'rar', '7z', 'tar', 'gz'].includes(ext) || mime.includes('zip') || mime.includes('compressed')) return 'zip';
  if (['txt', 'md'].includes(ext) || mime === 'text/plain') return 'txt';
  
  return 'other';
}

function getFileIcon(kind: string) {
  switch (kind) {
    case 'folder':
      return Folder;
    case 'image':
      return FileImage;
    case 'doc':
      return FileText;
    case 'video':
      return Video;
    case 'audio':
      return Music;
    case 'excel':
      return FileSpreadsheet;
    case 'pdf':
      return FileType2;
    case 'ppt':
      return Presentation;
    case 'zip':
      return FileArchive;
    case 'txt':
      return FileText;
    default:
      return File;
  }
}

function getFileIconColor(kind: string) {
  switch (kind) {
    case 'folder':
      return '#fbc02d';
    case 'image':
      return '#18a058';
    case 'doc':
      return '#2080f0';
    case 'video':
      return '#f0a020';
    case 'audio':
      return '#d03050';
    case 'excel':
      return '#16a34a';
    case 'pdf':
      return '#ef4444';
    case 'ppt':
      return '#f97316';
    case 'zip':
      return '#f59e0b';
    case 'txt':
      return '#6b7280';
    default:
      return '#999';
  }
}

function getKindLabel(kind: string) {
  switch (kind) {
    case 'folder':
      return '文件夹';
    case 'image':
      return '图片';
    case 'doc':
      return '文档';
    case 'video':
      return '视频';
    case 'audio':
      return '音频';
    case 'excel':
      return 'Excel';
    case 'pdf':
      return 'PDF';
    case 'ppt':
      return 'PPT';
    case 'zip':
      return '压缩包';
    case 'txt':
      return '文本';
    default:
      return '文件';
  }
}

function formatFileSize(file: ChooserFile): string {
  if (file.type === 'folder') return '-';
  const size = Number(file.size);
  if (!Number.isFinite(size) || size < 0) return '-';
  if (size === 0) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.min(Math.floor(Math.log(size) / Math.log(1024)), units.length - 1);
  return `${(size / Math.pow(1024, i)).toFixed(2)} ${units[i]}`;
}

function formatTime(timeStr: string | undefined): string {
  if (!timeStr) return '';
  try {
    return format(new Date(timeStr), 'yyyy-MM-dd HH:mm:ss');
  } catch {
    return timeStr;
  }
}

function getFileAccessUrl(file: ChooserFile): string {
  const storageUri = buildStorageUri(file);
  if (!storageUri) return '';
  return buildAccessUrl(storageUri, {
    previewPrefix: previewPrefix.value,
  });
}

function buildConfirmValues(files: ChooserFile[]) {
  if (props.mode === 'private') {
    return files.map((file) => file.id);
  }

  return files.map((file) => buildStorageUri(file)).filter(Boolean);
}

function normalizeFile(file: StorageFile): ChooserFile {
  const rawSize = Number(file.size);

  return {
    ...file,
    ext: file.ext || '',
    mime_type: file.mime_type || '',
    size: Number.isFinite(rawSize) ? rawSize : 0,
    bucket: file.bucket || '',
    object_key: file.object_key || '',
  };
}

async function loadList() {
  loading.value = true;
  try {
    const res = await listFiles({
      parent_id: currentPid.value || undefined,
      page: params.value.page,
      page_size: params.value.pageSize,
    });

    dataSource.value = (res.items || []).map(normalizeFile);
    params.value.itemCount = res.total || 0;
    params.value.pageCount = Math.ceil(params.value.itemCount / params.value.pageSize);
  } catch (error) {
    console.error(error);
    toast.error('加载数据失败');
  } finally {
    loading.value = false;
  }
}

function isEmptyDataSource(): boolean {
  return visibleDataSource.value.length === 0;
}

function onPageChange(page: number) {
  params.value.page = page;
  jumpPage.value = page;
  loadList();
}

function onPageSizeChange(size: number) {
  params.value.pageSize = size;
  params.value.page = 1;
  loadList();
}

function reloadTable() {
  params.value.page = 1;
  jumpPage.value = 1;
  loadList();
}

function handleSearch() {
  reloadTable();
}

function handleJumpPage() {
  const page = Math.min(Math.max(Number(jumpPage.value) || 1, 1), totalPages.value);
  jumpPage.value = page;
  if (page === params.value.page) return;
  onPageChange(page);
}

function handleShowUploadModal() {
  uploadModalRef.value?.showModal();
}

function handleAddFolder() {
  folderModalRef.value.open('add', { parent_id: currentPid.value });
}

function handleConfirm() {
  const selectedFiles = selectedIds.value
    .map((id) => selectedFileMap.get(id))
    .filter((file): file is ChooserFile => Boolean(file));

  if (selectedFiles.length === 0) {
    toast.error('请选择文件');
    return;
  }

  const values = buildConfirmValues(selectedFiles);
  if (values.length !== selectedFiles.length) {
    toast.error('选中文件缺少存储信息');
    return;
  }
  selectList.value = values.map(String);
  emit('saveChange', values);
  emit('confirm', values);
}

onMounted(async () => {
  loadList();
});

watch(
  () => props.fileList,
  (value) => {
    selectList.value = value || [];
    selectedIds.value = [];
    selectedFileMap.clear();
  }
);

defineExpose({
  reloadTable,
});
</script>

<style lang="less" scoped>
  .imageActive {
    border: 2px solid var(--td-brand-color);
  }
</style>
