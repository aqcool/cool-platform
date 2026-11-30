import { cloneDeep } from 'lodash-es';
import { useDictStore } from '@/store/modules/dict';
import type { ColumnDef } from '@tanstack/vue-table';
import { h, type Ref } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { ChevronRight, ChevronDown, Pencil, Trash2, Plus } from 'lucide-vue-next';
import { getLucideIconComponent } from '@/utils/icons';
import type { ApiIdInput } from '@/api/shared/types';

const dict = useDictStore();

export interface State {
  id: ApiIdInput;
  pid?: ApiIdInput | null;
  title: string;
  name: string;
  path: string;
  icon: string;
  type: MenuType;
  redirect: string;
  component?: string;
  always_show: MenuYesNo;
  is_root: MenuYesNo;
  is_frame: MenuYesNo;
  frame_src: string;
  keep_alive: MenuYesNo;
  hidden: MenuYesNo;
  affix: MenuYesNo;
  status: MenuStatus;
  sort: number;
  disabled: boolean;
  children?: State[] | null;
}

// 菜单状态和布尔值类型
export type MenuStatus = 0 | 1;
export type MenuYesNo = 0 | 1;
export type MenuType = 1 | 2;

function toNumber(value: unknown): number {
  return Number(value || 0);
}

export const defaultState: State = {
  id: 0,
  pid: 0,
  title: '',
  name: '',
  path: '',
  icon: '',
  type: 1,
  redirect: '',
  component: undefined,
  always_show: 0,
  is_root: 0,
  is_frame: 0,
  frame_src: '',
  keep_alive: 0,
  hidden: 0,
  affix: 0,
  status: 1,
  sort: 10,
  disabled: false,
  children: null,
};

export function newState(state: State | null): State {
  if (state !== null) {
    return defaultValueCheck(cloneDeep(state));
  }
  return defaultValueCheck(cloneDeep(defaultState));
}

// 默认值校正
export function defaultValueCheck(state: State): State {
  if (!state) {
    state = newState(null);
  }
  state.type = toNumber(state.type) as MenuType;
  state.always_show = toNumber(state.always_show) as MenuYesNo;
  state.is_root = toNumber(state.is_root) as MenuYesNo;
  state.is_frame = toNumber(state.is_frame) as MenuYesNo;
  state.keep_alive = toNumber(state.keep_alive) as MenuYesNo;
  state.hidden = toNumber(state.hidden) as MenuYesNo;
  state.affix = toNumber(state.affix) as MenuYesNo;
  state.status = toNumber(state.status) as MenuStatus;
  if (toNumber(state.pid) < 1) {
    state.pid = null;
  }
  if (state.always_show !== 1) state.always_show = 0;
  if (state.is_root !== 1) state.is_root = 0;
  if (state.is_frame !== 1) state.is_frame = 0;
  if (state.keep_alive !== 1) state.keep_alive = 0;
  if (state.hidden !== 1) state.hidden = 0;
  if (state.affix !== 1) state.affix = 0;
  if (state.status !== 1) state.status = 0;
  return state;
}

// 加载字典数据选项
export function loadOptions() {
  dict.loadOptions(['sys_menu_types', 'sys_menu_component', 'sys_normal_disable', 'sys_switch']);
}

// 表格列定义
export function columns(
  expandedKeys: Ref<Set<string>>,
  onToggle: (row: any) => void,
  dictStore: any
): ColumnDef<any>[] {
  return [
    {
      accessorKey: 'label',
      header: () => h('div', { class: 'font-medium' }, '菜单名称'),
      size: 200,
      cell: ({ row }) => {
        const record = row.original;
        const depth = record.depth || 0;
        const hasChildren = record.children?.length > 0;
        const isExpanded = expandedKeys.value.has(String(record.id));

        return h('div', { class: 'flex items-center gap-2' }, [
          hasChildren
            ? h(
                Button,
                {
                  variant: 'ghost',
                  size: 'icon',
                  class: 'h-6 w-6',
                  onClick: () => onToggle(record),
                },
                () =>
                  h(isExpanded ? ChevronDown : ChevronRight, {
                    class: 'h-4 w-4 transition-transform',
                  })
              )
            : h('span', { class: 'w-6' }),
          h('span', { style: { marginLeft: `${depth * 8}px` } }),
          h('span', { class: 'truncate' }, record.label),
        ]);
      },
    },
    {
      accessorKey: 'icon',
      header: () => h('div', { class: 'font-medium' }, '图标'),
      size: 80,
      cell: ({ row }) => {
        const icon = row.original.icon;
        if (!icon) return h('span', { class: 'text-muted-foreground' }, '-');

        const IconComponent = getLucideIconComponent(icon);
        return h('div', { class: 'flex items-center justify-center' }, [
          h(TooltipProvider, {}, () =>
            h(
              Tooltip,
              {},
              {
                default: () => [
                  h(TooltipTrigger, { asChild: true }, () =>
                    h(
                      'div',
                      {
                        class:
                          'flex h-8 w-8 items-center justify-center rounded-md text-muted-foreground',
                      },
                      [h(IconComponent, { class: 'h-4 w-4' })]
                    )
                  ),
                  h(TooltipContent, {}, () => icon),
                ],
              }
            )
          ),
        ]);
      },
    },
    {
      accessorKey: 'type',
      header: () => h('div', { class: 'font-medium' }, '类型'),
      size: 100,
      cell: ({ row }) => {
        const type = row.original.type;
        const typeOptions = dictStore
          .getOptionUnRef('sys_menu_types')
          .filter((opt: any) => opt.value === 1 || opt.value === 2);
        const option = typeOptions.find((opt: any) => Number(opt.value) === Number(type));
        const label = option ? option.label : '未知';

        let variant: 'default' | 'secondary' | 'destructive' | 'outline' = 'secondary';
        if (Number(type) === 1) variant = 'outline';
        if (Number(type) === 2) variant = 'default';

        return h(Badge, { variant }, label);
      },
    },
    {
      accessorKey: 'path',
      header: () => h('div', { class: 'font-medium' }, '路由'),
      size: 200,
      cell: ({ row }) => {
        const value = row.original.path;
        return h('span', { class: 'font-mono text-sm text-muted-foreground' }, value || '-');
      },
    },
    {
      accessorKey: 'sort',
      header: () => h('div', { class: 'font-medium' }, '排序'),
      size: 80,
      cell: ({ row }) => {
        return h('span', { class: 'text-muted-foreground' }, row.original.sort);
      },
    },
    {
      accessorKey: 'status',
      header: () => h('div', { class: 'font-medium' }, '状态'),
      size: 100,
      cell: ({ row }) => {
        const status = row.original.status;
        const statusOptions = dictStore.getOptionUnRef('sys_normal_disable');
        const option = statusOptions.find((opt: any) => Number(opt.value) === Number(status));
        const label = option ? option.label : '未知';

        return h(
          Badge,
          {
            variant: Number(status) === 1 ? 'default' : 'secondary',
            class:
              Number(status) === 1
                ? 'bg-green-100 text-green-700 hover:bg-green-100 border-green-200'
                : 'bg-gray-100 text-gray-700 hover:bg-gray-100 border-gray-200',
          },
          label
        );
      },
    },
  ];
}

// 操作列定义
export function createActionColumn(
  onDelete: (row: any) => void,
  onEdit: (row: any) => void,
  onAddSub: (row: any) => void,
  confirm: any,
  toast: any
): ColumnDef<any> {
  return {
    id: 'actions',
    header: () => h('div', { class: 'font-medium text-right' }, '操作'),
    size: 200,
    cell: ({ row }) => {
      const record = row.original;

      const actions = [
        // 新增
        h(
          TooltipProvider,
          {},
          {
            default: () =>
              h(
                Tooltip,
                {},
                {
                  default: () => [
                    h(
                      TooltipTrigger,
                      { asChild: true },
                      {
                        default: () =>
                          h(
                            Button,
                            {
                              variant: 'ghost',
                              size: 'sm',
                              class: 'h-7 text-primary hover:text-primary',
                              onClick: () => onAddSub(record),
                            },
                            () => [h(Plus, { class: 'h-3.5 w-3.5 mr-1' }), '新增']
                          ),
                      }
                    ),
                    h(TooltipContent, { side: 'top' }, () => '新增'),
                  ],
                }
              ),
          }
        ),
        // 编辑
        h(
          TooltipProvider,
          {},
          {
            default: () =>
              h(
                Tooltip,
                {},
                {
                  default: () => [
                    h(
                      TooltipTrigger,
                      { asChild: true },
                      {
                        default: () =>
                          h(
                            Button,
                            {
                              variant: 'ghost',
                              size: 'icon',
                              class: 'h-7 w-7 text-muted-foreground hover:text-foreground',
                              onClick: () => onEdit(record),
                            },
                            () => h(Pencil, { class: 'h-3.5 w-3.5' })
                          ),
                      }
                    ),
                    h(TooltipContent, { side: 'top' }, () => '编辑菜单'),
                  ],
                }
              ),
          }
        ),
        // 删除
        h(
          TooltipProvider,
          {},
          {
            default: () =>
              h(
                Tooltip,
                {},
                {
                  default: () => [
                    h(
                      TooltipTrigger,
                      { asChild: true },
                      {
                        default: () =>
                          h(
                            Button,
                            {
                              variant: 'ghost',
                              size: 'icon',
                              class:
                                'h-7 w-7 text-destructive hover:text-destructive hover:bg-destructive/10',
                              onClick: async () => {
                                const result = await confirm.show({
                                  title: '确认删除',
                                  content: `确定要删除菜单 "${record.label}" 吗？此操作不可撤销。`,
                                  confirmText: '删除',
                                  cancelText: '取消',
                                });
                                if (result) {
                                  await onDelete(record);
                                }
                              },
                            },
                            () => h(Trash2, { class: 'h-3.5 w-3.5' })
                          ),
                      }
                    ),
                    h(TooltipContent, { side: 'top' }, () => '删除菜单'),
                  ],
                }
              ),
          }
        ),
      ].filter(Boolean);

      return h('div', { class: 'flex items-center justify-end gap-1' }, actions);
    },
  };
}
