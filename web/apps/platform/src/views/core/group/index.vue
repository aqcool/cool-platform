<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  Building2,
  ChevronDown,
  ChevronRight,
  EllipsisVertical,
  FolderPlus,
  Pencil,
  Plus,
  Search,
  Trash2,
  UserCheck,
  Users,
} from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { listAccounts } from '@cool/api/polaris/v1/account';
import { deleteGroup, listGroups, updateGroup, type UserGroup } from '@cool/api/polaris/v1/group';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Input } from '@cool/ui/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Switch } from '@cool/ui/components/ui/switch';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { TreeSelect } from '@cool/ui/components/tree-select';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { usePermission } from '@cool/shared/composables/usePermission';
import EditGroup from './edit.vue';
import GroupMembersTab from './components/GroupMembersTab.vue';
import GroupRolesTab from './components/GroupRolesTab.vue';
import ResourceAuditLog from '../audit/components/ResourceAuditLog.vue';

type GroupDetailTab = 'members' | 'attributes' | 'roles' | 'events';
type TreeNode = UserGroup & { children: TreeNode[] };
type FlatNode = { node: TreeNode; level: number; hasChildren: boolean };

const GROUP_TABS: Array<{ key: GroupDetailTab; label: string }> = [
  { key: 'members', label: '组成员' },
  { key: 'roles', label: '角色映射' },
  { key: 'attributes', label: '属性' },
  { key: 'events', label: '操作日志' },
];

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const { hasPermission } = usePermission();

const canCreate = computed(() => hasPermission(['core.group.create_group']));
const canUpdate = computed(() => hasPermission(['core.group.update_group']));
const canDelete = computed(() => hasPermission(['core.group.delete_group']));

const loading = ref(false);
const groups = ref<UserGroup[]>([]);
const leaderOptions = ref<Array<{ value: string; label: string }>>([]);
const searchKeyword = ref('');
const typeFilter = ref<'all' | 'org' | 'group'>('all');
const expandedIds = ref<Set<string>>(new Set());
const selectedGroupId = ref<string>('');
const activeTab = ref<GroupDetailTab>('members');
const visitedTabs = reactive(new Set<GroupDetailTab>(['members']));

const editRef = ref<InstanceType<typeof EditGroup> | null>(null);

const groupById = computed(() => {
  const map = new Map<string, UserGroup>();
  for (const g of groups.value) {
    map.set(String(g.id), g);
  }
  return map;
});

function buildTree(list: UserGroup[]): TreeNode[] {
  const map = new Map<string, TreeNode>();
  const nodes: TreeNode[] = list.map((item) => {
    const node: TreeNode = { ...item, children: [] };
    map.set(String(item.id), node);
    return node;
  });

  const roots: TreeNode[] = [];
  for (const node of nodes) {
    const pid = String(node.parent_id || '0');
    const parent = pid !== '0' ? map.get(pid) : undefined;
    if (parent && parent.id !== node.id) {
      parent.children.push(node);
    } else {
      roots.push(node);
    }
  }
  return roots;
}

const treeRoots = computed(() => buildTree(groups.value));

function matchGroup(item: UserGroup, kw: string): boolean {
  if (typeFilter.value !== 'all' && (item.type || 'group') !== typeFilter.value) {
    return false;
  }
  if (!kw) return true;
  return [item.name, item.code, item.leader_name, item.description].some((text) =>
    text?.toLowerCase().includes(kw)
  );
}

const visibleTreeNodes = computed<FlatNode[]>(() => {
  const kw = searchKeyword.value.trim().toLowerCase();
  const hasFilter = Boolean(kw) || typeFilter.value !== 'all';
  const result: FlatNode[] = [];

  const filterSubtree = (node: TreeNode): TreeNode | null => {
    const childMatches = node.children
      .map(filterSubtree)
      .filter((child): child is TreeNode => child !== null);
    if (matchGroup(node, kw) || childMatches.length > 0) {
      return { ...node, children: childMatches };
    }
    return null;
  };

  const displayRoots = hasFilter
    ? treeRoots.value.map(filterSubtree).filter((n): n is TreeNode => n !== null)
    : treeRoots.value;

  const walk = (nodes: TreeNode[], level: number) => {
    for (const node of nodes) {
      const hasChildren = node.children.length > 0;
      result.push({ node, level, hasChildren });
      if (hasChildren && (hasFilter || expandedIds.value.has(String(node.id)))) {
        walk(node.children, level + 1);
      }
    }
  };
  walk(displayRoots, 0);
  return result;
});

const selectedGroup = computed<UserGroup | null>(() => {
  if (!selectedGroupId.value) return null;
  return groupById.value.get(selectedGroupId.value) || null;
});

const breadcrumbs = computed<UserGroup[]>(() => {
  const chain: UserGroup[] = [];
  const seen = new Set<string>();
  let curr = selectedGroup.value;
  while (curr && !seen.has(String(curr.id))) {
    seen.add(String(curr.id));
    chain.unshift(curr);
    const pid = String(curr.parent_id || '0');
    curr = pid !== '0' ? groupById.value.get(pid) || null : null;
  }
  return chain;
});

// 属性表单中的上级选择器树（排除自己及所有子孙节点，防止成环）
const parentSelectTree = computed(() => {
  const selfId = selectedGroupId.value;
  const blocked = new Set<string>();
  if (selfId) {
    const queue = [selfId];
    const childrenMap = new Map<string, string[]>();
    for (const g of groups.value) {
      const pid = String(g.parent_id || '0');
      if (pid !== '0') {
        const list = childrenMap.get(pid) || [];
        list.push(String(g.id));
        childrenMap.set(pid, list);
      }
    }
    while (queue.length > 0) {
      const id = queue.shift()!;
      if (blocked.has(id)) continue;
      blocked.add(id);
      for (const cid of childrenMap.get(id) || []) {
        queue.push(cid);
      }
    }
  }

  const convert = (nodes: TreeNode[]): Array<{ id: string; name: string; children?: any[] }> =>
    nodes
      .filter((n) => !blocked.has(String(n.id)))
      .map((n) => {
        const children = convert(n.children);
        return children.length > 0
          ? { id: String(n.id), name: n.name, children }
          : { id: String(n.id), name: n.name };
      });
  return convert(treeRoots.value);
});

function expandAncestors(targetId: string) {
  const next = new Set(expandedIds.value);
  let cursor = groupById.value.get(targetId);
  const visited = new Set<string>();
  while (cursor && String(cursor.parent_id || '0') !== '0') {
    const pid = String(cursor.parent_id);
    if (visited.has(pid)) break;
    visited.add(pid);
    next.add(pid);
    cursor = groupById.value.get(pid);
  }
  expandedIds.value = next;
}

function toggleExpand(id: string) {
  const next = new Set(expandedIds.value);
  if (next.has(id)) next.delete(id);
  else next.add(id);
  expandedIds.value = next;
}

async function loadLeaders() {
  try {
    const res = await listAccounts({ page: 1, page_size: 500, filter: 'status=1' });
    leaderOptions.value = (res.items || []).map((acc: Account) => {
      const display = acc.real_name || acc.name || acc.username;
      return {
        value: String(acc.id),
        label: display !== acc.username ? `${display} (@${acc.username})` : acc.username,
      };
    });
  } catch {
    leaderOptions.value = [];
  }
}

async function loadGroups(preferredId?: string) {
  loading.value = true;
  try {
    const res = await listGroups({ page: 1, page_size: 500 });
    const list = res.items || [];
    groups.value = list;

    if (expandedIds.value.size === 0) {
      const initialExpanded = new Set<string>();
      for (const g of list) {
        if (String(g.parent_id || '0') === '0') {
          initialExpanded.add(String(g.id));
        }
      }
      expandedIds.value = initialExpanded;
    }

    const queryId = preferredId || String(route.query.groupId || '');
    const byId = new Set(list.map((item) => String(item.id)));
    if (queryId && byId.has(queryId)) {
      selectedGroupId.value = queryId;
      expandAncestors(queryId);
    } else if (!selectedGroupId.value || !byId.has(selectedGroupId.value)) {
      selectedGroupId.value = list[0] ? String(list[0].id) : '';
    }
  } catch (error: any) {
    toast.error(error?.message || '加载用户组列表失败');
  } finally {
    loading.value = false;
  }
}

function selectGroupById(id: string) {
  if (!id) return;
  selectedGroupId.value = id;
  expandAncestors(id);
  if (String(route.query.groupId || '') !== id) {
    void router.replace({ query: { ...route.query, groupId: id } });
  }
}

function setDetailTab(tab: GroupDetailTab) {
  activeTab.value = tab;
  visitedTabs.add(tab);
}

watch(
  () => route.query.groupId,
  (val) => {
    const id = val ? String(val) : '';
    if (id && id !== selectedGroupId.value && groupById.value.has(id)) {
      selectedGroupId.value = id;
      expandAncestors(id);
    }
  }
);

function handleCreate(parentId?: string) {
  editRef.value?.openModal(null, parentId);
}

function handleEditModal(group: UserGroup) {
  editRef.value?.openModal(group);
}

async function handleDelete(group: UserGroup) {
  const ok = await confirm.show({
    title: '确认删除',
    content: `确定要删除用户组「${group.name}」吗？组内成员将立即失去通过该组继承的角色权限与应用访问权限。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!ok) return;

  try {
    await deleteGroup(group.id);
    toast.success('删除成功');
    if (selectedGroupId.value === String(group.id)) {
      selectedGroupId.value = '';
    }
    await loadGroups();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

// 属性表单
const attrSaving = ref(false);
const attrForm = reactive({
  name: '',
  code: '',
  type: 'group' as 'org' | 'group',
  parent_id: null as string | null,
  leader_id: '0',
  description: '',
  sort: 0,
  status: 1,
});

function syncAttrForm(group: UserGroup | null) {
  if (!group) return;
  attrForm.name = group.name || '';
  attrForm.code = group.code || '';
  attrForm.type = group.type === 'org' ? 'org' : 'group';
  attrForm.parent_id =
    group.parent_id && String(group.parent_id) !== '0' ? String(group.parent_id) : null;
  attrForm.leader_id =
    group.leader_id && String(group.leader_id) !== '0' ? String(group.leader_id) : '0';
  attrForm.description = group.description || '';
  attrForm.sort = Number(group.sort || 0);
  attrForm.status = Number(group.status || 1);
}

watch(
  selectedGroup,
  (group) => {
    syncAttrForm(group);
  },
  { immediate: true }
);

const attrDirty = computed(() => {
  const g = selectedGroup.value;
  if (!g) return false;
  const gParent = g.parent_id && String(g.parent_id) !== '0' ? String(g.parent_id) : null;
  const gLeader = g.leader_id && String(g.leader_id) !== '0' ? String(g.leader_id) : '0';
  return (
    attrForm.name.trim() !== (g.name || '') ||
    attrForm.code.trim() !== (g.code || '') ||
    attrForm.type !== (g.type === 'org' ? 'org' : 'group') ||
    (attrForm.parent_id || null) !== gParent ||
    attrForm.leader_id !== gLeader ||
    attrForm.description.trim() !== (g.description || '') ||
    Number(attrForm.sort || 0) !== Number(g.sort || 0) ||
    attrForm.status !== Number(g.status || 1)
  );
});

async function saveAttributes() {
  const g = selectedGroup.value;
  if (!g) return;
  if (!attrForm.name.trim() || !attrForm.code.trim()) {
    toast.error('用户组名称和编码不能为空');
    return;
  }

  attrSaving.value = true;
  try {
    await updateGroup(g.id, {
      name: attrForm.name.trim(),
      code: attrForm.code.trim(),
      type: attrForm.type,
      parent_id: attrForm.parent_id || '0',
      leader_id: attrForm.leader_id && attrForm.leader_id !== '0' ? attrForm.leader_id : '0',
      description: attrForm.description.trim(),
      sort: Number(attrForm.sort || 0),
      status: attrForm.status,
    });
    toast.success('保存成功');
    await loadGroups(String(g.id));
  } catch (error: any) {
    toast.error(error?.message || '保存失败');
  } finally {
    attrSaving.value = false;
  }
}

onMounted(() => {
  void Promise.all([loadGroups(), loadLeaders()]);
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <div
      class="grid min-h-0 flex-1 grid-cols-1 overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface lg:grid-cols-[280px_minmax(0,1fr)]"
    >
      <!-- 左侧层级用户组树 -->
      <aside class="flex min-h-0 flex-col border-b border-[var(--hairline)] bg-muted/15 lg:border-b-0 lg:border-r">
        <div class="flex shrink-0 flex-col gap-2 border-b border-[var(--hairline)] p-3">
          <div class="flex items-center gap-2">
            <div class="relative min-w-0 flex-1">
              <Search class="pointer-events-none absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
              <Input
                v-model="searchKeyword"
                placeholder="搜索组织 / 用户组"
                class="h-8 bg-surface pl-8 text-xs"
              />
            </div>
            <Button
              v-if="canCreate"
              variant="outline"
              size="icon"
              class="size-8 shrink-0 bg-surface"
              title="新建根用户组"
              aria-label="新建根用户组"
              @click="handleCreate()"
            >
              <Plus class="size-3.5" />
            </Button>
          </div>

          <div class="grid grid-cols-3 gap-1 rounded-md border border-[var(--hairline)] bg-background/70 p-0.5 text-[11px]">
            <button
              type="button"
              class="rounded py-1 font-medium transition-colors"
              :class="typeFilter === 'all' ? 'bg-surface text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
              @click="typeFilter = 'all'"
            >
              全部
            </button>
            <button
              type="button"
              class="rounded py-1 font-medium transition-colors"
              :class="typeFilter === 'org' ? 'bg-surface text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
              @click="typeFilter = 'org'"
            >
              组织节点
            </button>
            <button
              type="button"
              class="rounded py-1 font-medium transition-colors"
              :class="typeFilter === 'group' ? 'bg-surface text-foreground shadow-2xs' : 'text-muted-foreground hover:text-foreground'"
              @click="typeFilter = 'group'"
            >
              用户组
            </button>
          </div>
        </div>

        <div class="min-h-0 flex-1 space-y-0.5 overflow-y-auto p-2">
          <div v-if="loading && groups.length === 0" class="px-2 py-8 text-center text-xs text-muted-foreground">
            加载用户组中...
          </div>
          <div v-else-if="visibleTreeNodes.length === 0" class="px-2 py-8 text-center text-xs text-muted-foreground">
            {{ searchKeyword || typeFilter !== 'all' ? '没有匹配的用户组' : '暂无用户组' }}
          </div>
          <div
            v-for="{ node, level, hasChildren } in visibleTreeNodes"
            v-else
            :key="String(node.id)"
            class="group flex items-center gap-1 rounded-md py-1.5 pr-1.5 text-xs transition-colors"
            :class="
              selectedGroupId === String(node.id)
                ? 'bg-pill-active-bg font-medium text-pill-active-icon'
                : 'text-foreground hover:bg-surface-hover'
            "
            :style="{ paddingLeft: `${8 + level * 14}px` }"
          >
            <button
              v-if="hasChildren"
              type="button"
              class="flex size-4 shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-muted hover:text-foreground"
              aria-label="展开或收起子用户组"
              @click.stop="toggleExpand(String(node.id))"
            >
              <ChevronDown v-if="expandedIds.has(String(node.id)) || searchKeyword || typeFilter !== 'all'" class="size-3.5" />
              <ChevronRight v-else class="size-3.5" />
            </button>
            <span v-else class="size-4 shrink-0" />

            <button
              type="button"
              class="flex min-w-0 flex-1 items-center justify-between gap-2 text-left"
              @click="selectGroupById(String(node.id))"
            >
              <div class="flex min-w-0 flex-1 items-center gap-1.5">
                <Building2
                  v-if="node.type === 'org'"
                  class="size-3.5 shrink-0 text-muted-foreground"
                />
                <Users
                  v-else
                  class="size-3.5 shrink-0 text-muted-foreground"
                />
                <span class="truncate">{{ node.name }}</span>
                <span
                  v-if="node.status !== 1"
                  class="size-1.5 shrink-0 rounded-full bg-destructive"
                  title="已禁用"
                />
              </div>
              <Badge variant="secondary" class="h-5 shrink-0 px-1.5 font-mono text-[10px] font-normal tabular-nums">
                {{ node.member_count ?? 0 }}
              </Badge>
            </button>

            <DropdownMenu v-if="canCreate || canUpdate || canDelete">
              <DropdownMenuTrigger as-child>
                <button
                  type="button"
                  class="flex size-6 shrink-0 items-center justify-center rounded text-muted-foreground opacity-0 transition-opacity hover:bg-muted hover:text-foreground group-hover:opacity-100 data-[state=open]:opacity-100"
                  aria-label="用户组菜单"
                  @click.stop
                >
                  <EllipsisVertical class="size-3.5" />
                </button>
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end" class="w-36">
                <DropdownMenuItem v-if="canCreate" @click="handleCreate(String(node.id))">
                  <FolderPlus class="mr-2 size-3.5" />
                  新建子组
                </DropdownMenuItem>
                <DropdownMenuItem v-if="canUpdate" @click="handleEditModal(node)">
                  <Pencil class="mr-2 size-3.5" />
                  编辑
                </DropdownMenuItem>
                <template v-if="canDelete">
                  <DropdownMenuSeparator />
                  <DropdownMenuItem
                    class="text-destructive focus:text-destructive"
                    @click="handleDelete(node)"
                  >
                    <Trash2 class="mr-2 size-3.5" />
                    删除
                  </DropdownMenuItem>
                </template>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </div>
      </aside>

      <!-- 右侧用户组详情工作台 -->
      <section class="flex min-h-0 flex-col overflow-hidden bg-surface">
        <div
          v-if="!selectedGroup"
          class="flex flex-1 flex-col items-center justify-center gap-2 p-8 text-center"
        >
          <div class="flex size-11 items-center justify-center rounded-full bg-muted text-muted-foreground">
            <Users class="size-5" />
          </div>
          <h3 class="text-sm font-semibold text-foreground">暂无选中的用户组</h3>
          <p class="max-w-sm text-xs text-muted-foreground">
            请从左侧选择组织或用户组查看成员、角色与属性，或新建一个用户组。
          </p>
          <Button v-if="canCreate" size="sm" class="mt-2 h-8 text-xs" @click="handleCreate()">
            <Plus class="mr-1.5 size-3.5" />
            新建用户组
          </Button>
        </div>

        <template v-else>
          <!-- 头部面包屑、标题与操作 -->
          <div class="shrink-0 space-y-2 border-b border-[var(--hairline)] px-5 pt-4">
            <nav class="flex flex-wrap items-center gap-1 text-xs text-muted-foreground" aria-label="用户组路径">
              <span>用户组</span>
              <template v-for="(crumb, idx) in breadcrumbs" :key="String(crumb.id)">
                <ChevronRight class="size-3.5 shrink-0" />
                <button
                  v-if="idx < breadcrumbs.length - 1"
                  type="button"
                  class="transition-colors hover:text-foreground"
                  @click="selectGroupById(String(crumb.id))"
                >
                  {{ crumb.name }}
                </button>
                <span v-else class="text-foreground">{{ crumb.name }}</span>
              </template>
            </nav>

            <div class="flex flex-wrap items-start justify-between gap-3 pb-1">
              <div class="min-w-0 space-y-1">
                <div class="flex flex-wrap items-center gap-2">
                  <h2 class="truncate text-lg font-semibold tracking-tight text-foreground">
                    {{ selectedGroup.name }}
                  </h2>
                  <Badge variant="secondary" class="h-5 px-1.5 text-[11px] font-normal">
                    {{ selectedGroup.type === 'org' ? '组织节点' : '用户组' }}
                  </Badge>
                  <Badge variant="outline" class="h-5 px-1.5 font-mono text-[11px] font-normal">
                    {{ selectedGroup.code }}
                  </Badge>
                  <span
                    v-if="selectedGroup.leader_name"
                    class="inline-flex items-center gap-1 text-xs text-muted-foreground"
                  >
                    <UserCheck class="size-3.5" />
                    负责人：{{ selectedGroup.leader_name }}
                  </span>
                  <Badge
                    v-if="selectedGroup.status !== 1"
                    variant="secondary"
                    class="h-5 px-1.5 text-[11px] font-normal text-destructive"
                  >
                    已禁用
                  </Badge>
                </div>
                <p v-if="selectedGroup.description" class="text-xs text-muted-foreground">
                  {{ selectedGroup.description }}
                </p>
              </div>

              <DropdownMenu v-if="canCreate || canUpdate || canDelete">
                <DropdownMenuTrigger as-child>
                  <Button variant="outline" size="sm" class="h-8 gap-1.5 text-xs">
                    操作
                    <ChevronDown class="size-3.5" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="w-36">
                  <DropdownMenuItem v-if="canCreate" @click="handleCreate(String(selectedGroup.id))">
                    <FolderPlus class="mr-2 size-3.5" />
                    新建子用户组
                  </DropdownMenuItem>
                  <DropdownMenuItem v-if="canUpdate" @click="handleEditModal(selectedGroup)">
                    <Pencil class="mr-2 size-3.5" />
                    弹窗编辑
                  </DropdownMenuItem>
                  <template v-if="canDelete">
                    <DropdownMenuSeparator />
                    <DropdownMenuItem
                      class="text-destructive focus:text-destructive"
                      @click="handleDelete(selectedGroup)"
                    >
                      <Trash2 class="mr-2 size-3.5" />
                      删除用户组
                    </DropdownMenuItem>
                  </template>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>

            <!-- 内层 Tabs -->
            <div class="-mb-px flex items-center gap-5 overflow-x-auto">
              <button
                v-for="tab in GROUP_TABS"
                :key="tab.key"
                type="button"
                class="relative shrink-0 pb-2.5 text-sm font-medium transition-colors"
                :class="
                  activeTab === tab.key
                    ? 'text-pill-active-icon'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="setDetailTab(tab.key)"
              >
                {{ tab.label }}
                <span
                  v-if="activeTab === tab.key"
                  class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
                />
              </button>
            </div>
          </div>

          <!-- Tab 内容区 -->
          <div class="min-h-0 flex-1 overflow-hidden">
            <GroupMembersTab
              v-if="visitedTabs.has('members')"
              v-show="activeTab === 'members'"
              :group-id="String(selectedGroup.id)"
              :group-name="selectedGroup.name"
              :group-disabled="selectedGroup.status !== 1"
              @changed="loadGroups(String(selectedGroup.id))"
            />

            <GroupRolesTab
              v-if="visitedTabs.has('roles')"
              v-show="activeTab === 'roles'"
              :group-id="String(selectedGroup.id)"
              :group-name="selectedGroup.name"
              :group-disabled="selectedGroup.status !== 1"
            />

            <div v-show="activeTab === 'attributes'" class="h-full overflow-y-auto p-6">
              <div class="max-w-xl space-y-4">
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label for="group-attr-name" class="text-xs">
                      名称 <span class="text-destructive">*</span>
                    </Label>
                    <Input id="group-attr-name" v-model="attrForm.name" :disabled="!canUpdate" class="h-8 text-xs" />
                  </div>
                  <div class="space-y-1.5">
                    <Label for="group-attr-code" class="text-xs">
                      编码 <span class="text-destructive">*</span>
                    </Label>
                    <Input id="group-attr-code" v-model="attrForm.code" :disabled="!canUpdate" class="h-8 font-mono text-xs" />
                  </div>
                </div>

                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label class="text-xs">类型</Label>
                    <Select v-model="attrForm.type" :disabled="!canUpdate">
                      <SelectTrigger class="h-8 text-xs">
                        <SelectValue />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="org">组织节点（如部门/团队）</SelectItem>
                        <SelectItem value="group">用户组（跨部门协作/授权）</SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div class="space-y-1.5">
                    <Label class="text-xs">上级用户组</Label>
                    <TreeSelect
                      v-model="attrForm.parent_id"
                      :options="parentSelectTree"
                      key-field="id"
                      label-field="name"
                      children-field="children"
                      clearable
                      placeholder="无（作为根节点）"
                      :disabled="!canUpdate"
                      class="w-full"
                    />
                  </div>
                </div>

                <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                  <div class="space-y-1.5">
                    <Label class="text-xs">负责人（可选）</Label>
                    <Select v-model="attrForm.leader_id" :disabled="!canUpdate">
                      <SelectTrigger class="h-8 text-xs">
                        <SelectValue placeholder="未设置负责人" />
                      </SelectTrigger>
                      <SelectContent>
                        <SelectItem value="0">未设置</SelectItem>
                        <SelectItem
                          v-for="item in leaderOptions"
                          :key="item.value"
                          :value="item.value"
                        >
                          {{ item.label }}
                        </SelectItem>
                      </SelectContent>
                    </Select>
                  </div>
                  <div class="space-y-1.5">
                    <Label for="group-attr-sort" class="text-xs">排序</Label>
                    <NumberField
                      id="group-attr-sort"
                      v-model="attrForm.sort"
                      :min="0"
                      :disabled="!canUpdate"
                      :format-options="{ useGrouping: false }"
                    >
                      <NumberFieldContent>
                        <NumberFieldDecrement />
                        <NumberFieldInput class="h-8 text-xs" />
                        <NumberFieldIncrement />
                      </NumberFieldContent>
                    </NumberField>
                  </div>
                </div>

                <div class="space-y-1.5">
                  <Label for="group-attr-desc" class="text-xs">描述</Label>
                  <Textarea
                    id="group-attr-desc"
                    v-model="attrForm.description"
                    placeholder="说明该用户组的用途或成员范围（可选）"
                    :disabled="!canUpdate"
                    class="h-24 resize-none text-xs"
                  />
                </div>

                <div class="flex items-center justify-between rounded-lg border border-[var(--hairline)] px-4 py-3">
                  <div>
                    <div class="text-xs font-medium text-foreground">启用状态</div>
                    <div class="text-[11px] text-muted-foreground">
                      禁用后该用户组的角色与应用授权将暂不生效
                    </div>
                  </div>
                  <Switch
                    :model-value="attrForm.status === 1"
                    :disabled="!canUpdate"
                    @update:model-value="(val) => (attrForm.status = val ? 1 : 2)"
                  />
                </div>

                <div v-if="canUpdate" class="flex items-center gap-2 pt-2">
                  <Button size="sm" class="h-8 text-xs" :disabled="!attrDirty || attrSaving" @click="saveAttributes">
                    {{ attrSaving ? '保存中...' : '保存' }}
                  </Button>
                  <Button
                    variant="outline"
                    size="sm"
                    class="h-8 text-xs"
                    :disabled="!attrDirty || attrSaving"
                    @click="syncAttrForm(selectedGroup)"
                  >
                    重置
                  </Button>
                </div>
              </div>
            </div>

            <div v-if="visitedTabs.has('events')" v-show="activeTab === 'events'" class="flex h-full min-h-0 flex-col">
              <ResourceAuditLog
                target-type="group"
                :target-id="selectedGroupId"
                :active="activeTab === 'events'"
                empty-text="暂无该用户组的变更记录"
              />
            </div>
          </div>
        </template>
      </section>
    </div>

    <EditGroup
      ref="editRef"
      :groups="groups"
      :leader-options="leaderOptions"
      @reload-table="() => loadGroups(selectedGroupId || undefined)"
    />
  </div>
</template>