<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}

function updateOutputVars(raw: string) {
  const names = raw
    .split(/[,，\n]/)
    .map((s) => s.trim())
    .filter(Boolean);
  emit('update', { ...props.data, output_variables: names });
}

const outputVarsText = computed(() => {
  const arr = props.data.output_variables;
  if (Array.isArray(arr)) return arr.map(String).join(', ');
  return '';
});
</script>

<template>
  <div class="space-y-4">
    <p class="text-xs text-muted-foreground">
      收集指定变量为工作流输出 JSON；留空则导出全部上下文。
    </p>
    <div class="space-y-2">
      <Label>输出变量列表（逗号分隔）</Label>
      <Input
        :model-value="outputVarsText"
        placeholder="answer, knowledge_context"
        @update:model-value="updateOutputVars($event)"
      />
    </div>
    <div class="space-y-2">
      <Label>主输出变量（可选）</Label>
      <Input
        :model-value="(props.data.output_variable as string) || ''"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
