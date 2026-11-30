<script setup lang="ts">
import LoadingBar from './loading-bar.vue';
</script>

<template>
  <div class="relative">
    <LoadingBar />
    <slot />
  </div>
</template>
