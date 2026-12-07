<script setup lang="ts">
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';

const props = defineProps<{
  data: Record<string, unknown>;
  mode: 'stringify' | 'parse';
  contextVariables?: WorkflowContextVariable[];
}>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: unknown) {
  emit('update', { ...props.data, [field]: String(value ?? '') });
}
</script>

<template>
  <div class="space-y-4">
    <p class="text-xs text-muted-foreground">
      {{ mode === 'stringify' ? '将变量序列化为 JSON 字符串。' : '将 JSON 字符串解析为对象。' }}
    </p>
    <div class="space-y-2">
      <Label>输入变量</Label>
      <WorkflowVariableInput
        :model-value="(props.data.input_variable as string) || ''"
        :options="contextVariables || []"
        binding-key="input_variable"
        placeholder="按 / 选择上游变量"
        @update:model-value="updateField('input_variable', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || (mode === 'stringify' ? 'json_str' : 'parsed')"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
