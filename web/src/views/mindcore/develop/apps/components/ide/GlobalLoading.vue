<script setup lang="ts">
import { ref } from 'vue';

const loading = ref(false);
const loadingText = ref('加载中...');

function show(text?: string) {
  loadingText.value = text || '加载中...';
  loading.value = true;
}

function hide() {
  loading.value = false;
}

defineExpose({
  show,
  hide,
});
</script>

<template>
  <Teleport to="body">
    <Transition
      enter-active-class="transition-opacity duration-200"
      enter-from-class="opacity-0"
      enter-to-class="opacity-100"
      leave-active-class="transition-opacity duration-200"
      leave-from-class="opacity-100"
      leave-to-class="opacity-0"
    >
      <div
        v-if="loading"
        class="fixed inset-0 z-100 flex items-center justify-center bg-black/30 backdrop-blur-sm"
      >
        <div class="flex flex-col items-center gap-3 rounded-lg bg-white px-6 py-4 shadow-lg">
          <div class="size-8 animate-spin rounded-full border-4 border-gray-200 border-t-blue-500" />
          <span class="text-sm text-gray-600">{{ loadingText }}</span>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
