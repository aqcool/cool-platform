<template>
  <div class="relative">
    <LoadingBar />
    <slot></slot>
  </div>
</template>

<script lang="ts">
import { defineComponent } from 'vue';
import LoadingBar from './loading-bar.vue';

export default defineComponent({
  name: 'LoadingBarProvider',
  components: {
    LoadingBar,
  },
  setup() {
    return {};
  },
});
</script>
