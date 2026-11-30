import { defineStore } from 'pinia';
import { createStorage } from '@/utils/storage';
import { CurrentLocale } from '@/store/mutation-types';
import i18n from '@/locale/index';
import { useUserStore } from '@/store/modules/user';

export const availableLocales = [
  {
    label: '简体中文',
    key: 'zh-CN',
    color: '#DE2910',
    abbr: '简',
  },
  {
    label: '繁體中文',
    key: 'zh-TW',
    color: '#FE0000',
    abbr: '繁',
  },
  {
    label: 'English',
    key: 'en',
    color: '#3C3B6E',
    abbr: 'EN',
  },
];

export interface II18nStore {
  currentLocale: string;
}

const Storage = createStorage({ storage: localStorage });

export const useI18nStore = defineStore('I18nStore', {
  state: (): II18nStore => ({
    currentLocale: Storage.get(CurrentLocale, 'zh-CN'),
  }),
  getters: {},
  actions: {
    getLocale(): string {
      return this.currentLocale;
    },

    setLocale(locale: string) {
      if (availableLocales.some((l) => l.key === locale)) {
        (i18n.global.locale as any).value = locale;
        this.currentLocale = locale;
        Storage.set(CurrentLocale, locale);
      }
    },

    initLocale(): void {
      const userStore = useUserStore();
      const defaultLanguage = userStore.loginConfig?.default_language || 'zh-CN';

      // 未开启国际化功能，仅设置语言不持久化
      if (!userStore.loginConfig?.i18n_switch) {
        this.setLocale(defaultLanguage);
        return;
      }

      // 优先使用本地存储的语言设置
      const savedLocale = Storage.get(CurrentLocale, defaultLanguage);
      if (savedLocale && availableLocales.some((l) => l.key === savedLocale)) {
        this.setLocale(savedLocale);
        return;
      }

      // 使用系统配置的默认语言
      this.setLocale(defaultLanguage);
    },
  },
});
