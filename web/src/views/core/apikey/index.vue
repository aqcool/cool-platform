<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Copy,
  EllipsisVertical,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-vue-next';

import { computed, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import { usePagination } from 'alova/client';
import { deleteAPIKey, listAPIKeys, type APIKey } from '@/api/core/v1/apikey';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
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
import { useConfirm } from '@/composables/useConfirm';
import { State, newState } from './model';
import Edit from './edit.vue';

const confirm = useConfirm();
const { copy } = useClipboard();
const editRef = ref<InstanceType<typeof Edit> | null>(null);

const searchForm = reactive({
  name: '',
  status: 0,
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

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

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
  return value.length > 8
    ? `${value.substring(0, 4)}••••${value.substring(value.length - 4)}`
    : value;
}

async function handleCopy(value: string) {
  if (!value) return;
  await copy(value);
  toast.success('APIKey 已复制到剪贴板');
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
  const filters: string[] = [];
  if (searchForm.name) {
    filters.push(`name="${searchForm.name}"`);
  }
  if (searchForm.status) {
    filters.push(`status=${searchForm.status}`);
  }
  return filters.join(' && ') || undefined;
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
  searchForm.name = '';
  searchForm.status = 0;
  reloadTable();
}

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
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 说明卡片 -->
    <div class="shrink-0">
      <div class="rounded-lg border bg-card px-4 py-3">
        <div class="space-y-2">
          <div class="text-sm text-muted-foreground">
            APIKey 用于第三方系统与本平台进行身份认证与数据访问。
          </div>
          <div class="flex items-center gap-2 text-sm">
            <span class="font-medium text-orange-600">安全提示：</span>
            <span class="text-muted-foreground">
              APIKey 仅在创建时完整展示一次，请妥善保管并定期轮换；一旦泄露请立即禁用或删除。
            </span>
          </div>
          <div class="flex flex-wrap items-center gap-2 text-sm text-muted-foreground">
            <span>使用方式：请求时同时携带</span>
            <Badge variant="secondary" class="font-mono text-xs">
              X-API-Key: &lt;Key&gt;
            </Badge>
            <span>和</span>
            <Badge variant="secondary" class="font-mono text-xs">
              X-API-Secret: &lt;Secret&gt;
            </Badge>
            <span>。</span>
          </div>
        </div>
      </div>
    </div>

    <!-- Toolbar -->
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="search-name" class="text-sm">名称</Label>
        <Input
          id="search-name"
          v-model="searchForm.name"
          placeholder="搜索名称"
          class="w-48"
          @keyup.enter="reloadTable"
        />

        <Label for="search-status" class="text-sm">状态</Label>
        <Select v-model="searchForm.status">
          <SelectTrigger id="search-status" class="w-32">
            <SelectValue placeholder="全部状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="0">全部</SelectItem>
            <SelectItem :value="1">正常</SelectItem>
            <SelectItem :value="2">禁用</SelectItem>
          </SelectContent>
        </Select>

        <Button type="button" size="sm" :disabled="loading" @click="reloadTable"> 查询 </Button>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="handleReset">
          重置
        </Button>
      </div>

      <Button size="sm" @click="addTable">
        <Plus class="mr-1.5 h-4 w-4" />
        添加
      </Button>
    </div>

    <!-- Table -->
    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[900px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[180px] pl-4 font-medium">名称</TableHead>
              <TableHead class="h-10 min-w-[320px] font-medium">APIKey</TableHead>
              <TableHead class="h-10 w-[100px] font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-[180px] font-medium">创建时间</TableHead>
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
                  <Badge variant="secondary" class="max-w-[220px] truncate">
                    {{ record.name || '-' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="flex min-w-0 items-center gap-2">
                    <span class="max-w-[280px] truncate font-mono text-sm text-muted-foreground">
                      {{ maskAPIKey(record.value) }}
                    </span>
                    <Button
                      v-if="record.value"
                      variant="ghost"
                      size="icon"
                      class="h-7 w-7"
                      @click="handleCopy(record.value)"
                    >
                      <Copy class="h-4 w-4" />
                    </Button>
                  </div>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                    {{ record.status === 1 ? '正常' : '禁用' }}
                  </Badge>
                </TableCell>
                <TableCell class="text-sm text-muted-foreground">
                  {{ record.createdAt || '-' }}
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="icon"
                        class="h-8 w-8 text-muted-foreground hover:text-foreground"
                      >
                        <EllipsisVertical class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end" class="w-32">
                      <DropdownMenuItem @click="handleEdit(record)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuItem
                        class="text-destructive focus:text-destructive"
                        @click="handleDelete(record)"
                      >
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

      <div class="shrink-0 flex items-center justify-between gap-4 p-4">
        <div class="text-sm text-muted-foreground">共 {{ total }} 条</div>
        <div class="flex items-center gap-6 lg:gap-8">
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
          <div class="flex w-[100px] items-center justify-center text-sm font-medium">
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
    </div>

    <Edit ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
