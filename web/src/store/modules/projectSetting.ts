import { defineStore } from 'pinia';
import projectSetting from '@/settings/projectSetting';
import type { ImultiTabsSetting, IcrumbsSetting } from '/#/config';

const { darkTheme, appTheme, radius, sidebarVariant, multiTabsSetting, crumbsSetting } =
  projectSetting;

interface ProjectSettingState {
  //深色主题 (null = system, false = light, true = dark)
  darkTheme: boolean | null;
  //系统主题色
  appTheme: string;
  //圆角
  radius: number;
  sidebarVariant: string; //侧边栏样式
  multiTabsSetting: ImultiTabsSetting; //多标签
  crumbsSetting: IcrumbsSetting; //面包屑
  isMobile: boolean; // 是否处于移动端模式
}

export const useProjectSettingStore = defineStore('app-project-setting', {
  state: (): ProjectSettingState => ({
    darkTheme,
    appTheme,
    radius,
    sidebarVariant,
    isMobile: false, // 运行时状态，由屏幕宽度动态计算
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
    getSidebarVariant(): string {
      return this.sidebarVariant;
    },
    getIsMobile(): boolean {
      return this.isMobile;
    },
    getMultiTabsSetting(): ImultiTabsSetting {
      return this.multiTabsSetting;
    },
    getCrumbsSetting(): IcrumbsSetting {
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
      'sidebarVariant',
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
