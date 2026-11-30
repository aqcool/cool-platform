<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 主内容区域 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <!-- 搜索表单 -->
      <div class="shrink-0 flex flex-wrap items-end gap-4 pb-4">
        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">用户名</Label>
          <Input v-model="searchForm.username" placeholder="请输入用户名" class="w-[200px]" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">IP地址</Label>
          <Input v-model="searchForm.loginIp" placeholder="请输入IP地址" class="w-[200px]" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">状态</Label>
          <Select v-model="searchForm.status">
            <SelectTrigger class="w-37.5">
              <SelectValue placeholder="请选择状态" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="0">全部</SelectItem>
              <SelectItem
                v-for="item in loginStatusOptions"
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
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import { usePermission } from '@/composables/usePermission';
import { List, Export } from '@/api/core/v1/login-log';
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
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();
const { hasPermission } = usePermission();
const router = useRouter();

const loginStatusOptions = computed(() => dict.getOption('sys_login_status').value as any[]);

const searchForm = reactive({
  username: '',
  loginIp: '',
  status: 0 as number,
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
    List({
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

async function handleView(record: State) {
  if (record.sysLogId > 0) {
    router.push({ name: 'log_view', params: { id: record.sysLogId } });
  }
}

async function handleExport() {
  toast.loading('正在导出列表...');
  Export(searchForm);
}

const tableColumns = computed(() => {
  return [...columns, createActionColumn(handleView, hasPermission)];
});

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
    username: '',
    loginIp: '',
    status: 0,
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
  dict.loadOptions(['sys_login_status']);
});
</script>

<style lang="less" scoped></style>
