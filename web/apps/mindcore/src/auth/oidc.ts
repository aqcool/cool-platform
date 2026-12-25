import { createOidcClient, WEB_MINDCORE_CLIENT_ID } from '@cool/shared/auth/oidc';
import { buildAppUrl, getRuntimeEnvValue } from '@cool/shared/utils/env';

export const mindcoreOidcClient = createOidcClient({
  clientId: WEB_MINDCORE_CLIENT_ID,
  callbackPath: '/auth/callback',
  authorizeOrigin: getRuntimeEnvValue('VITE_PLATFORM_URL') || window.location.origin,
  storagePrefix: `${WEB_MINDCORE_CLIENT_ID}.oauth`,
});

export function getPlatformUrl(path = '/') {
  return buildAppUrl('VITE_PLATFORM_URL', window.location.origin, path);
}

export function getLicenseUrl(path = '/') {
  return buildAppUrl('VITE_LICENSE_URL', 'http://localhost:8005', path);
}
