import { createOidcClient } from '@cool/shared/auth/oidc';

export const platformOidcClient = createOidcClient({
  clientId: 'web-console',
  callbackPath: '/auth/console/callback',
  storagePrefix: 'web-console.oauth',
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
