<script setup lang="ts">
import { onMounted, onUnmounted, nextTick, ref, computed, reactive, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { ArrowLeft, ChevronDown, ChevronRight, HelpCircle } from 'lucide-vue-next';
import { useI18n } from 'vue-i18n';
import { GetDocument, ListKnowledgeChunks } from '@/api/mindcore/v1/knowledge';
import { fetchGroupConfig } from '@/composables/useCoreConfiguration';
import { CONFIG_GROUP_STORAGE } from '@/constants/configuration';
import { useUserStore } from '@/store/modules/user';
import { useAccessUrl } from '@/composables/useAccessUrl';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import MessageResponse from '@/components/ai-elements/message/MessageResponse.vue';

import type { DocmentType } from '@/utils/util.ts';
import type { KnowledgeItem, OCRBlock } from '../data';
import FileViewer from './components/FileViewer.vue';
import ParsingDetails from './components/ParsingDetails.vue';
import { debounce } from 'lodash-es';

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const docId = (route.params.docId as string) || (route.query.id as string);

const loading = ref(false);
const knowledge = ref<KnowledgeItem | null>(null);
const fileName = computed(() => knowledge.value?.fileName || '');
const fileType = computed(() => knowledge.value?.fileType?.toLowerCase() || '');
const filePath = computed(() => knowledge.value?.filePath || '');
const storageConfig = ref<Record<string, any>>({});
const { buildAccessUrl } = useAccessUrl();
const sourceUrl = computed(() => {
  return buildAccessUrl(filePath.value, { storageConfig: storageConfig.value });
});

const onlyOfficeCallbackUrl = computed(() => {
  return '/api/knowledgebases/onlyoffice/callback';
});

const knowledgeMetadata = computed(() => {
  const raw = knowledge.value?.metadata;
  if (!raw) return null;
  if (typeof raw === 'string') {
    try {
      return JSON.parse(raw) as Record<string, any>;
    } catch {
      return null;
    }
  }
  if (typeof raw === 'object') {
    return raw as Record<string, any>;
  }
  return null;
});

const provider = computed(() => {
  const meta = knowledgeMetadata.value;
  if (meta?.provider) return meta.provider;
  // Auto-detect based on data structure presence
  if (meta?.layout_results) return 'paddleocrvl';
  return 'mineru';
});

const contentListUrl = computed(() => {
  const meta = knowledgeMetadata.value;
  const path = meta?.content_list;
  if (!path || typeof path !== 'string') return '';
  return buildAccessUrl(path, { storageConfig: storageConfig.value });
});

const ocrData = ref<OCRBlock[]>([]);
const ocrPages = ref<OCRBlock[][]>([]);
const currentPage = ref(1);
const pdfUrl = computed(() => sourceUrl.value);
const wordUrl = computed(() => sourceUrl.value);

const fileExtension = computed(() => {
  const name = fileName.value || '';
  const parts = name.split('.');
  return parts.length > 1 ? parts.pop()?.toLowerCase() || '' : '';
});

const isPdf = computed(() => {
  return fileType.value.includes('pdf') || fileExtension.value === 'pdf';
});

const isImage = computed(() => {
  const ext = fileExtension.value || '';
  return (
    fileType.value.startsWith('image/') ||
    ['jpg', 'jpeg', 'png', 'bmp', 'webp', 'gif'].includes(ext)
  );
});

const isInteractive = computed(() => {
  return isPdf.value || isImage.value;
});

const pdfTotalPages = ref(0);
const totalPages = computed(() => Math.max(pdfTotalPages.value || 0, ocrPages.value.length || 0));

const rightScrollRef = ref<HTMLElement | null>(null);
const blockScrollRef = ref<HTMLElement | null>(null);
const syncing = ref<'left' | 'right' | null>(null);
const selectedBlockId = ref<number | null>(null);

const docmentObj = ref<DocmentType>({ fileName: '', file: null });

// Chunks related
const chunkList = ref<any[]>([]);
const chunkLoading = ref(false);
const isLoadingMore = ref(false);
const chunkPagination = reactive({
  current: 1,
  pageSize: 20,
  total: 0,
});

const expandedChunks = ref<Set<number>>(new Set());

const toggleQuestions = (index: number) => {
  const newSet = new Set(expandedChunks.value);
  if (newSet.has(index)) {
    newSet.delete(index);
  } else {
    newSet.add(index);
  }
  expandedChunks.value = newSet;
};

const isExpanded = (index: number) => expandedChunks.value.has(index);

const fetchChunks = async (append = false) => {
  if (!docId) return;
  if (append) {
    isLoadingMore.value = true;
  } else {
    chunkLoading.value = true;
  }
  try {
    const res: any = await ListKnowledgeChunks(docId, {
      page: chunkPagination.current,
      pageSize: chunkPagination.pageSize,
    });
    if (res?.lists) {
      const orderedChunks = (res.lists || []).slice().sort((a: any, b: any) => {
        const aIndex = Number(a?.chunkIndex ?? 0);
        const bIndex = Number(b?.chunkIndex ?? 0);
        if (aIndex !== bIndex) return aIndex - bIndex;
        return String(a?.id || '').localeCompare(String(b?.id || ''));
      });

      if (append) {
        chunkList.value = [...chunkList.value, ...orderedChunks];
      } else {
        chunkList.value = orderedChunks;
        expandedChunks.value = new Set();
        // Reset scroll to top when refreshing list
        nextTick(() => {
          if (blockScrollRef.value) {
            blockScrollRef.value.scrollTop = 0;
          }
        });
      }
      chunkPagination.total = res.totalCount || 0;
    }
  } catch (e) {
    console.error(e);
    toast.error(t('common.loadFailed') || '加载失败');
  } finally {
    chunkLoading.value = false;
    isLoadingMore.value = false;
  }
};

const onBlockScroll = (e: Event) => {
  const target = e.target as HTMLElement;
  const { scrollTop, clientHeight, scrollHeight } = target;

  // Check if scrolled near bottom (50px threshold)
  if (scrollHeight - scrollTop - clientHeight < 50) {
    if (
      !isLoadingMore.value &&
      !chunkLoading.value &&
      chunkList.value.length < chunkPagination.total
    ) {
      chunkPagination.current += 1;
      fetchChunks(true);
    }
  }
};

const isWord = computed(() => {
  const ext = fileExtension.value || '';
  return fileType.value.includes('word') || ['doc', 'docx'].includes(ext);
});
const isRightCollapsed = ref(false);
const toggleRightPane = () => {
  isRightCollapsed.value = !isRightCollapsed.value;
  nextTick(() => {
    // Trigger resize or similar if needed
  });
};

const activeTab = ref('block');

const getActiveRightScroll = () => {
  if (activeTab.value === 'correction') return parsingDetailsRef.value?.containerRef;
  if (activeTab.value === 'block') return blockScrollRef.value;
  return null;
};

const getChunkClass = (index: number) => {
  return index % 2 !== 0 ? 'chunk-odd' : 'chunk-even';
};

interface GeneratedQuestion {
  id: string;
  question: string;
}

const getGeneratedQuestions = (item: any): GeneratedQuestion[] => {
  if (!item || !item.metadata) return [];
  try {
    const metadata = typeof item.metadata === 'string' ? JSON.parse(item.metadata) : item.metadata;
    const questions = metadata.generated_questions || [];
    return questions.map((q: string | GeneratedQuestion, index: number) => {
      if (typeof q === 'string') {
        return { id: `legacy-${index}`, question: q };
      }
      return q;
    });
  } catch {
    return [];
  }
};

const handleOverlayClick = (block: OCRBlock) => {
  selectedBlockId.value = block.block_id;
  scrollToSelected();
};

const transformContentListToBlocks = (data: any[]): OCRBlock[] => {
  if (!Array.isArray(data)) return [];
  return data.map((item, index) => {
    // Coordinate handling: Support 'block_bbox', 'bbox' (Mineru) or 'coordinate' (PaddleOCR)
    let bbox = [0, 0, 0, 0];
    if (Array.isArray(item.block_bbox)) {
      bbox = item.block_bbox;
    } else if (Array.isArray(item.bbox)) {
      bbox = item.bbox;
    } else if (Array.isArray(item.coordinate)) {
      bbox = item.coordinate;
    }

    // Type handling: Support 'block_label', 'type' (Mineru) or 'label' (PaddleOCR)
    const rawType = item.block_label || item.type || item.label || 'text';
    const type = typeof rawType === 'string' ? rawType : 'text';

    let content = '';
    // Prefer explicit block_content if available (PaddleOCR)
    if (item.block_content) {
      content = item.block_content;
    } else {
      // Fallback to type-based extraction
      if (type === 'text' || type === 'title' || type === 'paragraph') {
        content = item.text || '';
      } else if (type === 'image' || type === 'figure') {
        const captions = Array.isArray(item.image_caption) ? item.image_caption : [];
        content = captions.join('\n') || item.img_path || '';
      } else if (type === 'equation' || type === 'formula') {
        content = item.text || '';
      } else if (type === 'table') {
        const captions = Array.isArray(item.table_caption) ? item.table_caption : [];
        const captionText = captions.join('\n');
        content = captionText || item.html || item.text || '[表格内容]';
      } else {
        content = item.text || '';
      }
    }

    const pageIdx = typeof item.page_idx === 'number' ? item.page_idx : item.page_id || 0;
    const textLevel = typeof item.text_level === 'number' ? item.text_level : 0;

    // Use index as block_id to ensure global uniqueness across pages
    // Backend block_id is often reset per page (0, 1, 2...) causing collisions when flattened
    const blockId = index;

    return {
      block_label: type,
      block_content: content,
      block_bbox: bbox,
      block_id: blockId,
      block_order: index,
      group_id: pageIdx,
      text_level: textLevel,
    } as OCRBlock;
  });
};

const loadOriginalContent = async () => {
  const meta = knowledgeMetadata.value || {};
  let url = '';

  // Determine URL based on provider or available keys
  if (meta.layout_results && typeof meta.layout_results === 'string') {
    url = meta.layout_results; // PaddleOCR
  } else if (meta.content_list && typeof meta.content_list === 'string') {
    url = meta.content_list; // Mineru
  } else {
    // Fallback: Check if computed contentListUrl has valid value
    url = contentListUrl.value;
  }

  // Resolve full access URL
  if (url) {
    url = buildAccessUrl(url);
  }

  if (!url) {
    // No valid URL found
    fileLoading.value = false;
    return;
  }

  ocrData.value = [];
  ocrPages.value = [];
  currentPage.value = 1;
  fileLoading.value = true;

  try {
    const response = await fetch(url);
    if (!response.ok) {
      throw new Error(`加载解析详情失败: ${response.statusText}`);
    }
    const data = await response.json();

    let blocksData: any[] = [];
    // Handle PaddleOCR structure (Array of Pages containing parsing_res_list)
    if (Array.isArray(data) && data.length > 0 && Array.isArray(data[0].parsing_res_list)) {
      data.forEach((page, pageIndex) => {
        if (Array.isArray(page.parsing_res_list)) {
          // Inject page_idx from the loop index
          const items = page.parsing_res_list.map((item: any) => ({
            ...item,
            page_idx: pageIndex,
          }));
          blocksData.push(...items);
        }
      });
    } else if (Array.isArray(data)) {
      // Handle Mineru structure (Flat list of blocks)
      blocksData = data;
    }

    const blocks = transformContentListToBlocks(blocksData);
    const pagesMap = new Map<number, OCRBlock[]>();
    blocks.forEach((block) => {
      const page = block.group_id || 0;
      if (!pagesMap.has(page)) {
        pagesMap.set(page, []);
      }
      pagesMap.get(page)!.push(block);
    });
    const sortedPages: OCRBlock[][] = Array.from(pagesMap.entries())
      .sort((a, b) => a[0] - b[0])
      .map(([, list]) => list);

    ocrPages.value = sortedPages;
    ocrData.value = sortedPages[0] || [];
  } catch (error: any) {
    console.error('Error loading content:', error);
    toast.error(error?.message || '加载原文件内容失败');
  } finally {
    fileLoading.value = false;
  }
};

// Watch for metadata changes to reload content
watch(
  () => knowledgeMetadata.value,
  (newMeta) => {
    if (newMeta) {
      loadOriginalContent();
    }
  },
  { deep: true }
);

const fileLoading = ref(false);

watch(currentPage, (newPage) => {
  ocrData.value = ocrPages.value[newPage - 1] || [];
  selectedBlockId.value = null;
});

const parsingDetailsRef = ref<InstanceType<typeof ParsingDetails> | null>(null);

const handleParsingSave = (blockId: number, content: string) => {
  for (const page of ocrPages.value) {
    const block = page.find((b) => b.block_id === blockId);
    if (block) {
      block.block_content = content;
      break;
    }
  }
  toast.success('保存成功');
};

const handleFavorite = async (block: OCRBlock) => {
  toast.success('收藏成功 (Mock)');
};

const handleBadParsing = async (block: OCRBlock) => {
  toast.success('反馈成功 (Mock)');
};

const hoveredBlockId = ref<number | null>(null);
const hoverSource = ref<'left' | 'right' | null>(null);

const fileViewerRef = ref<InstanceType<typeof FileViewer> | null>(null);

const debouncedScrollSync = debounce((block: OCRBlock, source: 'left' | 'right') => {
  const targetPage = block.group_id + 1;
  if (source === 'left') {
    const id = activeTab.value === 'correction' ? `ocr-block-${block.block_id}` : '';
    if (!id) return;
    const right = getActiveRightScroll();
    const el = document.getElementById(id);
    if (right && el) {
      const rect = el.getBoundingClientRect();
      const parentRect = right.getBoundingClientRect();
      if (rect.top >= parentRect.top && rect.bottom <= parentRect.bottom) return;

      const offset = rect.top - parentRect.top - parentRect.height / 2 + rect.height / 2;
      right.scrollTo({ top: right.scrollTop + offset, behavior: 'smooth' });
    }
  } else if (source === 'right') {
    if (fileViewerRef.value) {
      fileViewerRef.value.scrollToBlock(block);
    }
  }
}, 150);

const handleBlockHover = (block: OCRBlock, source: 'left' | 'right') => {
  hoveredBlockId.value = block.block_id;
  hoverSource.value = source;
  debouncedScrollSync(block, source);
};

const handleBlockLeave = () => {
  hoveredBlockId.value = null;
  hoverSource.value = null;
  debouncedScrollSync.cancel();
};

const handleParsingSelect = (block: OCRBlock) => {
  if (fileViewerRef.value) {
    fileViewerRef.value.scrollToBlock(block);
  }
};

const scrollToSelected = () => {
  nextTick(() => {
    const id = selectedBlockId.value != null ? `ocr-block-${selectedBlockId.value}` : '';
    if (!id) return;
    const right = getActiveRightScroll();
    const el = document.getElementById(id);
    if (right && el) {
      const rect = el.getBoundingClientRect();
      const parentRect = right.getBoundingClientRect();
      const offset = rect.top - parentRect.top - parentRect.height / 3;
      right.scrollTo({ top: right.scrollTop + offset, behavior: 'smooth' });
    }
  });
};

const copyBlock = async (block: OCRBlock) => {
  try {
    await navigator.clipboard.writeText(block.block_content || '');
    toast.success(t('common.copySuccess') || '复制成功');
  } catch {
    toast.error(t('common.copyFailed') || '复制失败');
  }
};

const copyFullText = async () => {
  try {
    const fullText = ocrPages.value
      .map((page) => page.map((block) => block.block_content).join('\n'))
      .join('\n\n');

    await navigator.clipboard.writeText(fullText || '');
    toast.success(t('common.copySuccess') || '复制成功');
  } catch {
    toast.error(t('common.copyFailed') || '复制失败');
  }
};

const handleBack = () => {
  // 如果有历史记录，返回上一页；否则跳转到知识库列表页
  if (window.history.length > 1) {
    router.back();
  } else {
    // 获取知识库 ID，跳转到知识库列表页
    const knowledgeId = route.query.id || route.query.knowledge_id;
    if (knowledgeId) {
      router.push({
        path: '/mindcore/library/knowledge',
        query: { id: knowledgeId },
      });
    } else {
      router.push('/mindcore/library');
    }
  }
};

const showCorrectionTab = computed(() => {
  return ['pdf', 'jpg', 'jpeg', 'png', 'bmp', 'webp', 'gif'].includes(fileExtension.value || '');
});

const onFileViewerScroll = (e: any) => {
  if (syncing.value) return;
  const right = getActiveRightScroll();
  if (!right) return;

  syncing.value = 'left';

  const lMax = Math.max(0, e.scrollHeight - e.clientHeight);
  const rMax = Math.max(0, right.scrollHeight - right.clientHeight);
  const ratio = lMax === 0 ? 0 : e.scrollTop / lMax;
  right.scrollTop = ratio * rMax;

  requestAnimationFrame(() => {
    syncing.value = null;
  });
};

const onRightScroll = (e?: Event) => {
  if (syncing.value) return;
  const leftRef = (fileViewerRef.value as any)?.leftScrollRef;
  const right = (e?.target as HTMLElement) || getActiveRightScroll();
  if (!leftRef || !right) return;

  syncing.value = 'right';
  const rMax = Math.max(0, right.scrollHeight - right.clientHeight);
  const lMax = Math.max(0, leftRef.scrollHeight - leftRef.clientHeight);
  const ratio = rMax === 0 ? 0 : right.scrollTop / rMax;
  leftRef.scrollTop = ratio * lMax;

  requestAnimationFrame(() => {
    syncing.value = null;
  });
};

const loadStorageConfig = async () => {
  try {
    storageConfig.value = await fetchGroupConfig(CONFIG_GROUP_STORAGE);
  } catch {
    storageConfig.value = {};
  }
};

onMounted(async () => {
  await loadStorageConfig();
  if (showCorrectionTab.value) {
    activeTab.value = 'correction';
  }
  if (!docId) {
    toast.error('Missing document ID');
    return;
  }

  fetchChunks();
  loading.value = true;
  try {
    const res: any = await GetDocument(docId);
    knowledge.value = {
      ...res,
      fileName: res.name,
      filePath: res.source_uri,
      fileType: res.mime_type,
    } as KnowledgeItem;
    await loadOriginalContent();
  } catch (e) {
    console.error(e);
    toast.error('Failed to load document details');
  } finally {
    loading.value = false;
  }
});
</script>

<template>
  <div class="h-full min-h-0 flex flex-col bg-[var(--td-bg-color-container)] overflow-hidden">
    <!-- 标题区域 -->
    <div
      class="h-14 flex items-center px-4 border-b border-[var(--td-component-stroke)] bg-[var(--td-bg-color-container)] sticky top-0 z-10"
    >
      <Button variant="ghost" size="icon" @click="handleBack">
        <ArrowLeft :size="16" />
      </Button>
      <span
        class="text-base font-semibold ml-2 flex-1 overflow-hidden text-ellipsis whitespace-nowrap"
        :title="fileName || 'Original Document'"
        >{{ fileName || 'Original Document' }}</span
      >

      <!-- Toggle Buttons -->
      <div
        v-if="!isRightCollapsed"
        class="bg-gray-100/60 backdrop-blur-md p-1 rounded-lg flex items-center gap-1 mr-4"
      >
        <button
          type="button"
          class="px-3 py-1 text-sm font-medium rounded-md transition-all duration-200"
          :class="
            activeTab === 'block'
              ? 'bg-white text-[var(--td-brand-color)] shadow-sm'
              : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
          "
          @click="activeTab = 'block'"
        >
          {{ $t('knowledge.blockDetails') || '分块详情' }}
        </button>
        <button
          v-if="showCorrectionTab"
          type="button"
          class="px-3 py-1 text-sm font-medium rounded-md transition-all duration-200"
          :class="
            activeTab === 'correction'
              ? 'bg-white text-[var(--td-brand-color)] shadow-sm'
              : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
          "
          @click="activeTab = 'correction'"
        >
          {{ $t('knowledge.correctionDetails') || '解析详情' }}
        </button>
      </div>
    </div>

    <div class="relative flex-1 overflow-y-hidden pb-0">
      <Spinner v-if="loading" class="absolute inset-0 z-10" />
      <div v-else class="flex gap-4 h-full min-h-0 pb-1">
        <!-- 左侧区域 源文件 -->
        <FileViewer
          ref="fileViewerRef"
          v-model:current-page="currentPage"
          v-model:file-loading="fileLoading"
          :is-interactive="isInteractive"
          :total-pages="totalPages"
          :ocr-pages="ocrPages"
          :selected-block-id="selectedBlockId"
          :hovered-block-id="hoveredBlockId"
          :hover-source="hoverSource"
          :pdf-url="pdfUrl"
          :is-pdf="isPdf"
          :word-url="wordUrl"
          :is-word="isWord"
          :file-extension="fileExtension"
          :file-name="fileName"
          :file-path="filePath"
          :user-id="String(userStore.info?.id || '')"
          :user-name="userStore.info?.realName || userStore.info?.username || ''"
          :only-office-callback-url="onlyOfficeCallbackUrl"
          :is-right-collapsed="isRightCollapsed"
          :provider="provider"
          @scroll="onFileViewerScroll"
          @overlay-click="handleOverlayClick"
          @block-hover="handleBlockHover"
          @block-leave="handleBlockLeave"
          @copy-block="copyBlock"
          @favorite-block="handleFavorite"
          @bad-parsing-block="handleBadParsing"
          @toggle-right-pane="toggleRightPane"
        />

        <!-- 右侧区域 分块详情、解析详情 -->
        <div v-if="!isRightCollapsed" class="flex-1 flex min-h-0 min-w-0">
          <div class="bg-white w-full h-full overflow-hidden flex flex-col">
            <!-- Content Area -->
            <div class="flex-1 overflow-hidden relative">
              <!-- Block Details Content -->
              <div
                v-if="activeTab === 'block'"
                key="tab-block"
                class="h-full flex flex-col relative"
              >
                <Spinner v-if="chunkLoading" class="absolute inset-0 z-10" />
                <div
                  v-else-if="chunkList.length === 0"
                  class="mt-3 text-black/40 text-xs p-4 text-center"
                  >暂无数据</div
                >
                <div
                  v-else
                  ref="blockScrollRef"
                  class="flex flex-col gap-3 flex-1 overflow-auto p-3"
                  @scroll="onBlockScroll"
                >
                  <div
                    class="rounded-lg border border-gray-100 bg-white group"
                    v-for="(item, index) in chunkList"
                    :key="index"
                    :class="getChunkClass(index)"
                  >
                    <div class="w-full m-0 p-4 bg-white">
                      <MessageResponse :content="item.content" />
                    </div>
                    <div
                      v-if="getGeneratedQuestions(item).length > 0"
                      class="px-4 py-3 bg-gray-50/50 border-t border-gray-50"
                    >
                      <div
                        class="flex items-center gap-1.5 cursor-pointer text-gray-400 text-xs font-medium py-1 rounded transition-colors duration-200 hover:text-[var(--td-brand-color)] w-fit"
                        @click="toggleQuestions(index)"
                      >
                        <component
                          :is="isExpanded(index) ? ChevronDown : ChevronRight"
                          :size="14"
                        />
                        <span>生成的问题 ({{ getGeneratedQuestions(item).length }})</span>
                      </div>
                      <div v-if="isExpanded(index)" class="mt-2 mb-1 flex flex-col gap-2">
                        <div
                          v-for="question in getGeneratedQuestions(item)"
                          :key="question.id"
                          class="flex items-start gap-2.5 p-2.5 bg-white rounded border border-gray-100 text-[13px] text-gray-600 leading-relaxed hover:border-gray-200 hover:shadow-sm transition-all duration-200"
                        >
                          <HelpCircle
                            :size="14"
                            class="text-[var(--td-brand-color)] shrink-0 mt-[3px] opacity-80"
                          />
                          <span class="flex-1 break-all">{{ question.question }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                  <div v-if="isLoadingMore" class="flex justify-center py-4">
                    <Spinner text="加载更多..." />
                  </div>
                </div>
              </div>

              <!-- Correction Details Content -->
              <ParsingDetails
                v-if="activeTab === 'correction'"
                ref="parsingDetailsRef"
                :ocr-pages="ocrPages"
                v-model:selected-block-id="selectedBlockId"
                v-model:hovered-block-id="hoveredBlockId"
                v-model:hover-source="hoverSource"
                @scroll="onRightScroll"
                @save="handleParsingSave"
                @select="handleParsingSelect"
                @copy-block="copyBlock"
                @favorite-block="handleFavorite"
                @bad-parsing-block="handleBadParsing"
                @block-hover="handleBlockHover"
                @block-leave="handleBlockLeave"
              />
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
