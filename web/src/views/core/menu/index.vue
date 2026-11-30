<script lang="ts" setup>
import {
  ChevronRight,
  ChevronsDown,
  ChevronsUp,
  EllipsisVertical,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-vue-next';

import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Table,
  TableHeader,
  TableRow,
  TableHead,
  TableBody,
  TableCell,
} from '@/components/ui/table';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { useConfirm } from '@/composables/useConfirm';
import { listMenus, deleteMenu } from '@/api/core/v1/menu';
import { newState, loadOptions } from '@/views/core/menu/model';
import AddModal from '@/views/core/menu/modal.vue';
import { getLucideIconComponent } from '@/utils/icons';

const confirm = useConfirm();

const addModalRef = ref();
const treeOption = ref<any[]>([]);
const pattern = ref('');
const expandedKeys = ref<Set<string>>(new Set());
const { loading, send: requestMenuList } = useRequest(() => listMenus(), {
  immediate: false,
});

function getMenuIcon(icon?: string) {
  return getLucideIconComponent(icon);
}

function getMenuLabel(row: any) {
  return row.title || row.name || '-';
}

const allKeys = computed(() => {
  const keys: string[] = [];
  function traverse(nodes: any[]) {
    if (!nodes || !Array.isArray(nodes)) return;
    for (const node of nodes) {
      if (node.children?.length) {
        keys.push(String(node.id));
        traverse(node.children);
      }
    }
  }
  traverse(treeOption.value);
  return keys;
});

const isAllExpanded = computed(() => {
  return allKeys.value.length > 0 && allKeys.value.every((key) => expandedKeys.value.has(key));
});

function getTypeLabel(type: number) {
  if (Number(type) === 1) return '目录';
  if (Number(type) === 2) return '菜单';
  return '未知';
}

function getTypeVariant(type: number): 'default' | 'secondary' | 'outline' {
  if (Number(type) === 1) return 'outline';
  if (Number(type) === 2) return 'default';
  return 'secondary';
}

const visibleData = computed(() => {
  const result: any[] = [];
  const searchText = pattern.value.toLowerCase();

  function traverse(nodes: any[], depth = 0) {
    for (const node of nodes) {
      const label = (node.title || '').toLowerCase();
      const path = (node.path || '').toLowerCase();
      const match = !pattern.value || label.includes(searchText) || path.includes(searchText);

      let hasMatchingChildren = false;
      if (node.children?.length) {
        for (const child of node.children) {
          const childLabel = (child.title || '').toLowerCase();
          if (childLabel.includes(searchText)) {
            hasMatchingChildren = true;
            break;
          }
        }
      }

      if (match || hasMatchingChildren) {
        result.push({ ...node, depth });
        const hasChildren = node.children?.length > 0;
        const isExpanded = expandedKeys.value.has(String(node.id));
        if (hasChildren && isExpanded) {
          traverse(node.children, depth + 1);
        }
      }
    }
  }
  traverse(treeOption.value);
  return result;
});

function toggleExpand(row: any) {
  const key = String(row.id);
  const newSet = new Set(expandedKeys.value);
  if (newSet.has(key)) {
    newSet.delete(key);
  } else {
    newSet.add(key);
  }
  expandedKeys.value = newSet;
}

function openCreateDrawer() {
  addModalRef.value.openModal(null);
}

function handleAddSub(row: any) {
  const state = newState(null);
  state.pid = row.id;
  if (Number(row.type) === 1) state.type = 2;
  else state.type = 1;
  addModalRef.value.openModal(state);
}

function handleEdit(row: any) {
  addModalRef.value.openModal(row);
}

async function handleDelete(row: any) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除菜单 "${getMenuLabel(row)}" 吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deleteMenu(row.id);
    toast.success('删除成功');
    loadTreeOption();
  }
}

function packHandle() {
  if (isAllExpanded.value) {
    expandedKeys.value = new Set();
  } else {
    expandedKeys.value = new Set(allKeys.value);
  }
}

async function loadTreeOption() {
  const menuSet = await requestMenuList();
  treeOption.value = menuSet.items;
  expandedKeys.value = new Set();
}

onMounted(() => {
  loadTreeOption();
  loadOptions();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <!-- Toolbar -->
    <div class="shrink-0 flex flex-wrap items-end justify-between gap-4 pb-4">
      <div class="flex flex-wrap items-center gap-2">
        <Button variant="outline" size="sm" @click="packHandle">
          <component :is="isAllExpanded ? ChevronsDown : ChevronsUp" class="mr-1.5 h-4 w-4" />
          {{ isAllExpanded ? '全部收起' : '全部展开' }}
        </Button>
        <Button size="sm" @click="openCreateDrawer">
          <Plus class="mr-1.5 h-4 w-4" />
          添加菜单
        </Button>
      </div>
      <div class="relative shrink-0">
        <Search
          class="absolute left-2.5 top-1/2 -translate-y-1/2 h-4 w-4 text-muted-foreground"
        />
        <Input v-model="pattern" placeholder="搜索菜单..." class="h-8 w-[220px] pl-8" />
      </div>
    </div>

    <!-- Table -->
    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[860px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 w-[280px] pl-4 font-medium">菜单名称</TableHead>
              <TableHead class="h-10 w-[72px] text-center font-medium">图标</TableHead>
              <TableHead class="h-10 w-[92px] font-medium">类型</TableHead>
              <TableHead class="h-10 min-w-[220px] font-medium">路由路径</TableHead>
              <TableHead class="h-10 w-[72px] font-medium">排序</TableHead>
              <TableHead class="h-10 w-[92px] font-medium">状态</TableHead>
              <TableHead class="h-10 w-[72px] pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <template v-if="loading">
              <TableRow v-for="i in 6" :key="i" class="h-11">
                <TableCell
                  v-for="j in 7"
                  :key="j"
                  :class="j === 1 ? 'pl-4' : j === 7 ? 'pr-4' : ''"
                >
                  <Skeleton class="h-4 w-full max-w-[180px]" />
                </TableCell>
              </TableRow>
            </template>
            <TableRow v-else-if="visibleData.length === 0">
              <TableCell colspan="7" class="h-32 text-center text-sm text-muted-foreground">
                暂无菜单数据
              </TableCell>
            </TableRow>
            <template v-else>
              <TableRow
                v-for="row in visibleData"
                :key="row.id"
                class="h-11 border-b border-border/50 hover:bg-muted/30"
              >
                <!-- Name -->
                <TableCell class="pl-4">
                  <div class="flex min-w-0 items-center gap-2">
                    <span
                      class="inline-flex h-6 w-6 shrink-0 items-center justify-center"
                      :style="{ marginLeft: `${(row.depth || 0) * 18}px` }"
                    >
                      <Button
                        v-if="row.children?.length"
                        variant="ghost"
                        size="icon"
                        class="h-6 w-6 text-muted-foreground hover:text-foreground"
                        @click="toggleExpand(row)"
                      >
                        <ChevronRight
                          class="h-4 w-4 transition-transform"
                          :class="{ 'rotate-90': expandedKeys.has(String(row.id)) }"
                        />
                      </Button>
                    </span>
                    <span class="min-w-0 truncate font-medium">{{ getMenuLabel(row) }}</span>
                  </div>
                </TableCell>
                <!-- Icon -->
                <TableCell class="text-center">
                  <TooltipProvider v-if="row.icon">
                    <Tooltip>
                      <TooltipTrigger as-child>
                        <span
                          class="inline-flex h-7 w-7 items-center justify-center rounded-md text-muted-foreground"
                        >
                          <component :is="getMenuIcon(row.icon)" class="h-4 w-4" />
                        </span>
                      </TooltipTrigger>
                      <TooltipContent>{{ row.icon }}</TooltipContent>
                    </Tooltip>
                  </TooltipProvider>
                  <span v-else class="text-muted-foreground/30">--</span>
                </TableCell>
                <!-- Type -->
                <TableCell>
                  <Badge :variant="getTypeVariant(row.type)" class="text-xs font-normal">
                    {{ getTypeLabel(row.type) }}
                  </Badge>
                </TableCell>
                <!-- Path -->
                <TableCell class="max-w-[320px]">
                  <span
                    v-if="row.path"
                    class="block truncate font-mono text-sm text-muted-foreground"
                  >
                    {{ row.path }}
                  </span>
                  <span v-else class="text-muted-foreground/30">--</span>
                </TableCell>
                <!-- Sort -->
                <TableCell>
                  <span class="text-sm text-muted-foreground">{{ row.sort }}</span>
                </TableCell>
                <!-- Status -->
                <TableCell>
                  <Badge
                    :variant="Number(row.status) === 1 ? 'default' : 'secondary'"
                    class="text-xs font-normal"
                  >
                    {{ Number(row.status) === 1 ? '正常' : '停用' }}
                  </Badge>
                </TableCell>
                <!-- Actions -->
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
                      <DropdownMenuItem @click="handleAddSub(row)">
                        <Plus class="mr-2 h-4 w-4" />
                        新增
                      </DropdownMenuItem>
                      <DropdownMenuItem @click="handleEdit(row)">
                        <Pencil class="mr-2 h-4 w-4" />
                        编辑
                      </DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem
                        class="text-destructive focus:text-destructive"
                        @click="handleDelete(row)"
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
    </div>

    <!-- Footer -->
    <div class="shrink-0 px-2 py-1 text-sm text-muted-foreground">
      共 {{ visibleData.length }} 条
    </div>

    <AddModal ref="addModalRef" :tree-data="treeOption" @reload-table="loadTreeOption" />
  </div>
</template>
