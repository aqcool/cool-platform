import { defineStore } from 'pinia';
import projectSetting from '@/settings/projectSetting';
import type { IheaderSetting, ImenuSetting, ImultiTabsSetting, IcrumbsSetting } from '/#/config';

const {
  darkTheme,
  appTheme,
  radius,
  layoutMode,
  sidebarVariant,
  contentLayout,
  isMobile,
  headerSetting,
  menuSetting,
  multiTabsSetting,
  crumbsSetting,
} = projectSetting;

interface ProjectSettingState {
  //深色主题 (null = system, false = light, true = dark)
  darkTheme: boolean | null;
  //系统主题色
  appTheme: string;
  //圆角
  radius: number;
  layoutMode: string; //布局模式
  sidebarVariant: string; //侧边栏样式
  contentLayout: string; //内容布局
  headerSetting: IheaderSetting; //顶部设置
  menuSetting: ImenuSetting; //菜单
  multiTabsSetting: ImultiTabsSetting; //多标签
  crumbsSetting: IcrumbsSetting; //面包屑
  isMobile: boolean; // 是否处于移动端模式
}

export const useProjectSettingStore = defineStore('app-project-setting', {
  state: (): ProjectSettingState => ({
    darkTheme,
    appTheme,
    radius,
    layoutMode,
    sidebarVariant,
    contentLayout,
    isMobile,
    headerSetting,
    menuSetting,
    multiTabsSetting,
    crumbsSetting,
  }),
  getters: {
    getDarkTheme(): boolean | null {
      return this.darkTheme;
    },
    getAppTheme(): string {
      return this.appTheme;
    },
    getRadius(): number {
      return this.radius;
    },
    getLayoutMode(): string {
      return this.layoutMode;
    },
    getSidebarVariant(): string {
      return this.sidebarVariant;
    },
    getContentLayout(): string {
      return this.contentLayout;
    },
    getIsMobile(): boolean {
      return this.isMobile;
    },
    getHeaderSetting(): object {
      return this.headerSetting;
    },
    getMenuSetting(): object {
      return this.menuSetting;
    },
    getMultiTabsSetting(): object {
      return this.multiTabsSetting;
    },
    getCrumbsSetting(): object {
      return this.crumbsSetting;
    },
  },
  actions: {
    setDarkTheme(value: boolean | null): void {
      this.darkTheme = value;
    },
    setAppTheme(value: string): void {
      this.appTheme = value;
    },
    setRadius(value: number): void {
      this.radius = value;
    },
    setIsMobile(value: boolean): void {
      this.isMobile = value;
    },
  },
  persist: {
    pick: [
      'darkTheme',
      'appTheme',
      'radius',
      'layoutMode',
      'sidebarVariant',
      'contentLayout',
      'headerSetting',
      'menuSetting',
      'multiTabsSetting',
      'crumbsSetting',
    ],
    afterHydrate(ctx) {
      // 确保嵌套对象字段完整，防止 pinia 3 升级后存储异常丢失默认值
      const store = ctx.store;
      // multiTabsSetting: 确保内嵌对象字段存在
      if (!store.multiTabsSetting || typeof store.multiTabsSetting.show === 'undefined') {
        store.multiTabsSetting = { ...multiTabsSetting };
      } else {
        // 合并默认值，补全新增字段
        store.multiTabsSetting = { ...multiTabsSetting, ...store.multiTabsSetting };
      }
      if (!store.menuSetting || typeof store.menuSetting.mixMenu === 'undefined') {
        store.menuSetting = { ...menuSetting };
      } else {
        store.menuSetting = { ...menuSetting, ...store.menuSetting };
      }
      if (!store.headerSetting || typeof store.headerSetting.fixed === 'undefined') {
        store.headerSetting = { ...headerSetting };
      } else {
        store.headerSetting = { ...headerSetting, ...store.headerSetting };
      }
      // crumbsSetting: 确保内嵌对象字段存在
      if (!store.crumbsSetting || typeof store.crumbsSetting.show === 'undefined') {
        store.crumbsSetting = { ...crumbsSetting };
      } else {
        store.crumbsSetting = { ...crumbsSetting, ...store.crumbsSetting };
      }
    },
  },
});

// Need to be used outside the setup
export function useProjectSettingStoreWithOut() {
  return useProjectSettingStore();
}
