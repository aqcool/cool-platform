<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue';

const progress = ref(0);

function update() {
  const doc = document.documentElement;
  const max = doc.scrollHeight - doc.clientHeight;
  progress.value = max > 0 ? Math.min(1, Math.max(0, window.scrollY / max)) : 0;
}

onMounted(() => {
  update();
  window.addEventListener('scroll', update, { passive: true });
  window.addEventListener('resize', update, { passive: true });
});

onBeforeUnmount(() => {
  window.removeEventListener('scroll', update);
  window.removeEventListener('resize', update);
});

const barStyle = computed(() => ({
  transform: `scaleX(${progress.value})`,
}));
</script>

<template>
  <div class="pointer-events-none fixed inset-x-0 top-0 z-[60] h-[2px] bg-transparent">
    <div
      class="h-full origin-left bg-[var(--brand-bg)] transition-transform duration-75 ease-out"
      :style="barStyle"
    />
  </div>
</template>
