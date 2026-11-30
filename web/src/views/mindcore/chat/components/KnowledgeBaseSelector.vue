<template>
  <Dialog v-model:open="showModal">
    <DialogContent class="max-w-4xl max-h-[85vh] flex flex-col p-0 gap-0">
      <!-- 标题栏 -->
      <DialogHeader class="px-6 py-5 border-b border-border/50 shrink-0">
        <DialogTitle class="text-lg font-semibold">选择知识库</DialogTitle>
      </DialogHeader>

      <div class="flex flex-col flex-1 overflow-hidden min-h-0">
        <!-- 搜索区域 -->
        <div
          class="flex items-center gap-3 px-6 py-4 border-b border-border/30 bg-muted/30 shrink-0"
        >
          <div class="flex-1 relative">
            <Search
              class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground pointer-events-none"
            />
            <Input
              v-model="searchParams.name"
              placeholder="搜索知识库..."
              class="pl-9 h-10 bg-background"
              @keydown.enter="handleSearch"
            />
          </div>

          <Select v-model="searchParams.type" @update:model-value="handleSearch">
            <SelectTrigger class="w-40 h-10 bg-background">
              <SelectValue placeholder="全部类型" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="undefined">全部类型</SelectItem>
              <SelectItem value="document">普通知识库</SelectItem>
              <SelectItem value="faq">QA知识库</SelectItem>
            </SelectContent>
          </Select>

          <Button class="h-10 px-5" @click="handleSearch">
            <Search class="h-4 w-4 mr-1.5" />
            搜索
          </Button>
        </div>

        <!-- 列表区域 -->
        <div class="flex-1 overflow-y-auto min-h-0 px-6 py-5 relative">
          <!-- 加载状态 -->
          <div
            v-if="loading"
            class="absolute inset-0 z-10 flex items-center justify-center bg-background/80 backdrop-blur-sm"
          >
            <div class="flex flex-col items-center gap-3">
              <Spinner class="h-8 w-8 text-primary" />
              <span class="text-sm text-muted-foreground">加载中...</span>
            </div>
          </div>

          <!-- 数据列表 -->
          <div
            v-else-if="dataList.length > 0"
            class="grid grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4"
          >
            <div
              v-for="item in dataList"
              :key="item.id"
              class="group relative bg-card border border-border rounded-xl p-4 cursor-pointer transition-all duration-200 hover:shadow-lg hover:shadow-primary/5 hover:border-primary/30 h-full flex flex-col"
              :class="{
                'border-primary ring-2 ring-primary/20 bg-primary/5': checkedRowKeys.includes(
                  item.id
                ),
              }"
              @click="toggleSelection(item)"
            >
              <!-- 选中标记 -->
              <div
                class="absolute top-3 right-3 z-10 transition-all duration-200"
                :class="
                  checkedRowKeys.includes(item.id) ? 'opacity-100 scale-100' : 'opacity-0 scale-75'
                "
              >
                <div class="h-5 w-5 rounded-full bg-primary flex items-center justify-center">
                  <Check class="h-3 w-3 text-primary-foreground" />
                </div>
              </div>

              <!-- 图标区域 -->
              <div class="flex items-start gap-3 mb-3">
                <div
                  class="shrink-0 h-10 w-10 rounded-lg bg-muted flex items-center justify-center transition-colors duration-200 group-hover:bg-primary/10"
                  :class="{ 'bg-primary/20': checkedRowKeys.includes(item.id) }"
                >
                  <File
                    v-if="item.type === 'document'"
                    class="h-5 w-5 text-muted-foreground group-hover:text-primary transition-colors"
                    :class="{ 'text-primary': checkedRowKeys.includes(item.id) }"
                  />
                  <MessageSquare
                    v-else-if="item.type === 'faq'"
                    class="h-5 w-5 text-muted-foreground group-hover:text-primary transition-colors"
                    :class="{ 'text-primary': checkedRowKeys.includes(item.id) }"
                  />
                  <BookOpen
                    v-else
                    class="h-5 w-5 text-muted-foreground group-hover:text-primary transition-colors"
                    :class="{ 'text-primary': checkedRowKeys.includes(item.id) }"
                  />
                </div>

                <div class="flex-1 min-w-0 pr-6">
                  <h3 class="font-medium text-sm leading-tight truncate mb-1" :title="item.name">
                    {{ item.name }}
                  </h3>
                  <Badge variant="secondary" class="text-[10px] h-5 px-2 font-normal">
                    {{ typeLabelMap[item.type] || item.type }}
                  </Badge>
                </div>
              </div>

              <!-- 描述 -->
              <p
                class="text-xs text-muted-foreground line-clamp-2 leading-relaxed flex-1"
                :title="item.description"
              >
                {{ item.description || '暂无描述' }}
              </p>

              <!-- 底部：时间 -->
              <div class="flex items-center gap-1.5 mt-3 pt-3 border-t border-border/50">
                <Calendar class="h-3 w-3 text-muted-foreground/60" />
                <span class="text-[11px] text-muted-foreground/60">
                  {{ item.createdAt }}
                </span>
              </div>
            </div>
          </div>

          <!-- 空状态 -->
          <div v-else class="h-full flex flex-col items-center justify-center py-16">
            <div class="h-16 w-16 rounded-2xl bg-muted flex items-center justify-center mb-4">
              <FolderOpen class="h-8 w-8 text-muted-foreground/50" />
            </div>
            <p class="text-sm font-medium text-foreground mb-1">暂无知识库</p>
            <p class="text-xs text-muted-foreground">尝试调整搜索条件或创建新的知识库</p>
          </div>
        </div>

        <!-- 分页区域 -->
        <div
          class="flex items-center justify-between py-2.5 px-6 border-t border-border/50 bg-muted/20 shrink-0 gap-4"
        >
          <span class="text-xs text-muted-foreground whitespace-nowrap shrink-0">
            共 <span class="font-medium text-foreground">{{ total }}</span> 条记录
          </span>
          <Pagination
            v-model:page="page"
            v-model:items-per-page="pageSize"
            :total="total"
            :items-per-page-options="pageSizes"
            show-jumper
            @update:page="handlePageChange"
            @update:items-per-page="handlePageChange"
          >
            <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
              <PaginationFirst class="h-8 px-2">
                <ChevronLeft class="h-4 w-4" />
                <span class="hidden sm:block text-xs">首页</span>
              </PaginationFirst>
              <PaginationPrevious class="h-8 px-2">
                <ChevronLeft class="h-4 w-4" />
                <span class="hidden sm:block text-xs">上一页</span>
              </PaginationPrevious>
              <div class="flex items-center gap-1 px-1">
                <template v-for="item in items" :key="item.value">
                  <PaginationItem v-if="item.type === 'page'" :value="item.value" as-child>
                    <Button
                      class="w-8 h-8 p-0 text-xs"
                      :variant="page === item.value ? 'default' : 'ghost'"
                    >
                      {{ item.value }}
                    </Button>
                  </PaginationItem>
                  <PaginationEllipsis
                    v-else
                    :key="item.type"
                    :index="item.index"
                    class="text-muted-foreground"
                  />
                </template>
              </div>
              <PaginationNext class="h-8 px-2">
                <span class="hidden sm:block text-xs">下一页</span>
                <ChevronRight class="h-4 w-4" />
              </PaginationNext>
              <PaginationLast class="h-8 px-2">
                <span class="hidden sm:block text-xs">末页</span>
                <ChevronRight class="h-4 w-4" />
              </PaginationLast>
            </PaginationContent>
          </Pagination>
        </div>

        <!-- 底部按钮 -->
        <div
          class="flex items-center justify-between pt-4 px-6 pb-5 border-t border-border/50 bg-background shrink-0"
        >
          <!-- 批量操作按钮 -->
          <div class="flex items-center gap-2">
            <Transition name="fade" mode="out-in">
              <div v-if="checkedRowKeys.length > 0" class="flex items-center gap-2">
                <Button variant="ghost" size="sm" class="h-8 text-xs" @click="selectAllCurrentPage">
                  <CheckCheck class="mr-1.5 h-3.5 w-3.5" />
                  全选当页
                </Button>
                <Button
                  variant="ghost"
                  size="sm"
                  class="h-8 text-xs text-destructive hover:text-destructive"
                  @click="clearSelection"
                >
                  <X class="mr-1.5 h-3.5 w-3.5" />
                  清空选择
                </Button>
              </div>
              <span v-else class="text-xs text-muted-foreground">点击卡片进行选择</span>
            </Transition>
          </div>

          <div class="flex items-center gap-3">
            <Button variant="outline" class="h-9 px-5" @click="closeModal"> 取消 </Button>
            <Button
              variant="default"
              class="h-9 px-6 min-w-[88px]"
              :disabled="checkedRowKeys.length === 0"
              @click="handleConfirm"
            >
              确定
              <span v-if="checkedRowKeys.length > 0" class="ml-1 opacity-80">
                ({{ checkedRowKeys.length }})
              </span>
            </Button>
          </div>
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, reactive, watch, computed } from 'vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationFirst,
  PaginationItem,
  PaginationLast,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import { Spinner } from '@/components/ui/spinner';
import {
  Search,
  Check,
  File,
  MessageSquare,
  BookOpen,
  CheckCheck,
  X,
  Calendar,
  FolderOpen,
  ChevronLeft,
  ChevronRight,
} from 'lucide-vue-next';
import { ListKnowledges as List } from '@/api/mindcore/v1/knowledge';
import { useMindcorePagination } from '@/views/mindcore/shared/composables';

// =====================
// 类型定义
// =====================

/** 知识库项接口 */
export interface KnowledgeBaseItem {
  id: number | string;
  name: string;
  description?: string;
  type: 'document' | 'faq' | string;
  createdAt?: string;
  [key: string]: unknown;
}

const props = defineProps<{
  modelValue?: boolean;
  defaultSelected?: KnowledgeBaseItem[];
}>();

const emit = defineEmits<{
  'update:modelValue': [value: boolean];
  confirm: [rows: KnowledgeBaseItem[]];
}>();

const showModal = ref(false);
const checkedRowKeys = ref<(number | string)[]>([]);
const checkedRows = ref<KnowledgeBaseItem[]>([]);

const searchParams = reactive({
  name: '',
  type: undefined as string | undefined,
});

const typeLabelMap: Record<string, string> = {
  document: '文档',
  faq: '问答',
};

const pageSizes = [10, 20, 50];

const listFilter = computed(() =>
  searchParams.name ? `name.contains("${searchParams.name}")` : undefined
);

const {
  loading,
  data: dataList,
  page,
  pageSize,
  total,
  reload,
} = useMindcorePagination(
  (currentPage, currentPageSize) =>
    List({
      page: currentPage,
      page_size: currentPageSize,
      filter: listFilter.value,
    }),
  {
    immediate: false,
    initialPageSize: 10,
    data: (res) =>
      (res.items || []).map((item: any) =>
        Object.assign({}, item, {
          type: item.format_type || 'document',
          createdAt: item.created_at,
        })
      ) as KnowledgeBaseItem[],
    watchingStates: [listFilter],
  }
);

watch(
  () => props.modelValue,
  (val) => {
    showModal.value = !!val;
    if (val) {
      initSelection();
      reload();
    }
  }
);

watch(showModal, (val) => {
  emit('update:modelValue', val);
});

const initSelection = () => {
  if (props.defaultSelected && props.defaultSelected.length > 0) {
    checkedRows.value = [...props.defaultSelected];
    checkedRowKeys.value = props.defaultSelected.map((item) => item.id);
  } else {
    checkedRows.value = [];
    checkedRowKeys.value = [];
  }
};

// 切换选中状态
const toggleSelection = (item: KnowledgeBaseItem) => {
  const itemId = item.id;
  if (checkedRowKeys.value.includes(itemId)) {
    checkedRowKeys.value = checkedRowKeys.value.filter((id) => id !== itemId);
    checkedRows.value = checkedRows.value.filter((row) => row.id !== itemId);
  } else {
    checkedRowKeys.value.push(itemId);
    checkedRows.value.push(item);
  }
};

// 全选当页
const selectAllCurrentPage = () => {
  dataList.value.forEach((item) => {
    if (!checkedRowKeys.value.includes(item.id)) {
      checkedRowKeys.value.push(item.id);
      checkedRows.value.push(item);
    }
  });
};

// 清空选择
const clearSelection = () => {
  checkedRowKeys.value = [];
  checkedRows.value = [];
};

const handleSearch = () => {
  page.value = 1;
  reload();
};

const handlePageChange = () => {
  reload();
};

const openModal = () => {
  showModal.value = true;
  initSelection();
  reload();
};

const closeModal = () => {
  showModal.value = false;
};

const handleConfirm = () => {
  emit('confirm', checkedRows.value);
  closeModal();
};

defineExpose({
  openModal,
});
</script>

<style scoped>
  .fade-enter-active,
  .fade-leave-active {
    transition: opacity 0.15s ease-out;
  }

  .fade-enter-from,
  .fade-leave-to {
    opacity: 0;
  }

  /* Line clamp utility for description */
  .line-clamp-2 {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
</style>
