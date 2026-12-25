import { createOidcClient, WEB_LICENSE_CLIENT_ID } from '@cool/shared/auth/oidc';
import { buildAppUrl, getRuntimeEnvValue } from '@cool/shared/utils/env';

export const licenseOidcClient = createOidcClient({
  clientId: WEB_LICENSE_CLIENT_ID,
  callbackPath: '/auth/callback',
  authorizeOrigin: getRuntimeEnvValue('VITE_PLATFORM_URL') || window.location.origin,
  storagePrefix: `${WEB_LICENSE_CLIENT_ID}.oauth`,
});

export function getPlatformUrl(path = '/') {
  return buildAppUrl('VITE_PLATFORM_URL', 'http://localhost:8002', path);
}

export function getMindcoreUrl(path = '/') {
  return buildAppUrl('VITE_MINDCORE_URL', 'http://localhost:8003', path);
}
