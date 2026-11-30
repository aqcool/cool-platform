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

// Content Layout: full = 全宽, centered = 居中
export type ContentLayout = 'full' | 'centered'
export const CONTENT_LAYOUTS = [
  { label: 'Full', value: 'full' as const },
  { label: 'Centered', value: 'centered' as const },
]

const setting = {
  //深色主题 (null = system, false = light, true = dark)
  darkTheme: null as boolean | null,
  //系统主题色
  appTheme: 'blue',
  //圆角
  radius: 0.75,
  //布局模式 default 默认 compact 紧凑 full 全屏
  layoutMode: 'compact',
  //侧边栏样式 sidebar 默认 inset 内嵌 floating 浮动
  sidebarVariant: 'inset',
  //内容布局 full 全宽 centered 居中
  contentLayout: 'centered' as ContentLayout,
  // 是否处于移动端模式
  isMobile: false,
  //顶部
  headerSetting: {
    //固定顶部
    fixed: true,
    //显示重载按钮
    isReload: true,
  },
  //多标签
  multiTabsSetting: {
    //是否显示
    show: false,
    //固定多标签
    fixed: false,
  },
  //菜单
  menuSetting: {
    //分割菜单
    mixMenu: false,
    //触发移动端侧边栏的宽度
    mobileWidth: 800,
  },
  //面包屑
  crumbsSetting: {
    //是否显示
    show: false,
    //显示图标
    showIcon: false,
  },
};
export default setting;
