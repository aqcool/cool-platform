<script lang="ts" setup>
import {
  Book,
  ChevronDown,
  ChevronRight,
  Pencil,
  Plus,
  Search,
  Trash2,
} from 'lucide-vue-next';

import { computed, defineComponent, h, onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { deleteDictType, listDictTypes } from '@/api/core/v1/dict';
import { useConfirm } from '@/composables/useConfirm';
import { DictType } from './model';
import DictData from './dict-data.vue';
import EditType from './edit-type.vue';

const TreeItem = defineComponent({
  name: 'TreeItem',
  props: {
    item: { type: Object, required: true },
    depth: { type: Number, default: 0 },
    selectedId: { type: [String, Number], default: 0 },
    expandedKeys: { type: Set, default: () => new Set() },
  },
  emits: ['select', 'toggle', 'add-child', 'edit', 'delete'],
  setup(props, { emit }) {
    const hasChildren = computed(() => props.item.children && props.item.children.length > 0);
    const isExpanded = computed(() => props.expandedKeys.has(String(props.item.id)));
    const isSelected = computed(() => String(props.selectedId) === String(props.item.id));

    return () => [
      h(
        'div',
        {
          class: `group flex cursor-pointer items-center gap-1 rounded-md px-3 py-2 text-sm transition-colors ${isSelected.value ? 'bg-primary/10 text-primary' : 'hover:bg-muted'}`,
          style: { paddingLeft: `${props.depth * 16 + 12}px` },
          onClick: () => emit('select', props.item),
        },
        [
          hasChildren.value
            ? h(
                Button,
                {
                  variant: 'ghost',
                  size: 'icon',
                  class: 'h-4 w-4 p-0',
                  onClick: (e: Event) => {
                    e.stopPropagation();
                    emit('toggle', props.item.id);
                  },
                },
                {
                  default: () =>
                    h(isExpanded.value ? ChevronDown : ChevronRight, {
                      class: 'h-3 w-3',
                    }),
                }
              )
            : h('span', { class: 'w-4' }),
          h('span', { class: 'flex-1 truncate' }, props.item.name),
          h(
            'div',
            {
              class: 'hidden gap-0.5 group-hover:flex',
              onClick: (e: Event) => e.stopPropagation(),
            },
            [
              h(
                Button,
                {
                  variant: 'ghost',
                  size: 'icon',
                  class: 'h-6 w-6',
                  title: '添加子类型',
                  onClick: () => emit('add-child', props.item),
                },
                { default: () => h(Plus, { class: 'h-3.5 w-3.5' }) }
              ),
              h(
                Button,
                {
                  variant: 'ghost',
                  size: 'icon',
                  class: 'h-6 w-6',
                  title: '编辑',
                  onClick: () => emit('edit', props.item),
                },
                { default: () => h(Pencil, { class: 'h-3.5 w-3.5' }) }
              ),
              h(
                Button,
                {
                  variant: 'ghost',
                  size: 'icon',
                  class: 'h-6 w-6 text-destructive hover:text-destructive',
                  title: '删除',
                  onClick: () => emit('delete', props.item),
                },
                { default: () => h(Trash2, { class: 'h-3.5 w-3.5' }) }
              ),
            ]
          ),
        ]
      ),
      hasChildren.value && isExpanded.value
        ? props.item.children.map((child: DictType) =>
            h(TreeItem, {
              key: child.id,
              item: child,
              depth: props.depth + 1,
              selectedId: props.selectedId,
              expandedKeys: props.expandedKeys,
              onSelect: (item: DictType) => emit('select', item),
              onToggle: (id: string | number) => emit('toggle', id),
              onAddChild: (item: DictType) => emit('add-child', item),
              onEdit: (item: DictType) => emit('edit', item),
              onDelete: (item: DictType) => emit('delete', item),
            })
          )
        : null,
    ];
  },
});

const confirm = useConfirm();
const editTypeRef = ref<InstanceType<typeof EditType> | null>(null);

const loading = ref(false);
const searchPattern = ref('');
const treeData = ref<DictType[]>([]);
const selectedTypeId = ref<string | number>(0);
const selectedTypeName = ref('');
const selectedType = ref<DictType | null>(null);
const expandedKeys = ref<Set<string>>(new Set());

const filteredTreeData = computed(() => {
  if (!searchPattern.value) {
    return treeData.value;
  }
  const pattern = searchPattern.value.toLowerCase();

  function filterItems(items: DictType[]): DictType[] {
    return items.reduce((acc: DictType[], item) => {
      const matches =
        item.name?.toLowerCase().includes(pattern) || item.type?.toLowerCase().includes(pattern);
      const filteredChildren = item.children ? filterItems(item.children) : [];

      if (matches || filteredChildren.length > 0) {
        acc.push({
          ...item,
          children: filteredChildren.length > 0 ? filteredChildren : item.children,
        });
      }
      return acc;
    }, []);
  }

  return filterItems(treeData.value);
});

function getAllNodeIds(items: DictType[]): string[] {
  const ids: string[] = [];
  function traverse(list: DictType[]) {
    for (const item of list) {
      ids.push(String(item.id));
      if (item.children?.length) {
        traverse(item.children);
      }
    }
  }
  traverse(items);
  return ids;
}

function toggleExpand(id: string | number) {
  const key = String(id);
  const newSet = new Set(expandedKeys.value);
  if (newSet.has(key)) {
    newSet.delete(key);
  } else {
    newSet.add(key);
  }
  expandedKeys.value = newSet;
}

function toggleExpandAll() {
  if (expandedKeys.value.size > 0) {
    expandedKeys.value = new Set();
  } else {
    expandedKeys.value = new Set(getAllNodeIds(treeData.value));
  }
}

function buildTree(items: DictType[]): DictType[] {
  const map = new Map<number, DictType>();
  const roots: DictType[] = [];

  items.forEach((item) => {
    map.set(Number(item.id), { ...item, children: [] });
  });

  items.forEach((item) => {
    const node = map.get(Number(item.id))!;
    if (item.pid && Number(item.pid) > 0) {
      const parent = map.get(Number(item.pid));
      if (parent) {
        parent.children = parent.children || [];
        parent.children.push(node);
      }
    } else {
      roots.push(node);
    }
  });

  return roots;
}

async function loadTreeData() {
  loading.value = true;
  try {
    const res = await listDictTypes({ page_size: 1000 });
    const items = (res?.items || []).map((item) => new DictType(item));
    treeData.value = buildTree(items);
    expandedKeys.value = new Set();
    // 默认选中第一个类型
    if (treeData.value.length > 0 && !selectedTypeId.value) {
      selectType(treeData.value[0]);
    }
  } finally {
    loading.value = false;
  }
}

function selectType(item: DictType) {
  selectedTypeId.value = item.id;
  selectedTypeName.value = item.name;
  selectedType.value = item;
}

function openCreateType() {
  editTypeRef.value?.openModal(null);
}

function openEditType(item?: DictType) {
  const target = item || selectedType.value;
  if (target) {
    editTypeRef.value?.openModal(target);
  }
}

function openAddChildType(parent: DictType) {
  editTypeRef.value?.openModal(null as any, parent);
}

async function handleDeleteType(item?: DictType) {
  const target = item || selectedType.value;
  if (!target) return;

  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除字典类型「${target.name}」吗？`,
    confirmText: '删除',
    cancelText: '取消',
  });

  if (result) {
    await deleteDictType(target.id);
    toast.success('删除成功');
    if (selectedType.value?.id === target.id) {
      selectedTypeId.value = 0;
      selectedTypeName.value = '';
      selectedType.value = null;
    }
    loadTreeData();
  }
}

onMounted(() => {
  loadTreeData();
});
</script>

<template>
  <div class="flex h-full flex-col gap-4">
    <!-- 左右分栏布局 -->
    <div class="relative flex flex-col lg:flex-row min-h-0 flex-1 gap-4 overflow-hidden">
      <!-- 左侧：字典类型树 -->
      <div class="flex w-full lg:w-72 shrink-0 flex-col overflow-hidden rounded-lg border bg-card">
        <div class="border-b px-4 py-3">
          <div class="flex items-center justify-between gap-3">
            <span class="text-sm font-medium">字典类型</span>
            <div class="flex gap-1">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" aria-label="添加字典类型" @click="openCreateType">
                    <Plus class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>添加类型</TooltipContent>
              </Tooltip>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" aria-label="展开/收起所有" @click="toggleExpandAll">
                    <ChevronDown v-if="expandedKeys.size > 0" class="h-4 w-4" />
                    <ChevronRight v-else class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>
                  {{ expandedKeys.size > 0 ? '全部收起' : '全部展开' }}
                </TooltipContent>
              </Tooltip>
            </div>
          </div>
          <div class="relative mt-3">
            <label for="dict-type-search" class="sr-only">搜索字典类型</label>
            <Search
              class="absolute left-2.5 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="dict-type-search"
              v-model="searchPattern"
              placeholder="搜索字典类型"
              class="pl-8"
            />
          </div>
        </div>

        <div class="flex-1 overflow-auto p-2">
          <div v-if="loading" class="flex items-center justify-center py-8">
            <div
              class="h-5 w-5 animate-spin rounded-full border-2 border-primary border-t-transparent"
            />
          </div>
          <div
            v-else-if="filteredTreeData.length === 0"
            class="py-8 text-center text-sm text-muted-foreground"
          >
            暂无数据
          </div>
          <div v-else class="space-y-0.5">
            <template v-for="item in filteredTreeData" :key="item.id">
              <TreeItem
                :item="item"
                :depth="0"
                :selected-id="selectedTypeId"
                :expanded-keys="expandedKeys"
                @select="selectType"
                @toggle="toggleExpand"
                @add-child="openAddChildType"
                @edit="openEditType"
                @delete="handleDeleteType"
              />
            </template>
          </div>
        </div>
      </div>

      <!-- 右侧：字典数据 -->
      <div class="flex min-w-0 flex-1 flex-col overflow-hidden rounded-lg border bg-card">
        <DictData v-if="selectedTypeId" :type-id="selectedTypeId" :type-code="selectedType?.type || ''" />
        <div v-else class="flex h-full items-center justify-center">
          <div class="text-center text-muted-foreground">
            <Book class="mx-auto mb-2 h-12 w-12 opacity-30" />
            <p class="text-sm">请从左侧选择一个字典类型</p>
          </div>
        </div>
      </div>
    </div>

    <EditType ref="editTypeRef" :option-tree-data="treeData" @load-data="loadTreeData" />
  </div>
</template>
