<script setup lang="ts">
import type { AgentIDEMode } from './agentMode';
import { AGENT_MODE_OPTIONS } from './agentMode';
import { Button } from '@/components/ui/button';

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
    <div class="mb-2 px-1 text-sm font-semibold leading-none text-slate-950">
      选择运行模式
    </div>
    <ul class="flex flex-col gap-1.5">
      <li v-for="opt in AGENT_MODE_OPTIONS" :key="opt.value">
        <Button
          variant="outline"
          class="h-auto w-full items-start justify-start gap-2.5 whitespace-normal rounded-lg p-2.5 text-left"
          :class="
            modelValue === opt.value
              ? 'border-blue-200 bg-blue-50'
              : 'border-slate-200 bg-white hover:border-slate-300 hover:bg-slate-50'
          "
          @click="select(opt.value)"
        >
          <div
            class="flex size-8 shrink-0 items-center justify-center rounded-md"
            :class="modelValue === opt.value ? 'bg-white text-blue-700' : 'bg-slate-100 text-slate-600'"
          >
            <component
              :is="opt.icon"
              class="size-[18px]"
              stroke-width="1.75"
            />
          </div>
          <div class="min-w-0 flex-1 pt-0.5">
            <div class="text-sm font-medium leading-snug text-slate-950">
              {{ opt.label }}
            </div>
            <div class="mt-1 text-xs leading-snug text-slate-500">
              {{ opt.description }}
            </div>
          </div>
        </Button>
      </li>
    </ul>
  </div>
</template>
