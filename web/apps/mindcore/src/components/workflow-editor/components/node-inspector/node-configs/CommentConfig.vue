<script setup lang="ts">
import { Label } from '@cool/ui/components/ui/label';
import { Textarea } from '@cool/ui/components/ui/textarea';

const props = defineProps<{ data: Record<string, unknown> }>();
const emit = defineEmits<{ (e: 'update', data: Record<string, unknown>): void }>();
</script>

<template>
  <div class="space-y-2">
    <Label>注释内容</Label>
    <Textarea
      class="min-h-[120px]"
      :model-value="(props.data.content as string) || ''"
      placeholder="输入说明文字…"
      @update:model-value="emit('update', { ...props.data, content: $event })"
    />
    <p class="text-xs text-muted-foreground">注释节点不参与执行，仅用于画布说明。</p>
  </div>
</template>
