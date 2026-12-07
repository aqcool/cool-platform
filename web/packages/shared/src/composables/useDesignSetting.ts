import { computed } from 'vue';
import { useProjectSettingStore } from '../store/modules/projectSetting';

export function useDesignSetting() {
  const settingStore = useProjectSettingStore();

  const getDarkTheme = computed(() => settingStore.darkTheme);

  const getAppTheme = computed(() => settingStore.appTheme);

  const getRadius = computed(() => settingStore.radius);

  return {
    getDarkTheme,
    getAppTheme,
    getRadius,
  };
}
