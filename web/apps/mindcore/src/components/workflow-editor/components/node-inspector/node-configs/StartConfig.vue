<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import { createWorkflowPortIdentity } from '@/components/workflow-editor/port-identity';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

interface StartVariable {
  id: string;
  name: string;
  type: string;
  source: string;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const variables = computed(() => (props.data.variables as StartVariable[]) || []);

function addVariable() {
  const id = createWorkflowPortIdentity('input', variables.value.map((variable) => variable.id));
  const newVars = [...variables.value, { id, name: '', type: 'string', source: '' }];
  emit('update', { ...props.data, variables: newVars });
}

function removeVariable(index: number) {
  const newVars = variables.value.filter((_, i) => i !== index);
  emit('update', { ...props.data, variables: newVars });
}

function updateVariable(index: number, field: keyof StartVariable, value: unknown) {
  const nextValue = String(value ?? '');
  const newVars = [...variables.value];
  newVars[index] = { ...newVars[index], [field]: nextValue };
  // Auto-fill source when name changes if source is empty
  if (field === 'name' && !newVars[index].source) {
    newVars[index].source = nextValue;
  }
  emit('update', { ...props.data, variables: newVars });
}
</script>

<template>
  <div class="space-y-4">
    <div>
      <h4 class="mb-2 text-sm font-medium text-slate-700">输入变量</h4>
      <div class="space-y-3">
        <div v-for="(variable, index) in variables" :key="variable.id" class="rounded-lg border border-slate-200 p-3">
          <div class="mb-2 flex items-center justify-between">
            <span class="text-xs font-medium text-slate-600">#{{ index + 1 }}</span>
            <Button variant="ghost" size="icon" class="h-6 w-6 text-red-500" @click="removeVariable(index)">
              <Trash2 class="h-3.5 w-3.5" />
            </Button>
          </div>

          <div class="space-y-2">
            <div>
              <Label class="text-xs">变量名</Label>
              <Input
                :model-value="variable.name"
                placeholder="例如: query"
                class="mt-1"
                @update:model-value="updateVariable(index, 'name', $event)"
              />
            </div>

            <div>
              <Label class="text-xs">类型</Label>
              <Select
                :model-value="variable.type"
                @update:model-value="updateVariable(index, 'type', $event)"
              >
                <SelectTrigger class="mt-1">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="string">字符串</SelectItem>
                  <SelectItem value="number">数字</SelectItem>
                  <SelectItem value="boolean">布尔</SelectItem>
                  <SelectItem value="object">对象</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div>
              <Label class="text-xs">来源字段</Label>
              <Input
                :model-value="variable.source"
                placeholder="输入 JSON 中的字段名"
                class="mt-1"
                @update:model-value="updateVariable(index, 'source', $event)"
              />
            </div>
          </div>
        </div>
      </div>

      <Button variant="outline" size="sm" class="mt-2 w-full" @click="addVariable">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加变量
      </Button>
    </div>
  </div>
</template>
