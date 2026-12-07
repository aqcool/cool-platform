import { computed } from 'vue';
import { useProjectSettingStore } from '../store/modules/projectSetting';

export function useProjectSetting() {
  const projectStore = useProjectSettingStore();

  const getSidebarVariant = computed(() => projectStore.sidebarVariant);

  const getIsMobile = computed(() => projectStore.isMobile);

  const getMultiTabsSetting = computed(() => projectStore.multiTabsSetting);

  const getCrumbsSetting = computed(() => projectStore.crumbsSetting);

  const getContentWidth = computed(() => projectStore.contentWidth);

  return {
    getSidebarVariant,
    getIsMobile,
    getMultiTabsSetting,
    getCrumbsSetting,
    getContentWidth,
  };
}
