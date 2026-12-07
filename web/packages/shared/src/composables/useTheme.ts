import { computed, watch, onMounted } from 'vue';
import { usePreferredDark } from '@vueuse/core';
import { useProjectSettingStore } from '../store/modules/projectSetting';
import { normalizeTheme, type Theme } from '../settings/projectSetting';

export function useDarkMode() {
  const settingStore = useProjectSettingStore();
  const preferredDark = usePreferredDark();

  const isDark = computed(() => {
    if (settingStore.darkTheme === null || settingStore.darkTheme === undefined) {
      return preferredDark.value;
    }
    return settingStore.darkTheme;
  });

  function toggleDarkMode() {
    settingStore.setDarkTheme(!isDark.value);
  }

  return { isDark, toggleDarkMode };
}

/**
 * 同步调色板属性到根节点，并清理历史内联主题变量避免覆盖亮暗变体
 */
export function applyThemeColor(theme?: Theme | string | null) {
  const palette = normalizeTheme(theme);
  const root = document.documentElement;
  root.dataset.palette = palette;
  root.style.removeProperty('--primary');
  root.style.removeProperty('--ring');
}

/**
 * 应用圆角 CSS 变量到 document root
 */
export function applyRadius(val: number) {
  document.documentElement.style.setProperty('--radius', `${val}rem`);
}

function applyDarkClass(dark: boolean) {
  document.documentElement.classList.toggle('dark', dark);
}

/**
 * 在 App.vue 中调用此 composable，确保应用启动及 Teleport 浮层均同步暗色与配色状态。
 */
export function useThemeInit() {
  const settingStore = useProjectSettingStore();
  const { isDark } = useDarkMode();

  onMounted(() => {
    applyDarkClass(isDark.value);
    applyThemeColor(settingStore.appTheme);
    applyRadius(settingStore.radius);
  });

  watch(
    isDark,
    (val) => {
      applyDarkClass(val);
    },
    { immediate: true }
  );

  watch(
    () => settingStore.appTheme,
    (theme) => {
      applyThemeColor(theme);
    }
  );

  watch(
    () => settingStore.radius,
    (val) => {
      applyRadius(val);
    }
  );
}
