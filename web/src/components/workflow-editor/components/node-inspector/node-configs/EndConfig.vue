<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const outputVariable = computed(() => (props.data.output_variable as string) || 'answer');

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">输出变量</Label>
      <Input :model-value="outputVariable" placeholder="answer" @update:model-value="updateField('output_variable', $event)" />
      <p class="text-xs text-slate-500">该变量将作为工作流的最终输出</p>
    </div>
  </div>
</template>
