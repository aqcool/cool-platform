<script setup lang="ts">
withDefaults(
  defineProps<{
    borderRadius?: string;
    duration?: number;
  }>(),
  {
    borderRadius: '26px',
    duration: 9,
  }
);
</script>

<template>
  <div
    class="glowing-border-shell relative p-[1.5px]"
    :style="{
      borderRadius,
      '--glow-duration': `${duration}s`,
    }"
  >
    <!-- Animated sweeping amber border layer -->
    <div
      aria-hidden="true"
      class="glowing-border-beam pointer-events-none absolute inset-0 overflow-hidden rounded-[inherit]"
    />
    <!-- Crisp inner surface -->
    <div
      class="relative z-10 h-full w-full overflow-hidden rounded-[calc(var(--inner-radius,26px)-1.5px)] bg-[var(--surface)]"
      :style="{ '--inner-radius': borderRadius }"
    >
      <slot />
    </div>
  </div>
</template>

<style scoped>
.glowing-border-shell {
  background: var(--hairline);
  box-shadow: var(--card-shadow);
}

.glowing-border-beam::before {
  content: '';
  position: absolute;
  inset: -120%;
  background: conic-gradient(
    from 0deg,
    transparent 0deg,
    transparent 290deg,
    color-mix(in srgb, var(--brand-bg) 55%, transparent) 325deg,
    var(--brand-bg) 348deg,
    transparent 360deg
  );
  animation: glowing-border-spin var(--glow-duration, 9s) linear infinite;
  opacity: 0.72;
}

@keyframes glowing-border-spin {
  from {
    transform: rotate(0deg);
  }
  to {
    transform: rotate(360deg);
  }
}

@media (prefers-reduced-motion: reduce) {
  .glowing-border-beam::before {
    animation: none;
    opacity: 0.25;
  }
}
</style>
