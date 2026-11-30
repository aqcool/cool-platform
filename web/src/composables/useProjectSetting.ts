import { computed } from 'vue';
import { useProjectSettingStore } from '@/store/modules/projectSetting';

export function useProjectSetting() {
  const projectStore = useProjectSettingStore();

  const getSidebarVariant = computed(() => projectStore.sidebarVariant);

  const getIsMobile = computed(() => projectStore.isMobile);

  const getMultiTabsSetting = computed(() => projectStore.multiTabsSetting);

  const getCrumbsSetting = computed(() => projectStore.crumbsSetting);

  return {
    getSidebarVariant,
    getIsMobile,
    getMultiTabsSetting,
    getCrumbsSetting,
  };
}
