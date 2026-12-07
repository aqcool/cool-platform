import { createI18n } from 'vue-i18n';
import type { I18nOptions } from 'vue-i18n';
import { CurrentLocale } from '../store/mutation-types';
import { storage } from '../utils/storage';
import en from './en.json';
import zhHant from './zh-Hant.json';
import zhHans from './zh-Hans.json';

export const SUPPORTED_LOCALES = ['zh-CN', 'zh-TW', 'en'] as const;
export type SupportedLocale = (typeof SUPPORTED_LOCALES)[number];

const messages = {
  en,
  'zh-TW': zhHant,
  'zh-CN': zhHans,
};

function resolveInitialLocale(): SupportedLocale {
  const saved = storage.get(CurrentLocale, 'zh-CN');
  return SUPPORTED_LOCALES.includes(saved as SupportedLocale) ? (saved as SupportedLocale) : 'zh-CN';
}

const initialLocale = resolveInitialLocale();
if (typeof document !== 'undefined') {
  document.documentElement.lang = initialLocale;
}

// 创建 i18n 实例配置
const i18nConfig: I18nOptions = {
  legacy: false, // 使用 Composition API 模式
  locale: initialLocale, // 默认语言
  fallbackLocale: 'zh-CN', // 回退语言
  messages, // 语言包
  missingWarn: false, // 关闭找不到 key 的警告
  fallbackWarn: false, // 关闭回退警告
  // 当找不到翻译时，返回 key 本身
  missing: (_locale, key) => {
    return key;
  },
};

const i18n = createI18n(i18nConfig);

export default i18n;

// 导出 t 函数，支持多种参数形式
export const t = (key: string, named?: Record<string, unknown>, options?: any): string => {
  if (named !== undefined) {
    return i18n.global.t(key, named, options) as string;
  }
  return i18n.global.t(key) as string;
};

/** 读取当前激活语言（兼容 vue-i18n 响应式 Ref 读取与类型收窄） */
export function getCurrentLocale(): string {
  const loc = i18n.global.locale as unknown;
  if (loc && typeof loc === 'object' && 'value' in loc) {
    return String((loc as { value: string }).value);
  }
  return typeof loc === 'string' ? loc : 'zh-CN';
}

/** 结合当前语言翻译路由标题，未配置译文时回退至原始标题 */
export function translateRouteTitle(title?: string, routeName?: string | symbol | null): string {
  // 读取响应式 locale，保证即使走兜底分支也能触发 computed 依赖追踪
  void getCurrentLocale();
  if (typeof routeName === 'string' && routeName) {
    const key = `routes.${routeName}`;
    if (i18n.global.te(key)) {
      return i18n.global.t(key) as string;
    }
  }
  return title || '';
}
