<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue';

const props = withDefaults(
  defineProps<{
    squareSize?: number;
    gridGap?: number;
    flickerChance?: number;
    maxOpacity?: number;
  }>(),
  {
    squareSize: 4,
    gridGap: 8,
    flickerChance: 0.16,
    maxOpacity: 0.22,
  }
);

const canvasRef = ref<HTMLCanvasElement | null>(null);

let rafId = 0;
let resizeObserver: ResizeObserver | null = null;
let themeObserver: MutationObserver | null = null;
let intersectionObserver: IntersectionObserver | null = null;
let isVisible = true;
let isDark = false;
let cols = 0;
let rows = 0;
let squares = new Float32Array(0);
let lastTime = 0;

function syncTheme() {
  isDark = document.documentElement.classList.contains('dark');
}

function setupGrid() {
  const canvas = canvasRef.value;
  if (!canvas || !canvas.parentElement) return;
  const rect = canvas.parentElement.getBoundingClientRect();
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const w = Math.max(1, Math.floor(rect.width));
  const h = Math.max(1, Math.floor(rect.height));

  canvas.width = Math.floor(w * dpr);
  canvas.height = Math.floor(h * dpr);
  canvas.style.width = `${w}px`;
  canvas.style.height = `${h}px`;

  const step = props.squareSize + props.gridGap;
  cols = Math.ceil(w / step);
  rows = Math.ceil(h / step);
  squares = new Float32Array(cols * rows);
  for (let i = 0; i < squares.length; i++) {
    squares[i] = Math.random() * props.maxOpacity;
  }

  const ctx = canvas.getContext('2d');
  if (ctx) {
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  }
}

function draw(now: number) {
  const canvas = canvasRef.value;
  if (!canvas) return;
  const ctx = canvas.getContext('2d');
  if (!ctx) return;

  if (isVisible) {
    const dt = lastTime ? Math.min((now - lastTime) / 1000, 0.1) : 0.016;
    lastTime = now;

    const w = canvas.clientWidth || 1;
    const h = canvas.clientHeight || 1;
    ctx.clearRect(0, 0, w, h);

    const rgb = isDark ? '245, 158, 11' : '180, 83, 9';
    const step = props.squareSize + props.gridGap;

    for (let i = 0; i < cols; i++) {
      for (let j = 0; j < rows; j++) {
        const idx = i * rows + j;
        if (Math.random() < props.flickerChance * dt) {
          squares[idx] = Math.random() * props.maxOpacity;
        }
        const alpha = squares[idx];
        if (alpha > 0.01) {
          ctx.fillStyle = `rgba(${rgb}, ${alpha.toFixed(3)})`;
          ctx.fillRect(i * step, j * step, props.squareSize, props.squareSize);
        }
      }
    }
  }

  rafId = window.requestAnimationFrame(draw);
}

onMounted(() => {
  syncTheme();
  setupGrid();

  themeObserver = new MutationObserver(syncTheme);
  themeObserver.observe(document.documentElement, {
    attributes: true,
    attributeFilter: ['class'],
  });

  if (canvasRef.value?.parentElement) {
    resizeObserver = new ResizeObserver(setupGrid);
    resizeObserver.observe(canvasRef.value.parentElement);

    intersectionObserver = new IntersectionObserver(
      (entries) => {
        isVisible = entries[0]?.isIntersecting ?? true;
      },
      { threshold: 0 }
    );
    intersectionObserver.observe(canvasRef.value.parentElement);
  }

  const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  if (reduced) {
    draw(performance.now());
    window.cancelAnimationFrame(rafId);
    rafId = 0;
  } else {
    rafId = window.requestAnimationFrame(draw);
  }
});

onBeforeUnmount(() => {
  if (rafId) window.cancelAnimationFrame(rafId);
  resizeObserver?.disconnect();
  themeObserver?.disconnect();
  intersectionObserver?.disconnect();
});
</script>

<template>
  <canvas
    ref="canvasRef"
    aria-hidden="true"
    class="pointer-events-none absolute inset-0 z-0 h-full w-full [mask-image:radial-gradient(ellipse_70%_70%_at_50%_40%,black_20%,transparent_85%)]"
  />
</template>
