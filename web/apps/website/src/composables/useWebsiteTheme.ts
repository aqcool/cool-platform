import { computed, ref, watch } from 'vue';
import { usePreferredDark } from '@vueuse/core';

export type WebsitePalette = 'warm';
export type WebsiteAppearance = 'light' | 'dark' | 'system';

const APPEARANCE_KEY = 'cool-website-appearance';

function readAppearance(): WebsiteAppearance {
  if (typeof window === 'undefined') return 'system';
  const raw = window.localStorage.getItem(APPEARANCE_KEY);
  if (raw === 'light' || raw === 'dark' || raw === 'system') return raw;
  return 'system';
}

const palette = ref<WebsitePalette>('warm');
const appearance = ref<WebsiteAppearance>(readAppearance());
let initialized = false;

export function useWebsiteTheme() {
  const preferredDark = usePreferredDark();

  const isDark = computed(() => {
    if (appearance.value === 'system') return preferredDark.value;
    return appearance.value === 'dark';
  });

  function apply() {
    if (typeof document === 'undefined') return;
    const root = document.documentElement;
    root.dataset.palette = 'warm';
    root.classList.toggle('dark', isDark.value);
  }

  function setAppearance(next: WebsiteAppearance) {
    appearance.value = next;
    if (typeof window !== 'undefined') {
      window.localStorage.setItem(APPEARANCE_KEY, next);
    }
    apply();
  }

  function toggleDark() {
    setAppearance(isDark.value ? 'light' : 'dark');
  }

  if (!initialized) {
    initialized = true;
    watch(isDark, () => apply(), { immediate: true });
  }

  return {
    palette,
    appearance,
    isDark,
    setAppearance,
    toggleDark,
  };
}
