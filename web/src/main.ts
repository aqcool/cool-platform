import './styles/tailwind.css';
import { createApp } from 'vue';
import App from './App.vue';
import router, { setupRouter } from './router';
import { setupStore } from '@/store';
import { setupDirectives } from '@/plugins';

import i18n from '@/locale/index';
import 'go-captcha-vue/dist/style.css';
import GoCaptcha from 'go-captcha-vue';

async function bootstrap() {
  const app = createApp(App);

  // 注册行为验证码组件库
  app.use(GoCaptcha);

  // 国际化
  app.use(i18n);

  // 注册全局自定义指令，如：v-permission权限指令
  setupDirectives(app);

  // 注册全局方法，如：app.config.globalProperties.$message = message
  //setupGlobalMethods(app);

  // 挂载状态管理
  setupStore(app);

  // 挂载路由
  await setupRouter(app);

  // 路由准备就绪后挂载APP实例
  await router.isReady();
  app.mount('#app', true);
}

void bootstrap();
