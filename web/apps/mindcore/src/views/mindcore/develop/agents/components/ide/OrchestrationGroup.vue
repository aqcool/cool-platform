<script setup lang="ts">
defineProps<{
  title: string;
  /** 分组列表容器：内部使用 hairline 分割 */
  grouped?: boolean;
}>();
</script>

<template>
  <section class="orchestration-group overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]">
    <div
      class="flex items-center justify-between gap-2 px-5 pt-5"
      :class="grouped ? 'pb-2' : 'pb-3'"
    >
      <h2 class="text-sm font-semibold tracking-tight text-foreground">
        {{ title }}
      </h2>
      <div class="shrink-0"><slot name="actions" /></div>
    </div>
    <div :class="grouped ? '' : 'px-5 pb-5'">
      <slot />
    </div>
  </section>
</template>
