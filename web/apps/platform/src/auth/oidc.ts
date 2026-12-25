import { createOidcClient, WEB_CONSOLE_CLIENT_ID } from '@cool/shared/auth/oidc';
import { buildAppUrl } from '@cool/shared/utils/env';

export const platformOidcClient = createOidcClient({
  clientId: WEB_CONSOLE_CLIENT_ID,
  callbackPath: '/auth/console/callback',
  storagePrefix: `${WEB_CONSOLE_CLIENT_ID}.oauth`,
  loginPath: '/login',
});

export function authorizeConsole(loginToken: string) {
  return platformOidcClient.authorizeWithLoginToken(loginToken);
}

export function getMindcoreUrl(path = '/') {
  return buildAppUrl('VITE_MINDCORE_URL', 'http://localhost:8003', path);
}

export function getLicenseUrl(path = '/') {
  return buildAppUrl('VITE_LICENSE_URL', 'http://localhost:8005', path);
}
