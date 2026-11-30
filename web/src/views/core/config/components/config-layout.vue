<script setup lang="ts">
defineProps<{
  title: string;
  description: string;
}>();
</script>

<template>
  <div class="flex flex-col gap-6">
    <div class="flex-shrink-0">
      <h2 class="text-2xl font-semibold tracking-tight">
        {{ title }}
      </h2>
      <p class="text-sm text-muted-foreground">
        {{ description }}
      </p>
    </div>

    <div class="grid grid-cols-1 gap-8 lg:grid-cols-[240px_1fr]">
      <aside class="w-full lg:w-[240px] lg:self-start">
        <slot name="aside" />
      </aside>

      <section class="min-w-0">
        <slot />
      </section>
    </div>
  </div>
</template>
