<script lang="ts" setup>
import {
  Check,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  Pencil,
  Plus,
  Trash2,
  X,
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
import { deleteDictData, listDictData } from '@/api/core/v1/dict';
import { useConfirm } from '@/composables/useConfirm';
import type { DictData } from './model';
import EditData from './edit-data.vue';

interface Props {
  typeId?: string | number;
  typeCode?: string;
}

const props = withDefaults(defineProps<Props>(), { typeId: 0, typeCode: '' });

const confirm = useConfirm();
const editDataRef = ref<InstanceType<typeof EditData> | null>(null);

const searchForm = reactive({
  label: '',
  value: '',
});

const currentFilter = ref<string | undefined>();
const typeId = computed(() => props.typeId);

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
    listDictData({
      page: currentPage,
      page_size: currentPageSize,
      filter: [currentFilter.value, props.typeCode ? `type="${props.typeCode}"` : '']
        .filter(Boolean)
        .join(' && '),
    }),
  {
    data: (res) => (props.typeId ? res.items : []),
    total: (res) => (props.typeId ? Number(res.total || 0) : 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 10,
    watchingStates: [currentFilter, typeId],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

async function handleDelete(record: DictData) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除字典数据「${record.label}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deleteDictData(record.id);
    toast.success('删除成功');
    refresh();
  }
}

function handleEdit(record: DictData) {
  editDataRef.value?.openModal(record);
}

function buildFilter() {
  const filterParts: string[] = [];
  if (searchForm.label) filterParts.push(`label="${searchForm.label}"`);
  if (searchForm.value) filterParts.push(`value="${searchForm.value}"`);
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
  searchForm.label = '';
  searchForm.value = '';
  reloadTable();
}

function addTable() {
  editDataRef.value?.openModal(null);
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
  <div class="flex h-full flex-col gap-4 p-4">
    <!-- Toolbar -->
    <div
      class="shrink-0 flex flex-col sm:flex-row items-start sm:items-center justify-between gap-4"
    >
      <div class="flex flex-col sm:flex-row items-start sm:items-center gap-3">
        <div class="flex items-center gap-2">
          <Label for="search-label" class="text-sm">字典标签</Label>
          <Input
            id="search-label"
            v-model="searchForm.label"
            placeholder="搜索标签"
            class="w-full sm:w-35"
            @keyup.enter="reloadTable"
          />
        </div>
        <div class="flex items-center gap-2">
          <Label for="search-value" class="text-sm">字典键值</Label>
          <Input
            id="search-value"
            v-model="searchForm.value"
            placeholder="搜索键值"
            class="w-full sm:w-35"
            @keyup.enter="reloadTable"
          />
        </div>
        <div class="flex gap-2">
          <Button type="button" size="sm" :disabled="loading" @click="reloadTable">查询</Button>
          <Button
            type="button"
            variant="outline"
            size="sm"
            :disabled="loading"
            @click="handleReset"
          >
            重置
          </Button>
        </div>
      </div>

      <Button size="sm" class="w-full sm:w-auto" @click="addTable">
        <Plus class="mr-1.5 h-4 w-4" />
        添加数据
      </Button>
    </div>

    <!-- Table -->
    <div class="relative min-h-0 flex-1 flex flex-col gap-4 overflow-auto">
      <!-- 移动端卡片视图 -->
      <div class="block lg:hidden">
        <div v-if="loading" class="flex items-center justify-center py-8">
          <div
            class="h-5 w-5 animate-spin rounded-full border-2 border-primary border-t-transparent"
          />
        </div>
        <div v-else-if="dataList.length === 0" class="py-8 text-center text-muted-foreground">
          暂无数据
        </div>
        <div v-else class="space-y-3">
          <div v-for="record in dataList" :key="record.id" class="border rounded-lg p-4">
            <div class="flex justify-between items-start">
              <div class="flex-1 min-w-0">
                <div class="flex items-center gap-2 mb-1">
                  <Badge variant="secondary" class="max-w-45 truncate">
                    {{ record.label || '-' }}
                  </Badge>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'" class="gap-1">
                    <Check v-if="record.status === 1" class="h-3 w-3" />
                    <X v-else class="h-3 w-3" />
                    {{ record.status === 1 ? '正常' : '隐藏' }}
                  </Badge>
                </div>
                <div class="font-mono text-sm text-muted-foreground">{{ record.value || '-' }}</div>
                <div class="text-xs text-muted-foreground mt-1">
                  {{ record.type || '-' }} · {{ record.value_type || '-' }} · 排序:
                  {{ record.sort }}
                </div>
              </div>
              <div class="flex gap-1 ml-2">
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-9 w-9"
                  aria-label="编辑"
                  @click="handleEdit(record)"
                >
                  <Pencil class="h-4 w-4" />
                </Button>
                <Button
                  variant="ghost"
                  size="icon"
                  class="h-9 w-9 text-destructive"
                  aria-label="删除"
                  @click="handleDelete(record)"
                >
                  <Trash2 class="h-4 w-4" />
                </Button>
              </div>
            </div>
            <div class="text-xs text-muted-foreground mt-2">
              创建时间: {{ record.created_at || '-' }}
            </div>
          </div>
        </div>
      </div>

      <!-- 桌面端表格视图 -->
      <div class="hidden overflow-hidden rounded-md border lg:block">
        <Table class="min-w-[920px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 pl-4 font-medium">字典标签</TableHead>
              <TableHead class="h-10 font-medium">字典键值</TableHead>
              <TableHead class="h-10 font-medium">键值类型</TableHead>
              <TableHead class="h-10 w-[96px] font-medium">状态</TableHead>
              <TableHead class="h-10 w-[72px] font-medium">排序</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="dataList.length === 0">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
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
                  <Badge variant="secondary" class="max-w-45 truncate">
                    {{ record.label || '-' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="font-mono text-sm">{{ record.value || '-' }}</div>
                </TableCell>
                <TableCell>
                  <Badge variant="outline">{{ record.value_type || '-' }}</Badge>
                </TableCell>
                <TableCell>
                  <Badge :variant="record.status === 1 ? 'default' : 'destructive'" class="gap-1">
                    <Check v-if="record.status === 1" class="h-3 w-3" />
                    <X v-else class="h-3 w-3" />
                    {{ record.status === 1 ? '正常' : '隐藏' }}
                  </Badge>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">{{ record.sort }}</div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">
                    {{ record.created_at || '-' }}
                  </div>
                </TableCell>
                <TableCell class="pr-4 text-right">
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button
                        variant="ghost"
                        size="icon"
                        class="h-8 w-8 text-muted-foreground hover:text-foreground"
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

      <div class="flex flex-col sm:flex-row items-center justify-between gap-4">
        <div class="text-muted-foreground text-sm">共 {{ total }} 条</div>
        <div class="flex flex-col sm:flex-row items-center gap-4">
          <div class="flex items-center gap-2">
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
          <div class="flex items-center gap-2">
            <Button
              variant="outline"
              size="icon"
              :disabled="page <= 1 || loading"
              @click="goToPage(1)"
            >
              <span class="sr-only">首页</span>
              <ChevronsLeft class="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="icon"
              :disabled="page <= 1 || loading"
              @click="goToPage(page - 1)"
            >
              <span class="sr-only">上一页</span>
              <ChevronLeft class="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(page + 1)"
            >
              <span class="sr-only">下一页</span>
              <ChevronRight class="h-4 w-4" />
            </Button>
            <Button
              variant="outline"
              size="icon"
              :disabled="page >= totalPages || loading"
              @click="goToPage(totalPages)"
            >
              <span class="sr-only">末页</span>
              <ChevronsRight class="h-4 w-4" />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <EditData ref="editDataRef" :type-id="typeId" @reload-table="reloadTable" />
  </div>
</template>
