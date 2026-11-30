<template>
  <div class="flex h-full flex-col gap-4">
    <div class="shrink-0 flex items-center justify-between">
      <Button variant="outline" size="sm" @click="toggleExpandAll">
        <ChevronDown v-if="isAllExpanded" class="mr-1.5 h-4 w-4" />
        <ChevronRight v-else class="mr-1.5 h-4 w-4" />
        {{ isAllExpanded ? '全部收起' : '全部展开' }}
      </Button>

      <Button size="sm" @click="addTable">
        <Plus class="mr-1.5 h-4 w-4" />
        添加角色
      </Button>
    </div>

    <div class="min-h-0 flex-1 overflow-auto">
      <div class="overflow-auto rounded-md border">
        <Table class="min-w-[920px]">
          <TableHeader class="sticky top-0 z-10 bg-muted/50">
            <TableRow class="hover:bg-transparent">
              <TableHead class="h-10 min-w-60 pl-4 font-medium">角色</TableHead>
              <TableHead class="h-10 min-w-37.5 font-medium">角色编码</TableHead>
              <TableHead class="h-10 min-w-55 font-medium">备注</TableHead>
              <TableHead class="h-10 w-25 font-medium">状态</TableHead>
              <TableHead class="h-10 min-w-45 font-medium">创建时间</TableHead>
              <TableHead class="h-10 w-20 pr-4 text-right font-medium">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-if="loading">
              <TableCell colspan="6" class="h-32 text-center text-sm text-muted-foreground">
                加载中...
              </TableCell>
            </TableRow>
            <TableRow v-else-if="visibleData.length === 0">
              <TableCell colspan="6" class="h-32 text-center text-sm text-muted-foreground">
                暂无数据
              </TableCell>
            </TableRow>
            <TableRow
              v-for="record in visibleData"
              v-else
              :key="record.id"
              class="h-11 border-b border-border/50 hover:bg-muted/30"
            >
              <TableCell class="pl-4 text-left">
                <div
                  class="flex min-w-0 items-center gap-1"
                  :style="{ paddingLeft: `${(record.depth || 0) * 16}px` }"
                >
                  <span class="flex h-5 w-5 shrink-0 items-center justify-center">
                    <Button
                      v-if="record.children?.length"
                      variant="ghost"
                      size="icon"
                      class="h-5 w-5"
                      @click.stop="toggleExpand(record)"
                    >
                      <ChevronRight
                        class="h-4 w-4 transition-transform"
                        :class="{ 'rotate-90': expandedKeys.has(String(record.id)) }"
                      />
                    </Button>
                  </span>
                  <Badge
                    variant="secondary"
                    :class="[
                      'max-w-[220px] truncate',
                      Number(record.id) === 1
                        ? 'bg-primary/10 text-primary hover:bg-primary/20'
                        : '',
                    ]"
                  >
                    {{ record.name || '-' }}
                  </Badge>
                </div>
              </TableCell>
              <TableCell class="text-center font-mono text-sm text-muted-foreground">
                {{ record.key || '-' }}
              </TableCell>
              <TableCell class="text-center">
                <div class="max-w-65 truncate text-sm text-muted-foreground">
                  {{ record.remark || '-' }}
                </div>
              </TableCell>
              <TableCell class="text-center">
                <Badge :variant="record.status === 1 ? 'default' : 'destructive'">
                  {{ record.status === 1 ? '正常' : '禁用' }}
                </Badge>
              </TableCell>
              <TableCell class="text-center text-sm text-muted-foreground">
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
                  <DropdownMenuContent align="end" class="w-36">
                    <DropdownMenuItem
                      v-if="Number(record.id) !== 1"
                      @click="handleMenuAuth(record)"
                    >
                      <Menu class="mr-2 h-4 w-4" />
                      菜单权限
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      v-if="Number(record.id) !== 1"
                      @click="handlePermissionAuth(record)"
                    >
                      <Key class="mr-2 h-4 w-4" />
                      权限配置
                    </DropdownMenuItem>
                    <DropdownMenuItem @click="handleAddSub(record)">
                      <UserPlus class="mr-2 h-4 w-4" />
                      添加子角色
                    </DropdownMenuItem>
                    <DropdownMenuItem @click="handleEdit(record)">
                      <Pencil class="mr-2 h-4 w-4" />
                      编辑
                    </DropdownMenuItem>
                    <DropdownMenuSeparator v-if="Number(record.id) !== 1" />
                    <DropdownMenuItem
                      v-if="Number(record.id) !== 1"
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
          </TableBody>
        </Table>
      </div>

      <div class="shrink-0 flex items-center justify-between p-4 text-sm text-muted-foreground">
        <div>共 {{ visibleData.length }} 条</div>
      </div>
    </div>

    <EditRole ref="editRoleRef" @reload-table="reloadTable" />
    <EditMenuAuth ref="editMenuAuthRef" @reload-table="reloadTable" />
    <EditPermissionAuth ref="editPermissionAuthRef" @reload-table="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
import {
  ChevronDown,
  ChevronRight,
  EllipsisVertical,
  Key,
  Menu,
  Pencil,
  Plus,
  Trash2,
  UserPlus,
} from 'lucide-vue-next';

import { computed, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRequest } from 'alova/client';
import { deleteRole, listRoles } from '@/api/core/v1/role';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table';
import { useConfirm } from '@/composables/useConfirm';
import { newState } from './model';
import EditRole from './editRole.vue';
import EditMenuAuth from './editMenuAuth.vue';
import EditPermissionAuth from './editPermissionAuth.vue';

const confirm = useConfirm();
const dataSource = ref<any[]>([]);
const editRoleRef = ref<InstanceType<typeof EditRole> | null>(null);
const editMenuAuthRef = ref<InstanceType<typeof EditMenuAuth> | null>(null);
const editPermissionAuthRef = ref<InstanceType<typeof EditPermissionAuth> | null>(null);
const expandedKeys = ref<Set<string>>(new Set());

const { loading, send: requestRoleList } = useRequest(
  () => listRoles({ page: 1, page_size: 1000 }),
  { immediate: false }
);

const allKeys = computed(() => {
  const keys: string[] = [];

  function traverse(nodes: any[]) {
    for (const node of nodes) {
      if (node.children?.length) {
        keys.push(String(node.id));
        traverse(node.children);
      }
    }
  }

  traverse(dataSource.value);
  return keys;
});

const isAllExpanded = computed(() => {
  return allKeys.value.length > 0 && allKeys.value.every((key) => expandedKeys.value.has(key));
});

const visibleData = computed(() => {
  const result: any[] = [];

  function traverse(nodes: any[], depth = 0) {
    for (const node of nodes) {
      result.push({ ...node, depth });
      const hasChildren = node.children?.length > 0;
      const isExpanded = expandedKeys.value.has(String(node.id));
      if (hasChildren && isExpanded) {
        traverse(node.children, depth + 1);
      }
    }
  }

  traverse(dataSource.value);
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

function toggleExpandAll() {
  if (isAllExpanded.value) {
    expandedKeys.value = new Set();
  } else {
    expandedKeys.value = new Set(allKeys.value);
  }
}

async function handleDelete(record: any) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除角色 "${record.name}" 吗？此操作不可撤销。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (result) {
    await deleteRole(record.id);
    toast.success('删除成功');
    reloadTable();
  }
}

function handleEdit(record: any) {
  editRoleRef.value?.openModal(record);
}

function handleAddSub(record: any) {
  const state = newState(null);
  state.pid = record.id;
  editRoleRef.value?.openModal(state);
}

function handleMenuAuth(record: any) {
  editMenuAuthRef.value?.openModal(record);
}

function handlePermissionAuth(record: any) {
  editPermissionAuthRef.value?.openModal(record);
}

async function loadDataTable() {
  const res = await requestRoleList();
  const list = (res?.items || []).map((item) =>
    Object.assign({}, item, {
      createdAt: item.created_at,
      updatedAt: item.updated_at,
    })
  );
  dataSource.value = convertListToTree(list);

  const keys: string[] = [];

  function traverse(nodes: any[]) {
    for (const node of nodes) {
      if (node.children?.length) {
        keys.push(String(node.id));
        traverse(node.children);
      }
    }
  }

  traverse(dataSource.value);
  expandedKeys.value = new Set(keys);
}

function convertListToTree(list: any[]): any[] {
  const map: Record<string, number> = {};
  const roots: any[] = [];
  const nodes: any[] = [];

  list.forEach((item, index) => {
    const node = Object.assign({}, item, { children: [] });
    nodes.push(node);
    map[String(item.id)] = index;
  });

  list.forEach((item, index) => {
    const node = nodes[index];
    const pid = item.pid || 0;
    if (Number(pid) === 0) {
      roots.push(node);
    } else if (map[String(pid)] !== undefined) {
      nodes[map[String(pid)]].children.push(node);
    }
  });

  return roots;
}

function reloadTable() {
  loadDataTable();
}

function addTable() {
  editRoleRef.value?.openModal({} as Recordable);
}

onMounted(() => {
  loadDataTable();
});
</script>
