<script setup lang="ts">
import { computed } from 'vue';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { useWorkflowStore } from '../../../stores/workflow';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const store = useWorkflowStore();

const parentId = computed(() => String(props.data.parent_id || ''));

const parentCandidates = computed(() =>
  store.nodes.filter((n) => {
    const t = n.data?.runtime_type;
    return t === 'loop' || t === 'batch';
  }),
);

function updateParent(value: string) {
  const patch: Record<string, unknown> = { ...props.data };
  if (!value || value === '__none__') {
    delete patch.parent_id;
  } else {
    patch.parent_id = value;
  }
  emit('update', patch);
}
</script>

<template>
  <div class="space-y-2">
    <Label>所属循环 / 批处理（父节点）</Label>
    <Select :model-value="parentId || '__none__'" @update:model-value="updateParent(String($event))">
      <SelectTrigger>
        <SelectValue placeholder="无（主流程）" />
      </SelectTrigger>
      <SelectContent>
        <SelectItem value="__none__">无（主流程）</SelectItem>
        <SelectItem
          v-for="node in parentCandidates"
          :key="node.id"
          :value="node.id"
        >
          {{ node.data?.title || node.id }} ({{ node.data?.runtime_type }})
        </SelectItem>
      </SelectContent>
    </Select>
    <p class="text-xs text-muted-foreground">
      跳出 / 继续节点应挂在循环体或批处理体子图内；保存后会在定义中写入 parent_id。
    </p>
  </div>
</template>
