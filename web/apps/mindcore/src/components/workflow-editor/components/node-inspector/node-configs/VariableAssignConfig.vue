<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Field, FieldGroup, FieldLabel } from '@cool/ui/components/ui/field';
import { Input } from '@cool/ui/components/ui/input';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';
import { createWorkflowPortIdentity } from '@/components/workflow-editor/port-identity';

interface Assignment {
  id: string;
  target_variable: string;
  source_variable: string;
  expression: string;
}

const props = defineProps<{
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const assignments = computed<Assignment[]>(() => {
  const raw = props.data.assignments;
  if (!Array.isArray(raw)) return [];
  return raw.map((item, index) => {
    const assignment = item as Record<string, unknown>;
    return {
      id: String(assignment.id || `assignment-${index + 1}`),
      target_variable: String(assignment.target_variable || assignment.variable || ''),
      source_variable: String(assignment.source_variable || ''),
      expression: String(assignment.expression || assignment.value || ''),
    };
  });
});

function addAssignment() {
  const current = assignments.value.map((assignment) => ({ ...assignment }));
  const id = createWorkflowPortIdentity(
    'assignment',
    current.map((assignment) => assignment.id)
  );
  current.push({ id, target_variable: '', source_variable: '', expression: '' });
  emit('update', { ...props.data, assignments: current });
}

function removeAssignment(index: number) {
  emit('update', {
    ...props.data,
    assignments: assignments.value.filter((_, itemIndex) => itemIndex !== index),
  });
}

function updateAssignment(index: number, field: keyof Assignment, value: unknown) {
  const current = assignments.value.map((assignment) => ({ ...assignment }));
  current[index] = { ...current[index], [field]: String(value ?? '') };
  emit('update', { ...props.data, assignments: current });
}
</script>

<template>
  <FieldGroup class="gap-3">
    <div
      v-for="(assignment, index) in assignments"
      :key="assignment.id"
      class="rounded-lg border bg-muted/20 p-3"
    >
      <div class="mb-2 flex items-center justify-between">
        <span class="text-xs font-medium text-muted-foreground">赋值 {{ index + 1 }}</span>
        <Button
          type="button"
          variant="ghost"
          size="icon"
          class="size-7 text-muted-foreground hover:text-destructive"
          :aria-label="`删除赋值 ${index + 1}`"
          @click="removeAssignment(index)"
        >
          <Trash2 class="size-3.5" />
        </Button>
      </div>

      <FieldGroup class="gap-3">
        <Field class="gap-1.5">
          <FieldLabel class="text-xs">输出名称</FieldLabel>
          <Input
            :model-value="assignment.target_variable"
            placeholder="例如：result"
            class="h-8 font-mono text-xs"
            @update:model-value="updateAssignment(index, 'target_variable', $event)"
          />
        </Field>

        <Field class="gap-1.5">
          <FieldLabel class="text-xs">上下文来源</FieldLabel>
          <WorkflowVariableInput
            :model-value="assignment.source_variable"
            :options="contextVariables || []"
            :binding-key="`assignments.${assignment.id}.source_variable`"
            placeholder="按 / 选择上游变量"
            @update:model-value="updateAssignment(index, 'source_variable', $event)"
          />
        </Field>

        <Field class="gap-1.5">
          <FieldLabel class="text-xs">表达式</FieldLabel>
          <WorkflowVariableInput
            :model-value="assignment.expression"
            :options="contextVariables || []"
            :binding-key="`assignments.${assignment.id}.expression`"
            mode="template"
            placeholder="输入文字，按 / 插入上下文变量"
            @update:model-value="updateAssignment(index, 'expression', $event)"
          />
        </Field>
      </FieldGroup>
    </div>

    <Button type="button" variant="outline" size="sm" class="w-full" @click="addAssignment">
      <Plus class="size-3.5" />
      添加赋值
    </Button>
  </FieldGroup>
</template>
