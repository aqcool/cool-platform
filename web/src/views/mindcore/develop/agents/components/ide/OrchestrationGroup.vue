<script setup lang="ts">
import { Separator } from '@/components/ui/separator';

defineProps<{
  title: string;
  /** 技能等分组内使用扁平面板，去掉子项间距 */
  grouped?: boolean;
}>();
</script>

<template>
  <div class="orchestration-group">
    <div class="mb-2 flex min-h-5 items-center gap-2.5 px-0.5">
      <div class="shrink-0 text-xs font-semibold text-foreground">
        {{ title }}
      </div>
      <Separator class="flex-1" />
      <div class="shrink-0"><slot name="actions" /></div>
    </div>
    <div
      :class="
        grouped ? 'overflow-hidden rounded-lg border bg-card shadow-xs' : 'flex flex-col gap-1.5'
      "
    >
      <slot />
    </div>
  </div>
</template>
