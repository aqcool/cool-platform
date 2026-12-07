import { createOidcClient } from '@cool/shared/auth/oidc';

export const mindcoreOidcClient = createOidcClient({
  clientId: 'web-mindcore',
  callbackPath: '/auth/callback',
  authorizeOrigin: import.meta.env.VITE_PLATFORM_URL || window.location.origin,
  storagePrefix: 'web-mindcore.oauth',
});

export function getPlatformUrl(path = '/') {
  const origin = (import.meta.env.VITE_PLATFORM_URL || window.location.origin).replace(/\/$/, '');
  const normalizedPath = path.startsWith('/') ? path : `/${path}`;
  return normalizedPath === '/' ? origin : `${origin}${normalizedPath}`;
}
