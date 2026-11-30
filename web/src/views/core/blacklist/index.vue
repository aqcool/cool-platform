<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-vue-next';

import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { usePagination } from 'alova/client';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { deleteBlacklist, listBlacklists, type Blacklist } from '@/api/core/v1/blacklist';
import { useConfirm } from '@/composables/useConfirm';
import { State, newState } from './model';
import Edit from './edit.vue';

const confirm = useConfirm();
const editRef = ref<InstanceType<typeof Edit> | null>(null);

const searchForm = reactive({
  ip: '',
  status: 0 as number,
  remark: '',
});

const currentFilter = ref<string | undefined>();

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
    listBlacklists({
      page: currentPage,
      page_size: currentPageSize,
      filter: currentFilter.value,
    }),
  {
    data: (res) => res.items.map(normalizeBlacklist),
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

async function handleDelete(record: State) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除IP「${record.ip}」的访问策略吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deleteBlacklist(record.id);
    toast.success('删除成功');
    refresh();
  }
}

function handleEdit(record: State) {
  editRef.value?.openModal(record);
}

function normalizeBlacklist(item: Blacklist): State {
  return newState({
    id: item.id,
    ip: item.ip,
    remark: item.remark,
    status: item.status,
    createTime: item.created_at || '',
    updateTime: item.updated_at || '',
  });
}

function buildFilter() {
  const filterParts: string[] = [];
  if (searchForm.ip) {
    filterParts.push(`ip="${searchForm.ip}"`);
  }
  if (searchForm.status !== 0) {
    filterParts.push(`status=${searchForm.status}`);
  }
  if (searchForm.remark) {
    filterParts.push(`remark="${searchForm.remark}"`);
  }
  return filterParts.join(' && ') || undefined;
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

function handleReset() {
  searchForm.ip = '';
  searchForm.status = 0;
  searchForm.remark = '';
  reloadTable();
}

function addTable() {
  editRef.value?.openModal(null);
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
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="search-ip" class="text-sm">IP地址</Label>
        <Input
          id="search-ip"
          v-model="searchForm.ip"
          placeholder="搜索IP地址"
          class="w-44"
          @keyup.enter="reloadTable"
        />
        <Label for="search-status" class="text-sm">状态</Label>
        <Select v-model="searchForm.status">
          <SelectTrigger id="search-status" class="w-30">
            <SelectValue placeholder="全部" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="0">全部</SelectItem>
            <SelectItem :value="1">已启用</SelectItem>
            <SelectItem :value="2">已禁用</SelectItem>
          </SelectContent>
        </Select>
        <Label for="search-remark" class="text-sm">备注</Label>
        <Input
          id="search-remark"
          v-model="searchForm.remark"
          placeholder="搜索备注"
          class="w-40"
          @keyup.enter="reloadTable"
        />
        <Button type="button" size="sm" :disabled="loading" @click="reloadTable">查询</Button>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="handleReset">
          重置
        </Button>
      </div>
      <Button size="sm" @click="addTable">
        <Plus class="mr-1.5 h-4 w-4" />
        添加策略
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[760px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 pl-4 font-medium">IP地址</TableHead>
              <TableHead class="h-10 font-medium">备注</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="5" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="dataList.length === 0">
              <TableCell colspan="5" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in dataList"
                :key="record.id"
                class="h-11 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <div class="font-mono text-sm">{{ record.ip }}</div>
                </TableCell>
                <TableCell>
                  <div class="max-w-[240px] truncate text-sm text-muted-foreground">
                    {{ record.remark || '-' }}
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                    {{ record.status === 1 ? '已启用' : '已禁用' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">
                    {{ record.createTime || '-' }}
                  </div>
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        class="h-8 w-8 p-0 text-muted-foreground hover:text-foreground"
                      >
                        <span class="sr-only">打开菜单</span>
                        <EllipsisVertical class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem @click="handleEdit(record)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem class="text-destructive" @click="handleDelete(record)">
                        <Trash2 class="mr-2 h-4 w-4" />
                        删除
                      </DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </TableCell>
              </TableRow>
            </template>
          </TableBody>
        </Table>
      </div>

      <div class="shrink-0 flex items-center justify-end p-4">
        <div class="text-muted-foreground hidden flex-1 text-sm lg:flex">共 {{ total }} 条</div>
        <div class="flex w-full items-center gap-8 lg:w-fit">
          <div class="hidden items-center gap-2 lg:flex">
            <Label for="rows-per-page" class="text-sm font-medium">每页行数</Label>
            <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
              <SelectTrigger id="rows-per-page" size="sm" class="w-20">
                <SelectValue :placeholder="String(pageSize)" />
              </SelectTrigger>
              <SelectContent side="top">
                <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="String(size)">
                  {{ size }}
                </SelectItem>
              </SelectContent>
            </Select>
          </div>
          <div class="flex w-fit items-center justify-center text-sm font-medium">
            第 {{ page }} 页 / 共 {{ totalPages }} 页
          </div>
          <div class="ml-auto flex items-center gap-2 lg:ml-0">
            <Button
              variant="outline"
              class="hidden h-8 w-8 p-0 lg:flex"
              :disabled="page <= 1 || loading"
              @click="goToPage(1)"
            >
              <span class="sr-only">首页</span>
              <ChevronsLeft />
            </Button>
            <Button
              variant="outline"
              class="size-8"
              size="icon"
              :disabled="page <= 1 || loading"
              @click="goToPage(page - 1)"
            >
              <span class="sr-only">上一页</span>
              <ChevronLeft />
            </Button>
            <Button
              variant="outline"
              class="size-8"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(page + 1)"
            >
              <span class="sr-only">下一页</span>
              <ChevronRight />
            </Button>
            <Button
              variant="outline"
              class="hidden size-8 lg:flex"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(totalPages)"
            >
              <span class="sr-only">末页</span>
              <ChevronsRight />
            </Button>
          </div>
        </div>
      </div>
    </div>
    <Edit ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
