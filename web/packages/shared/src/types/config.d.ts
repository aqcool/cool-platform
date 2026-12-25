export interface ProjectSettingState {
  // 主题配置
  darkTheme: boolean | null;
  appTheme: string;
  radius: number;
  // 布局配置
  sidebarVariant: string;
  contentWidth: 'fluid' | 'fixed';
  // 多标签
  multiTabsSetting: ImultiTabsSetting;
  // 面包屑
  crumbsSetting: IcrumbsSetting;
}

export interface IbodySetting {
  fixed: boolean;
}

export interface IcrumbsSetting {
  show: boolean;
  showIcon: boolean;
}

export interface ImultiTabsSetting {
  show: boolean;
  fixed: boolean;
}
export interface GlobConfig {
  title: string;
  apiUrl: string;
  shortName: string;
  urlPrefix?: string;
  uploadUrl?: string;
  imgUrl?: string;
  livekitUrl?: string;
}

export interface GlobEnvConfig {
  // 标题
  VITE_GLOB_APP_TITLE: string;
  // 接口地址
  VITE_GLOB_API_URL: string;
  // 接口前缀
  VITE_GLOB_API_URL_PREFIX?: string;
  // Project abbreviation
  VITE_GLOB_APP_SHORT_NAME: string;
  // 图片上传地址
  VITE_GLOB_UPLOAD_URL?: string;
  //图片前缀地址
  VITE_GLOB_IMG_URL?: string;
  // LiveKit WebSocket 地址
  VITE_GLOB_LIVEKIT_URL?: string;
  // 跨应用入口地址（支持构建期环境变量与部署期 app.config.js 覆盖）
  VITE_PLATFORM_URL?: string;
  VITE_MINDCORE_URL?: string;
  VITE_LICENSE_URL?: string;
}
