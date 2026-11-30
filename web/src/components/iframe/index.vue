<template>
  <div class="relative w-full h-screen">
    <div
      v-if="loading"
      class="absolute inset-0 flex items-center justify-center bg-background/80 z-10"
    >
      <Loader2 class="h-8 w-8 animate-spin text-primary" />
    </div>
    <iframe :src="frameSrc" ref="frameRef" class="w-full h-full border-0"></iframe>
  </div>
</template>

<script setup lang="ts">
import { ref, unref, onMounted, nextTick } from 'vue';
import { useRoute } from 'vue-router';
import { Loader2 } from 'lucide-vue-next';

const currentRoute = useRoute();
const loading = ref(false);
const frameRef = ref<HTMLIFrameElement | null>(null);
const frameSrc = ref<string>('');

if (unref(currentRoute.meta)?.frameSrc) {
  frameSrc.value = unref(currentRoute.meta)?.frameSrc as string;
}

function hideLoading() {
  loading.value = false;
}

function init() {
  nextTick(() => {
    const iframe = unref(frameRef);
    if (!iframe) return;
    const _frame = iframe as any;
    if (_frame.attachEvent) {
      _frame.attachEvent('onload', () => {
        hideLoading();
      });
    } else {
      iframe.onload = () => {
        hideLoading();
      };
    }
  });
}

onMounted(() => {
  loading.value = true;
  init();
});

function open(src: string) {
  frameSrc.value = src;
}

defineExpose({
  open,
});
</script>
