<script setup lang="ts">
import { computed, ref } from 'vue';

const cardRef = ref<HTMLElement | null>(null);
const isHovered = ref(false);
const rotateX = ref(0);
const rotateY = ref(0);
const glareX = ref(50);
const glareY = ref(50);

function onPointerMove(e: PointerEvent) {
  const el = cardRef.value;
  if (!el) return;
  const rect = el.getBoundingClientRect();
  if (rect.width <= 0 || rect.height <= 0) return;

  const px = (e.clientX - rect.left) / rect.width;
  const py = (e.clientY - rect.top) / rect.height;

  glareX.value = px * 100;
  glareY.value = py * 100;

  // Restrained, tactile 3D tilt (-6deg .. +6deg)
  rotateY.value = (px - 0.5) * 11;
  rotateX.value = (0.5 - py) * 11;
  isHovered.value = true;
}

function onPointerLeave() {
  isHovered.value = false;
  rotateX.value = 0;
  rotateY.value = 0;
}

const cardStyle = computed(() => ({
  transform: isHovered.value
    ? `perspective(900px) rotateX(${rotateX.value.toFixed(2)}deg) rotateY(${rotateY.value.toFixed(2)}deg) translateY(-3px)`
    : 'perspective(900px) rotateX(0deg) rotateY(0deg) translateY(0px)',
  transition: isHovered.value
    ? 'transform 120ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 220ms ease, border-color 220ms ease'
    : 'transform 420ms cubic-bezier(0.22, 1, 0.36, 1), box-shadow 300ms ease, border-color 300ms ease',
}));

const glareStyle = computed(() => ({
  opacity: isHovered.value ? 1 : 0,
  background: `radial-gradient(240px circle at ${glareX.value.toFixed(1)}% ${glareY.value.toFixed(1)}%, rgba(245, 158, 11, 0.16), rgba(255, 255, 255, 0.18) 38%, transparent 72%)`,
}));
</script>

<template>
  <div
    ref="cardRef"
    class="glare-card-3d relative will-change-transform"
    :style="cardStyle"
    @pointermove="onPointerMove"
    @pointerleave="onPointerLeave"
  >
    <slot />
    <!-- Specular Glare Reflection Layer -->
    <div
      aria-hidden="true"
      class="pointer-events-none absolute inset-0 rounded-[inherit] transition-opacity duration-300"
      :style="glareStyle"
    />
  </div>
</template>
