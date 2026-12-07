import type { RouteMeta } from 'vue-router';
import { useUserStore } from '../store/modules/user';

export function usePermission() {
  const user = useUserStore();
  const granted = (code: string) => user.isSuperAdmin || user.getPermissions.includes(code);

  function hasPermission(codes: string[]) {
    return !codes?.length || codes.some(granted);
  }

  function canAccessRoute(meta: RouteMeta = {}) {
    if (meta.requiresSuperAdmin && !user.isSuperAdmin) return false;
    return !Array.isArray(meta.permissions) || hasPermission(meta.permissions);
  }

  return {
    hasPermission,
    hasSomePermission: (codes: string[]) => codes.some(granted),
    hasEveryPermission: (codes: string[]) => codes.every(granted),
    canAccessRoute,
  };
}
