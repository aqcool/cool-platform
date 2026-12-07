<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@cool/ui/components/ui/field';
import { Input } from '@cool/ui/components/ui/input';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';
import { createWorkflowPortIdentity } from '@/components/workflow-editor/port-identity';

interface AggregationEntry {
  id: string;
  key: string;
  source: string;
}

const props = defineProps<{
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
}>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const entries = computed<AggregationEntry[]>(() => {
  const raw = props.data.variables;
  if (!Array.isArray(raw)) return [];
  return raw.map((item, index) => {
    if (item && typeof item === 'object') {
      const entry = item as Record<string, unknown>;
      return {
        id: String(entry.id || `aggregate-input-${index + 1}`),
        key: String(entry.key || ''),
        source: String(entry.source || ''),
      };
    }
    const source = String(item || '');
    return { id: `aggregate-input-${index + 1}`, key: source, source };
  });
});

function commit(next: AggregationEntry[]) {
  emit('update', { ...props.data, variables: next });
}

function addEntry() {
  const next = entries.value.map((entry) => ({ ...entry }));
  const id = createWorkflowPortIdentity(
    'aggregate-input',
    next.map((entry) => entry.id)
  );
  next.push({ id, key: '', source: '' });
  commit(next);
}

function removeEntry(index: number) {
  commit(entries.value.filter((_, itemIndex) => itemIndex !== index));
}

function updateEntry(index: number, field: 'key' | 'source', value: unknown) {
  const next = entries.value.map((entry) => ({ ...entry }));
  next[index] = { ...next[index], [field]: String(value ?? '') };
  commit(next);
}

function updateOutputName(value: unknown) {
  emit('update', { ...props.data, output_variable: String(value ?? '') });
}
</script>

<template>
  <FieldGroup class="gap-4">
    <Field>
      <div class="flex items-start justify-between gap-3">
        <div class="min-w-0">
          <FieldLabel>聚合项</FieldLabel>
          <FieldDescription class="text-xs"
            >为结果字段指定名称，并从上下文选择它的值。</FieldDescription
          >
        </div>
        <Button type="button" variant="outline" size="sm" class="h-8 shrink-0" @click="addEntry">
          <Plus class="size-3.5" />
          添加
        </Button>
      </div>

      <div v-if="entries.length" class="space-y-2">
        <div
          v-for="(entry, index) in entries"
          :key="entry.id"
          class="grid grid-cols-[minmax(0,0.8fr)_minmax(0,1.2fr)_2rem] items-end gap-2 rounded-lg border bg-muted/20 p-2.5"
        >
          <Field class="gap-1.5">
            <FieldLabel class="text-xs">结果键</FieldLabel>
            <Input
              :model-value="entry.key"
              placeholder="例如：context"
              class="h-8 font-mono text-xs"
              @update:model-value="updateEntry(index, 'key', $event)"
            />
          </Field>
          <Field class="gap-1.5">
            <FieldLabel class="text-xs">上下文来源</FieldLabel>
            <WorkflowVariableInput
              :model-value="entry.source"
              :options="contextVariables || []"
              :binding-key="`variables.${entry.id}`"
              placeholder="按 / 选择上游变量"
              @update:model-value="updateEntry(index, 'source', $event)"
            />
          </Field>
          <Button
            type="button"
            variant="ghost"
            size="icon"
            class="size-8 text-muted-foreground hover:text-destructive"
            :aria-label="`删除聚合项 ${index + 1}`"
            @click="removeEntry(index)"
          >
            <Trash2 class="size-3.5" />
          </Button>
        </div>
      </div>
      <div
        v-else
        class="rounded-lg border border-dashed px-3 py-5 text-center text-xs text-muted-foreground"
      >
        尚未添加聚合项
      </div>
    </Field>

    <Field>
      <FieldLabel>输出名称</FieldLabel>
      <Input
        :model-value="(props.data.output_variable as string) || 'aggregated'"
        placeholder="aggregated"
        class="font-mono"
        @update:model-value="updateOutputName($event)"
      />
    </Field>
  </FieldGroup>
</template>
