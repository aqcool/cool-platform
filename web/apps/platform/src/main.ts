import './styles/main.css';
import { createApp } from 'vue';
import App from './App.vue';
import { setupAppApiAuth } from '@cool/shared/auth/oidc';
import { configureAppRuntime } from '@cool/shared/settings/appConfig';
import { setupStore, store } from '@cool/shared/store';
import { useAsyncRouteStore } from '@cool/shared/store/modules/asyncRoute';
import { setupDirectives } from '@cool/shared/plugins';
import i18n from '@cool/shared/locale/index';
import { platformOidcClient } from './auth/oidc';
import { platformRoutes } from './router/routes';
import router, { setupRouter } from './router';

configureAppRuntime({
  homePath: '/overview',
  homeRedirect: '/overview/index',
  loginPath: '/login',
});

setupAppApiAuth({
  oidcClient: platformOidcClient,
  onUnauthorized: () => {
    const returnPath = window.location.pathname + window.location.search + window.location.hash;
    window.location.href =
      window.location.pathname === '/login'
        ? '/login'
        : '/login?' + new URLSearchParams({ redirect: returnPath });
  },
});

async function bootstrap() {
  const app = createApp(App);

  app.use(i18n);
  setupDirectives(app);
  setupStore(app);

  useAsyncRouteStore(store).setMenuRoutes(platformRoutes);
  setupRouter(app);

  app.mount('#app');

  void router.isReady().catch((error) => {
    console.error('[router] initial navigation failed', error);
  });
}

void bootstrap().catch((error) => {
  console.error('[app] bootstrap failed', error);
});
