<template>
  <div class="flex h-full min-h-0 flex-col gap-3">
    <div class="flex shrink-0 flex-wrap items-center gap-2">
      <div class="relative">
        <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="searchForm.username"
          placeholder="搜索账号/标识"
          class="h-8 w-48 pl-8 text-sm"
          @keyup.enter="reloadTable"
        />
      </div>

      <Select v-model="searchForm.eventType">
        <SelectTrigger class="h-8 w-44 text-sm">
          <SelectValue placeholder="全部事件类型" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部事件类型</SelectItem>
          <SelectItem v-for="item in userSecurityEventTypeOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </SelectItem>
        </SelectContent>
      </Select>

      <Input
        v-model="searchForm.loginIp"
        placeholder="筛选来源 IP"
        class="h-8 w-40 text-sm"
        @keyup.enter="reloadTable"
      />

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

      <span class="ml-auto text-xs tabular-nums text-muted-foreground">
        共 {{ total }} 条
      </span>
    </div>

    <div class="flex min-h-0 flex-1 flex-col overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
      <DataTable
        :columns="columns"
        :data="dataList"
        :loading="loading"
        :page-count="pageCount || 1"
        :page-index="page - 1"
        :page-size="pageSize"
        @update:page-index="handlePageChange"
        @update:page-size="handlePageSizeChange"
      />
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, reactive, ref, watch } from 'vue';
import { watchDebounced } from '@vueuse/core';
import { usePagination } from 'alova/client';
import { Search, X } from 'lucide-vue-next';
import { List, normalizeLoginLog } from '@cool/api/polaris/v1/login-log';
import { Button } from '@cool/ui/components/ui/button';
import { DataTable } from '@cool/ui/components/ui/data-table';
import { Input } from '@cool/ui/components/ui/input';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { columns, State, userSecurityEventTypeOptions } from './model';

const timeRangeOptions = [
  { value: '24h', label: '近 24 小时', ms: 24 * 60 * 60 * 1000 },
  { value: '7d', label: '近 7 天', ms: 7 * 24 * 60 * 60 * 1000 },
  { value: '30d', label: '近 30 天', ms: 30 * 24 * 60 * 60 * 1000 },
] as const;

const searchForm = reactive({
  username: '',
  eventType: 'all',
  loginIp: '',
  timeRange: '24h',
});

const hasActiveFilters = computed(
  () =>
    searchForm.username.trim() !== '' ||
    searchForm.eventType !== 'all' ||
    searchForm.loginIp.trim() !== '' ||
    searchForm.timeRange !== '24h'
);

const currentParams = ref<Record<string, unknown>>({});

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount,
  total,
  reload,
} = usePagination(
  (currentPage, currentPageSize) =>
    List({
      page: currentPage,
      pageSize: currentPageSize,
      ...currentParams.value,
    }),
  {
    data: (res) =>
      (res.items || []).map((item) => Object.assign(new State(), normalizeLoginLog(item))),
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentParams],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

function buildStartTimeNs(rangeKey: string): string | undefined {
  if (rangeKey === '24h') return undefined;
  const option = timeRangeOptions.find((item) => item.value === rangeKey);
  if (!option) return undefined;
  return (BigInt(Date.now() - option.ms) * 1_000_000n).toString();
}

function buildParams() {
  return {
    username: searchForm.username.trim() || undefined,
    eventType: searchForm.eventType === 'all' ? undefined : searchForm.eventType,
    loginIp: searchForm.loginIp.trim() || undefined,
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
  searchForm.username = '';
  searchForm.eventType = 'all';
  searchForm.loginIp = '';
  searchForm.timeRange = '24h';
}

watchDebounced(
  () => [searchForm.username, searchForm.loginIp],
  () => reloadTable(),
  { debounce: 300 }
);

watch(
  () => [searchForm.eventType, searchForm.timeRange],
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
