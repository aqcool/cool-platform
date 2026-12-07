<script setup lang="ts">
import { MULTI_AGENT_PALETTE, type MultiAgentPaletteItem } from './palette';
import { Button } from '@cool/ui/components/ui/button';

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
    class="pointer-events-auto w-[360px] overflow-hidden rounded-2xl border border-[var(--hairline)] bg-popover shadow-[var(--popover-shadow)]"
  >
    <div class="border-b border-[var(--hairline)] px-4 py-3 text-xs text-muted-foreground">
      将节点拖拽到画布中，或双击画布添加节点
    </div>
    <div class="divide-y divide-[var(--hairline)]">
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
          <div class="text-sm font-medium text-foreground">{{ item.title }}</div>
          <div class="text-xs text-muted-foreground">{{ item.subtitle }}</div>
        </div>
        <Button
          variant="ghost"
          size="sm"
          class="h-auto shrink-0 rounded-xl px-3 py-1 text-pill-active-icon hover:bg-accent-soft hover:text-pill-active-icon"
          @click.stop="emit('pick', item)"
        >
          {{ item.action === 'select' ? '选择' : '添加' }}
        </Button>
      </div>
    </div>
  </div>
</template>
