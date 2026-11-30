import { h, render } from 'vue';
import type { App } from 'vue';
import Dialog from '@/components/ui/dialog/Dialog.vue';
import DialogContent from '@/components/ui/dialog/DialogContent.vue';
import DialogHeader from '@/components/ui/dialog/DialogHeader.vue';
import DialogTitle from '@/components/ui/dialog/DialogTitle.vue';
import DialogFooter from '@/components/ui/dialog/DialogFooter.vue';
import DialogClose from '@/components/ui/dialog/DialogClose.vue';
import Button from '@/components/ui/button/Button.vue';

/**
 * 确认对话框选项
 */
export interface ConfirmOptions {
  /**
   * 标题
   */
  title: string;

  /**
   * 内容
   */
  content: string;

  /**
   * 确认按钮文本
   * @default '确认'
   */
  confirmText?: string;

  /**
   * 取消按钮文本
   * @default '取消'
   */
  cancelText?: string;

  /**
   * 确认按钮类型
   * @default 'default'
   */
  confirmVariant?: 'default' | 'destructive' | 'outline' | 'secondary' | 'ghost' | 'link';

  /**
   * 是否显示取消按钮
   * @default true
   */
  showCancel?: boolean;
}

/**
 * useConfirm 返回对象
 */
export interface UseConfirmReturn {
  /**
   * 显示确认对话框
   * @param options 对话框选项
   * @returns Promise<boolean> true=确认, false=取消
   */
  show: (options: ConfirmOptions) => Promise<boolean>;

  /**
   * 显示信息提示对话框（只有一个确定按钮）
   * @param options 对话框选项
   * @returns Promise<void>
   */
  info: (options: Omit<ConfirmOptions, 'showCancel' | 'cancelText'>) => Promise<void>;
}

/**
 * 确认对话框内部组件
 */
const ConfirmDialog = {
  props: {
    open: {
      type: Boolean,
      default: false,
    },
    options: {
      type: Object as () => ConfirmOptions,
      required: true,
    },
  },
  emits: ['update:open', 'confirm', 'cancel'],
  setup(props: any, { emit }: any) {
    const handleClose = () => {
      emit('update:open', false);
    };

    const handleConfirm = () => {
      emit('confirm');
      handleClose();
    };

    const handleCancel = () => {
      emit('cancel');
      handleClose();
    };

    return () => {
      const options = props.options as ConfirmOptions;

      return h(
        Dialog,
        {
          open: props.open,
          'onUpdate:open': (value: boolean) => emit('update:open', value),
        },
        () => [
          h(
            DialogContent,
            {
              class: 'sm:max-w-[425px]',
            },
            {
              default: () => [
                h(
                  DialogHeader,
                  {},
                  {
                    default: () => h(DialogTitle, {}, () => options.title),
                  }
                ),

                h('div', { class: 'py-4' }, options.content),

                h(
                  DialogFooter,
                  {},
                  {
                    default: () => [
                      options.showCancel !== false &&
                        h(
                          DialogClose,
                          {},
                          {
                            default: () =>
                              h(Button, { variant: 'outline' }, () => options.cancelText || '取消'),
                          }
                        ),

                      h(
                        Button,
                        {
                          variant: options.confirmVariant || 'default',
                          onClick: handleConfirm,
                        },
                        () => options.confirmText || '确认'
                      ),
                    ],
                  }
                ),
              ],
            }
          ),
        ]
      );
    };
  },
};

/**
 * 确认对话框组合式函数
 *
 * 基于 shadcn-vue Dialog 实现，提供与 naive-ui useDialog 兼容的 API
 *
 * @example
 * ```ts
 * const confirm = useConfirm();
 *
 * // 基础用法
 * const result = await confirm.show({
 *   title: '确认删除',
 *   content: '此操作无法撤销，确定要删除吗？'
 * });
 * if (result) {
 *   // 用户点击了确认
 *   handleDelete();
 * }
 *
 * // 自定义按钮文本
 * const result = await confirm.show({
 *   title: '确认删除',
 *   content: '此操作无法撤销，确定要删除吗？',
 *   confirmText: '删除',
 *   cancelText: '再想想',
 *   confirmVariant: 'destructive'
 * });
 *
 * // 全局访问
 * window.$confirm.show({
 *   title: '提示',
 *   content: '确定要执行此操作吗？'
 * });
 * ```
 *
 * @returns useConfirmReturn
 */
export function useConfirm(): UseConfirmReturn {
  const show = (options: ConfirmOptions): Promise<boolean> => {
    return new Promise((resolve) => {
      const container = document.createElement('div');
      document.body.appendChild(container);

      let app: App | null = null;
      let isOpen = true;

      const handleConfirm = () => {
        resolve(true);
        cleanup();
      };

      const handleCancel = () => {
        resolve(false);
        cleanup();
      };

      const handleOpenChange = (open: boolean) => {
        if (!open) {
          resolve(false);
          cleanup();
        }
      };

      const cleanup = () => {
        if (app) {
          app.unmount();
        }
        if (container && container.parentNode) {
          container.parentNode.removeChild(container);
        }
        isOpen = false;
      };

      const VNode = h(ConfirmDialog, {
        open: isOpen,
        options,
        'onUpdate:open': handleOpenChange,
        onConfirm: handleConfirm,
        onCancel: handleCancel,
      });

      app = createApp({
        render: () => VNode,
      });

      app.mount(container);
    });
  };

  const info = (options: Omit<ConfirmOptions, 'showCancel' | 'cancelText'>): Promise<void> => {
    return new Promise((resolve) => {
      const container = document.createElement('div');
      document.body.appendChild(container);

      let app: App | null = null;
      let isOpen = true;

      const handleConfirm = () => {
        resolve();
        cleanup();
      };

      const handleOpenChange = (open: boolean) => {
        if (!open) {
          resolve();
          cleanup();
        }
      };

      const cleanup = () => {
        if (app) {
          app.unmount();
        }
        if (container && container.parentNode) {
          container.parentNode.removeChild(container);
        }
        isOpen = false;
      };

      const VNode = h(ConfirmDialog, {
        open: isOpen,
        options: { ...options, showCancel: false },
        'onUpdate:open': handleOpenChange,
        onConfirm: handleConfirm,
        onCancel: handleConfirm,
      });

      app = createApp({
        render: () => VNode,
      });

      app.mount(container);
    });
  };

  return { show, info };
}

/**
 * 全局注册 $confirm 方法
 *
 * 在 main.ts 中调用:
 * ```ts
 * import { setupGlobalConfirm } from '@/composables/useConfirm';
 *
 * // setupStore(app);
 * setupGlobalConfirm(app);
 * ```
 *
 * @param app Vue 应用实例
 */
export function setupGlobalConfirm(app: App) {
  const confirm = useConfirm();
  app.config.globalProperties.$confirm = confirm;

  if (typeof window !== 'undefined') {
    (window as any).$confirm = confirm;
  }
}
