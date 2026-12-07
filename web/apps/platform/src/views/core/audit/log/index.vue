<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div class="flex shrink-0 flex-wrap items-center gap-2">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="searchForm.keyword"
          placeholder="搜索摘要、对象、IP 或链路 ID"
          class="h-8 w-60 pl-8 text-sm"
          @keyup.enter="reloadTable"
        />
      </div>

      <Select v-model="searchForm.userId">
        <SelectTrigger id="audit-operator" class="h-8 w-32 text-sm">
          <SelectValue placeholder="全部操作人" />
        </SelectTrigger>
        <SelectContent>
          <SelectGroup>
            <SelectItem value="all">全部操作人</SelectItem>
            <SelectItem v-for="option in operatorOptions" :key="option.id" :value="option.id">
              {{ option.label }}
            </SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>

      <Select v-model="searchForm.resourceType">
        <SelectTrigger class="h-8 w-32 text-sm">
          <SelectValue placeholder="全部资源" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部资源</SelectItem>
          <SelectGroup v-for="group in resourceTypeGroups" :key="group.label">
            <SelectLabel class="px-2 py-1 text-[11px] font-medium text-muted-foreground">
              {{ group.label }}
            </SelectLabel>
            <SelectItem v-for="item in group.items" :key="item.value" :value="item.value">
              {{ item.label }}
            </SelectItem>
          </SelectGroup>
        </SelectContent>
      </Select>

      <Select v-model="searchForm.operationType">
        <SelectTrigger class="h-8 w-28 text-sm">
          <SelectValue placeholder="全部操作" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部操作</SelectItem>
          <SelectItem v-for="item in operationTypeOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </SelectItem>
        </SelectContent>
      </Select>

      <Select v-model="searchForm.timeRange">
        <SelectTrigger class="h-8 w-28 text-sm">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem v-for="item in timeRangeOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </SelectItem>
        </SelectContent>
      </Select>

      <Button
        v-if="hasActiveFilters"
        variant="ghost"
        size="sm"
        class="h-8 gap-1 px-2 text-xs text-muted-foreground hover:text-foreground"
        @click="resetFilters"
      >
        <X class="size-3.5" />
        重置
      </Button>

      <span class="ml-auto whitespace-nowrap text-xs tabular-nums text-muted-foreground">
        共 {{ total }} 条
      </span>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <DataTable
        :columns="tableColumns"
        :data="dataList"
        :loading="loading"
        :page-count="pageCount || 1"
        :page-index="page - 1"
        :page-size="pageSize"
        @update:page-index="handlePageChange"
        @update:page-size="handlePageSizeChange"
      />
    </div>

    <Dialog v-model:open="detailOpen">
      <DialogContent class="flex max-h-[85vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-2xl">
        <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12 text-left">
          <DialogTitle class="flex items-center gap-2 text-base font-semibold">
            <span
              v-if="detailRecord"
              :class="`inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 text-[11px] font-medium leading-none ${getOperationTagClass(detailRecord.operationType)}`"
            >
              {{ getOperationLabel(detailRecord.operationType) }}
            </span>
            <span class="break-all text-sm font-medium text-foreground">
              {{ detailRecord?.summary || detailRecord?.eventType || '审计事件详情' }}
            </span>
          </DialogTitle>
          <DialogDescription class="mt-1.5 flex flex-wrap items-center gap-x-4 gap-y-1 text-xs">
            <span v-if="detailRecord" class="inline-flex items-center gap-1.5">
              <span :class="`size-1.5 rounded-full ${getOutcomeDotClass(detailRecord.outcome)}`" />
              <span :class="getOutcomeTextClass(detailRecord.outcome)">
                {{ getOutcomeLabel(detailRecord.outcome) }}
              </span>
            </span>
            <span v-if="detailRecord?.eventType" class="font-mono text-muted-foreground">
              {{ detailRecord.eventType }}
            </span>
            <span v-if="detailRecord?.createdAt" class="font-mono tabular-nums text-muted-foreground">
              {{ detailRecord.createdAt }}
            </span>
          </DialogDescription>
        </DialogHeader>

        <div v-if="detailRecord" class="min-h-0 flex-1 space-y-5 overflow-y-auto px-6 py-5">
          <dl class="grid grid-cols-[88px_1fr] gap-x-4 gap-y-3 text-sm">
            <dt class="text-xs text-muted-foreground">操作人</dt>
            <dd class="font-medium text-foreground">
              {{ detailRecord.actorName || '系统' }}
            </dd>

            <dt class="text-xs text-muted-foreground">资源类型</dt>
            <dd class="text-xs text-foreground">
              {{ getResourceLabel(detailRecord.resourceType) }}
              <span class="ml-1 font-mono text-muted-foreground">({{ detailRecord.resourceType }})</span>
            </dd>

            <dt class="text-xs text-muted-foreground">来源 IP</dt>
            <dd class="font-mono text-xs tabular-nums text-foreground">
              {{ detailRecord.ip || '—' }}
            </dd>

            <dt class="text-xs text-muted-foreground">链路 ID</dt>
            <dd class="flex min-w-0 items-center gap-1.5">
              <span class="truncate font-mono text-xs text-foreground" :title="detailRecord.traceId">
                {{ detailRecord.traceId || '—' }}
              </span>
              <Button
                v-if="detailRecord.traceId"
                variant="ghost"
                size="icon"
                class="size-6 shrink-0 text-muted-foreground hover:text-foreground"
                aria-label="复制链路 ID"
                @click="handleCopyTraceId(detailRecord.traceId)"
              >
                <Copy class="size-3.5" />
              </Button>
            </dd>

            <dt class="text-xs text-muted-foreground">事件 ID</dt>
            <dd class="font-mono text-xs tabular-nums text-muted-foreground">
              {{ detailRecord.id || '—' }}
            </dd>

            <dt class="text-xs text-muted-foreground">User-Agent</dt>
            <dd class="break-all font-mono text-xs leading-relaxed text-muted-foreground">
              {{ detailRecord.userAgent || '—' }}
            </dd>
          </dl>

          <div v-if="detailRecord.targets.length > 0" class="space-y-2">
            <h3 class="text-xs font-medium text-muted-foreground">关联对象</h3>
            <div class="flex flex-wrap gap-1.5">
              <span
                v-for="target in detailRecord.targets"
                :key="`${target.type}:${target.id}`"
                class="inline-flex items-center gap-1.5 rounded-md border border-[var(--hairline)] bg-muted/40 px-2.5 py-1 text-xs text-foreground"
              >
                <span>{{ formatTargetLabel(target) }}</span>
                <span class="font-mono text-[11px] text-muted-foreground">#{{ target.id }}</span>
              </span>
            </div>
          </div>

          <div v-if="detailRecord.representation" class="space-y-1.5">
            <h3 class="text-xs font-medium text-muted-foreground">变更内容</h3>
            <pre class="max-h-72 overflow-auto rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 font-mono text-xs leading-relaxed text-foreground">{{ JSON.stringify(detailRecord.representation, null, 2) }}</pre>
          </div>

          <div class="space-y-1.5">
            <div class="flex items-center justify-between">
              <h3 class="text-xs font-medium text-muted-foreground">原始事件</h3>
              <span v-if="detailLoading" class="text-[11px] text-muted-foreground">同步详情中...</span>
            </div>
            <pre class="max-h-72 overflow-auto rounded-lg border border-[var(--hairline)] bg-muted/40 p-3 font-mono text-xs leading-relaxed text-foreground">{{ detailRawJson }}</pre>
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useClipboard, watchDebounced } from '@vueuse/core';
import { usePagination } from 'alova/client';
import { Copy, Search, X } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listAccounts } from '@cool/api/polaris/v1/account';
import { getLogList, normalizeAdminEvent, viewLog } from '@cool/api/polaris/v1/log';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Button } from '@cool/ui/components/ui/button';
import { DataTable } from '@cool/ui/components/ui/data-table';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  columns,
  createActionColumn,
  formatTargetLabel,
  getOperationLabel,
  getOperationTagClass,
  getOutcomeDotClass,
  getOutcomeLabel,
  getOutcomeTextClass,
  getResourceLabel,
  operationTypeOptions,
  resourceTypeGroups,
  State,
} from './model';

const { copy } = useClipboard();
const accountDirectory = ref<Map<string, Account>>(new Map());

function getDisplayName(account?: { real_name?: string; name?: string; username?: string }) {
  return account?.real_name || account?.name || account?.username || '未知成员';
}

function resolveActorName(record: State) {
  if (record.actorId && (!record.actorName || record.actorName === `账号#${record.actorId}` || record.actorName === record.actorId)) {
    const account = accountDirectory.value.get(record.actorId);
    if (account) {
      record.actorName = getDisplayName(account);
    }
  }
  return record;
}

onMounted(async () => {
  try {
    const res = await listAccounts({ page: 1, page_size: 200, order_by: 'id' });
    accountDirectory.value = new Map((res.items || []).map((item) => [String(item.id), item] as const));
  } catch {
    accountDirectory.value = new Map();
  }
});

const operatorOptions = computed(() =>
  Array.from(accountDirectory.value.values(), (account) => {
    const name = getDisplayName(account);
    const label = name === account.username ? name : `${name}（${account.username}）`;
    return { id: String(account.id), label };
  })
);

const timeRangeOptions = [
  { value: 'all', label: '全部时间', ms: 0 },
  { value: '24h', label: '近 24 小时', ms: 24 * 60 * 60 * 1000 },
  { value: '7d', label: '近 7 天', ms: 7 * 24 * 60 * 60 * 1000 },
  { value: '30d', label: '近 30 天', ms: 30 * 24 * 60 * 60 * 1000 },
] as const;

const searchForm = reactive({
  keyword: '',
  userId: 'all',
  resourceType: 'all',
  operationType: 'all',
  timeRange: 'all',
});

const hasActiveFilters = computed(
  () =>
    searchForm.keyword.trim() !== '' ||
    searchForm.userId !== 'all' ||
    searchForm.resourceType !== 'all' ||
    searchForm.operationType !== 'all' ||
    searchForm.timeRange !== 'all'
);

const currentParams = ref<Record<string, unknown>>({});

const {
  loading,
  data: logItems,
  page,
  pageSize,
  pageCount,
  total,
  reload,
} = usePagination(
  (currentPage, currentPageSize) =>
    getLogList({
      page: currentPage,
      pageSize: currentPageSize,
      ...currentParams.value,
    }),
  {
    data: (res) => res.items || [],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentParams],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const dataList = computed(() =>
  logItems.value.map((item) => resolveActorName(Object.assign(new State(), normalizeAdminEvent(item))))
);

const tableColumns = computed(() => [...columns, createActionColumn(handleView)]);

const detailOpen = ref(false);
const detailLoading = ref(false);
const detailRecord = ref<State | null>(null);

const detailRawJson = computed(() => {
  if (!detailRecord.value) return '{}';
  return JSON.stringify(detailRecord.value.raw || detailRecord.value, null, 2);
});

async function handleView(record: State) {
  detailRecord.value = record;
  detailOpen.value = true;
  if (!record.id) return;

  detailLoading.value = true;
  try {
    const res = await viewLog({ id: record.id });
    const rawDetail = res?.detail;
    if (rawDetail && detailRecord.value?.id === record.id) {
      detailRecord.value = resolveActorName(Object.assign(new State(), normalizeAdminEvent(rawDetail)));
    }
  } catch {
    // 保留列表行数据继续展示
  } finally {
    detailLoading.value = false;
  }
}

async function handleCopyTraceId(traceId: string) {
  await copy(traceId);
  toast.success('已复制链路 ID');
}

function buildStartTimeNs(rangeKey: string): string | undefined {
  if (rangeKey === 'all') return undefined;
  const option = timeRangeOptions.find((item) => item.value === rangeKey);
  if (!option || option.ms <= 0) return undefined;
  return (BigInt(Date.now() - option.ms) * 1_000_000n).toString();
}

function buildParams() {
  return {
    keyword: searchForm.keyword.trim() || undefined,
    userId: searchForm.userId === 'all' ? undefined : searchForm.userId,
    resourceType: searchForm.resourceType === 'all' ? undefined : searchForm.resourceType,
    operationType: searchForm.operationType === 'all' ? undefined : searchForm.operationType,
    startTime: buildStartTimeNs(searchForm.timeRange),
  };
}

function reloadTable() {
  const nextParams = buildParams();
  if (JSON.stringify(currentParams.value) === JSON.stringify(nextParams)) {
    reload();
    return;
  }
  page.value = 1;
  currentParams.value = nextParams;
}

function resetFilters() {
  searchForm.keyword = '';
  searchForm.userId = 'all';
  searchForm.resourceType = 'all';
  searchForm.operationType = 'all';
  searchForm.timeRange = 'all';
}

watchDebounced(
  () => searchForm.keyword,
  () => reloadTable(),
  { debounce: 300 }
);

watch(
  () => [
    searchForm.userId,
    searchForm.resourceType,
    searchForm.operationType,
    searchForm.timeRange,
  ],
  () => reloadTable()
);

function handlePageChange(nextPage: number) {
  page.value = nextPage + 1;
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
  page.value = 1;
}
</script>
