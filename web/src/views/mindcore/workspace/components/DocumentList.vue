<template>
  <div class="flex-1 flex flex-col min-w-0 h-full bg-slate-50 dark:bg-slate-900">
    <!-- 工具栏 -->
    <header
      class="h-20 flex items-center justify-between px-8 py-4 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700"
    >
      <div class="flex items-center gap-4">
        <div class="relative w-72">
          <Search class="absolute left-4 top-1/2 -translate-y-1/2 w-5 h-5 text-slate-400" />
          <Input
            v-model="searchValue"
            placeholder="搜索文档..."
            class="pl-11 h-11 bg-slate-50 dark:bg-slate-700 border-0 rounded-xl text-slate-700 dark:text-slate-200 placeholder:text-slate-400 focus-visible:ring-2 focus-visible:ring-blue-500"
          />
        </div>
      </div>

      <div class="flex items-center gap-3" v-if="!isBatchMode">
        <Button
          variant="ghost"
          class="h-9 px-4 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
          :class="{
            'bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400': showAdvancedFilter,
          }"
          @click="showAdvancedFilter = !showAdvancedFilter"
        >
          <Filter class="w-4 h-4 mr-2" />
          高级筛选
        </Button>
        <Button
          variant="ghost"
          class="h-9 px-4 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
          @click="toggleBatchMode"
        >
          <ListChecks class="w-4 h-4 mr-2" />
          批量管理
        </Button>
      </div>
      <div v-else class="flex items-center gap-3">
        <div class="flex items-center gap-2 px-3 py-1.5 bg-slate-100 dark:bg-slate-700 rounded-lg">
          <Checkbox
            :checked="isAllSelected"
            :indeterminate="isIndeterminate"
            @update:checked="handleSelectAll"
            class="data-[state=checked]:bg-blue-600 data-[state=checked]:border-blue-600"
          />
          <span class="text-sm text-slate-600 dark:text-slate-300">全选</span>
        </div>
        <div class="px-3 py-1.5 bg-blue-50 dark:bg-blue-900/30 rounded-lg">
          <span class="text-sm text-blue-600 dark:text-blue-400">
            已选择 <span class="font-bold">{{ selectedIds.size }}</span> 项
          </span>
        </div>
        <Button
          variant="ghost"
          class="h-9 px-4 rounded-lg text-red-600 hover:bg-red-50 dark:hover:bg-red-900/20"
          @click="handleDelete"
        >
          <Trash2 class="w-4 h-4 mr-2" />
          删除
        </Button>
        <Button
          variant="ghost"
          class="h-9 px-4 rounded-lg text-slate-600 dark:text-slate-300 hover:bg-slate-100 dark:hover:bg-slate-700"
          @click="toggleBatchMode"
        >
          取消
        </Button>
      </div>
    </header>

    <!-- 筛选栏 -->
    <Transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0 -translate-y-2"
      enter-to-class="opacity-100 translate-y-0"
      leave-active-class="transition-all duration-150 ease-in"
      leave-from-class="opacity-100 translate-y-0"
      leave-to-class="opacity-0 -translate-y-2"
    >
      <div
        v-if="showAdvancedFilter"
        class="px-8 py-4 bg-white dark:bg-slate-800 border-b border-slate-200 dark:border-slate-700 flex items-center gap-4"
      >
        <Select v-model="filterRecordType">
          <SelectTrigger class="w-36 h-9 rounded-lg bg-slate-50 dark:bg-slate-700 border-0">
            <SelectValue placeholder="文档类型" />
          </SelectTrigger>
          <SelectContent class="rounded-xl">
            <SelectItem v-for="opt in recordTypeOptions" :key="opt.value" :value="opt.value">
              {{ opt.label }}
            </SelectItem>
          </SelectContent>
        </Select>
        <Popover>
          <PopoverTrigger as-child>
            <Button
              variant="outline"
              size="sm"
              class="w-60 h-9 justify-start font-normal rounded-lg bg-slate-50 dark:bg-slate-700 border-0"
            >
              <Calendar class="mr-2 h-4 w-4 text-slate-400" />
              <span class="text-slate-600 dark:text-slate-300">
                {{ dateRangeText }}
              </span>
            </Button>
          </PopoverTrigger>
          <PopoverContent class="w-auto p-0 rounded-xl" align="start">
            <RangeCalendar v-model="dateRange" class="rounded-xl" />
          </PopoverContent>
        </Popover>
        <Button
          variant="ghost"
          size="sm"
          class="ml-auto h-9 px-3 rounded-lg text-slate-500 hover:text-slate-700 dark:hover:text-slate-300"
          @click="clearFilters"
        >
          <X class="w-4 h-4 mr-2" />
          清空筛选
        </Button>
      </div>
    </Transition>

    <!-- 内容区域 -->
    <div class="flex-1 overflow-y-auto p-8">
      <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-6">
        <article
          v-for="item in documents"
          :key="item.id"
          class="group bg-white dark:bg-slate-800 rounded-2xl overflow-hidden border border-slate-200 dark:border-slate-700 cursor-pointer transition-all duration-200 hover:shadow-lg hover:shadow-slate-200/50 dark:hover:shadow-slate-900/50 hover:-translate-y-1 hover:border-slate-300 dark:hover:border-slate-600"
          @click="handleCardClick(item.id)"
          tabindex="0"
          @keydown.enter="handleCardClick(item.id)"
        >
          <!-- 预览区域 -->
          <div
            class="aspect-[16/10] bg-gradient-to-br from-slate-50 to-slate-100 dark:from-slate-700/50 dark:to-slate-800/50 p-5 relative overflow-hidden"
          >
            <div
              class="text-sm text-slate-500 dark:text-slate-400 leading-relaxed line-clamp-4 select-none"
            >
              {{ item.preview }}
            </div>
            <!-- 渐变遮罩 -->
            <div
              class="absolute inset-x-0 bottom-0 h-16 bg-gradient-to-t from-white dark:from-slate-800 to-transparent"
            ></div>
          </div>

          <!-- 内容 -->
          <div class="p-5">
            <h3
              class="font-semibold text-slate-800 dark:text-white mb-3 line-clamp-2 min-h-[2.75rem] group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors"
            >
              {{ item.title }}
            </h3>

            <!-- 底部信息 -->
            <div class="flex items-center justify-between text-slate-400 text-sm">
              <div class="flex items-center gap-1.5">
                <Clock class="w-4 h-4" />
                <span>{{ item.date }}</span>
              </div>
              <Checkbox
                v-if="isBatchMode"
                :checked="selectedIds.has(item.id)"
                @click.stop
                @update:checked="(val) => handleSelection(item.id, val)"
                class="data-[state=checked]:bg-blue-600 data-[state=checked]:border-blue-600"
              />
            </div>
          </div>
        </article>
      </div>
    </div>

    <!-- 分页底部 -->
    <footer
      class="py-4 px-8 flex justify-between items-center bg-white dark:bg-slate-800 border-t border-slate-200 dark:border-slate-700"
    >
      <div class="text-sm text-slate-500 dark:text-slate-400">
        共
        <span class="font-medium text-slate-700 dark:text-slate-300">{{ documents.length }}</span>
        篇文档
      </div>
      <Pagination
        v-slot="{ page }"
        :items-per-page="12"
        :total="documents.length"
        :sibling-count="1"
        show-edges
        :default-page="1"
      >
        <PaginationContent v-model="currentPage" class="gap-1">
          <PaginationFirst class="h-9 w-9 rounded-lg" />
          <PaginationPrevious class="h-9 w-9 rounded-lg" />
          <PaginationItem v-for="item in paginationItems" :key="item" :value="item" as-child>
            <Button
              variant="ghost"
              class="h-9 w-9 rounded-lg"
              :class="
                page === item
                  ? 'bg-blue-600 text-white hover:bg-blue-700'
                  : 'hover:bg-slate-100 dark:hover:bg-slate-700'
              "
            >
              {{ item }}
            </Button>
          </PaginationItem>
          <PaginationNext class="h-9 w-9 rounded-lg" />
          <PaginationLast class="h-9 w-9 rounded-lg" />
        </PaginationContent>
      </Pagination>
    </footer>
  </div>
</template>

<script setup lang="ts">
import {
  Calendar,
  Clock,
  Filter,
  ListChecks,
  Search,
  Trash2,
  X,
} from 'lucide-vue-next';

import { ref, computed } from 'vue';
import { useRouter } from 'vue-router';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Checkbox } from '@/components/ui/checkbox';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Pagination,
  PaginationContent,
  PaginationFirst,
  PaginationItem,
  PaginationLast,
  PaginationNext,
  PaginationPrevious,
} from '@/components/ui/pagination';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { RangeCalendar } from '@/components/ui/range-calendar';
import { documents as mockDocuments } from '../mock';

const router = useRouter();
const showAdvancedFilter = ref(false);
const currentPage = ref(1);
const searchValue = ref('');

// 批量管理相关
const isBatchMode = ref(false);
const selectedIds = ref(new Set<number>());

const isAllSelected = computed(() => {
  return documents.value.length > 0 && selectedIds.value.size === documents.value.length;
});

const isIndeterminate = computed(() => {
  return selectedIds.value.size > 0 && selectedIds.value.size < documents.value.length;
});

const paginationItems = computed(() => {
  return [1];
});

const toggleBatchMode = () => {
  isBatchMode.value = !isBatchMode.value;
  if (!isBatchMode.value) {
    selectedIds.value.clear();
  }
};

const handleSelectAll = (checked: boolean) => {
  if (checked) {
    documents.value.forEach((doc) => selectedIds.value.add(doc.id));
  } else {
    selectedIds.value.clear();
  }
};

const handleSelection = (id: number, checked: boolean) => {
  if (checked) {
    selectedIds.value.add(id);
  } else {
    selectedIds.value.delete(id);
  }
};

const handleDelete = () => {
  if (selectedIds.value.size === 0) return;
  documents.value = documents.value.filter((doc) => !selectedIds.value.has(doc.id));
  selectedIds.value.clear();
  if (documents.value.length === 0) {
    isBatchMode.value = false;
  }
};

// 筛选相关
const filterRecordType = ref('all');
const dateRange = ref<{ start: Date; end: Date } | undefined>(undefined);

const dateRangeText = computed(() => {
  if (!dateRange.value) return '选择日期范围';
  const start = formatDate(dateRange.value.start);
  const end = formatDate(dateRange.value.end);
  return `${start} - ${end}`;
});

const recordTypeOptions = [
  { label: '全部记录', value: 'all' },
  { label: '文档', value: 'document' },
  { label: '图片', value: 'image' },
  { label: '视频', value: 'video' },
  { label: '音频', value: 'audio' },
];

const formatDate = (date: Date) => {
  return new Intl.DateTimeFormat('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  }).format(date);
};

const clearFilters = () => {
  filterRecordType.value = 'all';
  dateRange.value = undefined;
};

const handleCardClick = (id: number) => {
  if (isBatchMode.value) {
    const checked = !selectedIds.value.has(id);
    handleSelection(id, checked);
  } else {
    router.push({ name: 'DocumentDetail', query: { id } });
  }
};

const documents = ref(mockDocuments);
</script>

<style scoped>
  /* 预览文本的多行截断样式 */
  .line-clamp-4 {
    display: -webkit-box;
    -webkit-line-clamp: 4;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .line-clamp-2 {
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  /* 文章卡片焦点状态 */
  article:focus-visible {
    outline: 2px solid var(--primary);
    outline-offset: 2px;
  }
</style>
