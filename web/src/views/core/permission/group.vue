<script lang="ts" setup>
import {
  EllipsisVertical,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-vue-next';

import { onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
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
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { deletePermissionGroup, listPermissionGroups } from '@/api/core/v1/permission';
import { useConfirm } from '@/composables/useConfirm';
import type { PermissionGroup } from '@/api/types/core/v1/permission';
import EditGroup from './editGroup.vue';

const confirm = useConfirm();
const editRef = ref<InstanceType<typeof EditGroup> | null>(null);

const searchForm = reactive({
  name: '',
  code: '',
});

const tableData = ref<PermissionGroup[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const currentFilter = ref<string | undefined>();

const { loading, send: requestGroupList } = useRequest(
  () =>
    listPermissionGroups({
      page: page.value,
      page_size: pageSize.value,
      filter: currentFilter.value,
    }),
  {
    immediate: false,
  }
);

async function loadData() {
  const res = await requestGroupList();
  tableData.value = res?.items || [];
  total.value = res?.total || 0;
}

function buildFilter() {
  const filters: string[] = [];
  if (searchForm.name) {
    filters.push(`name="${searchForm.name}"`);
  }
  if (searchForm.code) {
    filters.push(`code="${searchForm.code}"`);
  }
  return filters.join(' && ') || undefined;
}

function reloadTable() {
  currentFilter.value = buildFilter();
  page.value = 1;
  loadData();
}

function handleReset() {
  searchForm.name = '';
  searchForm.code = '';
  reloadTable();
}

function addTable() {
  editRef.value?.openModal(null);
}

function handleEdit(record: PermissionGroup) {
  editRef.value?.openModal(record);
}

async function handleDelete(record: PermissionGroup) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除权限分组「${record.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deletePermissionGroup(record.id);
    toast.success('删除成功');
    reloadTable();
  }
}

function handlePageChange(newPage: number) {
  page.value = newPage;
  loadData();
}

onMounted(() => {
  loadData();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="search-name" class="text-sm">分组名称</Label>
        <Input
          id="search-name"
          v-model="searchForm.name"
          placeholder="搜索分组名称"
          class="w-40"
          @keyup.enter="reloadTable"
        />
        <Label for="search-code" class="text-sm">分组编码</Label>
        <Input
          id="search-code"
          v-model="searchForm.code"
          placeholder="搜索编码"
          class="w-35"
          @keyup.enter="reloadTable"
        />
        <Button type="button" size="sm" :disabled="loading" @click="reloadTable">查询</Button>
        <Button type="button" variant="outline" size="sm" :disabled="loading" @click="handleReset">
          重置
        </Button>
      </div>

      <div class="flex shrink-0 flex-wrap items-center gap-2">
        <Button size="sm" @click="addTable">
          <Plus class="mr-1.5 h-4 w-4" />
          添加分组
        </Button>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[920px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-[180px] pl-4 font-medium">分组名称</TableHead>
              <TableHead class="h-10 font-medium">分组编码</TableHead>
              <TableHead class="h-10 font-medium">描述</TableHead>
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
            <TableRow v-else-if="tableData.length === 0">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <TableRow
              v-for="record in tableData"
              v-else
              :key="record.id"
              class="h-11 border-b border-border/50 hover:bg-muted/30"
            >
              <TableCell class="pl-4">
                <Badge variant="secondary" class="max-w-[200px] truncate">
                  {{ record.name }}
                </Badge>
              </TableCell>
              <TableCell>
                <div class="font-mono text-sm">{{ record.code || '-' }}</div>
              </TableCell>
              <TableCell>
                <div class="max-w-[260px] truncate text-sm text-muted-foreground">
                  {{ record.description || '-' }}
                </div>
              </TableCell>
              <TableCell>
                <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                  {{ record.status === 1 ? '正常' : '禁用' }}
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
          </TableBody>
        </Table>
      </div>

      <div class="shrink-0 flex items-center justify-between p-4">
        <div class="text-muted-foreground text-sm">共 {{ total }} 条</div>
        <div v-if="total > pageSize" class="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            :disabled="page <= 1"
            @click="handlePageChange(page - 1)"
          >
            上一页
          </Button>
          <span class="text-sm text-muted-foreground">{{ page }}</span>
          <Button
            variant="outline"
            size="sm"
            :disabled="page * pageSize >= total"
            @click="handlePageChange(page + 1)"
          >
            下一页
          </Button>
        </div>
      </div>
    </div>

    <EditGroup ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
