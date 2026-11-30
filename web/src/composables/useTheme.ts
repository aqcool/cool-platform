import { computed, watch, onMounted } from 'vue';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { THEME_PRIMARY_COLORS, type Theme } from '@/settings/projectSetting';

export function useDarkMode() {
  const settingStore = useProjectSettingStore();

  const isDark = computed(() => {
    if (settingStore.darkTheme === null || settingStore.darkTheme === undefined) {
      return window.matchMedia('(prefers-color-scheme: dark)').matches;
    }
    return settingStore.darkTheme;
  });

  function toggleDarkMode() {
    settingStore.setDarkTheme(!isDark.value);
  }

  return { isDark, toggleDarkMode };
}

/**
 * 应用 oklch 主题色到 CSS 变量
 */
export function applyThemeColor(theme: Theme) {
  const color = THEME_PRIMARY_COLORS.find(c => c.theme === theme)?.primaryColor;
  if (color) {
    document.documentElement.style.setProperty('--primary', color);
    document.documentElement.style.setProperty('--ring', color);
  }
}

/**
 * 应用圆角 CSS 变量到 document root
 */
export function applyRadius(val: number) {
  document.documentElement.style.setProperty('--radius', `${val}rem`);
}

/**
 * 在 App.vue 中调用此 composable，确保应用启动时就从持久化 store 中恢复所有 CSS 变量。
 * 同时 watch store 变化以实时更新。
 */
export function useThemeInit() {
  const settingStore = useProjectSettingStore();

  // 应用初始化
  onMounted(() => {
    // 恢复主题色
    applyThemeColor(settingStore.appTheme as Theme);

    // 恢复圆角
    applyRadius(settingStore.radius);
  });

  // 监听暗色模式切换（oklch 格式不需要根据暗色模式调整）
  watch(
    () => settingStore.darkTheme,
    () => {
      // oklch 格式的主题色在亮色和暗色模式下保持一致
    }
  );

  // 监听主题色变更
  watch(
    () => settingStore.appTheme,
    (theme) => {
      applyThemeColor(theme as Theme);
    }
  );

  // 监听圆角变更
  watch(
    () => settingStore.radius,
    (val) => {
      applyRadius(val);
    }
  );
}
