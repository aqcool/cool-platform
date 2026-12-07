<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { computed, ref, watch } from 'vue';
import { Check, ChevronDown, ChevronRight, X } from 'lucide-vue-next';
import { cn } from '@cool/ui/lib/utils';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { Button } from '@cool/ui/components/ui/button';

// 类型定义
interface TreeNode {
  [key: string]: any;
  children?: TreeNode[] | null;
}

interface Props {
  options: TreeNode[];
  modelValue?: string | number | (string | number)[] | null;
  keyField?: string;
  labelField?: string;
  childrenField?: string;
  multiple?: boolean;
  checkable?: boolean;
  defaultExpandAll?: boolean;
  placeholder?: string;
  disabled?: boolean;
  clearable?: boolean;
  class?: HTMLAttributes['class'];
}

const props = withDefaults(defineProps<Props>(), {
  options: () => [],
  keyField: 'key',
  labelField: 'label',
  childrenField: 'children',
  multiple: false,
  checkable: true,
  defaultExpandAll: false,
  placeholder: '请选择',
  disabled: false,
  clearable: false,
});

const emit = defineEmits<{
  (e: 'update:modelValue', value: string | number | (string | number)[] | null): void;
  (
    e: 'change',
    value: string | number | (string | number)[] | null,
    node: TreeNode | TreeNode[] | null
  ): void;
}>();

// 状态
const open = ref(false);
const expandedKeys = ref<Set<string | number>>(new Set());

// 初始化展开状态
watch(
  () => [props.options, props.defaultExpandAll],
  () => {
    if (props.defaultExpandAll) {
      expandedKeys.value = getAllNodeKeys(props.options);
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

// 选中的值
const selectedValue = computed(() => props.modelValue);

// 是否多选模式（必须显式设置 multiple 或 checkable 为 true）
const isMultiple = computed(() => props.multiple);

// 选中的 key 列表
const selectedKeys = computed(() => {
  const value = selectedValue.value;
  if (value == null) return [];
  if (Array.isArray(value)) return value;
  return [value];
});

// 选中的节点列表
const selectedNodes = computed(() => {
  return selectedKeys.value
    .map((key) => findNode(props.options, key))
    .filter(Boolean) as TreeNode[];
});

// 显示文本
const displayText = computed(() => {
  if (selectedNodes.value.length === 0) {
    return '';
  }
  if (isMultiple.value) {
    return selectedNodes.value.map(getNodeLabel).join('、');
  }
  return getNodeLabel(selectedNodes.value[0]);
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
}

// 检查节点是否展开
function isExpanded(key: string | number): boolean {
  return expandedKeys.value.has(key);
}

// 检查节点是否选中
function isSelected(key: string | number): boolean {
  return selectedKeys.value.includes(key);
}

// 处理节点点击（单选模式）
function handleNodeClick(node: TreeNode) {
  if (isMultiple.value) {
    handleCheckboxChange(node, !isSelected(getNodeKey(node)));
  } else {
    const key = getNodeKey(node);
    emit('update:modelValue', key);
    emit('change', key, node);
    open.value = false;
  }
}

// 处理复选框变化（多选模式）
function handleCheckboxChange(node: TreeNode, checked: boolean) {
  const key = getNodeKey(node);
  let newKeys: (string | number)[];

  if (checked) {
    // 选中：添加当前节点和所有后代节点
    const descendants = getDescendants(node);
    const allKeys = [key, ...descendants.map(getNodeKey)];
    newKeys = [...new Set([...selectedKeys.value, ...allKeys])];
  } else {
    // 取消选中：移除当前节点和所有后代节点
    const descendants = getDescendants(node);
    const keysToRemove = new Set([key, ...descendants.map(getNodeKey)]);
    newKeys = selectedKeys.value.filter((k) => !keysToRemove.has(k));
  }

  emit('update:modelValue', newKeys);
  emit(
    'change',
    newKeys,
    checked
      ? [...selectedNodes.value, node]
      : selectedNodes.value.filter((n) => getNodeKey(n) !== key)
  );
}

// 清除选择
function handleClear(e: Event) {
  e.stopPropagation();
  if (isMultiple.value) {
    emit('update:modelValue', []);
    emit('change', [], null);
  } else {
    emit('update:modelValue', null);
    emit('change', null, null);
  }
}

// 渲染树节点
function renderTreeNode(node: TreeNode, depth = 0): any {
  const key = getNodeKey(node);
  const label = getNodeLabel(node);
  const children = getChildren(node);
  const hasChildren = children && children.length > 0;
  const selected = isSelected(key);
  const expanded = isExpanded(key);

  return {
    key,
    label,
    depth,
    hasChildren,
    selected,
    expanded,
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

  const rendered = props.options.map((n) => renderTreeNode(n));
  flatten(rendered);
  return result;
});
</script>

<template>
  <div class="relative">
    <Popover v-model:open="open">
      <PopoverTrigger as-child>
        <button
          type="button"
          data-slot="tree-select-trigger"
          role="combobox"
          :aria-expanded="open"
          :disabled="disabled"
          :class="
            cn(
              'border-input focus-visible:border-ring focus-visible:ring-ring/20 dark:bg-input/30 dark:hover:bg-input/50 flex h-9 w-full items-center justify-between gap-2 rounded-xl border bg-transparent px-3 py-2 text-sm whitespace-nowrap shadow-xs transition-[color,box-shadow] outline-none focus-visible:ring-2 disabled:cursor-not-allowed disabled:opacity-50',
              !displayText && 'text-muted-foreground',
              clearable && selectedKeys.length > 0 && 'pr-14',
              props.class
            )
          "
        >
          <span class="truncate">{{ displayText || placeholder }}</span>
          <div class="flex shrink-0 items-center gap-1">
            <ChevronDown class="size-4 opacity-50" />
          </div>
        </button>
      </PopoverTrigger>
      <PopoverContent class="w-[var(--reka-popover-trigger-width)] p-0" align="start">
        <ScrollArea class="h-72">
          <div class="p-1">
            <div
              v-if="flatNodes.length === 0"
              class="py-6 text-center text-sm text-muted-foreground"
            >
              暂无数据
            </div>
            <div
              v-for="node in flatNodes"
              :key="node.key"
              class="flex items-center gap-1 rounded-sm px-2 py-1.5 text-sm cursor-pointer hover:bg-accent hover:text-accent-foreground"
              :class="{ 'bg-accent text-accent-foreground': node.selected && !isMultiple }"
              @click="handleNodeClick(findNode(props.options, node.key)!)"
            >
              <!-- 展开/收起按钮 -->
              <span
                class="w-4 h-4 flex items-center justify-center shrink-0"
                :style="{ marginLeft: `${node.depth * 16}px` }"
              >
                <Button
                  v-if="node.hasChildren"
                  variant="ghost"
                  size="icon-sm"
                  class="size-4 rounded-sm"
                  @click.stop="toggleExpand(node.key)"
                >
                  <ChevronRight
                    class="h-4 w-4 transition-transform"
                    :class="{ 'rotate-90': node.expanded }"
                  />
                </Button>
              </span>
              <!-- 复选框 - 仅作为视觉展示，点击事件由父级统一处理 -->
              <Checkbox
                v-if="isMultiple"
                :checked="node.selected"
                class="shrink-0 pointer-events-none"
              />
              <!-- 单选勾选图标 -->
              <Check
                v-else
                class="h-4 w-4 shrink-0 transition-opacity"
                :class="node.selected ? 'opacity-100' : 'opacity-0'"
              />
              <!-- 标签 -->
              <span class="truncate">{{ node.label }}</span>
            </div>
          </div>
        </ScrollArea>
      </PopoverContent>
    </Popover>
    <Button
      v-if="clearable && selectedKeys.length > 0"
      variant="ghost"
      size="icon-sm"
      class="absolute right-7 top-1/2 z-10 size-5 -translate-y-1/2 opacity-70 hover:opacity-100"
      aria-label="清空选择"
      @click.stop="handleClear"
    >
      <X />
    </Button>
  </div>
</template>
