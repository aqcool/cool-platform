<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}

function updateVariables(raw: string) {
  const names = raw
    .split(/[,，\n]/)
    .map((s) => s.trim())
    .filter(Boolean);
  emit('update', { ...props.data, variables: names });
}

const variablesText = computed(() => {
  const arr = props.data.variables;
  if (Array.isArray(arr)) return arr.map(String).join(', ');
  return '';
});
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>聚合变量（逗号分隔）</Label>
      <Input
        :model-value="variablesText"
        placeholder="a, b, c"
        @update:model-value="updateVariables($event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'aggregated'"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
