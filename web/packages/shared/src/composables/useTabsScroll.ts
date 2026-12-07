import { ref, nextTick } from 'vue';

export function useTabsScroll() {
  const navScroll = ref<HTMLElement | null>(null);
  const navWrap = ref<HTMLElement | null>(null);
  const scrollable = ref(false);

  /**
   * 滚动到指定位置
   * @param value 目标位置
   * @param amplitude 每次滚动的步长
   */
  function scrollTo(value: number, amplitude: number): void {
    if (!navScroll.value) return;
    
    const currentScroll = navScroll.value.scrollLeft;
    const scrollWidth =
      (amplitude > 0 && currentScroll + amplitude >= value) ||
      (amplitude < 0 && currentScroll + amplitude <= value)
        ? value
        : currentScroll + amplitude;
    
    navScroll.value.scrollTo(scrollWidth, 0);
    
    if (scrollWidth === value) return;
    
    requestAnimationFrame(() => scrollTo(value, amplitude));
  }

  /**
   * 向左滚动
   */
  function scrollPrev(): void {
    if (!navScroll.value) return;
    
    const containerWidth = navScroll.value.offsetWidth;
    const currentScroll = navScroll.value.scrollLeft;

    if (!currentScroll) return;
    
    const scrollLeft = currentScroll > containerWidth ? currentScroll - containerWidth : 0;
    scrollTo(scrollLeft, (scrollLeft - currentScroll) / 20);
  }

  /**
   * 向右滚动
   */
  function scrollNext(): void {
    if (!navScroll.value) return;
    
    const containerWidth = navScroll.value.offsetWidth;
    const navWidth = navScroll.value.scrollWidth;
    const currentScroll = navScroll.value.scrollLeft;

    if (navWidth - currentScroll <= containerWidth) return;
    
    const scrollLeft =
      navWidth - currentScroll > containerWidth * 2
        ? currentScroll + containerWidth
        : navWidth - containerWidth;
    
    scrollTo(scrollLeft, (scrollLeft - currentScroll) / 20);
  }

  /**
   * 更新滚动状态
   * @param autoScroll 是否自动滚动到当前激活的标签
   */
  async function updateNavScroll(activeKey: string, autoScroll?: boolean): Promise<void> {
    await nextTick();
    if (!navScroll.value) return;
    
    const containerWidth = navScroll.value.offsetWidth;
    const navWidth = navScroll.value.scrollWidth;

    if (containerWidth < navWidth) {
      scrollable.value = true;
      if (autoScroll) {
        const tagList = Array.from(navScroll.value.querySelectorAll('.tabs-card-scroll-item'));
        tagList.forEach((tag) => {
          if (tag.id === `tag${activeKey.split('/').join('\\/')}`) {
            (tag as HTMLElement).scrollIntoView({ behavior: 'smooth', inline: 'center' });
          }
        });
      }
    } else {
      scrollable.value = false;
    }
  }

  /**
   * 使用 ResizeObserver 监听容器尺寸变化
   */
  function observeResize(callback: () => void): (() => void) {
    if (!navWrap.value) return () => {};
    
    const resizeObserver = new ResizeObserver(() => {
      callback();
    });
    
    resizeObserver.observe(navWrap.value);
    
    return () => {
      resizeObserver.disconnect();
    };
  }

  return {
    navScroll,
    navWrap,
    scrollable,
    scrollPrev,
    scrollNext,
    updateNavScroll,
    observeResize,
  };
}
