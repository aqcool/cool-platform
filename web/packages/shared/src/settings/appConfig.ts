import type { Component, InjectionKey } from 'vue';

export interface AppRuntimeConfig {
  homePath: string;
  homeRedirect: string;
  loginPath: string;
  logoutRedirect?: () => Promise<void> | void;
}

const runtimeConfig: AppRuntimeConfig = {
  homePath: '/',
  homeRedirect: '/',
  loginPath: '/login',
};

export function configureAppRuntime(config: Partial<AppRuntimeConfig>) {
  Object.assign(runtimeConfig, config);
}

export function getAppRuntime(): Readonly<AppRuntimeConfig> {
  return runtimeConfig;
}

export interface LayoutMenuLink {
  label: string;
  icon: Component;
  /** 站内路由或执行回调 */
  action: () => void;
  external?: boolean;
}

export interface AppSwitcherItem {
  id: string;
  name: string;
  description: string;
  icon: Component;
  current?: boolean;
  external?: boolean;
  action: () => void;
}

export interface AppLayoutConfig {
  homeUrl?: string;
  appName?: string;
  appHomeAction?: () => void;
  appSwitcherTitle?: string;
  appSwitcherSubtitle?: string;
  appSwitcherItems?: AppSwitcherItem[];
  manageTenantsAction?: () => void;
  accountMenuItems?: LayoutMenuLink[];
  platformMenuItems?: LayoutMenuLink[];
  sidebarFooterLinks?: LayoutMenuLink[];
  userDropdownItems?: LayoutMenuLink[];
  accountSettingsAction?: () => void;
}

export const APP_LAYOUT_CONFIG_KEY: InjectionKey<AppLayoutConfig> = Symbol('cool-app-layout-config');
