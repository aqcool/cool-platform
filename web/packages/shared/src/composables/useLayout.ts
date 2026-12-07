import { ref } from 'vue';

const sidebarCollapsed = ref(false);
const referenceDrawerVisible = ref(false);
const currentReferences = ref<any[]>([]);

export function useLayout() {
  return {
    sidebarCollapsed,
    referenceDrawerVisible,
    currentReferences,
    toggleSidebar: () => (sidebarCollapsed.value = !sidebarCollapsed.value),
    setSidebarCollapsed: (val: boolean) => (sidebarCollapsed.value = val),
    showReferences: (refs: any[]) => {
      currentReferences.value = refs;
      referenceDrawerVisible.value = true;
      sidebarCollapsed.value = true; // 打开引用时自动收起侧边栏
    },
    hideReferences: () => {
      referenceDrawerVisible.value = false;
    },
  };
}
