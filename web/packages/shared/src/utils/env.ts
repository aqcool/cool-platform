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
