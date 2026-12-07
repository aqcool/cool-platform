import { useConfirm } from './useConfirm';
import { getAppRuntime } from '../settings/appConfig';
import { TABS_ROUTES } from '../store/mutation-types';
import { useUserStore } from '../store/modules/user';

// 整页退出同时清除内存中的身份和已打开的标签。
export function useLogout() {
  const userStore = useUserStore();
  const confirm = useConfirm();

  async function confirmLogout() {
    const result = await confirm.show({
      title: '退出确认',
      content: '确定要退出登录吗？',
      confirmText: '确定退出',
      cancelText: '取消',
      confirmVariant: 'destructive',
    });

    if (!result) return;

    await userStore.logout();
    localStorage.removeItem(TABS_ROUTES);
    const runtime = getAppRuntime();
    if (runtime.logoutRedirect) {
      await runtime.logoutRedirect();
      return;
    }
    window.location.replace(runtime.loginPath);
  }

  return { confirmLogout };
}
