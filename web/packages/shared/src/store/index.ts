import type { App } from 'vue';
import { createPinia } from 'pinia';
import piniaPluginPersistedstate from 'pinia-plugin-persistedstate';

const STORE_VERSION_KEY = '__store_version__';
const CURRENT_STORE_VERSION = 4;
if (typeof window !== 'undefined') {
  const savedVersion = Number(localStorage.getItem(STORE_VERSION_KEY)) || 0;
  if (savedVersion < CURRENT_STORE_VERSION) {
    if (savedVersion < 3) localStorage.removeItem('app-project-setting');
    localStorage.removeItem('CURRENT-DICT');
    localStorage.setItem(STORE_VERSION_KEY, String(CURRENT_STORE_VERSION));
  }
}

const store = createPinia();
store.use(piniaPluginPersistedstate);

export function setupStore(app: App<Element>) {
  app.use(store);
}

export { store };
