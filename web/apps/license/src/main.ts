import './styles/main.css';
import { createApp } from 'vue';
import App from './App.vue';
import { setupAppApiAuth } from '@cool/shared/auth/oidc';
import { configureAppRuntime } from '@cool/shared/settings/appConfig';
import { setupStore, store } from '@cool/shared/store';
import { useAsyncRouteStore } from '@cool/shared/store/modules/asyncRoute';
import { setupDirectives } from '@cool/shared/plugins';
import i18n from '@cool/shared/locale/index';
import { getPlatformUrl, licenseOidcClient } from './auth/oidc';
import { licenseRoutes } from './router/routes';
import router, { setupRouter } from './router';

configureAppRuntime({
  homePath: '/overview/index',
  homeRedirect: '/overview/index',
  loginPath: '/auth/callback',
  logoutRedirect: () => {
    window.location.replace(getPlatformUrl('/login'));
  },
});

setupAppApiAuth({
  oidcClient: licenseOidcClient,
});

async function bootstrap() {
  const app = createApp(App);
  app.use(i18n);
  setupDirectives(app);
  setupStore(app);

  useAsyncRouteStore(store).setMenuRoutes(licenseRoutes);
  setupRouter(app);

  app.mount('#app');

  void router.isReady().catch((error) => {
    console.error('[router] initial navigation failed', error);
  });
}

void bootstrap().catch((error) => {
  console.error('[app] bootstrap failed', error);
});
