import './styles/tailwind.css';
import { createApp } from 'vue';
import App from './App.vue';
import router, { setupRouter } from './router';
import { setupStore } from '@/store';
import { setupDirectives } from '@/plugins';

import i18n from '@/locale/index';

async function bootstrap() {
  const app = createApp(App);

  // 国际化
  app.use(i18n);

  // 注册全局自定义指令，如：v-permission权限指令
  setupDirectives(app);

  // 注册全局方法，如：app.config.globalProperties.$message = message
  //setupGlobalMethods(app);

  // 挂载状态管理
  setupStore(app);

  // 挂载路由
  setupRouter(app);

  app.mount('#app');

  void router.isReady().catch((error) => {
    console.error('[router] initial navigation failed', error);
  });
}

void bootstrap().catch((error) => {
  console.error('[app] bootstrap failed', error);
});
