<script setup lang="ts">
withDefaults(
  defineProps<{
    items: string[];
    duration?: number;
  }>(),
  {
    duration: 34,
  }
);
</script>

<template>
  <div
    class="marquee-wrapper relative overflow-hidden [mask-image:linear-gradient(to_right,transparent,black_10%,black_90%,transparent)]"
  >
    <div
      class="marquee-track flex w-max items-center gap-3 py-1"
      :style="{ '--marquee-duration': `${duration}s` }"
    >
      <template v-for="copy in 2" :key="copy">
        <div
          v-for="(item, idx) in items"
          :key="`${copy}-${idx}`"
          class="inline-flex shrink-0 items-center gap-2 rounded-full border border-[var(--hairline)] bg-[var(--surface)] px-4 py-1.5 text-xs font-medium text-[var(--muted-foreground)]"
        >
          <span class="h-1.5 w-1.5 rounded-full bg-[var(--brand-bg)]/75" />
          <span class="whitespace-nowrap">{{ item }}</span>
        </div>
      </template>
    </div>
  </div>
</template>

<style scoped>
.marquee-track {
  animation: marquee-scroll var(--marquee-duration, 34s) linear infinite;
}

.marquee-wrapper:hover .marquee-track {
  animation-play-state: paused;
}

@keyframes marquee-scroll {
  from {
    transform: translateX(0);
  }
  to {
    transform: translateX(-50%);
  }
}

@media (prefers-reduced-motion: reduce) {
  .marquee-track {
    animation: none;
  }
}
</style>
