<script setup lang="ts">
import type { AgentIDEMode } from './agentMode';
import { AGENT_MODE_OPTIONS } from './agentMode';
import { cozeAgentTheme as t } from './cozeAgentTheme';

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
  <div class="mode-change-popover-content w-[453px]">
    <div
      class="mb-3 px-1 text-[15px] font-semibold leading-none"
      :style="{ color: t.textPrimary }"
    >
      选择模式
    </div>
    <ul class="flex flex-col gap-2.5">
      <li v-for="opt in AGENT_MODE_OPTIONS" :key="opt.value">
        <button
          type="button"
          class="flex w-full gap-3 rounded-xl border p-3.5 text-left transition-colors"
          :class="
            modelValue === opt.value
              ? 'border-[#5a5cf5] bg-[#eef3ff]'
              : 'border-[#e5e6eb] bg-white hover:border-[#c9cdd4] hover:bg-[#f7f8fa]'
          "
          @click="select(opt.value)"
        >
          <div
            class="flex size-9 shrink-0 items-center justify-center rounded-lg"
            :class="modelValue === opt.value ? 'bg-white/80' : 'bg-[#f2f3f5]'"
          >
            <component
              :is="opt.icon"
              class="size-[18px]"
              :class="modelValue === opt.value ? 'text-[#5a5cf5]' : 'text-[#4e5969]'"
              stroke-width="1.75"
            />
          </div>
          <div class="min-w-0 flex-1 pt-0.5">
            <div
              class="text-[14px] font-medium leading-snug"
              :style="{ color: t.textPrimary }"
            >
              {{ opt.label }}
            </div>
            <div
              class="mt-1.5 text-[12px] leading-[1.55]"
              :style="{ color: t.textSecondary }"
            >
              {{ opt.description }}
            </div>
          </div>
        </button>
      </li>
    </ul>
  </div>
</template>
