// 移动端布局断点宽度
export const MOBILE_WIDTH = 800;

export const THEMES = ['obsidian', 'cobalt', 'warm'] as const;
export type Theme = (typeof THEMES)[number];

export interface ThemePaletteOption {
  theme: Theme;
  name: string;
  dot: string;
}

export const THEME_PALETTES: ThemePaletteOption[] = [
  { theme: 'obsidian', name: '石墨黑', dot: '#18181B' },
  { theme: 'cobalt', name: '科技蓝', dot: '#0052D9' },
  { theme: 'warm', name: '暖石纸白', dot: '#B45309' },
];

export const THEME_PRIMARY_COLORS: { theme: Theme; primaryColor: string }[] = [
  { theme: 'obsidian', primaryColor: '#18181B' },
  { theme: 'cobalt', primaryColor: '#0052D9' },
  { theme: 'warm', primaryColor: '#B45309' },
];

export function normalizeTheme(raw?: string | null): Theme {
  if (raw === 'obsidian' || raw === 'cobalt' || raw === 'warm') {
    return raw;
  }
  if (raw === 'blue') return 'cobalt';
  if (raw === 'orange' || raw === 'yellow') return 'warm';
  return 'obsidian';
}

export const RADIUS = [0, 0.25, 0.5, 0.75, 1] as const;
export type Radius = (typeof RADIUS)[number];

export const CONTENT_WIDTH_MODES = ['fluid', 'fixed'] as const;
export type ContentWidthMode = (typeof CONTENT_WIDTH_MODES)[number];

// 定宽模式下主体内容区统一最大宽度（与 BaseLayout / MindcoreLayout 共享，避免双端漂移）
export const CONTENT_FIXED_MAX_WIDTH_CLASS = 'mx-auto max-w-[1200px]';

export function normalizeContentWidth(raw?: string | null): ContentWidthMode {
  return raw === 'fixed' ? 'fixed' : 'fluid';
}

const setting = {
  //深色主题 (null = system, false = light, true = dark)
  darkTheme: null as boolean | null,
  //系统配色方案
  appTheme: 'obsidian' as Theme,
  //圆角
  radius: 0.75,
  //侧边栏样式 sidebar 默认 inset 内嵌 floating 浮动
  sidebarVariant: 'inset',
  //内容区域宽度模式：fluid 流式自适应 / fixed 定宽居中
  contentWidth: 'fluid' as ContentWidthMode,
  //多标签（默认关闭）
  multiTabsSetting: {
    show: false,
    fixed: false,
  },
  //面包屑（默认关闭）
  crumbsSetting: {
    show: false,
    showIcon: false,
  },
};
export default setting;
