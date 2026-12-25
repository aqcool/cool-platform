<script setup lang="ts">
import { Motion } from 'motion-v';

withDefaults(
  defineProps<{
    delay?: number;
    duration?: number;
    yOffset?: number;
    blur?: string;
    class?: string;
  }>(),
  {
    delay: 0,
    duration: 0.65,
    yOffset: 20,
    blur: '10px',
    class: '',
  }
);
</script>

<template>
  <Motion
    as="div"
    :initial="{ opacity: 0, filter: `blur(${blur})`, y: yOffset }"
    :while-in-view="{ opacity: 1, filter: 'blur(0px)', y: 0 }"
    :in-view-options="{ once: true, amount: 0.15 }"
    :transition="{ duration, delay, ease: [0.22, 1, 0.36, 1] }"
    :class="$props.class"
  >
    <slot />
  </Motion>
</template>
