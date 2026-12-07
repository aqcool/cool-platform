<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';

const props = defineProps<{ data: Record<string, unknown>; contextVariables?: WorkflowContextVariable[] }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: unknown) {
  emit('update', { ...props.data, [field]: String(value ?? '') });
}

function updateInputVars(raw: unknown) {
  const names = String(raw || '')
    .split(/[,，\n]/)
    .map((s) => s.trim())
    .filter(Boolean);
  emit('update', { ...props.data, input_variables: names });
}

const inputVarsText = computed(() => {
  const arr = props.data.input_variables;
  if (Array.isArray(arr)) return arr.map(String).join(', ');
  return '';
});

const operation = computed(() => String(props.data.operation || 'concat'));
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>操作</Label>
      <Select
        :model-value="operation"
        @update:model-value="updateField('operation', $event)"
      >
        <SelectTrigger><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="concat">拼接</SelectItem>
          <SelectItem value="template">模板</SelectItem>
          <SelectItem value="split">分割</SelectItem>
          <SelectItem value="replace">替换</SelectItem>
        </SelectContent>
      </Select>
    </div>
    <div v-if="operation === 'concat' || operation === 'template'" class="space-y-2">
      <Label>上下文组装规则（优先）</Label>
      <WorkflowVariableInput
        class="min-h-[80px] font-mono text-sm"
        :model-value="(props.data.template as string) || ''"
        :options="contextVariables || []"
        binding-key="template"
        mode="template"
        placeholder="知识={{.knowledge_context}}\n数据库={{.database_result}}"
        @update:model-value="updateField('template', $event)"
      />
      <p class="text-xs leading-5 text-muted-foreground">
        留空时按下方输入变量和分隔符拼接；填写后按运行上下文渲染输出。
      </p>
    </div>
    <div v-if="operation === 'concat'" class="space-y-2">
      <Label>输入变量（逗号分隔，组装规则为空时使用）</Label>
      <WorkflowVariableInput
        :model-value="inputVarsText"
        :options="contextVariables || []"
        binding-key="input_variables"
        multiple
        placeholder="选择上游变量"
        @update:model-value="updateInputVars($event)"
      />
    </div>
    <div v-if="operation === 'concat' || operation === 'split'" class="space-y-2">
      <Label>分隔符</Label>
      <Input
        :model-value="(props.data.separator as string) || '\\n'"
        @update:model-value="updateField('separator', $event)"
      />
    </div>
    <div v-if="operation === 'split' || operation === 'replace'" class="space-y-2">
      <Label>输入变量</Label>
      <WorkflowVariableInput
        :model-value="(props.data.input_variable as string) || ''"
        :options="contextVariables || []"
        binding-key="input_variable"
        placeholder="输入 / 选择上游变量"
        @update:model-value="updateField('input_variable', $event)"
      />
    </div>
    <template v-if="operation === 'replace'">
      <div class="space-y-2">
        <Label>查找内容</Label>
        <Input
          :model-value="(props.data.search as string) || ''"
          @update:model-value="updateField('search', $event)"
        />
      </div>
      <div class="space-y-2">
        <Label>替换为</Label>
        <Input
          :model-value="(props.data.replacement as string) || ''"
          @update:model-value="updateField('replacement', $event)"
        />
      </div>
    </template>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'text_result'"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
