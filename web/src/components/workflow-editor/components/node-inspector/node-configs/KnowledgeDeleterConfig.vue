<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>知识库 ID</Label>
      <Input
        type="number"
        :model-value="String(Number(props.data.knowledge_id) || 0)"
        @update:model-value="updateField('knowledge_id', Number($event) || 0)"
      />
    </div>
    <div class="space-y-2">
      <Label>文档 ID</Label>
      <Input
        type="number"
        :model-value="String(Number(props.data.document_id) || 0)"
        @update:model-value="updateField('document_id', Number($event) || 0)"
      />
    </div>
    <div class="space-y-2">
      <Label>或文档 ID 变量</Label>
      <Input
        :model-value="(props.data.document_id_variable as string) || 'document_id'"
        @update:model-value="updateField('document_id_variable', $event)"
      />
    </div>
  </div>
</template>
