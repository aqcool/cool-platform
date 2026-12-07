<script setup lang="ts">
import PromptEditor from '@/components/mindcore/PromptEditor.vue';
import PromptTemplatePicker from './PromptTemplatePicker.vue';

defineProps<{
  modelValue: string;
  agentName?: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();
</script>

<template>
  <div class="system-area flex min-h-0 flex-col rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
    <div class="mb-3 flex items-center justify-between gap-2">
      <h2 class="text-sm font-semibold tracking-tight text-foreground">指令</h2>
      <PromptTemplatePicker @select="emit('update:modelValue', $event.content)" />
    </div>

    <PromptEditor
      class="h-40 rounded-xl border-[var(--hairline)] bg-canvas/55 shadow-none focus-within:bg-surface"
      :model-value="modelValue"
      aria-label="Agent 指令"
      placeholder="定义 Agent 的角色、目标和行为边界"
      @update:model-value="emit('update:modelValue', $event)"
    />
  </div>
</template>
