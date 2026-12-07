<script setup lang="ts">
import { computed } from 'vue';
import { Plus, Trash2 } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import { Select, SelectContent, SelectGroup, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import WorkflowCodeEditor from '@/components/workflow-editor/WorkflowCodeEditor.vue';
import WorkflowVariableInput from '@/components/workflow-editor/WorkflowVariableInput.vue';
import type { WorkflowContextVariable } from '@/components/workflow-editor/context-variables';
import { createWorkflowPortIdentity } from '@/components/workflow-editor/port-identity';

interface Props {
  data: Record<string, unknown>;
  contextVariables?: WorkflowContextVariable[];
  expanded?: boolean;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
  (e: 'update:expanded', value: boolean): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const language = computed(() => (props.data.language as string) === 'bash' ? 'bash' : 'python');
const languageLabel = computed(() => language.value === 'bash' ? 'Bash' : 'Python');
const code = computed(() => (props.data.code as string) || '');
const timeout = computed(() => {
  const n = Number(props.data.timeout);
  return Number.isFinite(n) && n > 0 ? n : 30;
});
const outputVariables = computed(() => (props.data.output_variables as string[]) || []);
const outputPortIDs = computed(() => (props.data.output_port_ids as string[]) || []);
const inputMappings = computed(() => {
  const raw = props.data.input_variables;
  if (!raw || typeof raw !== 'object' || Array.isArray(raw)) return [] as Array<{ target: string; source: string }>;
  return Object.entries(raw as Record<string, unknown>).map(([target, source]) => ({
    target,
    source: String(source ?? ''),
  }));
});

function updateField(field: string, value: unknown) {
  emit('update', { ...props.data, [field]: value });
}

function updateStringField(field: string, value: unknown) {
  emit('update', { ...props.data, [field]: String(value ?? '') });
}

function commitInputMappings(items: Array<{ target: string; source: string }>) {
  const next = Object.fromEntries(
    items
      .map((item) => [item.target.trim(), item.source.trim()])
      .filter(([target]) => Boolean(target)),
  );
  emit('update', { ...props.data, input_variables: next });
}

function addInputMapping() {
  const index = inputMappings.value.length + 1;
  commitInputMappings([...inputMappings.value, { target: `input_${index}`, source: '' }]);
}

function removeInputMapping(index: number) {
  commitInputMappings(inputMappings.value.filter((_, i) => i !== index));
}

function updateInputMapping(index: number, field: 'target' | 'source', value: unknown) {
  const next = inputMappings.value.slice();
  const current = next[index];
  if (!current) return;
  next[index] = { ...current, [field]: String(value ?? '') };
  commitInputMappings(next);
}

function addOutputVariable() {
  const id = createWorkflowPortIdentity('code-output', outputPortIDs.value);
  emit('update', {
    ...props.data,
    output_variables: [...outputVariables.value, ''],
    output_port_ids: [...outputPortIDs.value, id],
  });
}

function removeOutputVariable(index: number) {
  emit('update', {
    ...props.data,
    output_variables: outputVariables.value.filter((_, i) => i !== index),
    output_port_ids: outputPortIDs.value.filter((_, i) => i !== index),
  });
}

function updateOutputVariable(index: number, value: unknown) {
  const next = [...outputVariables.value];
  next[index] = String(value ?? '');
  emit('update', { ...props.data, output_variables: next });
}

</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">输入映射</Label>
      <div class="space-y-2">
        <div
          v-for="(mapping, index) in inputMappings"
          :key="index"
          class="grid grid-cols-[1fr_1fr_auto] items-center gap-2"
        >
          <Input
            :model-value="mapping.target"
            placeholder="inputs.json 字段"
            @update:model-value="updateInputMapping(index, 'target', $event)"
          />
          <WorkflowVariableInput
            :model-value="mapping.source"
            :options="contextVariables || []"
            :binding-key="`input_variables.${mapping.target || index}`"
            placeholder="输入 / 选择上游变量"
            @update:model-value="updateInputMapping(index, 'source', $event)"
          />
          <Button variant="ghost" size="icon" class="h-8 w-8 text-red-500" @click="removeInputMapping(index)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <Button variant="outline" size="sm" class="w-full" @click="addInputMapping">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加输入映射
      </Button>
    </div>

    <div class="grid grid-cols-2 gap-3">
      <div class="space-y-2">
        <Label class="text-sm font-medium">执行语言</Label>
        <Select :model-value="language" @update:model-value="updateField('language', $event)">
          <SelectTrigger class="w-full">
            <SelectValue placeholder="请选择语言">{{ languageLabel }}</SelectValue>
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value="python">Python</SelectItem>
              <SelectItem value="bash">Bash</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>
      <div class="space-y-2">
        <Label class="text-sm font-medium">超时（秒）</Label>
        <NumberField
          :model-value="timeout"
          :min="1"
          :max="300"
          @update:model-value="updateField('timeout', $event || 30)"
        >
          <NumberFieldInput />
        </NumberField>
      </div>
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">执行代码</Label>
      <div class="flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-muted-foreground">
        <span>输入 <code class="font-mono text-foreground/75">$WORK_DIR/inputs.json</code></span>
        <span>结果 <code class="font-mono text-foreground/75">$OUTPUT_DIR/result.json</code></span>
        <span>附件 <code class="font-mono text-foreground/75">$OUTPUT_DIR/artifacts/</code></span>
      </div>
      <WorkflowCodeEditor
        :model-value="code"
        :language="language"
        :expanded="expanded"
        placeholder="读取 $WORK_DIR/inputs.json，写入 $OUTPUT_DIR/result.json"
        @update:model-value="updateStringField('code', $event)"
        @update:expanded="emit('update:expanded', $event)"
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量声明</Label>
      <div class="space-y-2">
        <div v-for="(variable, index) in outputVariables" :key="index" class="flex items-center gap-2">
          <Input
            :model-value="variable"
            placeholder="outputs 字段名"
            class="flex-1"
            @update:model-value="updateOutputVariable(index, $event)"
          />
          <Button variant="ghost" size="icon" class="h-8 w-8 text-red-500" @click="removeOutputVariable(index)">
            <Trash2 class="h-4 w-4" />
          </Button>
        </div>
      </div>
      <Button variant="outline" size="sm" class="w-full" @click="addOutputVariable">
        <Plus class="mr-1.5 h-3.5 w-3.5" />
        添加输出变量
      </Button>
    </div>
  </div>
</template>
