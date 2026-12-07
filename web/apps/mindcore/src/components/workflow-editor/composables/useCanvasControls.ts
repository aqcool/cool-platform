import { ref, watch, type Ref } from 'vue';

type VueFlowInstance = {
  zoomIn: () => void;
  zoomOut: () => void;
  setTransform: (viewport: { zoom: number; x: number; y: number }) => void;
  fitView: (options?: { padding?: number; duration?: number }) => void;
  getViewport: () => { zoom: number };
  onViewportChange: (handler: (viewport: { zoom: number }) => void) => void;
};

/**
 * 画布控制 composable（缩放/平移/适应视图）
 */
export function useCanvasControls(vueFlowInstanceRef: Ref<VueFlowInstance | null>) {
  const zoom = ref(1);
  const isMinimapOpen = ref(false);

  /**
   * 缩放画布
   */
  function zoomIn() {
    vueFlowInstanceRef.value?.zoomIn();
  }

  /**
   * 缩小画布
   */
  function zoomOut() {
    vueFlowInstanceRef.value?.zoomOut();
  }

  /**
   * 重置缩放
   */
  function zoomReset(value = 1) {
    vueFlowInstanceRef.value?.setTransform({ zoom: value, x: 0, y: 0 });
  }

  /**
   * 适应视图（显示所有节点）
   */
  function fitView() {
    vueFlowInstanceRef.value?.fitView({ padding: 0.2, duration: 200 });
  }

  /**
   * 居中视图
   */
  function centerView() {
    vueFlowInstanceRef.value?.fitView({ padding: 0.5, duration: 200 });
  }

  /**
   * 切换小地图
   */
  function toggleMinimap() {
    isMinimapOpen.value = !isMinimapOpen.value;
  }

  // 同步 viewport zoom 到本地 zoom ref
  watch(
    () => vueFlowInstanceRef.value,
    (instance) => {
      if (instance) {
        const viewport = instance.getViewport();
        zoom.value = viewport.zoom;
        instance.onViewportChange(({ zoom: newZoom }) => {
          zoom.value = newZoom;
        });
      }
    },
    { immediate: true }
  );

  return {
    zoom,
    isMinimapOpen,
    zoomIn,
    zoomOut,
    zoomReset,
    fitView,
    centerView,
    toggleMinimap,
  };
}
