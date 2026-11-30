<template>
  <div class="flex-1 flex min-h-0 min-w-0 h-full relative bg-gray-50">
    <Spinner v-if="fileLoading" text="正在加载源文件..." class="absolute inset-0 z-10" />
    <component
      v-else
      :is="currentViewer"
      v-bind="viewerProps"
      class="w-full h-full"
      @loaded="onLoaded"
      @error="onError"
      @overlay-click="onOverlayClick"
      @block-hover="onBlockHover"
      @block-leave="onBlockLeave"
      @page-change="onPageChange"
      @toggle-right-pane="$emit('toggle-right-pane')"
      @copy-block="$emit('copy-block', $event)"
      @favorite-block="$emit('favorite-block', $event)"
      @bad-parsing-block="$emit('bad-parsing-block', $event)"
      ref="viewerRef"
    />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import { fetchGroupConfig } from '@/composables/useCoreConfiguration';
import { Spinner } from '@/components/ui/spinner';
import PdfPreview from './PdfPreview.vue';
import ImagePreview from './ImagePreview.vue';
import TextPreview from './TextPreview.vue';
import OnlyOfficeViewer from '@/components/OnlyOfficeViewer.vue';
import type { OCRBlock } from '../model';
import { CONFIG_GROUP_PREVIEW } from '@/constants/configuration';

const props = defineProps<{
  fileLoading: boolean;
  totalPages: number;
  currentPage: number;
  ocrPages: OCRBlock[][];
  selectedBlockId: number | null;
  hoveredBlockId: number | null;
  hoverSource: 'left' | 'right' | null;
  pdfUrl: string; // Used for PDF and Image
  wordUrl: string; // Used for Office files
  isPdf: boolean;
  isWord: boolean; // Actually implies Office types handled by OnlyOffice
  fileExtension: string;
  fileName: string;
  filePath: string;
  userId: string;
  userName: string;
  onlyOfficeCallbackUrl: string;
  isRightCollapsed: boolean;
  provider?: string;
}>();

const emit = defineEmits<{
  (e: 'update:currentPage', page: number): void;
  (e: 'update:fileLoading', loading: boolean): void;
  (e: 'page-change', pageInfo: any): void;
  (e: 'scroll', event: any): void;
  (e: 'overlay-click', block: OCRBlock): void;
  (e: 'block-hover', block: OCRBlock, source: 'left' | 'right'): void;
  (e: 'block-leave'): void;
  (e: 'copy-block', block: OCRBlock): void;
  (e: 'favorite-block', block: OCRBlock): void;
  (e: 'bad-parsing-block', block: OCRBlock): void;
  (e: 'pdf-loaded', pdf: any): void;
  (e: 'pdf-error', error: any): void;
  (e: 'toggle-right-pane'): void;
}>();

const viewerRef = ref<any>(null);
const documentServerUrl = ref<string>('');

onMounted(() => {
  fetchGroupConfig(CONFIG_GROUP_PREVIEW).then((res) => {
    if (res.onlyoffice_endpoint) {
      documentServerUrl.value = res.onlyoffice_endpoint;
    }
  });
});

const isImage = computed(() => {
  const ext = props.fileExtension.toLowerCase();
  return ['jpg', 'jpeg', 'png', 'bmp', 'webp', 'gif'].includes(ext);
});

const isText = computed(() => {
  const ext = props.fileExtension.toLowerCase();
  return ['txt', 'md', 'json', 'log', 'xml', 'yaml', 'yml'].includes(ext);
});

const currentViewer = computed(() => {
  if (props.isPdf) return PdfPreview;
  if (isImage.value) return ImagePreview;
  if (isText.value) return TextPreview;
  // Fallback to OnlyOffice for everything else (doc, docx, xls, xlsx, ppt, pptx, csv)
  return OnlyOfficeViewer;
});

const viewerProps = computed(() => {
  const commonProps = {
    selectedBlockId: props.selectedBlockId,
    hoveredBlockId: props.hoveredBlockId,
  };

  if (props.isPdf) {
    return {
      ...commonProps,
      pdfUrl: props.pdfUrl,
      ocrPages: props.ocrPages,
      hoverSource: props.hoverSource,
      provider: props.provider,
    };
  }

  if (isImage.value) {
    return {
      ...commonProps,
      url: props.pdfUrl, // Detail.vue passes image url as pdfUrl/sourceUrl
      ocrPages: props.ocrPages,
      currentPage: props.currentPage,
    };
  }

  if (isText.value) {
    return {
      url: props.wordUrl || props.pdfUrl, // Use whichever is available
    };
  }

  // OnlyOffice
  return {
    url: props.wordUrl,
    fileType: props.fileExtension,
    title: props.fileName,
    filePath: props.filePath,
    userId: props.userId,
    userName: props.userName,
    callbackUrl: props.onlyOfficeCallbackUrl,
    documentServerUrl: documentServerUrl.value,
    fullscreen: props.isRightCollapsed,
  };
});

const onLoaded = (data: any) => {
  emit('update:fileLoading', false);
  if (props.isPdf) {
    emit('pdf-loaded', data);
  }
};

const onError = (error: any) => {
  emit('update:fileLoading', false);
  console.error('File viewer error:', error);
  if (props.isPdf) {
    emit('pdf-error', error);
  } else {
    toast.error('文件加载失败');
  }
};

const onOverlayClick = (block: OCRBlock) => {
  emit('overlay-click', block);
};

const onBlockHover = (block: OCRBlock) => {
  emit('block-hover', block, 'left');
};

const onBlockLeave = () => {
  emit('block-leave');
};

const onPageChange = (page: number) => {
  emit('update:currentPage', page);
};

// Expose methods if needed (e.g. scrollToBlock)
const scrollToBlock = (block: OCRBlock) => {
  if (viewerRef.value && typeof viewerRef.value.scrollToBlock === 'function') {
    viewerRef.value.scrollToBlock(block);
  }
};

defineExpose({
  scrollToBlock,
});
</script>
