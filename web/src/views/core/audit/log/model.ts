import { h } from 'vue';
import type { ColumnDef } from '@tanstack/vue-table';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Eye } from 'lucide-vue-next';
import { timestampToTime } from '@/utils/date';

export class State {
  id = 0;
  reqId = '';
  appId = '';
  merchantId = 0;
  memberId = 0;
  memberName = '';
  method = '';
  module = '';
  url = '';
  getData: Record<string, any> | null = null;
  postData: Record<string, string[]> | null = null;
  headerData: Record<string, string[]> | null = null;
  ip = '';
  provinceId = 0;
  cityId = 0;
  errorCode = 0;
  errorMsg = '';
  errorData: string[] = [];
  userAgent = '';
  takeUpTime = 0;
  timestamp = 0;
  status = 0;
  createdAt = '';
  updatedAt = '';
  deletedAt = '';
  cityLabel = '';
  tags = '';
  summary = '';
  description = '';
}

// 表格列定义 - TanStack Table 格式
export const columns: ColumnDef<State>[] = [
  {
    accessorKey: 'memberName',
    header: () => h('div', { class: 'font-medium text-center' }, '访客'),
    size: 180,
    cell: ({ row }) => {
      const state = row.original;
      const name =
        state.memberId === 0 ? state.memberName : state.memberName + '(' + state.memberId + ')';
      const location = state.cityLabel !== '' ? state.cityLabel : '局域网';

      return h('div', { class: 'flex flex-col gap-1' }, [
        h('span', { class: 'font-medium' }, name),
        h('span', { class: 'text-xs text-muted-foreground' }, `IP: ${state.ip}`),
        h('span', { class: 'text-xs text-muted-foreground' }, location),
      ]);
    },
  },
  {
    accessorKey: 'url',
    header: () => h('div', { class: 'font-medium text-center' }, '请求接口'),
    size: 260,
    cell: ({ row }) => {
      const state = row.original;
      const method = state.method;
      const isGet = method === 'GET';

      return h('div', { class: 'flex flex-col gap-1' }, [
        h('div', { class: 'flex items-center gap-2' }, [
          h(
            Badge,
            {
              variant: isGet ? 'outline' : 'default',
              class: 'text-xs',
            },
            method
          ),
          h('span', { class: 'text-sm truncate max-w-[200px]' }, state.url),
        ]),
        h('span', { class: 'text-xs text-muted-foreground' }, state.tags),
      ]);
    },
  },
  {
    accessorKey: 'errorCode',
    header: () => h('div', { class: 'font-medium text-center' }, '接口响应'),
    size: 260,
    cell: ({ row }) => {
      const state = row.original;
      const hasError = state.errorCode !== 0;

      return h('div', { class: 'flex flex-col gap-1' }, [
        h('div', { class: 'flex items-center gap-2' }, [
          hasError
            ? h(
                Badge,
                { variant: 'destructive', class: 'text-xs' },
                `${state.errorCode} → ${state.errorMsg}`
              )
            : h(Badge, { variant: 'outline', class: 'text-xs' }, state.errorMsg || '成功'),
        ]),
        h('span', { class: 'text-xs text-muted-foreground' }, `耗时: ${state.takeUpTime}ms`),
        h(
          'span',
          { class: 'text-xs text-muted-foreground' },
          `响应: ${timestampToTime(state.timestamp)}`
        ),
      ]);
    },
  },
  {
    accessorKey: 'createdAt',
    header: () => h('div', { class: 'font-medium text-center' }, '访问时间'),
    size: 180,
    cell: ({ row }) => {
      return h('span', { class: 'text-sm text-muted-foreground' }, row.original.createdAt);
    },
  },
];

// 操作列定义
export function createActionColumn(onView: (row: State) => void): ColumnDef<State> {
  return {
    id: 'actions',
    header: () => h('div', { class: 'font-medium text-center' }, '操作'),
    size: 120,
    cell: ({ row }) => {
      return h('div', { class: 'flex items-center justify-center gap-1' }, [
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
                              onClick: () => onView(row.original),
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
