<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-[600px] max-h-[85vh] flex flex-col">
      <DialogHeader>
        <DialogTitle>菜单权限配置</DialogTitle>
        <DialogDescription>
          为角色 <Badge variant="secondary">{{ formValue.name }}</Badge> 分配菜单访问权限
        </DialogDescription>
      </DialogHeader>

      <div class="flex-1 flex flex-col gap-4 overflow-hidden py-4">
        <!-- Search & Cascade Toggle -->
        <div class="flex items-center gap-4 flex-shrink-0">
          <div class="relative flex-1">
            <Search class="absolute left-3 top-1/2 -translate-y-1/2 w-4 h-4 text-muted-foreground" />
            <Input v-model="pattern" placeholder="搜索菜单名称或权限路径..." class="pl-9" />
          </div>
          <div class="flex items-center gap-2">
            <Label class="text-sm text-muted-foreground">父子联动</Label>
            <Switch v-model="cascade" />
          </div>
        </div>

        <!-- Loading -->
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <!-- Tree -->
        <div v-else class="flex-1 overflow-auto rounded-md border min-h-0">
          <TreeView
            ref="treeRef"
            v-model="checkedKeys"
            :options="treeData"
            :expanded="expandedKeys"
            :search-text="pattern"
            :cascade="cascade"
            key-field="id"
            label-field="title"
            children-field="children"
            checkable
            selectable
            default-expand-all
            class="h-full"
            @update:expanded="onExpandedKeys"
          />
        </div>

        <!-- Import Panel -->
        <div
          v-if="showImportSelect"
          class="flex items-center gap-2 p-3 border rounded-md bg-muted/30 flex-shrink-0"
        >
          <TreeSelect
            v-model="importRoleId"
            :options="editRoleOption"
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
          <Button variant="ghost" size="sm" @click="packHandle">
            <component :is="expandedKeys.length ? FolderOpen : Folder" class="w-4 h-4 mr-1" />
            {{ expandedKeys.length ? '全部收起' : '全部展开' }}
          </Button>
          <Button variant="ghost" size="sm" @click="checkedAllHandle">
            <component :is="checkedAll ? MinusCircle : CheckCircle" class="w-4 h-4 mr-1" />
            {{ checkedAll ? '取消全选' : '全部选择' }}
          </Button>
        </div>
        <div class="flex items-center gap-2">
          <span class="text-sm text-muted-foreground">
            已选 <Badge variant="secondary" class="font-mono">{{ checkedKeys.length }}</Badge> 项
          </span>
          <Button :disabled="formBtnLoading" @click="confirmForm">确定</Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { computed, nextTick, ref } from 'vue';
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
import { Spinner } from '@/components/ui/spinner';
import { Switch } from '@/components/ui/switch';
import { Label } from '@/components/ui/label';
import { TreeView } from '@/components/tree-view';
import { TreeSelect } from '@/components/tree-select';
import { Search, Import, Folder, FolderOpen, CheckCircle, MinusCircle } from 'lucide-vue-next';
import { getRoleMenus, assignMenus, listRoles } from '@/api/core/v1/role';
import { getAllExpandKeys } from '@/utils';
import { listMenus } from '@/api/core/v1/menu';
import { State, newState } from '@/views/core/role/model';

const emit = defineEmits(['reloadTable']);
const loading = ref(false);
const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formBtnLoading = ref(false);
const rawRoleOption = ref<State[]>([]);
const checkedAll = ref(false);
const cascade = ref(true); // 父子联动开关
const treeData = ref<any[]>([]);
const expandedKeys = ref<(string | number)[]>([]);
const checkedKeys = ref<(string | number)[]>([]);
const pattern = ref('');
const showImportSelect = ref(false);
const importRoleId = ref<string | number | null>(null);
const treeRef = ref<InstanceType<typeof TreeView>>();

const editRoleOption = computed<State[]>(() => {
  if (!rawRoleOption.value) return [];
  return rawRoleOption.value.filter((item) => item.id !== formValue.value.id);
});

function confirmForm() {
  formBtnLoading.value = true;
  assignMenus(formValue.value.id, checkedKeys.value)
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

function onExpandedKeys(keys: (string | number)[]) {
  expandedKeys.value = keys;
}

function packHandle() {
  if (expandedKeys.value.length) {
    expandedKeys.value = [];
    treeRef.value?.collapseAll();
  } else {
    expandedKeys.value = getAllExpandKeys(treeData.value) as [];
    treeRef.value?.expandAll();
  }
}

async function checkedAllHandle() {
  if (!checkedAll.value) {
    treeRef.value?.checkAll();
    await nextTick();
    checkedAll.value = true;
  } else {
    treeRef.value?.uncheckAll();
    await nextTick();
    checkedAll.value = false;
  }
}

async function handleImportConfirm() {
  if (!importRoleId.value) {
    toast.error('请选择要导入的角色');
    return;
  }
  showImportSelect.value = false;
  await getPermissions(importRoleId.value);
  toast.success('导入成功，提交后生效');
}

async function loadMenuList() {
  const menuSet = await listMenus();
  treeData.value = menuSet.items;
  expandedKeys.value = getAllExpandKeys(treeData.value) as [];
}

async function getPermissions(id: string | number) {
  checkedKeys.value = [];
  checkedAll.value = false;
  const res = await getRoleMenus(id);
  // 从菜单树中提取所有ID
  const menuIds: (string | number)[] = [];
  function extractIds(nodes: any[]) {
    for (const node of nodes) {
      menuIds.push(node.id);
      if (node.children?.length) {
        extractIds(node.children);
      }
    }
  }
  extractIds(res.items || []);
  checkedKeys.value = menuIds.map(String);
}

async function loadDataList() {
  const res = await listRoles({ page: 1, page_size: 1000 });
  const list = (res?.items || []).map((item) =>
    Object.assign({}, item, {
      createdAt: item.created_at,
      updatedAt: item.updated_at,
    })
  );
  rawRoleOption.value = convertListToTree(list);
}

// 列表转树形结构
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

async function openModal(record: Recordable) {
  loading.value = true;
  showModal.value = true;
  formValue.value = newState(record);
  await loadMenuList();
  await getPermissions(record.id);
  await loadDataList();
  loading.value = false;
}

defineExpose({
  openModal,
});
</script>
