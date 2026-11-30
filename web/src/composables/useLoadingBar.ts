/**
 * Loading Bar Composable
 * 替代 naive-ui 的 useLoadingBar
 * 用于显示页面顶部进度条
 */

import { ref, computed } from 'vue';
import { createGlobalState } from '@vueuse/core';

const useGlobalLoadingBar = createGlobalState(() => {
  const loading = ref(false);
  const progress = ref(0);
  const started = ref(false);

  let animationFrame: number | null = null;
  let lastTimestamp = 0;

  function animate(timestamp: number) {
    if (!started.value) return;

    if (!lastTimestamp) {
      lastTimestamp = timestamp;
    }

    const delta = timestamp - lastTimestamp;

    // 模拟进度：开始快，中间慢，接近 100% 时慢
    if (progress.value < 30) {
      progress.value += (delta / 100) * 2; // 快速
    } else if (progress.value < 70) {
      progress.value += (delta / 100) * 1; // 中速
    } else {
      progress.value += (delta / 100) * 0.3; // 慢速
    }

    // 不超过 95%
    progress.value = Math.min(progress.value, 95);

    if (progress.value < 95) {
      animationFrame = requestAnimationFrame(animate);
    }

    lastTimestamp = timestamp;
  }

  function start() {
    if (loading.value) return;

    loading.value = true;
    progress.value = 0;
    started.value = true;
    lastTimestamp = 0;

    animationFrame = requestAnimationFrame(animate);
  }

  function finish() {
    if (!loading.value) return;

    loading.value = false;
    started.value = false;

    if (animationFrame) {
      cancelAnimationFrame(animationFrame);
      animationFrame = null;
    }

    // 快速完成到 100%
    progress.value = 100;

    // 延迟后重置
    setTimeout(() => {
      progress.value = 0;
    }, 300);
  }

  function error() {
    if (!loading.value) return;

    loading.value = false;
    started.value = false;

    if (animationFrame) {
      cancelAnimationFrame(animationFrame);
      animationFrame = null;
    }

    // 错误时显示红色并完成
    progress.value = 100;

    // 延迟后重置
    setTimeout(() => {
      progress.value = 0;
    }, 300);
  }

  return {
    loading,
    progress,
    start,
    finish,
    error,
  };
});

export interface LoadingBarInstance {
  /** 开始加载 */
  start: () => void;
  /** 完成加载 */
  finish: () => void;
  /** 加载失败 */
  error: () => void;
  /** 是否正在加载 */
  isLoading: () => boolean;
}

/**
 * 使用 Loading Bar
 * @returns LoadingBar 实例
 */
export function useLoadingBar(): LoadingBarInstance {
  const { start, finish, error, loading } = useGlobalLoadingBar();

  return {
    start,
    finish,
    error,
    isLoading: () => loading.value,
  };
}

/**
 * 全局 Loading Bar 状态（用于在 App.vue 中显示）
 */
export function useGlobalLoadingBarState() {
  return useGlobalLoadingBar();
}
