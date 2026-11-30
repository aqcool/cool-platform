<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const knowledgeId = computed(() => Number(props.data.knowledge_id) || 0);
const contentVar = computed(() => (props.data.content_variable as string) || 'content');

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label>知识库 ID</Label>
      <Input type="number" :model-value="String(knowledgeId)" @update:model-value="updateField('knowledge_id', Number($event) || 0)" />
    </div>
    <div class="space-y-2">
      <Label>内容变量</Label>
      <Input :model-value="contentVar" @update:model-value="updateField('content_variable', $event)" />
    </div>
    <div class="space-y-2">
      <Label>文档名称（可选）</Label>
      <Input :model-value="(props.data.document_name as string) || ''" @update:model-value="updateField('document_name', $event)" />
    </div>
    <div class="space-y-2">
      <Label>输出变量</Label>
      <Input :model-value="(props.data.output_variable as string) || 'index_result'" @update:model-value="updateField('output_variable', $event)" />
    </div>
  </div>
</template>
