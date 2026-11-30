<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface Props {
  data: Record<string, unknown>;
}

interface Emits {
  (e: 'update', data: Record<string, unknown>): void;
}

const props = defineProps<Props>();
const emit = defineEmits<Emits>();

const loopType = computed(() => (props.data.loop_type as string) || 'for');
const iterations = computed(() => Number(props.data.iterations) || 0);
const itemsVariable = computed(() => (props.data.items_variable as string) || '');
const currentItemVariable = computed(() => (props.data.current_item_variable as string) || '');

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <div class="space-y-2">
      <Label class="text-sm font-medium">循环类型</Label>
      <Select :model-value="loopType" @update:model-value="updateField('loop_type', $event)">
        <SelectTrigger>
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="for">固定次数 (For)</SelectItem>
          <SelectItem value="forEach">遍历列表 (ForEach)</SelectItem>
          <SelectItem value="while">条件循环 (While)</SelectItem>
        </SelectContent>
      </Select>
    </div>

    <div v-if="loopType === 'for'" class="space-y-2">
      <Label class="text-sm font-medium">循环次数</Label>
      <NumberField
        :model-value="iterations"
        :min="1"
        @update:model-value="updateField('iterations', $event)"
      >
        <NumberFieldInput placeholder="10" />
      </NumberField>
    </div>

    <div v-if="loopType === 'while'" class="space-y-2">
      <Label class="text-sm font-medium">条件变量</Label>
      <Input
        :model-value="(props.data.condition_variable as string) || ''"
        placeholder="非空 / 非 false 时继续循环"
        @update:model-value="updateField('condition_variable', $event)"
      />
    </div>

    <div v-if="loopType === 'forEach'" class="space-y-2">
      <Label class="text-sm font-medium">列表变量</Label>
      <Input
        :model-value="itemsVariable"
        placeholder="例如: {{knowledge_retrieval.results}}"
        @update:model-value="updateField('items_variable', $event)"
      />
    </div>

    <div class="space-y-2">
      <Label class="text-sm font-medium">当前项变量名</Label>
      <Input
        :model-value="currentItemVariable"
        placeholder="例如: item"
        @update:model-value="updateField('current_item_variable', $event)"
      />
    </div>
  </div>
</template>
