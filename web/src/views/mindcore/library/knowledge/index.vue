<template>
  <div class="flex h-full min-h-0 flex-col bg-white overflow-hidden">
    <!-- Header -->
    <KnowledgeHeader
      :kb-info="kbInfo"
      :knowledge-base-type="knowledgeBaseType"
      :batch-delete-disabled="batchDeleteDisabled"
      :search-keyword="searchParams.title"
      :search-type="searchParams.type"
      @back="handleBack"
      @add="handleAdd"
      @add-faq="handleAddFAQ"
      @upload="handleUploadFile"
      @import="showImportModal = true"
      @parse="handleParse"
      @batch-delete="handleBatchDelete"
      @batch-delete-faq="handleBatchDeleteFAQ"
      @search="reloadTable"
      @update:search-keyword="searchParams.title = $event"
      @update:search-type="searchParams.type = $event"
    />

    <!-- Main Content Area -->
    <div class="flex flex-1 min-h-0 overflow-hidden relative">
      <!-- Sidebar -->
      <KnowledgeSidebar
        v-if="knowledgeBaseType !== 'faq'"
        :kb-info="kbInfo"
        :tag-list="tagList"
        :selected-tag-ids="searchParams.tagIds"
        :show-add-tag-input="showAddTagInput"
        :show-tag-color-picker="showTagColorPicker"
        :new-tag-name="newTagName"
        :tag-color-option="tagColorOptions"
        @select-all-tags="handleSelectAllTags"
        @select-tag="handleSelectTag"
        @delete-tag="handleDeleteTag"
        @create-tag="handleCreateTag"
        @start-add-tag="startAddTag"
        @update:show-add-tag-input="showAddTagInput = $event"
        @update:show-tag-color-picker="showTagColorPicker = $event"
        @update:new-tag-name="newTagName = $event"
      />

      <!-- Content List -->
      <div class="flex-1 flex flex-col min-w-0 bg-white h-full relative">
        <div class="h-full flex flex-col relative">
          <!-- Loading Overlay -->
          <div
            v-if="loading"
            class="absolute inset-0 bg-white/80 flex items-center justify-center z-10"
          >
            <Spinner class="size-6" />
          </div>

          <!-- FAQ List -->
          <template v-if="knowledgeBaseType === 'faq'">
            <FAQDataTable
              :data-list="faqDataList"
              @check="handleFAQCheck"
              @edit="handleEditFAQ"
              @delete="handleDeleteFAQ"
            />
          </template>

          <!-- File List -->
          <template v-else>
            <FileCardGrid
              :data-list="dataList"
              :checked-ids="checkedIds"
              :tag-list="tagList"
              :tag-map="tagMap"
              @click="handleClick"
              @check="handleCheck"
              @edit="handleEdit"
              @delete="handleDelete"
              @clear-item-tag="handleClearItemTag"
              @tag-dropdown-select="handleTagDropdownSelect"
            />
          </template>

          <!-- Pagination -->
          <div class="sticky bottom-0 z-50 border-t border-gray-200 bg-white shrink-0">
            <div class="flex items-center justify-between gap-4 px-4 py-4">
              <div class="flex items-center gap-3">
                <span class="text-sm text-gray-600">共 {{ total }} 条</span>
                <div class="flex items-center gap-2">
                  <Select
                    :model-value="pageSize"
                    @update:model-value="handlePageSizeChange"
                  >
                    <SelectTrigger class="h-8 w-20">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem :value="10">10</SelectItem>
                      <SelectItem :value="20">20</SelectItem>
                      <SelectItem :value="50">50</SelectItem>
                      <SelectItem :value="100">100</SelectItem>
                    </SelectContent>
                  </Select>
                  <span class="text-sm text-gray-600">条/页</span>
                </div>
              </div>

              <div class="flex items-center gap-4">
                <Pagination
                  v-model:page="page"
                  :total="total"
                  :items-per-page="pageSize"
                  :sibling-count="1"
                  show-edges
                  @update:page="handlePageChange"
                >
                  <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
                    <PaginationPrevious class="h-8 w-8 p-0">
                      <ChevronLeft class="h-4 w-4" />
                    </PaginationPrevious>
                    <template v-for="(item, index) in items" :key="index">
                      <PaginationItem
                        v-if="item.type === 'page'"
                        :value="item.value"
                        :is-active="item.value === page"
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

                <div class="flex items-center gap-2">
                  <span class="text-sm text-gray-600 whitespace-nowrap">跳至</span>
                  <NumberField
                    v-model="jumpPage"
                    :min="1"
                    :max="totalPages"
                    class="h-8 w-16"
                  >
                    <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
                  </NumberField>
                  <span class="text-sm text-gray-600 whitespace-nowrap">页</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- File Input -->
    <input ref="fileInputRef" type="file" class="hidden" @change="handleFileChange" />

    <!-- Knowledge Form Modal -->
    <KnowledgeFormModal
      v-model:show="showModal"
      :form-data="formParams"
      :loading="formBtnLoading"
      @confirm="confirmForm"
      @update:form-data="formParams = $event"
    />

    <!-- FAQ Form Modal -->
    <FAQFormModal
      v-model:show="showFAQModal"
      :form-data="faqFormParams"
      :loading="formBtnLoading"
      @confirm="confirmFAQForm"
      @update:form-data="faqFormParams = $event"
    />

    <!-- Import Modal -->
    <ImportModal
      v-model:show="showImportModal"
      :import-path="importPath"
      :loading="importLoading"
      @update:import-path="importPath = $event"
      @confirm="handleImportPreParsed"
    />
  </div>
</template>

<script lang="ts" setup>
import { reactive, ref, onMounted, computed, watch } from 'vue';
import { toast } from 'vue-sonner';
import { useRoute, useRouter } from 'vue-router';
import { useConfirm } from '@/composables/useConfirm';
import { useMindcorePagination, useMindcoreRequest } from '@/views/mindcore/shared/composables';
import { Spinner } from '@/components/ui/spinner';
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import {
  ListKnowledgeDocuments as ListKnowledge,
  CreateKnowledgeDocument as CreateKnowledge,
  UpdateKnowledgeDocument as UpdateKnowledge,
  DeleteKnowledgeDocument as DeleteKnowledge,
  UploadKnowledgeDocument as CreateKnowledgeFromFile,
  GetKnowledge as GetKnowledgeBase,
} from '@/api/mindcore/v1/knowledge';
// 已移除旧API导入: MindCore后端无FAQ/图谱/预解析能力
// import {
//   SubmitParseTask,
//   ListEntries,
//   CreateEntry,
//   UpdateEntry,
//   DeleteEntries,
//   ImportPreParsedData,
// } from '@/api/mindcore/v1/knowledgebase';
import { defaultState, KnowledgeItem, FAQEntry, defaultFAQState } from '../data';
import { cloneDeep } from 'lodash-es';
import { useKnowledgeTags } from './components/composables/useKnowledgeTags';
import KnowledgeHeader from './components/KnowledgeHeader.vue';
import KnowledgeSidebar from './components/KnowledgeSidebar.vue';
import FileCardGrid from './components/FileCardGrid.vue';
import FAQDataTable from './components/FAQDataTable.vue';
import KnowledgeFormModal from './components/modals/KnowledgeFormModal.vue';
import FAQFormModal from './components/modals/FAQFormModal.vue';
import ImportModal from './components/modals/ImportModal.vue';
import { ChevronLeft, ChevronRight } from 'lucide-vue-next';

const confirm = useConfirm();
const router = useRouter();
const route = useRoute();

// Knowledge base info
const kbInfo = ref<any | null>(null);
const knowledgeBaseType = ref<string>('');

// Search params
const searchParams = reactive({
  title: '',
  type: undefined as string | undefined,
  tagIds: [] as string[],
});

// Data lists
const faqDataList = ref<FAQEntry[]>([]);
const faqLoading = ref(false);
const actionLoading = ref(false);
const checkedIds = ref<string[]>([]);
const batchDeleteDisabled = ref(true);

const jumpPage = ref(1);

function getCurrentKnowledgeBaseId(): string {
  const routeId = route.query.id;
  if (typeof routeId === 'string' && routeId) {
    return routeId;
  }
  if (Array.isArray(routeId) && routeId.length > 0) {
    return String(routeId[0]);
  }
  if (kbInfo.value?.id) {
    return String(kbInfo.value.id);
  }
  return '';
}

const knowledgeBaseId = computed(() => getCurrentKnowledgeBaseId());

const documentFilter = computed(() =>
  searchParams.title ? `name.contains("${searchParams.title}")` : undefined
);

const {
  loading: documentLoading,
  data: dataList,
  page,
  pageSize,
  pageCount: totalPages,
  total,
  reload: reloadDocuments,
} = useMindcorePagination(
  (currentPage, currentPageSize) => {
    if (knowledgeBaseType.value === 'faq') {
      return ListKnowledge(knowledgeBaseId.value, {
        page: 1,
        page_size: 1,
        filter: 'id=-1',
      });
    }
    return ListKnowledge(knowledgeBaseId.value, {
      page: currentPage,
      page_size: currentPageSize,
      filter: documentFilter.value,
    });
  },
  {
    initialPageSize: 10,
    immediate: false,
    data: (res) => {
      if (knowledgeBaseType.value === 'faq') {
        return [];
      }
      return (res.items || []).map((item: any) => ({
        ...item,
        title: item.name,
        filePath: item.source_uri,
        fileType: item.mime_type,
        status: item.status,
      })) as KnowledgeItem[];
    },
    total: (res) => (knowledgeBaseType.value === 'faq' ? 0 : Number(res.total || 0)),
    watchingStates: [knowledgeBaseId, documentFilter, () => knowledgeBaseType.value],
  }
);

const {
  loading: kbInfoLoading,
  data: kbInfoData,
  send: fetchKnowledgeBaseInfo,
} = useMindcoreRequest(
  () => GetKnowledgeBase(knowledgeBaseId.value),
  { immediate: false }
);

watch(kbInfoData, (res) => {
  if (!res) return;
  kbInfo.value = res;
  knowledgeBaseType.value = res.type || 'Document';
});

watch(page, (value) => {
  jumpPage.value = value;
});

const loading = computed(
  () => documentLoading.value || kbInfoLoading.value || faqLoading.value || actionLoading.value
);

// File upload
const fileInputRef = ref<HTMLInputElement | null>(null);

// Knowledge form
const showModal = ref(false);
const formBtnLoading = ref(false);
const formParams = ref<KnowledgeItem>(cloneDeep(defaultState));

// FAQ form
const showFAQModal = ref(false);
const faqFormParams = ref<FAQEntry>(cloneDeep(defaultFAQState));

// Import modal
const showImportModal = ref(false);
const importPath = ref('/Users/anqiang/Desktop/doc-parser-tools/output');
const importLoading = ref(false);

// Tags
const knowledgeBaseIdGetter = () => route.query.id as string;
const {
  tagList,
  tagMap,
  tagColorOptions,
  showTagColorPicker,
  showAddTagInput,
  newTagName,
  loadTagList,
  startAddTag,
  handleCreateTag: createTag,
  handleDeleteTag: deleteTag,
  handleTagChange,
  handleClearItemTag: clearItemTag,
} = useKnowledgeTags(knowledgeBaseIdGetter);

// Load data
const loadData = async () => {
  const id = knowledgeBaseId.value;
  if (!id) return;

  if (!knowledgeBaseType.value) {
    try {
      await fetchKnowledgeBaseInfo();
    } catch (e) {
      console.error('Failed to get knowledge base info', e);
      knowledgeBaseType.value = 'Document';
    }
  }

  if (knowledgeBaseType.value === 'faq') {
    faqLoading.value = true;
    try {
      await loadFAQData();
    } finally {
      faqLoading.value = false;
    }
    return;
  }

  await loadTagList();
  reloadDocuments();
};

const loadFAQData = async () => {
  // FAQ API 暂未接入 MindCore 后端
  faqDataList.value = [];
};

// Navigation
function handleBack() {
  // 如果有历史记录，返回上一页；否则跳转到资源列表页
  if (window.history.length > 1) {
    router.back();
  } else {
    router.push('/mindcore/library');
  }
}

function handleClick(item: KnowledgeItem) {
  router.push({
    path: '/mindcore/library/knowledge/detail',
    query: { id: item.id },
  });
}

function handleKnowledgeGraph() {
  router.push({
    path: '/mindcore/library/knowledgegraph',
    query: { id: route.query.id },
  });
}

// Parse
async function handleParse() {
  toast.error('解析任务功能暂未开放');
}

// Table operations
function reloadTable() {
  page.value = 1;
  loadData();
}

function handlePageChange(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value) return;
  page.value = nextPage;
  if (knowledgeBaseType.value === 'faq') {
    loadFAQData();
  }
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
  page.value = 1;
  if (knowledgeBaseType.value === 'faq') {
    loadFAQData();
  }
}

function handleJumpPage() {
  const page = Math.max(1, Math.min(jumpPage.value || 1, totalPages.value));
  handlePageChange(page);
}

function handleCheck(checked: boolean, id: string) {
  if (checked) {
    checkedIds.value.push(id);
  } else {
    checkedIds.value = checkedIds.value.filter((item) => item !== id);
  }
  batchDeleteDisabled.value = checkedIds.value.length === 0;
}

// Knowledge operations
function handleAdd() {
  formParams.value = cloneDeep(defaultState);
  const knowledgeBaseId = getCurrentKnowledgeBaseId();
  if (knowledgeBaseId) {
    formParams.value.knowledgeBaseId = knowledgeBaseId;
  }
  showModal.value = true;
}

function handleEdit(record: KnowledgeItem) {
  formParams.value = cloneDeep(record);
  showModal.value = true;
}

async function handleDelete(record: KnowledgeItem) {
  const result = await confirm.show({
    title: '提示',
    content: '您确定要删除此数据吗？',
    confirmText: '确定',
    cancelText: '取消',
  });
  if (result) {
    actionLoading.value = true;
    const kbId = getCurrentKnowledgeBaseId();
    DeleteKnowledge(kbId, record.id)
      .then(() => {
        toast.success('删除成功');
        reloadTable();
      })
      .finally(() => {
        actionLoading.value = false;
      });
  }
}

async function handleBatchDelete() {
  const result = await confirm.show({
    title: '提示',
    content: '您确定要删除选中数据吗？',
    confirmText: '确定',
    cancelText: '取消',
  });
  if (result) {
    if (!checkedIds.value.length) {
      toast.error('请选择要删除的数据');
      return;
    }
    actionLoading.value = true;
    const kbId = getCurrentKnowledgeBaseId();
    Promise.all(checkedIds.value.map((id) => DeleteKnowledge(kbId, id)))
      .then(() => {
        toast.success('删除成功');
        checkedIds.value = [];
        batchDeleteDisabled.value = true;
        reloadTable();
      })
      .finally(() => {
        actionLoading.value = false;
      });
  }
}

function confirmForm(data: KnowledgeItem) {
  formBtnLoading.value = true;
  const kbId = getCurrentKnowledgeBaseId();
  if (data.id) {
    UpdateKnowledge(kbId, data.id, {
      name: data.title,
    })
      .then(() => {
        toast.success('操作成功');
        showModal.value = false;
        reloadTable();
      })
      .finally(() => {
        formBtnLoading.value = false;
      });
  } else {
    CreateKnowledge(kbId, {
      name: data.title,
    })
      .then(() => {
        toast.success('操作成功');
        showModal.value = false;
        reloadTable();
      })
      .finally(() => {
        formBtnLoading.value = false;
      });
  }
}

// File upload
function handleUploadFile() {
  if (!route.query.id) {
    toast.error('缺少知识库ID，无法上传文件');
    return;
  }
  if (fileInputRef.value) {
    fileInputRef.value.click();
  }
}

function handleFileChange(e: Event) {
  const target = e.target as HTMLInputElement;
  if (!target.files || target.files.length === 0) {
    return;
  }
  const file = target.files[0];
  const id = getCurrentKnowledgeBaseId();
  if (!id) {
    toast.error('缺少知识库ID，无法上传文件');
    target.value = '';
    return;
  }
  actionLoading.value = true;
  CreateKnowledgeFromFile(id, file)
    .then(() => {
      toast.success('文件上传成功，正在解析');
      reloadTable();
    })
    .finally(() => {
      actionLoading.value = false;
      target.value = '';
    });
}

// FAQ operations
function handleAddFAQ() {
  faqFormParams.value = cloneDeep(defaultFAQState);
  faqFormParams.value.knowledgeBaseId = getCurrentKnowledgeBaseId();
  faqFormParams.value.answers = [''];
  showFAQModal.value = true;
}

function handleEditFAQ(row: FAQEntry) {
  faqFormParams.value = cloneDeep(row);
  if (!faqFormParams.value.answers || faqFormParams.value.answers.length === 0) {
    faqFormParams.value.answers = [''];
  }
  showFAQModal.value = true;
}

async function handleDeleteFAQ(_row: FAQEntry) {
  const result = await confirm.show({
    title: '提示',
    content: '您确定要删除此FAQ条目吗？',
    confirmText: '确定',
    cancelText: '取消',
  });
  if (result) {
    toast.error('FAQ 功能暂未开放');
  }
}

async function handleBatchDeleteFAQ() {
  const result = await confirm.show({
    title: '提示',
    content: '您确定要删除选中FAQ条目吗？',
    confirmText: '确定',
    cancelText: '取消',
  });
  if (result) {
    toast.error('FAQ 功能暂未开放');
  }
}

function handleFAQCheck(rowKeys: string[]) {
  checkedIds.value = rowKeys;
  batchDeleteDisabled.value = checkedIds.value.length === 0;
}

function confirmFAQForm(_data: FAQEntry) {
  toast.error('FAQ 功能暂未开放');
  showFAQModal.value = false;
}

// Tag operations
function handleSelectTag(tagID: string) {
  searchParams.tagIds = tagID ? [tagID] : [];
  reloadTable();
}

function handleSelectAllTags() {
  searchParams.tagIds = [];
  reloadTable();
}

function handleCreateTag(color: string) {
  createTag(color, reloadTable);
}

function handleDeleteTag(tag: any) {
  deleteTag(tag, reloadTable);
}

function handleClearItemTag(item: KnowledgeItem) {
  clearItemTag(item, reloadTable);
}

function handleTagDropdownSelect(key: string, item: KnowledgeItem) {
  if (key === 'create_new_tag') {
    startAddTag();
    return;
  }
  handleTagChange(key, item, reloadTable);
}

// Import
async function handleImportPreParsed(_path: string) {
  toast.error('预解析导入功能暂未开放');
}

onMounted(() => {
  loadData();
});
</script>

<style lang="less" scoped></style>
