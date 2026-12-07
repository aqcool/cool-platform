<script lang="ts" setup>
import {
  Check,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Copy,
  Plus,
} from 'lucide-vue-next';

import { computed, onBeforeUnmount, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useClipboard, watchDebounced } from '@vueuse/core';
import { usePagination } from 'alova/client';
import { deleteAPIKey, listAPIKeys, type APIKey } from '@cool/api/polaris/v1/apikey';
import { Button } from '@cool/ui/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { State, newState } from './model';
import Edit from './edit.vue';

function normalizeAPIKey(item: APIKey): State {
  return newState({
    id: item.id,
    name: item.name,
    value: item.key,
    status: item.status,
    createdAt: item.created_at || '',
    updatedAt: item.updated_at || '',
  });
}

function maskAPIKey(value: string) {
  if (!value) return '-';
  if (value.length > 10) {
    return `${value.slice(0, 7)}••••${value.slice(-4)}`;
  }
  return value.length > 8 ? `${value.slice(0, 4)}••••${value.slice(-4)}` : value;
}

const props = withDefaults(
  defineProps<{
    keyword?: string;
  }>(),
  {
    keyword: '',
  }
);

const confirm = useConfirm();
const { copy } = useClipboard();
const editRef = ref<InstanceType<typeof Edit> | null>(null);
const currentFilter = ref<string | undefined>();
const copiedId = ref<string | number | null>(null);
let copiedTimer: ReturnType<typeof setTimeout> | null = null;

onBeforeUnmount(() => {
  if (copiedTimer) {
    clearTimeout(copiedTimer);
    copiedTimer = null;
  }
});

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount,
  total,
  reload,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listAPIKeys({
      page: currentPage,
      page_size: currentPageSize,
      filter: currentFilter.value,
    }),
  {
    data: (res) => (res.items || []).map(normalizeAPIKey),
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const hasKeyword = computed(() => props.keyword.trim().length > 0);
const totalPages = computed(() => Math.max(1, pageCount.value || 1));

async function handleCopy(record: State) {
  if (!record.value) return;
  await copy(record.value);
  copiedId.value = record.id;
  if (copiedTimer) clearTimeout(copiedTimer);
  copiedTimer = setTimeout(() => {
    if (copiedId.value === record.id) {
      copiedId.value = null;
    }
  }, 1200);
  toast.success('API Key 已复制到剪贴板');
}

async function handleDelete(record: State) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除 "${record.name}" 吗？此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  await deleteAPIKey(record.id);
  toast.success('删除成功');
  refresh();
}

function buildFilter() {
  const name = props.keyword.trim().replaceAll('"', '\\"');
  return name ? `name="${name}"` : undefined;
}

function reloadTable() {
  const nextFilter = buildFilter();
  if (currentFilter.value === nextFilter) {
    reload();
    return;
  }
  page.value = 1;
  currentFilter.value = nextFilter;
}

watchDebounced(
  () => props.keyword,
  () => reloadTable(),
  { debounce: 300 }
);

function addTable() {
  editRef.value?.openModal(newState(null));
}

function handleEdit(record: State) {
  editRef.value?.openModal(record);
}

function handlePageSizeChange(value: unknown) {
  pageSize.value = Number(value);
  page.value = 1;
}

function goToPage(targetPage: number) {
  const nextPage = Math.min(Math.max(targetPage, 1), totalPages.value);
  if (nextPage === page.value) return;
  page.value = nextPage;
}

defineExpose({
  openCreateModal: addTable,
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <!-- 纵向悬浮卡片列表（内部滚动） -->
    <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-4">
      <div v-if="loading && dataList.length === 0" class="flex flex-col gap-2.5">
        <Skeleton v-for="i in 4" :key="i" class="h-16 rounded-2xl" />
      </div>

      <div
        v-else-if="dataList.length === 0"
        class="rounded-2xl border border-[var(--hairline)] bg-surface py-14 text-center shadow-[var(--card-shadow)]"
      >
        <div class="text-sm font-medium text-foreground">
          {{ hasKeyword ? '没有匹配的密钥' : '暂无访问密钥' }}
        </div>
        <p class="mt-1 text-xs text-muted-foreground">
          {{ hasKeyword ? '换个关键词试试' : '点击右上角创建第一个服务端访问密钥' }}
        </p>
        <Button
          v-if="!hasKeyword"
          variant="outline"
          size="sm"
          class="mt-4 h-8 rounded-xl text-xs"
          @click="addTable"
        >
          <Plus class="mr-1.5 h-3.5 w-3.5" />
          创建密钥
        </Button>
      </div>

      <div v-else class="flex flex-col gap-2.5">
        <div
          v-for="record in dataList"
          :key="record.id"
          class="group grid grid-cols-1 items-center gap-3 rounded-2xl border border-[var(--hairline)] bg-surface px-5 py-3.5 shadow-[var(--card-shadow)] transition-all duration-150 hover:border-foreground/15 hover:shadow-md dark:hover:border-white/20 sm:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_auto_auto] sm:gap-5"
        >
          <!-- 名称 + 36×36 双色钥匙图标 -->
          <div class="flex min-w-0 items-center gap-3.5">
            <div
              class="flex h-9 w-9 shrink-0 items-center justify-center rounded-[11px] border border-zinc-900/10 bg-gradient-to-br from-zinc-900/10 to-zinc-900/[0.02] text-zinc-900 shadow-[inset_0_1px_0_rgba(255,255,255,0.85)] dark:border-white/15 dark:from-white/12 dark:to-white/5 dark:text-zinc-100 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]"
            >
              <svg class="h-5 w-5" viewBox="0 0 24 24" fill="none">
                <circle
                  cx="8.2"
                  cy="15.2"
                  r="4.8"
                  fill="currentColor"
                  fill-opacity="0.2"
                  stroke="currentColor"
                  stroke-width="1.65"
                />
                <circle cx="8.2" cy="15.2" r="1.4" fill="currentColor" />
                <path
                  d="M11.8 11.6L19.5 4M16.5 7l2.6 2.6M19 4.5l2 2"
                  stroke="currentColor"
                  stroke-width="1.7"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                />
              </svg>
            </div>
            <span class="truncate text-sm font-semibold tracking-[-0.01em] text-foreground">
              {{ record.name || '-' }}
            </span>
          </div>

          <!-- 掩码 API Key + 复制 -->
          <div class="flex items-center">
            <div
              class="-ml-2 inline-flex items-center gap-1.5 rounded-lg px-2 py-1 transition-colors group-hover:bg-canvas"
            >
              <code class="font-mono text-xs text-muted-foreground">
                {{ maskAPIKey(record.value) }}
              </code>
              <button
                v-if="record.value"
                type="button"
                title="复制完整密钥"
                class="inline-flex h-6 w-6 items-center justify-center rounded-md text-muted-foreground opacity-55 transition-all hover:bg-surface-hover hover:text-foreground group-hover:opacity-100"
                @click="handleCopy(record)"
              >
                <Check v-if="copiedId === record.id" class="h-3.5 w-3.5 text-emerald-500" />
                <Copy v-else class="h-3.5 w-3.5" />
              </button>
            </div>
          </div>

          <!-- 状态 -->
          <div class="flex items-center">
            <span
              class="inline-flex items-center gap-1.5 text-xs"
              :class="record.status === 1 ? 'text-foreground' : 'text-muted-foreground'"
            >
              <span
                class="h-1.5 w-1.5 rounded-full"
                :class="
                  record.status === 1
                    ? 'bg-emerald-500 ring-4 ring-emerald-500/15'
                    : 'bg-zinc-400/70'
                "
              />
              {{ record.status === 1 ? '启用' : '禁用' }}
            </span>
          </div>

          <!-- 操作 -->
          <div class="flex items-center justify-end gap-1 whitespace-nowrap">
            <button
              type="button"
              class="rounded-lg px-2.5 py-1 text-xs text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
              @click="handleEdit(record)"
            >
              编辑
            </button>
            <button
              type="button"
              class="rounded-lg px-2.5 py-1 text-xs text-destructive transition-colors hover:bg-destructive/10"
              @click="handleDelete(record)"
            >
              删除
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- 吸底标准分页组件 -->
    <div
      class="flex shrink-0 flex-wrap items-center justify-between gap-4 border-t border-[var(--hairline)] pt-3.5"
    >
      <div class="text-sm tabular-nums text-muted-foreground">共 {{ total }} 条</div>
      <div class="flex flex-wrap items-center gap-6 lg:gap-8">
        <div class="flex items-center gap-2">
          <p class="text-sm font-medium">每页行数</p>
          <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
            <SelectTrigger class="h-8 w-[70px]">
              <SelectValue :placeholder="String(pageSize)" />
            </SelectTrigger>
            <SelectContent side="top">
              <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="String(size)">
                {{ size }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="flex w-[100px] items-center justify-center text-sm font-medium tabular-nums">
          第 {{ page }} / {{ totalPages }} 页
        </div>
        <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            class="hidden h-8 w-8 lg:flex"
            :disabled="page <= 1"
            @click="goToPage(1)"
          >
            <ChevronsLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="h-8 w-8"
            :disabled="page <= 1"
            @click="goToPage(page - 1)"
          >
            <ChevronLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="h-8 w-8"
            :disabled="page >= totalPages"
            @click="goToPage(page + 1)"
          >
            <ChevronRight />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="hidden h-8 w-8 lg:flex"
            :disabled="page >= totalPages"
            @click="goToPage(totalPages)"
          >
            <ChevronsRight />
          </Button>
        </div>
      </div>
    </div>

    <Edit ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
