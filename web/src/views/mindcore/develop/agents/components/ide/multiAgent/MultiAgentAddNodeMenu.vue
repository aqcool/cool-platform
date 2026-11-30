<script setup lang="ts">
import { MULTI_AGENT_PALETTE, type MultiAgentPaletteItem } from './palette';

defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  pick: [item: MultiAgentPaletteItem];
}>();
</script>

<template>
  <div
    v-if="open"
    class="pointer-events-auto w-[360px] overflow-hidden rounded-xl border border-[#e5e6eb] bg-white shadow-xl"
  >
    <div class="border-b border-[#f2f3f5] px-4 py-3 text-xs text-[#86909c]">
      将节点拖拽到画布中，或双击画布添加节点
    </div>
    <div class="divide-y divide-[#f2f3f5]">
      <div
        v-for="item in MULTI_AGENT_PALETTE"
        :key="item.type"
        class="flex items-center gap-3 px-4 py-3"
      >
        <div
          class="flex size-10 shrink-0 items-center justify-center rounded-xl"
          :class="item.iconClass"
        >
          <component :is="item.icon" class="size-5" />
        </div>
        <div class="min-w-0 flex-1">
          <div class="text-sm font-medium text-[#1d2129]">{{ item.title }}</div>
          <div class="text-xs text-[#86909c]">{{ item.subtitle }}</div>
        </div>
        <button
          type="button"
          class="shrink-0 rounded-md px-3 py-1 text-sm text-[#3370ff] transition-colors hover:bg-[rgba(51,112,255,0.08)]"
          @click.stop="emit('pick', item)"
        >
          {{ item.action === 'select' ? '选择' : '添加' }}
        </button>
      </div>
    </div>
  </div>
</template>
