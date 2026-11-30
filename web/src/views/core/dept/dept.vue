<script lang="ts" setup>
import {
  ChevronRight,
  EllipsisVertical,
  Pencil,
  Plus,
  Trash2,
} from 'lucide-vue-next';

import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import { deleteDept, listDepts } from '@/api/core/v1/dept';
import type { ApiIdInput } from '@/api/shared/types';
import { useConfirm } from '@/composables/useConfirm';
import { State, newState } from './model';
import Edit from './edit.vue';

const confirm = useConfirm();
const editRef = ref<InstanceType<typeof Edit> | null>(null);

const searchForm = reactive({
  name: '',
  code: '',
  leader: '',
});

const tableData = ref<State[]>([]);
const checkedIds = ref<ApiIdInput[]>([]);
const expandedKeys = ref<Set<string>>(new Set());
const allTreeKeys = ref<string[]>([]);
const currentFilter = ref<string | undefined>();

const { loading, send: requestDeptList } = useRequest(
  () =>
    listDepts({
      page: 1,
      page_size: 9999,
      filter: currentFilter.value,
    }),
  {
    immediate: false,
  }
);

const flatTableData = computed(() => {
  const result: State[] = [];

  function flatten(items: State[]) {
    for (const item of items) {
      result.push(item);
      if (expandedKeys.value.has(String(item.id)) && item.children?.length) {
        flatten(item.children);
      }
    }
  }

  flatten(tableData.value);
  return result;
});

const visibleIds = computed(() => flatTableData.value.map((item) => item.id));
const isAllSelected = computed(
  () => visibleIds.value.length > 0 && visibleIds.value.every((id) => checkedIds.value.includes(id))
);
const isSomeSelected = computed(
  () => visibleIds.value.some((id) => checkedIds.value.includes(id)) && !isAllSelected.value
);

function pruneSelection() {
  const visibleIdSet = new Set(visibleIds.value.map((id) => String(id)));
  checkedIds.value = checkedIds.value.filter((id) => visibleIdSet.has(String(id)));
}

function toggleAllRows(value: boolean | 'indeterminate') {
  if (value === true) {
    const selected = new Map(checkedIds.value.map((id) => [String(id), id]));
    for (const id of visibleIds.value) {
      selected.set(String(id), id);
    }
    checkedIds.value = Array.from(selected.values());
    return;
  }

  const visibleIdSet = new Set(visibleIds.value.map((id) => String(id)));
  checkedIds.value = checkedIds.value.filter((id) => !visibleIdSet.has(String(id)));
}

function toggleRow(id: ApiIdInput, value: boolean | 'indeterminate') {
  if (value === true) {
    if (!checkedIds.value.includes(id)) {
      checkedIds.value = [...checkedIds.value, id];
    }
    return;
  }
  checkedIds.value = checkedIds.value.filter((checkedId) => checkedId !== id);
}

function toggleExpand(id: ApiIdInput) {
  const key = String(id);
  const newSet = new Set(expandedKeys.value);
  if (newSet.has(key)) {
    newSet.delete(key);
  } else {
    newSet.add(key);
  }
  expandedKeys.value = newSet;
  pruneSelection();
}

async function loadData() {
  const res = await requestDeptList();
  const list = (res?.items || []).map((item) =>
    Object.assign({}, item, {
      createdAt: item.created_at,
      updatedAt: item.updated_at,
    })
  );

  tableData.value = convertListToTree(list, 'id', 'pid');
  allTreeKeys.value = list.map((item: State) => String(item.id));
  expandedKeys.value = new Set(allTreeKeys.value);
  pruneSelection();
}

function buildFilter() {
  const filters: string[] = [];
  if (searchForm.name) {
    filters.push(`name="${searchForm.name}"`);
  }
  if (searchForm.code) {
    filters.push(`code="${searchForm.code}"`);
  }
  if (searchForm.leader) {
    filters.push(`leader="${searchForm.leader}"`);
  }
  return filters.join(' && ') || undefined;
}

function assignLevel(items: State[], level = 0) {
  for (const item of items) {
    item.level = level;
    if (item.children?.length) {
      assignLevel(item.children, level + 1);
    }
  }
}

function convertListToTree(list: any[], idKey: string, pidKey: string): State[] {
  const map: Record<string, number> = {};
  const roots: State[] = [];
  const nodes: State[] = [];

  list.forEach((item, index) => {
    const node = newState(item);
    node.children = [];
    nodes.push(node);
    map[String(item[idKey])] = index;
  });

  list.forEach((item, index) => {
    const node = nodes[index];
    const pid = item[pidKey];
    if (Number(pid) === 0) {
      roots.push(node);
    } else if (map[String(pid)] !== undefined) {
      nodes[map[String(pid)]].children?.push(node);
    }
  });

  assignLevel(roots);
  return roots;
}

function reloadTable() {
  currentFilter.value = buildFilter();
  checkedIds.value = [];
  loadData();
}

function handleReset() {
  searchForm.name = '';
  searchForm.code = '';
  searchForm.leader = '';
  reloadTable();
}

function addTable() {
  editRef.value?.openModal(null);
}

function handleAddChild(record: State) {
  const state = newState(null);
  state.pid = record.id;
  editRef.value?.openModal(state);
}

function handleEdit(record: State) {
  editRef.value?.openModal(record);
}

async function handleDelete(record: State) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除部门「${record.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deleteDept(record.id);
    toast.success('删除成功');
    reloadTable();
  }
}

async function handleBatchDelete() {
  if (checkedIds.value.length < 1) {
    toast.error('请至少选择一项要删除的数据');
    return;
  }

  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除选中的 ${checkedIds.value.length} 个部门吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await Promise.all(checkedIds.value.map((id) => deleteDept(id)));
    checkedIds.value = [];
    toast.success('删除成功');
    reloadTable();
  }
}

function handleAllExpanded() {
  if (expandedKeys.value.size) {
    expandedKeys.value = new Set();
  } else {
    expandedKeys.value = new Set(allTreeKeys.value);
  }
  pruneSelection();
}

onMounted(() => {
  loadData();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <div class="shrink-0 flex flex-wrap items-center justify-between gap-4">
      <div class="flex flex-wrap items-center gap-3">
        <Label for="search-name" class="text-sm">部门名称</Label>
        <Input
          id="search-name"
          v-model="searchForm.name"
          placeholder="搜索部门名称"
          class="w-40"
          @keyup.enter="reloadTable"
        />
        <Label for="search-code" class="text-sm">部门编码</Label>
        <Input
          id="search-code"
          v-model="searchForm.code"
          placeholder="搜索编码"
          class="w-35"
          @keyup.enter="reloadTable"
        />
        <Label for="search-leader" class="text-sm">负责人</Label>
        <Input
          id="search-leader"
          v-model="searchForm.leader"
          placeholder="搜索负责人"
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
          添加部门
        </Button>
        <Button
          variant="outline"
          size="sm"
          :disabled="checkedIds.length === 0"
          @click="handleBatchDelete"
        >
          批量删除
        </Button>
        <Button variant="outline" size="sm" @click="handleAllExpanded">
          {{ expandedKeys.size ? '全部收起' : '全部展开' }}
        </Button>
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[1080px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 w-12 pl-4 font-medium">
                <Checkbox
                  :model-value="isAllSelected || (isSomeSelected && 'indeterminate')"
                  aria-label="Select all"
                  @update:model-value="toggleAllRows"
                />
              </TableHead>
              <TableHead class="h-10 min-w-[240px] font-medium">部门名称</TableHead>
              <TableHead class="h-10 font-medium">部门编码</TableHead>
              <TableHead class="h-10 font-medium">负责人</TableHead>
              <TableHead class="h-10 font-medium">联系电话</TableHead>
              <TableHead class="h-10 w-[96px] font-medium">状态</TableHead>
              <TableHead class="h-10 w-[72px] font-medium">排序</TableHead>
              <TableHead class="h-10 min-w-[160px] font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-[80px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="flatTableData.length === 0">
              <TableCell colspan="9" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="record in flatTableData"
                :key="record.id"
                :data-state="checkedIds.includes(record.id) ? 'selected' : undefined"
                class="h-11 border-b border-border/50 hover:bg-muted/30"
              >
                <TableCell class="pl-4">
                  <Checkbox
                    :model-value="checkedIds.includes(record.id)"
                    aria-label="Select row"
                    @update:model-value="(value) => toggleRow(record.id, value)"
                  />
                </TableCell>
                <TableCell>
                  <div class="flex min-w-0 items-center gap-1">
                    <span
                      class="flex h-5 w-5 shrink-0 items-center justify-center"
                      :style="{ marginLeft: `${(record.level || 0) * 20}px` }"
                    >
                      <Button
                        v-if="record.children?.length"
                        variant="ghost"
                        size="icon"
                        class="h-5 w-5"
                        @click.stop="toggleExpand(record.id)"
                      >
                        <ChevronRight
                          class="h-4 w-4 transition-transform"
                          :style="{
                            transform: expandedKeys.has(String(record.id)) ? 'rotate(90deg)' : '',
                          }"
                        />
                      </Button>
                    </span>
                    <Badge variant="secondary" class="max-w-[220px] truncate">
                      {{ record.name }}
                    </Badge>
                  </div>
                </TableCell>
                <TableCell>
                  <div class="font-mono text-sm">{{ record.code || '-' }}</div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">{{ record.leader || '-' }}</div>
                </TableCell>
                <TableCell>
                  <div class="text-sm text-muted-foreground">{{ record.phone || '-' }}</div>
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
                    {{ record.createdAt || '-' }}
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
                      <DropdownMenuItem @click="handleAddChild(record)">
                        <Plus class="mr-2 h-4 w-4" />
                        添加子部门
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
        <div
          v-if="checkedIds.length > 0"
          class="text-muted-foreground hidden flex-1 text-sm lg:flex"
        >
          已选中 {{ checkedIds.length }} / {{ flatTableData.length }} 行
        </div>
        <div v-else class="text-muted-foreground hidden flex-1 text-sm lg:flex">
          共 {{ flatTableData.length }} 条
        </div>
      </div>
    </div>

    <Edit ref="editRef" @reload-table="reloadTable" />
  </div>
</template>
