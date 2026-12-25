<script setup lang="ts">
import { ref } from 'vue';

const containerRef = ref<HTMLElement | null>(null);
const active = ref(false);
const pillStyle = ref<Record<string, string>>({
  opacity: '0',
  transform: 'translate3d(0px, 0px, 0px)',
  width: '0px',
  height: '0px',
});

function onPointerOver(e: PointerEvent) {
  const container = containerRef.value;
  if (!container) return;
  const target = (e.target as HTMLElement | null)?.closest('[data-hover-card]') as HTMLElement | null;
  if (!target || !container.contains(target)) return;

  const cRect = container.getBoundingClientRect();
  const tRect = target.getBoundingClientRect();
  const pad = 6;

  active.value = true;
  pillStyle.value = {
    opacity: '1',
    transform: `translate3d(${(tRect.left - cRect.left - pad).toFixed(1)}px, ${(tRect.top - cRect.top - pad).toFixed(1)}px, 0px)`,
    width: `${(tRect.width + pad * 2).toFixed(1)}px`,
    height: `${(tRect.height + pad * 2).toFixed(1)}px`,
  };
}

function onPointerLeave() {
  active.value = false;
  pillStyle.value = {
    ...pillStyle.value,
    opacity: '0',
  };
}
</script>

<template>
  <div
    ref="containerRef"
    class="relative"
    @pointerover="onPointerOver"
    @pointerleave="onPointerLeave"
  >
    <!-- Smooth sliding warm-amber hover backdrop -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute top-0 left-0 z-0 rounded-[22px] bg-[var(--accent-soft)] transition-all duration-300 ease-out"
      :style="pillStyle"
    />
    <div class="relative z-10">
      <slot />
    </div>
  </div>
</template>
