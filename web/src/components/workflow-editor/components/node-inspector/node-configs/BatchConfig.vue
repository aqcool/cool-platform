<script setup lang="ts">
import { computed } from 'vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();

const itemsVar = computed(() => (props.data.items_variable as string) || 'items');
const collectVar = computed(() => (props.data.collect_variable as string) || 'answer');
const maxBatch = computed(() => Number(props.data.max_batch_size) || 100);
const concurrent = computed(() => Number(props.data.concurrent_size) || 1);

function updateField(field: string, value: string | number) {
  emit('update', { ...props.data, [field]: value });
}
</script>

<template>
  <div class="space-y-4">
    <p class="text-xs text-muted-foreground">从节点连出「批处理体」与「完成」两条边（handle: body / done）。</p>
    <div class="space-y-2">
      <Label>列表变量</Label>
      <Input :model-value="itemsVar" @update:model-value="updateField('items_variable', $event)" />
    </div>
    <div class="space-y-2">
      <Label>当前项变量</Label>
      <Input
        :model-value="(props.data.current_item_variable as string) || 'batch_item'"
        @update:model-value="updateField('current_item_variable', $event)"
      />
    </div>
    <div class="space-y-2">
      <Label>每轮收集字段</Label>
      <Input :model-value="collectVar" @update:model-value="updateField('collect_variable', $event)" />
    </div>
    <div class="space-y-2">
      <Label>并发数</Label>
      <NumberField :model-value="concurrent" :min="1" :max="20" @update:model-value="updateField('concurrent_size', $event)">
        <NumberFieldInput />
      </NumberField>
    </div>
    <div class="space-y-2">
      <Label>最大批次数</Label>
      <NumberField :model-value="maxBatch" :min="1" :max="500" @update:model-value="updateField('max_batch_size', $event)">
        <NumberFieldInput />
      </NumberField>
    </div>
    <div class="space-y-2">
      <Label>输出变量（数组）</Label>
      <Input :model-value="(props.data.output_variable as string) || 'batch_output'" @update:model-value="updateField('output_variable', $event)" />
    </div>
  </div>
</template>
