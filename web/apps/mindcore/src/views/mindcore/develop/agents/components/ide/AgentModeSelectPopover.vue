<script setup lang="ts">
import type { AgentIDEMode } from './agentMode';
import { AGENT_MODE_OPTIONS } from './agentMode';
import { Button } from '@cool/ui/components/ui/button';

defineProps<{
  modelValue: AgentIDEMode;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: AgentIDEMode];
  select: [value: AgentIDEMode];
}>();

function select(mode: AgentIDEMode) {
  emit('update:modelValue', mode);
  emit('select', mode);
}
</script>

<template>
  <div class="mode-change-popover-content w-full">
    <div class="mb-1.5 px-2 text-xs font-semibold leading-none text-muted-foreground">
      运行模式
    </div>
    <ul class="flex flex-col gap-1">
      <li v-for="opt in AGENT_MODE_OPTIONS" :key="opt.value">
        <Button
          variant="ghost"
          class="h-auto w-full items-start justify-start gap-2.5 whitespace-normal rounded-xl p-2.5 text-left transition-colors"
          :class="
            modelValue === opt.value
              ? 'bg-accent-soft hover:bg-accent-soft'
              : 'hover:bg-surface-hover'
          "
          @click="select(opt.value)"
        >
          <div
            class="flex size-7 shrink-0 items-center justify-center rounded-lg"
            :class="
              modelValue === opt.value
                ? 'bg-surface text-pill-active-icon shadow-xs'
                : 'bg-canvas text-muted-foreground'
            "
          >
            <component
              :is="opt.icon"
              class="size-4"
              stroke-width="1.75"
            />
          </div>
          <div class="min-w-0 flex-1">
            <div class="text-xs font-semibold leading-snug text-foreground">
              {{ opt.label }}
            </div>
            <div class="mt-0.5 text-xs leading-snug text-muted-foreground">
              {{ opt.description }}
            </div>
          </div>
        </Button>
      </li>
    </ul>
  </div>
</template>
