<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 主内容区域 -->
    <div class="min-h-0 flex-1 overflow-auto">
      <!-- 搜索表单 -->
      <div class="shrink-0 flex flex-wrap items-end gap-4 pb-4">
        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">链路ID</Label>
          <Input v-model="searchForm.traceId" placeholder="请输入链路ID" class="w-50" />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">日志内容</Label>
          <Input
            v-model="searchForm.content"
            placeholder="请输入日志内容关键词"
            class="w-50"
          />
        </div>

        <div class="flex flex-col gap-2">
          <Label class="text-sm font-medium">日志级别</Label>
          <Select v-model="searchForm.levelFormat">
            <SelectTrigger class="w-40">
              <SelectValue placeholder="请选择日志级别" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="0">全部</SelectItem>
              <SelectItem v-for="item in logTypeOptions" :key="item.value" :value="item.value">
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

    <!-- 日志详情对话框 -->
    <Dialog v-model:open="showModal">
      <DialogContent class="sm:max-w-150 max-h-[85vh]">
        <DialogHeader>
          <DialogTitle>日志详情</DialogTitle>
        </DialogHeader>

        <div class="space-y-4">
              <!-- 日志内容 -->
              <Card>
                <CardHeader class="pb-3">
                  <CardTitle class="text-base">日志内容</CardTitle>
                </CardHeader>
                <CardContent>
                  <Alert variant="destructive">
                    <AlertDescription>{{ preview?.content }}</AlertDescription>
                  </Alert>
                </CardContent>
              </Card>

              <!-- 堆栈打印 -->
              <Card>
                <CardHeader class="pb-3">
                  <CardTitle class="text-base">堆栈打印</CardTitle>
                </CardHeader>
                <CardContent>
                  <JsonViewer
                    :value="JSON.parse(preview?.stack || '{}')"
                    :expand-depth="10"
                    sort
                    style="width: 100%; min-width: 3.125rem"
                  />
                </CardContent>
              </Card>
            </div>

            <DialogFooter>
              <Button variant="outline" @click="showModal = false">关闭</Button>
            </DialogFooter>
          </DialogContent>
        </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import { List, Export } from '@/api/core/v1/serve-log';
import { columns, State, createActionColumn } from './model';
import { useRouter } from 'vue-router';
import { Search, RotateCcw } from 'lucide-vue-next';
import { JsonViewer } from 'vue3-json-viewer';
import 'vue3-json-viewer/dist/vue3-json-viewer.css';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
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
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { useDictStore } from '@/store/modules/dict';

const dict = useDictStore();
const router = useRouter();

const logTypeOptions = computed(() => dict.getOption('sys_log_type').value as any[]);

const searchForm = reactive({
  traceId: '',
  content: '',
  levelFormat: 0 as number,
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

const showModal = ref(false);
const preview = ref<State | null>(null);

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
  return [
    ...columns,
    createActionColumn({
      onView: handleView,
      onStack: (record) => {
        preview.value = record;
        showModal.value = true;
      },
    }),
  ];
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
    traceId: '',
    content: '',
    levelFormat: 0,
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

onMounted(async () => {
  dict.loadOptions(['sys_normal_disable', 'sys_log_type']);
});
</script>

<style lang="less" scoped></style>
