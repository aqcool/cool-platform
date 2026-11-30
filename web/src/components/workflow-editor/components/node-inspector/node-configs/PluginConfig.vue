<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const pluginId = computed(() => Number(props.data.plugin_id) || 0);
const toolId = computed(() => Number(props.data.tool_id) || 0);
const outputVariable = computed(() => (props.data.output_variable as string) || 'plugin_result');
const parametersJson = computed(() => {
  const p = props.data.parameters;
  if (typeof p === 'string') return p;
  try {
    return JSON.stringify(p ?? {}, null, 2);
  } catch {
    return '{}';
  }
});

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}

function updateParameters(raw: string) {
  try {
    const parsed = JSON.parse(raw || '{}');
    emit('update', { ...props.data, parameters: parsed });
  } catch {
    emit('update', { ...props.data, parameters: raw });
  }
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">插件 ID</Label>
      <Input
        type="number"
        :model-value="String(pluginId)"
        @update:model-value="updateField('plugin_id', Number($event) || 0)"
      />
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">工具 ID</Label>
      <Input
        type="number"
        :model-value="String(toolId)"
        @update:model-value="updateField('tool_id', Number($event) || 0)"
      />
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">请求参数 (JSON)</Label>
      <Textarea
        :model-value="parametersJson"
        class="min-h-[120px] font-mono text-xs"
        placeholder='{"query": "{{.query}}"}'
        @update:model-value="updateParameters(String($event))"
      />
    </div>
    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input
        :model-value="outputVariable"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
