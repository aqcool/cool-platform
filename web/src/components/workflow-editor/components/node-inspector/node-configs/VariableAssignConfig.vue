<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

interface Assignment {
  target_variable: string;
  source_variable: string;
  expression: string;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const assignments = computed<Assignment[]>(() => {
  const raw = props.data.assignments;
  if (!Array.isArray(raw)) return [];
  return raw.map((a: Record<string, unknown>) => ({
    target_variable: String(a.target_variable || a.variable || ''),
    source_variable: String(a.source_variable || ''),
    expression: String(a.expression || a.value || ''),
  }));
});

function addAssignment() {
  const current = assignments.value.map((a) => ({ ...a }));
  current.push({ target_variable: '', source_variable: '', expression: '' });
  emit('update', { ...props.data, assignments: current });
}

function removeAssignment(index: number) {
  const current = assignments.value.filter((_, i) => i !== index);
  emit('update', { ...props.data, assignments: current });
}

function updateAssignment(index: number, field: keyof Assignment, value: string) {
  const current = assignments.value.map((a) => ({ ...a }));
  current[index] = { ...current[index], [field]: value };
  emit('update', { ...props.data, assignments: current });
}
</script>

<template>
  <div class="space-y-4">
    <div>
      <h4 class="mb-2 text-sm font-medium text-slate-700">赋值列表</h4>
      <div class="space-y-3">
        <div v-for="(assignment, index) in assignments" :key="index" class="rounded-lg border border-slate-200 p-3">
          <div class="mb-2 flex items-center justify-between">
            <span class="text-xs font-medium text-slate-600">#{{ index + 1 }}</span>
            <Button variant="ghost" size="icon" class="h-6 w-6 text-red-500" @click="removeAssignment(index)">
              <Trash2 class="h-3.5 w-3.5" />
            </Button>
          </div>

          <div class="space-y-2">
            <div>
              <Label class="text-xs">目标变量</Label>
              <Input
                :model-value="assignment.target_variable"
                placeholder="例如: result"
                class="mt-1"
                @update:model-value="updateAssignment(index, 'target_variable', $event)"
              />
            </div>

            <div>
              <Label class="text-xs">来源变量</Label>
              <Input
                :model-value="assignment.source_variable"
                placeholder="例如: answer"
                class="mt-1"
                @update:model-value="updateAssignment(index, 'source_variable', $event)"
              />
            </div>

            <div>
              <Label class="text-xs">表达式</Label>
              <Input
                :model-value="assignment.expression"
                placeholder="例如: {{.query}}"
                class="mt-1"
                @update:model-value="updateAssignment(index, 'expression', $event)"
              />
            </div>
          </div>
        </div>
      </div>

      <Button variant="outline" size="sm" class="mt-2 w-full" @click="addAssignment">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加赋值
      </Button>
    </div>
  </div>
</template>
