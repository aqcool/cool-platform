// 移动端布局断点宽度
export const MOBILE_WIDTH = 800

// app theme preset color (oklch format)
export const THEMES = ['zinc', 'red', 'rose', 'orange', 'green', 'blue', 'yellow', 'violet'] as const
export type Theme = typeof THEMES[number]

export const THEME_PRIMARY_COLORS: { theme: Theme; primaryColor: string }[] = [
  { theme: 'zinc', primaryColor: 'oklch(44.2% 0.017 285.786)' },
  { theme: 'red', primaryColor: 'oklch(57.7% 0.245 27.325)' },
  { theme: 'rose', primaryColor: 'oklch(0.645 0.246 16.439)' },
  { theme: 'orange', primaryColor: 'oklch(0.705 0.213 47.604)' },
  { theme: 'green', primaryColor: 'oklch(0.723 0.219 149.579)' },
  { theme: 'blue', primaryColor: 'oklch(48.8% 0.243 264.376)' },
  { theme: 'yellow', primaryColor: 'oklch(68.1% 0.162 75.834)' },
  { theme: 'violet', primaryColor: 'oklch(0.606 0.25 292.717)' },
] as const

export const RADIUS = [0, 0.25, 0.5, 0.75, 1] as const
export type Radius = typeof RADIUS[number]

const setting = {
  //深色主题 (null = system, false = light, true = dark)
  darkTheme: null as boolean | null,
  //系统主题色
  appTheme: 'blue',
  //圆角
  radius: 0.75,
  //侧边栏样式 sidebar 默认 inset 内嵌 floating 浮动
  sidebarVariant: 'inset',
  //多标签
  multiTabsSetting: {
    //是否显示
    show: true,
    //固定多标签
    fixed: true,
  },
  //面包屑
  crumbsSetting: {
    //是否显示
    show: true,
    //显示图标
    showIcon: true,
  },
};
export default setting;
