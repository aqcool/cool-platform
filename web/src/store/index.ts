import type { App } from 'vue';
import { createPinia } from 'pinia';
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate';

// 当 pinia 升级后，清除可能导致展示异常的旧存储数据
// 通过版本号检测来进行一次性迁移
const STORE_VERSION_KEY = '__store_version__';
const CURRENT_STORE_VERSION = '3';
if (typeof window !== 'undefined') {
  const savedVersion = localStorage.getItem(STORE_VERSION_KEY);
  if (savedVersion !== CURRENT_STORE_VERSION) {
    // 旧版本存储，清除 projectSetting store 防止数据格式不兼容
    localStorage.removeItem('app-project-setting');
    localStorage.setItem(STORE_VERSION_KEY, CURRENT_STORE_VERSION);
  }
}

const store = createPinia();
store.use(piniaPluginPersistedstate);

export function setupStore(app: App<Element>) {
  app.use(store);
}

export { store };
