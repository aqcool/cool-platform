<script setup lang="ts">
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: string) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>问题模板</Label>
      <Textarea
        class="min-h-[100px] font-mono text-sm"
        :model-value="(props.data.question as string) || ''"
        placeholder="例如：请回答：{{.query}}"
        @update:model-value="updateField('question', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input
        :model-value="(props.data.output_variable as string) || 'answer'"
        @update:model-value="updateField('output_variable', $event)"
      />
    </div>
  </div>
</template>
