import { h } from 'vue';
import type { ColumnDef } from '@tanstack/vue-table';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Eye } from 'lucide-vue-next';
import { renderOptionTag } from '@/utils';

export const loginStatusOptions = [
  { value: 1, label: '成功', color: 'bg-green-100 text-green-800' },
  { value: 2, label: '失败', color: 'bg-red-100 text-red-800' },
];

export class State {
  id = 0;
  username = '';
  loginIp = '';
  cityLabel = '';
  browser = '';
  os = '';
  status = 0;
  errMsg = '';
  loginAt = '';
  sysLogId = 0;
}

// 表格列定义 - TanStack Table 格式
export const columns: ColumnDef<State>[] = [
  {
    accessorKey: 'username',
    header: () => h('div', { class: 'font-medium text-center' }, '用户名'),
    size: 120,
    cell: ({ row }) => {
      return h(Badge, { variant: 'secondary' }, row.original.username);
    },
  },
  {
    accessorKey: 'loginIp',
    header: () => h('div', { class: 'font-medium text-center' }, '登录IP'),
    size: 160,
  },
  {
    accessorKey: 'cityLabel',
    header: () => h('div', { class: 'font-medium text-center' }, 'IP归属地'),
    size: 200,
  },
  {
    accessorKey: 'browser',
    header: () => h('div', { class: 'font-medium text-center' }, '浏览器'),
    size: 200,
  },
  {
    accessorKey: 'os',
    header: () => h('div', { class: 'font-medium text-center' }, '操作系统'),
    size: 150,
  },
  {
    accessorKey: 'status',
    header: () => h('div', { class: 'font-medium text-center' }, '状态'),
    size: 120,
    cell: ({ row }) => {
      return renderOptionTag(loginStatusOptions, row.original.status);
    },
  },
  {
    accessorKey: 'errMsg',
    header: () => h('div', { class: 'font-medium text-center' }, '提示信息'),
    size: 200,
    cell: ({ row }) => {
      const errMsg = row.original.errMsg;
      const status = row.original.status;

      if (errMsg) {
        return h('span', errMsg);
      }

      if (status === 1) {
        return h('span', { class: 'text-muted-foreground' }, '登录成功');
      }

      return h('span');
    },
  },
  {
    accessorKey: 'loginAt',
    header: () => h('div', { class: 'font-medium text-center' }, '登录时间'),
    size: 180,
    cell: ({ row }) => {
      return h('span', { class: 'text-sm text-muted-foreground' }, row.original.loginAt);
    },
  },
];

// 操作列定义
export function createActionColumn(
  onView: (row: State) => void,
  hasPermission: (perms: string[]) => boolean
): ColumnDef<State> {
  return {
    id: 'actions',
    header: () => h('div', { class: 'font-medium text-center' }, '操作'),
    size: 120,
    cell: ({ row }) => {
      const record = row.original;
      const canView = hasPermission(['core.audit.get_audit_log']) && record.sysLogId > 0;

      return h('div', { class: 'flex items-center justify-center gap-1' }, [
        canView &&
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
                                class: 'h-8 w-8',
                                onClick: () => onView(record),
                              },
                              {
                                default: () => h(Eye, { class: 'h-4 w-4' }),
                              }
                            ),
                        }
                      ),
                      h(TooltipContent, { side: 'top' }, { default: () => '查看详情' }),
                    ],
                  }
                ),
            }
          ),
      ]);
    },
  };
}
