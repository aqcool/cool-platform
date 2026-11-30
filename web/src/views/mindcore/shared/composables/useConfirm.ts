/**
 * Confirm dialog composable
 */
import { ref } from 'vue';

export interface ConfirmOptions {
  title?: string;
  content?: string;
  confirmText?: string;
  cancelText?: string;
  variant?: 'default' | 'danger';
}

export function useConfirm() {
  const isOpen = ref(false);
  const currentOptions = ref<ConfirmOptions>({});
  const resolveRef = ref<((value: boolean) => void) | null>(null);

  function confirm(opts: ConfirmOptions): Promise<boolean> {
    return new Promise((resolve) => {
      isOpen.value = true;
      currentOptions.value = opts;
      resolveRef.value = resolve;
    });
  }

  function handleConfirm() {
    resolveRef.value?.(true);
    isOpen.value = false;
  }

  function handleCancel() {
    resolveRef.value?.(false);
    isOpen.value = false;
  }

  function info(opts: ConfirmOptions) {
    return confirm({ ...opts, variant: 'default' });
  }

  function danger(opts: ConfirmOptions) {
    return confirm({ ...opts, variant: 'danger' });
  }

  return {
    isOpen,
    options: currentOptions,
    confirm,
    info,
    danger,
    handleConfirm,
    handleCancel,
  };
}
