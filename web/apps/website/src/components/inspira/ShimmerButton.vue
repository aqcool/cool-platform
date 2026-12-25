<script setup lang="ts">
import { RouterLink } from 'vue-router';

withDefaults(
  defineProps<{
    href?: string;
    to?: string;
    target?: string;
    class?: string;
  }>(),
  {
    href: undefined,
    to: undefined,
    target: undefined,
    class: '',
  }
);
</script>

<template>
  <component
    :is="to ? RouterLink : href ? 'a' : 'button'"
    v-bind="
      to
        ? { to }
        : href
          ? { href, target, rel: target === '_blank' ? 'noopener' : undefined }
          : { type: 'button' }
    "
    class="shimmer-btn group relative inline-flex items-center justify-center gap-2 overflow-hidden rounded-full bg-[var(--brand-bg)] px-6 py-3 text-sm font-medium text-[var(--brand-fg)] shadow-[var(--card-shadow)] transition-all duration-200 hover:opacity-95 hover:scale-[1.01] active:scale-[0.98]"
    :class="$props.class"
  >
    <span class="shimmer-sweep pointer-events-none absolute inset-0 -translate-x-full bg-gradient-to-r from-transparent via-white/25 to-transparent" />
    <span class="relative z-10 inline-flex items-center gap-2">
      <slot />
    </span>
  </component>
</template>

<style scoped>
.shimmer-sweep {
  animation: shimmer-slide 3.2s infinite ease-in-out;
}
.shimmer-btn:hover .shimmer-sweep {
  animation-duration: 1.5s;
}
@keyframes shimmer-slide {
  0% {
    transform: translateX(-120%);
  }
  45%,
  100% {
    transform: translateX(120%);
  }
}
@media (prefers-reduced-motion: reduce) {
  .shimmer-sweep {
    animation: none;
  }
}
</style>
