<script setup lang="ts">
import { ChevronLeft, ChevronRight } from 'lucide-vue-next';

const props = withDefaults(
  defineProps<{
    open: boolean;
    placement: 'left' | 'right';
    width?: number;
    title: string;
  }>(),
  { width: 400 },
);

const emit = defineEmits<{
  'update:open': [value: boolean];
}>();

function toggle() {
  emit('update:open', !props.open);
}
</script>

<template>
  <div
    class="multi-agent-side-sheet pointer-events-none absolute inset-y-0 z-20"
    :class="placement === 'left' ? 'left-0' : 'right-0'"
    :style="{ width: open ? `${width}px` : '0px' }"
  >
    <button
      v-if="!open"
      type="button"
      class="pointer-events-auto absolute top-[18px] z-30 flex size-7 items-center justify-center rounded border border-[rgba(29,28,35,0.08)] bg-white shadow-sm"
      :class="placement === 'left' ? 'left-0' : 'right-0'"
      :title="open ? '收起' : '展开'"
      @click="toggle"
    >
      <ChevronRight v-if="placement === 'left'" class="size-4 text-[#86909c]" />
      <ChevronLeft v-else class="size-4 text-[#86909c]" />
    </button>

    <div
      v-show="open"
      class="pointer-events-auto flex h-full flex-col overflow-hidden bg-[#f7f7fa] shadow-[0_6px_8px_0_rgba(29,28,35,0.06),0_0_2px_0_rgba(29,28,35,0.18)] transition-[width] duration-100"
      :style="{ width: `${width}px` }"
    >
      <header
        class="flex h-14 shrink-0 items-center border-b border-[rgba(29,28,35,0.08)] px-6"
        :class="placement === 'left' ? 'flex-row-reverse' : ''"
      >
        <button
          type="button"
          class="inline-flex size-5 shrink-0 items-center justify-center rounded border border-[rgba(29,28,35,0.08)] bg-white shadow-sm"
          @click="toggle"
        >
          <ChevronLeft v-if="placement === 'left'" class="size-3 text-[#86909c]" />
          <ChevronRight v-else class="size-3 text-[#86909c]" />
        </button>
        <div
          class="flex min-w-0 flex-1 items-center justify-between gap-3"
          :class="placement === 'left' ? 'flex-row-reverse pr-2' : 'pl-2'"
        >
          <h2 class="shrink-0 text-lg font-semibold text-[#1c1d23]">{{ title }}</h2>
          <div class="flex items-center">
            <slot name="actions" />
          </div>
        </div>
      </header>
      <div class="min-h-0 flex-1 overflow-hidden">
        <slot />
      </div>
    </div>
  </div>
</template>
