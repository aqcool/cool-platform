<script setup lang="ts">
withDefaults(
  defineProps<{
    class?: string;
  }>(),
  {
    class: '',
  }
);
</script>

<template>
  <div
    class="relative transition-all duration-200 hover:-translate-y-0.5"
    :class="$props.class"
  >
    <slot />
  </div>
</template>
