<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 主内容区域 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <!-- 搜索表单 -->
      <div class="shrink-0 flex flex-wrap items-end gap-4 pb-4">
        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">链路ID</Label>
          <Input v-model="searchForm.reqId" placeholder="请输入链路ID" class="w-50" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">操作人</Label>
          <ComplexAccountPicker
            v-model:value="searchForm.complexMemberId"
            placeholder="请选择操作人"
          />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">接口路径</Label>
          <Input v-model="searchForm.url" placeholder="请输入接口路径" class="w-50" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">关键词</Label>
          <Input v-model="searchForm.keyword" placeholder="请输入关键词" class="w-50" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">访问IP</Label>
          <Input v-model="searchForm.ip" placeholder="请输入IP地址" class="w-50" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">请求方式</Label>
          <Select v-model="searchForm.method">
            <SelectTrigger class="w-40">
              <SelectValue placeholder="请选择请求方式" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem v-for="item in httpMethodOptions" :key="item.value" :value="item.value">
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">请求耗时</Label>
          <Select v-model="searchForm.takeUpTime">
            <SelectTrigger class="w-40">
              <SelectValue placeholder="请选择请求耗时" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem
                v-for="item in httpHandlerTimeOptions"
                :key="item.value"
                :value="item.value"
              >
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">状态码</Label>
          <Select v-model="searchForm.errorCode">
            <SelectTrigger class="w-40">
              <SelectValue placeholder="请选择状态码" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem
                v-for="item in httpApiCodeOptions"
                :key="item.value"
                :value="item.value"
              >
                {{ item.label }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>

        <div class="flex gap-2">
          <Button type="button" size="sm" @click="handleSearch">
            搜索
          </Button>
          <Button type="button" variant="outline" size="sm" @click="handleReset">
            重置
          </Button>
        </div>
      </div>

      <!-- 数据表格 -->
      <div class="min-h-0 flex-1">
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
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { usePagination } from 'alova/client';
import { getLogList } from '@/api/core/v1/log';
import { columns, State, createActionColumn } from './model';
import { useRouter } from 'vue-router';
import { Search, RotateCcw } from 'lucide-vue-next';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { DataTable } from '@/components/ui/data-table';
import ComplexAccountPicker from '@/components/complex-account-picker/index.vue';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();
const router = useRouter();

const httpMethodOptions = computed(() => dict.getOption('HTTPMethod').value as any[]);
const httpHandlerTimeOptions = computed(() => dict.getOption('HTTPHandlerTime').value as any[]);
const httpApiCodeOptions = computed(() => dict.getOption('HTTPApiCode').value as any[]);

const searchForm = reactive({
  reqId: '',
  complexMemberId: null,
  url: '',
  keyword: '',
  ip: '',
  method: 'all',
  takeUpTime: 'all',
  errorCode: 'all',
});

const currentParams = ref<Record<string, unknown>>({});

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount,
  reload,
} = usePagination(
  (currentPage, currentPageSize) =>
    getLogList({
      page: currentPage,
      pageSize: currentPageSize,
      ...currentParams.value,
    }),
  {
    data: (res) => res.list || [],
    total: (res) => Number(res.totalCount || 0),
    initialData: { list: [], totalCount: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentParams],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const tableColumns = computed(() => {
  return [...columns, createActionColumn(handleView)];
});

function handleView(record: State) {
  router.push({ name: 'log_view', params: { id: record.id } });
}

function buildParams() {
  return { ...searchForm };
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

function handleSearch() {
  reloadTable();
}

function handleReset() {
  Object.assign(searchForm, {
    reqId: '',
    complexMemberId: null,
    url: '',
    keyword: '',
    ip: '',
    method: 'all',
    takeUpTime: 'all',
    errorCode: 'all',
  });
  reloadTable();
}

function handlePageChange(nextPage: number) {
  page.value = nextPage + 1;
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
  page.value = 1;
}

onMounted(() => {
  dict.loadOptions(['HTTPMethod', 'HTTPHandlerTime', 'HTTPApiCode']);
});
</script>

<style lang="less" scoped></style>
