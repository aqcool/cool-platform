<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-150 max-h-[85vh] flex flex-col">
      <DialogHeader>
        <DialogTitle>权限配置</DialogTitle>
        <DialogDescription>
          为角色 <Badge variant="secondary">{{ formValue.name }}</Badge> 分配操作权限
        </DialogDescription>
      </DialogHeader>

      <div class="flex-1 flex flex-col gap-4 overflow-hidden py-4">
        <!-- Search -->
        <div class="relative shrink-0">
          <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
          <Input v-model="searchText" placeholder="搜索权限名称或编码..." class="pl-9" />
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <!-- Permission Groups -->
        <div v-else class="flex-1 overflow-auto rounded-md border min-h-0">
          <div
            v-if="filteredGroups.length === 0"
            class="flex items-center justify-center py-8 text-muted-foreground"
          >
            暂无权限数据
          </div>
          <div v-else class="divide-y">
            <div v-for="group in filteredGroups" :key="group.id" class="p-3">
              <div class="flex items-center gap-2 mb-2">
                <Button
                  variant="ghost"
                  size="icon-sm"
                  class="size-4 shrink-0 rounded-sm"
                  :aria-label="`${isGroupExpanded(group.id) ? '收起' : '展开'}${group.name}`"
                  @click="toggleGroupExpand(group.id)"
                >
                  <ChevronRight
                    class="h-4 w-4 transition-transform"
                    :class="{ 'rotate-90': isGroupExpanded(group.id) }"
                  />
                </Button>
                <Checkbox
                  :model-value="isGroupChecked(group)"
                  :indeterminate="isGroupIndeterminate(group)"
                  @update:model-value="(val: boolean) => toggleGroup(group, val)"
                />
                <Label class="font-medium cursor-pointer" @click="toggleGroupExpand(group.id)">
                  {{ group.name }}
                </Label>
                <Badge variant="outline" class="text-xs">
                  {{ getGroupCheckedCount(group) }}/{{ getGroupPermissions(group).length }}
                </Badge>
              </div>
              <div v-if="isGroupExpanded(group.id)" class="pl-6 grid grid-cols-3 gap-2">
                <div
                  v-for="perm in getGroupPermissions(group)"
                  :key="perm.code"
                  class="flex items-center gap-2 p-2 rounded-md hover:bg-muted/50"
                >
                  <Checkbox
                    :model-value="checkedCodesMap.get(perm.code) === true"
                    @update:model-value="(val: boolean) => togglePermission(perm.code, val)"
                  />
                  <Label class="text-sm cursor-pointer truncate">
                    {{ perm.name }}
                  </Label>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Import Panel -->
        <div
          v-if="showImportSelect"
          class="flex items-center gap-2 p-3 border rounded-md bg-muted/30 flex-shrink-0"
        >
          <TreeSelect
            v-model="importRoleId"
            :options="roleOptions"
            key-field="id"
            label-field="name"
            children-field="children"
            placeholder="选择要导入权限的角色"
            clearable
            class="flex-1"
          />
          <Button variant="outline" size="sm" @click="showImportSelect = false">取消</Button>
          <Button size="sm" @click="handleImportConfirm">导入</Button>
        </div>
      </div>

      <DialogFooter class="flex-col gap-3 sm:flex-row sm:justify-between">
        <div class="flex items-center gap-2">
          <Button variant="ghost" size="sm" @click="showImportSelect = true">
            <Import class="w-4 h-4 mr-1" />
            导入权限
          </Button>
          <Button variant="ghost" size="sm" @click="checkedAllHandle">
            <component :is="checkedAll ? MinusCircle : CheckCircle" class="w-4 h-4 mr-1" />
            {{ checkedAll ? '取消全选' : '全部选择' }}
          </Button>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-sm text-muted-foreground">
            已选 <Badge variant="secondary" class="font-mono">{{ checkedCodes.size }}</Badge> 项
          </span>
          <Button :disabled="formBtnLoading" @click="confirmForm">确定</Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import { Checkbox } from '@/components/ui/checkbox';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { TreeSelect } from '@/components/tree-select';
import { Search, Import, CheckCircle, MinusCircle, ChevronRight } from 'lucide-vue-next';
import { assignPermissions, getRolePermissions, listRoles } from '@/api/core/v1/role';
import { listPermissions } from '@/api/core/v1/permission';
import { listPermissionGroups } from '@/api/core/v1/permission';
import { State, newState } from '@/views/core/role/model';
import type { Permission, PermissionGroup } from '@/api/types/core/v1/permission';

const emit = defineEmits(['reloadTable']);
const loading = ref(false);
const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formBtnLoading = ref(false);
const searchText = ref('');
const showImportSelect = ref(false);
const importRoleId = ref<string | number | null>(null);
const roleOptions = ref<State[]>([]);

const permissionGroups = ref<PermissionGroup[]>([]);
const permissions = ref<Permission[]>([]);
const checkedCodes = ref<Set<string>>(new Set()); // 使用权限code作为唯一标识
const expandedGroups = ref<Set<string>>(new Set()); // 展开的分组

// checked 状态 Map（用于模板渲染，确保响应式追踪）
const checkedCodesMap = computed(() => {
  const map = new Map<string, boolean>();
  checkedCodes.value.forEach((code) => {
    map.set(code, true);
  });
  return map;
});

const checkedAll = computed(() => {
  if (permissions.value.length === 0) return false;
  return permissions.value.every((p) => checkedCodes.value.has(p.code));
});

const filteredGroups = computed(() => {
  if (!searchText.value) return permissionGroups.value;
  const search = searchText.value.toLowerCase();
  return permissionGroups.value.filter((group) => {
    const groupName = group.name.toLowerCase();
    if (groupName.includes(search)) return true;
    const groupPerms = getGroupPermissions(group);
    return groupPerms.some(
      (p) => p.name.toLowerCase().includes(search) || p.code.toLowerCase().includes(search)
    );
  });
});

function isGroupExpanded(groupId: string): boolean {
  return expandedGroups.value.has(groupId);
}

function toggleGroupExpand(groupId: string) {
  const newSet = new Set(expandedGroups.value);
  if (newSet.has(groupId)) {
    newSet.delete(groupId);
  } else {
    newSet.add(groupId);
  }
  expandedGroups.value = newSet;
}

function getGroupPermissions(group: PermissionGroup): Permission[] {
  return permissions.value.filter((p) => p.group_id === group.id);
}

function getGroupCheckedCount(group: PermissionGroup): number {
  const groupPerms = getGroupPermissions(group);
  return groupPerms.filter((p) => checkedCodes.value.has(p.code)).length;
}

function isGroupChecked(group: PermissionGroup): boolean {
  const groupPerms = getGroupPermissions(group);
  return groupPerms.length > 0 && groupPerms.every((p) => checkedCodes.value.has(p.code));
}

function isGroupIndeterminate(group: PermissionGroup): boolean {
  const groupPerms = getGroupPermissions(group);
  const checkedCount = groupPerms.filter((p) => checkedCodes.value.has(p.code)).length;
  return checkedCount > 0 && checkedCount < groupPerms.length;
}

function toggleGroup(group: PermissionGroup, checked: boolean) {
  const groupPerms = getGroupPermissions(group);
  const newSet = new Set(checkedCodes.value);
  if (checked) {
    // 选中分组时，选中该分组下的所有权限并展开分组
    groupPerms.forEach((p) => newSet.add(p.code));
    // 自动展开分组
    const expandedSet = new Set(expandedGroups.value);
    expandedSet.add(String(group.id));
    expandedGroups.value = expandedSet;
  } else {
    groupPerms.forEach((p) => newSet.delete(p.code));
  }
  checkedCodes.value = newSet;
}

function togglePermission(code: string, checked: boolean) {
  const newSet = new Set(checkedCodes.value);
  if (checked) {
    newSet.add(code);
  } else {
    newSet.delete(code);
  }
  checkedCodes.value = newSet;
}

function checkedAllHandle() {
  if (checkedAll.value) {
    checkedCodes.value = new Set();
  } else {
    checkedCodes.value = new Set(permissions.value.map((p) => p.code));
  }
}

async function handleImportConfirm() {
  if (!importRoleId.value) {
    toast.error('请选择要导入的角色');
    return;
  }
  showImportSelect.value = false;
  await loadRolePermissions(importRoleId.value);
  toast.success('导入成功，提交后生效');
}

async function loadPermissions() {
  const [groupRes, permRes] = await Promise.all([
    listPermissionGroups({ page: 1, page_size: 1000 }),
    listPermissions({ page: 1, page_size: 1000 }),
  ]);
  permissionGroups.value = groupRes?.items || [];
  permissions.value = permRes?.items || [];
}

async function loadRolePermissions(roleId: string | number) {
  const res = await getRolePermissions(roleId);
  checkedCodes.value = new Set(res?.codes || []);
}

async function loadRoleOptions() {
  const res = await listRoles({ page: 1, page_size: 1000 });
  const list = (res?.items || []).map((item) =>
    Object.assign({}, item, {
      createdAt: item.created_at,
      updatedAt: item.updated_at,
    })
  );
  roleOptions.value = convertListToTree(list);
}

function convertListToTree(list: any[]): any[] {
  const map: Record<string, number> = {};
  const roots: any[] = [];
  const nodes: any[] = [];

  list.forEach((item, index) => {
    const node = { ...item, children: [] };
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

function confirmForm() {
  formBtnLoading.value = true;
  assignPermissions(formValue.value.id, Array.from(checkedCodes.value))
    .then(() => {
      toast.success('操作成功');
      closeForm();
      emit('reloadTable');
    })
    .catch((error) => {
      toast.error(error.message || '操作失败');
    })
    .finally(() => {
      formBtnLoading.value = false;
    });
}

function closeForm() {
  showModal.value = false;
}

async function openModal(record: Recordable) {
  loading.value = true;
  showModal.value = true;
  formValue.value = newState(record);
  searchText.value = '';
  showImportSelect.value = false;
  importRoleId.value = null;
  expandedGroups.value = new Set(); // 默认折叠所有分组
  await Promise.all([loadPermissions(), loadRolePermissions(record.id), loadRoleOptions()]);
  loading.value = false;
}

defineExpose({
  openModal,
});
</script>
