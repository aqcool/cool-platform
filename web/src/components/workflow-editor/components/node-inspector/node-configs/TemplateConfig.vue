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

const template = computed(() => (props.data.template as string) || '');
const inputVariable = computed(() => (props.data.input_variable as string) || '');
const outputVariable = computed(() => (props.data.output_variable as string) || '');

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">模板内容</Label>
      <Textarea
        :model-value="template"
        class="min-h-[160px] font-mono text-sm"
        placeholder="使用 {{variable}} 引用变量，例如：&#10;你好 {{name}}，你的答案是 {{answer}}"
        @update:model-value="updateField('template', $event)"
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输入变量</Label>
      <Input
        :model-value="inputVariable"
        placeholder="例如: query"
        @update:model-value="updateField('input_variable', $event)"
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input
        :model-value="outputVariable"
        placeholder="例如: formatted_output"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
