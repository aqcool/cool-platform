import { h } from 'vue';
import type { ColumnDef } from '@tanstack/vue-table';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Eye, Layers } from 'lucide-vue-next';
import { renderOptionTag } from '@/utils';
import { format } from 'date-fns';

export const logTypeOptions = [
  { value: 2, label: 'INFO', color: 'bg-blue-100 text-blue-800' },
  { value: 3, label: 'WARN', color: 'bg-yellow-100 text-yellow-800' },
  { value: 4, label: 'ERROR', color: 'bg-red-100 text-red-800' },
  { value: 1, label: 'DEBUG', color: 'bg-gray-100 text-gray-800' },
];

export class State {
  id = 0;
  traceId = '';
  levelFormat = 0;
  content = '';
  triggerNs = 0;
  createdAt = '';
  stack = '{}';
  sysLogId = 0;
}

// 表格列定义 - TanStack Table 格式
export const columns: ColumnDef<State>[] = [
  {
    accessorKey: 'id',
    header: () => h('div', { class: 'font-medium text-center' }, '日志ID'),
    size: 80,
  },
  {
    accessorKey: 'traceId',
    header: () => h('div', { class: 'font-medium text-center' }, '链路ID'),
    size: 280,
    cell: ({ row }) => {
      return h(Badge, { variant: 'outline' }, row.original.traceId);
    },
  },
  {
    accessorKey: 'levelFormat',
    header: () => h('div', { class: 'font-medium text-center' }, '日志级别'),
    size: 120,
    cell: ({ row }) => {
      return renderOptionTag(logTypeOptions, row.original.levelFormat);
    },
  },
  {
    accessorKey: 'content',
    header: () => h('div', { class: 'font-medium text-center' }, '日志内容'),
    size: 320,
    cell: ({ row }) => {
      return h('span', { class: 'text-sm truncate max-w-[300px] block' }, row.original.content);
    },
  },
  {
    accessorKey: 'triggerNs',
    header: () => h('div', { class: 'font-medium text-center' }, '触发时间'),
    size: 200,
    cell: ({ row }) => {
      const triggerNs = row.original.triggerNs;
      if (triggerNs <= 0) {
        return h('span', { class: 'text-muted-foreground' }, '-');
      }
      return h(
        'span',
        { class: 'text-sm text-muted-foreground' },
        format(new Date(triggerNs / 1000000), 'yyyy-MM-dd HH:mm:ss.SSS')
      );
    },
  },
  {
    accessorKey: 'createdAt',
    header: () => h('div', { class: 'font-medium text-center' }, '记录时间'),
    size: 180,
    cell: ({ row }) => {
      return h('span', { class: 'text-sm text-muted-foreground' }, row.original.createdAt);
    },
  },
];

// 操作列配置
interface ActionColumnOptions {
  onView: (row: State) => void;
  onStack: (row: State) => void;
}

// 操作列定义
export function createActionColumn(options: ActionColumnOptions): ColumnDef<State> {
  const { onView, onStack } = options;

  return {
    id: 'actions',
    header: () => h('div', { class: 'font-medium text-center' }, '操作'),
    size: 180,
    cell: ({ row }) => {
      const record = row.original;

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
                              onClick: () => onStack(record),
                            },
                            {
                              default: () => h(Layers, { class: 'h-4 w-4' }),
                            }
                          ),
                      }
                    ),
                    h(TooltipContent, { side: 'top' }, { default: () => '堆栈' }),
                  ],
                }
              ),
          }
        ),
        record.sysLogId > 0 &&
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
                      h(TooltipContent, { side: 'top' }, { default: () => '访问日志' }),
                    ],
                  }
                ),
            }
          ),
      ]);
    },
  };
}
