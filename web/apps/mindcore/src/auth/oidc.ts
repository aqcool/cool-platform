import { createOidcClient, WEB_MINDCORE_CLIENT_ID } from '@cool/shared/auth/oidc';

export const mindcoreOidcClient = createOidcClient({
  clientId: WEB_MINDCORE_CLIENT_ID,
  callbackPath: '/auth/callback',
  authorizeOrigin: import.meta.env.VITE_PLATFORM_URL || window.location.origin,
  storagePrefix: `${WEB_MINDCORE_CLIENT_ID}.oauth`,
});

export function getPlatformUrl(path = '/') {
  const origin = (import.meta.env.VITE_PLATFORM_URL || window.location.origin).replace(/\/$/, '');
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return normalizedPath === '/' ? origin : `${origin}${normalizedPath}`;
}
