import onErrorImage from '@/assets/images/onerror.png';

const DEFAULT_MODAL_GUTTER = 32;

export function fallbackSrc(): string {
  return onErrorImage;
}

export function errorImg(event?: Event | null): string {
  const src = fallbackSrc();
  const target = event?.target;

  if (target instanceof HTMLImageElement && target.src !== src) {
    target.src = src;
  }

  return src;
}

export function adaModalWidth(width: number): number {
  if (typeof window === 'undefined') {
    return width;
  }

  const viewportWidth = window.innerWidth || document.documentElement.clientWidth || width;
  const safeWidth = Math.max(viewportWidth - DEFAULT_MODAL_GUTTER * 2, 320);

  return Math.min(width, safeWidth);
}

