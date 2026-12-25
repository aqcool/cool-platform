import type { GlobEnvConfig } from '../types/config';
import { warn } from '../utils/log';

/**
 * 获取配置文件变量名
 */
export const getConfigFileName = (env: Record<string, any>) => {
  return `__PRODUCTION__${env.VITE_GLOB_APP_SHORT_NAME || '__APP'}__CONF__`
    .toUpperCase()
    .replace(/\s/g, '');
};

export function getCommonStoragePrefix() {
  const { VITE_GLOB_APP_SHORT_NAME } = getAppEnvConfig();
  return `${VITE_GLOB_APP_SHORT_NAME}__${getEnv()}`.toUpperCase();
}

export function getStorageShortName() {
  const version = import.meta.env.VITE_APP_VERSION || '0.1.0';
  return `${getCommonStoragePrefix()}__${version}__`.toUpperCase();
}

export function getAppEnvConfig() {
  const ENV_NAME = getConfigFileName(import.meta.env);

  const ENV = ((import.meta.env.DEV
    ? (import.meta.env as unknown as GlobEnvConfig)
    : (window as any)[ENV_NAME]) || import.meta.env) as unknown as GlobEnvConfig;

  const {
    VITE_GLOB_APP_TITLE = '',
    VITE_GLOB_API_URL = '',
    VITE_GLOB_APP_SHORT_NAME = 'COOL',
    VITE_GLOB_API_URL_PREFIX = '',
    VITE_GLOB_UPLOAD_URL = '',
    VITE_GLOB_IMG_URL = '',
    VITE_GLOB_LIVEKIT_URL = '',
  } = ENV;

  if (!/^[a-zA-Z_]*$/.test(VITE_GLOB_APP_SHORT_NAME)) {
    warn(
      `VITE_GLOB_APP_SHORT_NAME Variables can only be characters/underscores, please modify in the environment variables and re-running.`
    );
  }

  return {
    VITE_GLOB_APP_TITLE,
    VITE_GLOB_API_URL,
    VITE_GLOB_APP_SHORT_NAME,
    VITE_GLOB_API_URL_PREFIX,
    VITE_GLOB_UPLOAD_URL,
    VITE_GLOB_IMG_URL,
    VITE_GLOB_LIVEKIT_URL,
  };
}

export type AppUrlEnvKey = 'VITE_PLATFORM_URL' | 'VITE_MINDCORE_URL' | 'VITE_LICENSE_URL';

/**
 * 读取跨应用 URL 等运行时配置：生产环境优先取 app.config.js，其次回退到构建期 VITE_* 环境变量。
 */
export function getRuntimeEnvValue(key: AppUrlEnvKey): string {
  const envName = getConfigFileName(import.meta.env);
  const runtimeConf = !import.meta.env.DEV ? (window as any)[envName] : undefined;
  const runtimeValue = typeof runtimeConf?.[key] === 'string' ? runtimeConf[key].trim() : '';
  if (runtimeValue) return runtimeValue;

  const buildRaw = (import.meta.env as Record<string, unknown>)[key];
  return typeof buildRaw === 'string' ? buildRaw.trim() : '';
}

/**
 * 拼接生态应用跳转地址（优先运行时配置，其次构建期环境变量，最后兜底地址）。
 */
export function buildAppUrl(key: AppUrlEnvKey, fallbackOrigin: string, path = '/'): string {
  const origin = (getRuntimeEnvValue(key) || fallbackOrigin).replace(/\/$/, '');
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return normalizedPath === '/' ? origin : `${origin}${normalizedPath}`;
}

export const devMode = 'development';
export const prodMode = 'production';

export function getEnv(): string {
  return import.meta.env.MODE;
}

export function isDevMode(): boolean {
  return import.meta.env.DEV;
}

export function isProdMode(): boolean {
  return import.meta.env.PROD;
}
