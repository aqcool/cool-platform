<template>
  <Transition name="loading-bar-fade">
    <div v-if="progress > 0" class="fixed top-0 left-0 right-0 z-[9999] pointer-events-none">
      <!-- 背景轨道 -->
      <div class="h-0.5 bg-muted/30">
        <!-- 进度条主体 -->
        <div
          class="h-full transition-all duration-300 ease-out"
          :class="{
            'bg-primary': !errorState,
            'bg-destructive': errorState,
          }"
          :style="{ width: `${progress}%` }"
        >
          <!-- 前端发光点 -->
          <div
            v-if="progress < 100"
            class="absolute right-0 top-1/2 -translate-y-1/2 w-2 h-2 rounded-full shadow-lg"
            :class="{
              'bg-primary shadow-primary/50': !errorState,
              'bg-destructive shadow-destructive/50': errorState,
            }"
          ></div>
        </div>
      </div>
    </div>
  </Transition>
</template>

<script lang="ts" setup>
import { computed } from 'vue';
import { useGlobalLoadingBarState } from '@cool/ui/composables/useLoadingBar';

const { progress, loading } = useGlobalLoadingBarState();

const errorState = computed(() => {
  // 如果进度是 100% 但 loading 为 false，可能是错误或完成
  return progress.value === 100 && !loading.value;
});
</script>

<style scoped>
.loading-bar-fade-enter-active,
.loading-bar-fade-leave-active {
  transition: opacity 0.3s ease;
}

.loading-bar-fade-enter-from,
.loading-bar-fade-leave-to {
  opacity: 0;
}
</style>
