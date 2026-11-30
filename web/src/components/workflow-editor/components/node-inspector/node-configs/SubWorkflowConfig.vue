<script setup lang="ts">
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
      <Label>子工作流 ID</Label>
      <Input
        type="number"
        :model-value="String(Number(props.data.workflow_id) || 0)"
        @update:model-value="updateField('workflow_id', Number($event) || 0)"
      />
    </div>
    <div class="space-y-2">
      <Label>版本（0=最新发布）</Label>
      <Input
        type="number"
        :model-value="String(Number(props.data.version) || 0)"
        @update:model-value="updateField('version', Number($event) || 0)"
      />
    </div>
  </div>
</template>
