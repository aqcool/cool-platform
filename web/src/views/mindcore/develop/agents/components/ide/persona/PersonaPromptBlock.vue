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
  <div class="system-area flex min-h-0 flex-col gap-2">
    <div class="flex items-center justify-between px-0.5">
      <h3 class="text-xs font-semibold text-foreground">指令</h3>
      <PromptTemplatePicker @select="emit('update:modelValue', $event.content)" />
    </div>

    <PromptEditor
      class="h-40"
      :model-value="modelValue"
      aria-label="Agent 指令"
      placeholder="定义 Agent 的角色、目标和行为边界"
      @update:model-value="emit('update:modelValue', $event)"
    />
  </div>
</template>
