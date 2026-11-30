<script setup lang="ts">
/** Coze GroupingContainer（center placement） */
defineProps<{
  title: string;
  /** 技能等分组内使用扁平 collapse-panel，去掉子项间距 */
  grouped?: boolean;
}>();
</script>

<template>
  <div class="orchestration-group pb-6 last:pb-3">
    <div class="mb-1.5 flex min-h-[22px] items-center justify-between px-2">
      <div class="text-sm font-semibold leading-5 text-[#1d2129]">
        {{ title }}
      </div>
      <slot name="actions" />
    </div>
    <div :class="grouped ? 'overflow-hidden rounded-lg bg-[rgba(46,46,56,0.04)]' : 'space-y-2'">
      <slot />
    </div>
  </div>
</template>
