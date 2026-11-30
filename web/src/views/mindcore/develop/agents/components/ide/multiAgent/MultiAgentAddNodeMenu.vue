<script setup lang="ts">
import { MULTI_AGENT_PALETTE, type MultiAgentPaletteItem } from './palette';
import { Button } from '@/components/ui/button';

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
    class="pointer-events-auto w-[360px] overflow-hidden rounded-lg border border-slate-200 bg-white shadow-xl"
  >
    <div class="border-b border-slate-100 px-4 py-3 text-xs text-slate-500">
      将节点拖拽到画布中，或双击画布添加节点
    </div>
    <div class="divide-y divide-slate-100">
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
          <div class="text-sm font-medium text-slate-950">{{ item.title }}</div>
          <div class="text-xs text-slate-500">{{ item.subtitle }}</div>
        </div>
        <Button
          variant="ghost"
          size="sm"
          class="h-auto shrink-0 px-3 py-1 text-blue-700 hover:bg-blue-50 hover:text-blue-700"
          @click.stop="emit('pick', item)"
        >
          {{ item.action === 'select' ? '选择' : '添加' }}
        </Button>
      </div>
    </div>
  </div>
</template>
