<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { computed, ref, watch, type ShallowRef } from 'vue';
import { ChevronRight, Search } from 'lucide-vue-next';
import { cn } from '@/lib/utils';
import { Checkbox } from '@/components/ui/checkbox';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Input } from '@/components/ui/input';

// 类型定义
interface TreeNode {
  [key: string]: any;
  children?: TreeNode[];
}

interface Props {
  options: TreeNode[];
  modelValue?: (string | number)[];
  keyField?: string;
  labelField?: string;
  childrenField?: string;
  checkable?: boolean;
  selectable?: boolean;
  multiple?: boolean;
  defaultExpandAll?: boolean;
  expanded?: (string | number)[];
  searchText?: string;
  cascade?: boolean; // 父子联动开关
  class?: HTMLAttributes['class'];
}

const props = withDefaults(defineProps<Props>(), {
  options: () => [],
  modelValue: () => [],
  keyField: 'key',
  labelField: 'label',
  childrenField: 'children',
  checkable: false,
  selectable: true,
  multiple: false,
  defaultExpandAll: false,
  expanded: () => [],
  searchText: '',
  cascade: true, // 默认开启父子联动
});

const emit = defineEmits<{
  (e: 'update:modelValue', value: (string | number)[]): void;
  (e: 'update:expanded', value: (string | number)[]): void;
  (e: 'check', node: TreeNode, checked: boolean, value: (string | number)[]): void;
  (e: 'select', node: TreeNode, selected: boolean): void;
}>();

// 内部展开状态
const expandedKeys = ref<Set<string | number>>(new Set(props.expanded));

// 同步外部 expanded 变化
watch(
  () => props.expanded,
  (newVal) => {
    expandedKeys.value = new Set(newVal);
  },
  { immediate: true }
);

// 初始化展开状态
watch(
  () => props.options,
  () => {
    if (props.defaultExpandAll && props.options.length > 0) {
      expandedKeys.value = getAllNodeKeys(props.options);
      emit('update:expanded', Array.from(expandedKeys.value));
    }
  },
  { immediate: true }
);

// 获取所有节点 key
function getAllNodeKeys(nodes: TreeNode[]): Set<string | number> {
  const keys = new Set<string | number>();
  function traverse(list: TreeNode[]) {
    for (const node of list) {
      const key = node[props.keyField];
      keys.add(key);
      const children = node[props.childrenField];
      if (children?.length) {
        traverse(children);
      }
    }
  }
  traverse(nodes);
  return keys;
}

// 获取节点 key
function getNodeKey(node: TreeNode): string | number {
  return node[props.keyField];
}

// 获取节点标签
function getNodeLabel(node: TreeNode): string {
  return node[props.labelField];
}

// 获取子节点
function getChildren(node: TreeNode): TreeNode[] | undefined {
  return node[props.childrenField];
}

// 查找节点
function findNode(nodes: TreeNode[], key: string | number): TreeNode | null {
  for (const node of nodes) {
    if (getNodeKey(node) === key) return node;
    const children = getChildren(node);
    if (children?.length) {
      const found = findNode(children, key);
      if (found) return found;
    }
  }
  return null;
}

// 获取所有后代节点
function getDescendants(node: TreeNode): TreeNode[] {
  const result: TreeNode[] = [];
  const children = getChildren(node);
  if (children?.length) {
    for (const child of children) {
      result.push(child);
      result.push(...getDescendants(child));
    }
  }
  return result;
}

// 获取所有祖先节点 key
function getAncestorKeys(nodes: TreeNode[], targetKey: string | number): (string | number)[] {
  const result: (string | number)[] = [];
  function findAncestors(list: TreeNode[], ancestors: (string | number)[]): boolean {
    for (const node of list) {
      const key = getNodeKey(node);
      if (key === targetKey) {
        result.push(...ancestors);
        return true;
      }
      const children = getChildren(node);
      if (children?.length) {
        const found = findAncestors(children, [...ancestors, key]);
        if (found) return true;
      }
    }
    return false;
  }
  findAncestors(nodes, []);
  return result;
}

// 选中的 key 列表
const selectedKeys = computed(() => props.modelValue || []);

// checked 状态 Map（用于模板渲染）
const checkedMap = computed(() => {
  const map = new Map<string | number, boolean>();
  const keys = selectedKeys.value;
  for (const key of keys) {
    map.set(String(key), true);
  }
  return map;
});

// 搜索过滤
const filteredOptions = computed(() => {
  if (!props.searchText) return props.options;
  const search = props.searchText.toLowerCase();

  function filterNodes(nodes: TreeNode[]): TreeNode[] {
    return nodes
      .map((node) => {
        const label = String(getNodeLabel(node) || '').toLowerCase();
        const permissions = String(node.permissions || '').toLowerCase();
        const children = getChildren(node);
        const filteredChildren = children?.length ? filterNodes(children) : [];

        if (label.includes(search) || permissions.includes(search) || filteredChildren.length > 0) {
          return {
            ...node,
            [props.childrenField]: filteredChildren,
          };
        }
        return null;
      })
      .filter(Boolean) as TreeNode[];
  }

  return filterNodes(props.options);
});

// 切换节点展开状态
function toggleExpand(key: string | number) {
  const newSet = new Set(expandedKeys.value);
  if (newSet.has(key)) {
    newSet.delete(key);
  } else {
    newSet.add(key);
  }
  expandedKeys.value = newSet;
  emit('update:expanded', Array.from(newSet));
}

// 检查节点是否展开
function isExpanded(key: string | number): boolean {
  return expandedKeys.value.has(key);
}

// 检查节点是否选中
function isChecked(key: string | number): boolean {
  const strKey = String(key);
  const keys = props.modelValue || [];
  return keys.some((k) => String(k) === strKey);
}

// 处理复选框变化
function handleCheckboxChange(node: TreeNode, checked: boolean) {
  const key = String(getNodeKey(node));
  let newKeys: string[];

  if (props.cascade) {
    // 父子联动模式
    if (checked) {
      // 选中：添加当前节点和所有后代节点
      const descendants = getDescendants(node);
      const allKeys = [key, ...descendants.map((n) => String(getNodeKey(n)))];
      newKeys = [...new Set([...selectedKeys.value.map(String), ...allKeys])];
    } else {
      // 取消选中：移除当前节点和所有后代节点
      const descendants = getDescendants(node);
      const keysToRemove = new Set([key, ...descendants.map((n) => String(getNodeKey(n)))]);
      newKeys = selectedKeys.value.map(String).filter((k) => !keysToRemove.has(k));
    }
  } else {
    // 非联动模式：只切换当前节点
    if (checked) {
      newKeys = [...new Set([...selectedKeys.value.map(String), key])];
    } else {
      newKeys = selectedKeys.value.map(String).filter((k) => k !== key);
    }
  }

  emit('update:modelValue', newKeys);
  emit('check', node, checked, newKeys);
}

// 处理节点点击
function handleNodeClick(node: TreeNode) {
  if (!props.selectable) return;

  const key = getNodeKey(node);
  if (props.checkable) {
    handleCheckboxChange(node, !isChecked(key));
  } else if (props.selectable) {
    emit('select', node, true);
  }
}

// 渲染树节点
function renderTreeNode(node: TreeNode, depth = 0): any {
  const key = getNodeKey(node);
  const label = getNodeLabel(node);
  const children = getChildren(node);
  const hasChildren = children && children.length > 0;
  const checked = isChecked(key);
  const expanded = isExpanded(key);

  return {
    key,
    label,
    depth,
    hasChildren,
    checked,
    expanded,
    node,
    children: children?.map((child) => renderTreeNode(child, depth + 1)),
  };
}

// 扁平化的树节点（用于渲染）
const flatNodes = computed(() => {
  const result: ReturnType<typeof renderTreeNode>[] = [];

  function flatten(nodes: ReturnType<typeof renderTreeNode>[]) {
    for (const node of nodes) {
      result.push(node);
      if (node.expanded && node.children) {
        flatten(node.children);
      }
    }
  }

  const rendered = filteredOptions.value.map((n) => renderTreeNode(n));
  flatten(rendered);
  return result;
});

// 展开全部
function expandAll() {
  expandedKeys.value = getAllNodeKeys(props.options);
  emit('update:expanded', Array.from(expandedKeys.value));
}

// 收起全部
function collapseAll() {
  expandedKeys.value = new Set();
  emit('update:expanded', []);
}

// 全选
function checkAll() {
  const allKeys = Array.from(getAllNodeKeys(props.options)).map(String);
  emit('update:modelValue', allKeys);
}

// 取消全选
function uncheckAll() {
  emit('update:modelValue', []);
}

// 暴露方法
defineExpose({
  expandAll,
  collapseAll,
  checkAll,
  uncheckAll,
});
</script>

<template>
  <div :class="cn('flex flex-col gap-2', props.class)">
    <div class="border rounded-md">
      <ScrollArea class="h-72">
        <div class="p-1">
          <div v-if="flatNodes.length === 0" class="py-6 text-center text-sm text-muted-foreground">
            暂无数据
          </div>
          <div
            v-for="item in flatNodes"
            :key="item.key"
            class="flex items-center gap-1 rounded-sm px-2 py-1.5 text-sm cursor-pointer hover:bg-accent hover:text-accent-foreground"
            :class="{ 'bg-accent/50': item.checked && !checkable }"
            @click="handleNodeClick(item.node)"
          >
            <!-- 展开/收起按钮 -->
            <span
              class="w-4 h-4 flex items-center justify-center shrink-0"
              :style="{ marginLeft: `${item.depth * 4}px` }"
            >
              <button
                v-if="item.hasChildren"
                type="button"
                class="rounded-sm hover:bg-muted p-0.5"
                @click.stop="toggleExpand(item.key)"
              >
                <ChevronRight
                  class="h-4 w-4 transition-transform"
                  :class="{ 'rotate-90': item.expanded }"
                />
              </button>
            </span>
            <!-- 占位（无子节点时） -->
            <span
              v-if="!item.hasChildren"
              class="w-4 h-4 shrink-0"
              :style="{ marginLeft: `${item.depth * 4}px` }"
            ></span>
            <!-- 复选框 -->
            <Checkbox
              v-if="checkable"
              :model-value="checkedMap.get(String(item.key)) || false"
              class="shrink-0"
              @update:model-value="(checked) => handleCheckboxChange(item.node, checked)"
              @click.stop
            />
            <!-- 标签 -->
            <span class="truncate">{{ item.label }}</span>
          </div>
        </div>
      </ScrollArea>
    </div>
  </div>
</template>
