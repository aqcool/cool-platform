import { createOidcClient, WEB_CONSOLE_CLIENT_ID } from '@cool/shared/auth/oidc';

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
  const base = (import.meta.env.VITE_MINDCORE_URL || 'http://localhost:8003').replace(/\/$/, '');
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return normalizedPath === '/' ? base : `${base}${normalizedPath}`;
}
