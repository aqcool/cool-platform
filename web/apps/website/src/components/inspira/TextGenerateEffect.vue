<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';

const props = withDefaults(
  defineProps<{
    text: string;
    delay?: number;
    stagger?: number;
    duration?: number;
  }>(),
  {
    delay: 0.04,
    stagger: 0.045,
    duration: 0.55,
  }
);

const chars = computed(() => Array.from(props.text));
const visible = ref(false);

onMounted(() => {
  window.requestAnimationFrame(() => {
    visible.value = true;
  });
});
</script>

<template>
  <span class="inline-block">
    <span
      v-for="(ch, idx) in chars"
      :key="`${idx}-${ch}`"
      class="inline-block transition-all ease-out"
      :style="{
        transitionDuration: `${duration}s`,
        transitionDelay: `${delay + idx * stagger}s`,
        opacity: visible ? 1 : 0,
        filter: visible ? 'blur(0px)' : 'blur(8px)',
        transform: visible ? 'translateY(0px)' : 'translateY(10px)',
      }"
    >
      {{ ch === ' ' ? '\u00A0' : ch }}
    </span>
  </span>
</template>
