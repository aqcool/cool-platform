import { createI18n } from 'vue-i18n';
import zhCN from './zh-CN.json';
import en from './en.json';

// 获取存储的语言或浏览器语言
function getStoredLocale(): string {
  const stored = localStorage.getItem('locale');
  if (stored === 'zh-CN' || stored === 'en') return stored;

  const browserLang = navigator.language.toLowerCase();
  if (browserLang.startsWith('zh')) return 'zh-CN';
  if (browserLang.startsWith('en')) return 'en';

  return 'zh-CN';
}

const i18n = createI18n({
  legacy: false,
  locale: getStoredLocale(),
  fallbackLocale: 'zh-CN',
  messages: {
    'zh-CN': zhCN,
    en,
  },
});

export default i18n;

// 切换语言
export function setLocale(locale: string): void {
  if (locale !== 'zh-CN' && locale !== 'en') return;
  i18n.global.locale.value = locale;
  localStorage.setItem('locale', locale);
  document.documentElement.setAttribute('lang', locale);
}

// 获取当前语言
export function getLocale(): string {
  return i18n.global.locale.value;
}
