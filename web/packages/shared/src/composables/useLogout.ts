import { useConfirm } from './useConfirm';
import { t } from '../locale/index';
import { getAppRuntime } from '../settings/appConfig';
import { TABS_ROUTES } from '../store/mutation-types';
import { useUserStore } from '../store/modules/user';

// 整页退出同时清除内存中的身份和已打开的标签。
export function useLogout() {
  const userStore = useUserStore();
  const confirm = useConfirm();

  async function confirmLogout() {
    const result = await confirm.show({
      title: t('layout.logout.title'),
      content: t('layout.logout.content'),
      confirmText: t('layout.logout.confirmText'),
      cancelText: t('layout.logout.cancelText'),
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
