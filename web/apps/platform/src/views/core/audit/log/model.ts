import { h } from 'vue';
import type { ColumnDef } from '@tanstack/vue-table';
import type { AuditTargetItem } from '@cool/api/polaris/v1/log';
import { Button } from '@cool/ui/components/ui/button';

export class State {
  id = '';
  eventType = '';
  operationType = '';
  resourceType = '';
  actorId = '';
  actorType = '';
  actorName = '';
  targetType = '';
  targetId = '';
  targetName = '';
  targets: AuditTargetItem[] = [];
  outcome = 'success';
  summary = '';
  representation: Record<string, any> | null = null;
  ip = '';
  userAgent = '';
  traceId = '';
  timestamp = 0;
  createdAt = '';
  raw: Record<string, any> | null = null;
}

export const operationTypeOptions = [
  { value: 'CREATE', label: '创建' },
  { value: 'UPDATE', label: '更新' },
  { value: 'DELETE', label: '删除' },
  { value: 'ACTION', label: '操作' },
] as const;

export interface ResourceTypeOption {
  value: string;
  label: string;
}

export interface ResourceTypeGroup {
  label: string;
  items: readonly ResourceTypeOption[];
}

export const resourceTypeGroups: readonly ResourceTypeGroup[] = [
  {
    label: '组织与身份',
    items: [
      { value: 'GROUP', label: '用户组' },
      { value: 'GROUP_MEMBERSHIP', label: '用户组成员' },
      { value: 'GROUP_ROLE_MAPPING', label: '用户组角色' },
      { value: 'USER', label: '账号' },
      { value: 'USER_ROLE_MAPPING', label: '账号角色' },
      { value: 'USER_SESSION', label: '用户会话' },
    ],
  },
  {
    label: '角色与权限',
    items: [
      { value: 'ROLE', label: '角色' },
      { value: 'ROLE_PERMISSION_MAPPING', label: '角色权限' },
      { value: 'ROLE_INCLUSION', label: '角色包含' },
      { value: 'ROLE_MEMBERSHIP', label: '角色成员' },
      { value: 'PERMISSION', label: '权限' },
      { value: 'PERMISSION_GROUP', label: '权限分组' },
    ],
  },
  {
    label: '应用与集成',
    items: [
      { value: 'OAUTH_CLIENT', label: 'OAuth 应用' },
      { value: 'OAUTH_PROVIDER', label: '第三方身份源' },
      { value: 'API_KEY', label: 'API Key' },
    ],
  },
  {
    label: '租户与配置',
    items: [
      { value: 'TENANT', label: '租户' },
      { value: 'CONFIG', label: '系统配置' },
    ],
  },
];

export const resourceTypeOptions = resourceTypeGroups.flatMap((group) => group.items);

export const outcomeOptions = [
  { value: 'success', label: '成功' },
  { value: 'failed', label: '失败' },
] as const;

const operationLabelMap: Record<string, string> = Object.fromEntries(
  operationTypeOptions.map((item) => [item.value, item.label])
);

const resourceLabelMap: Record<string, string> = Object.fromEntries(
  resourceTypeOptions.map((item) => [item.value, item.label])
);

const targetTypeLabelMap: Record<string, string> = {
  user: '账号',
  role: '角色',
  permission: '权限',
  permission_group: '权限分组',
  group: '用户组',
  oauth_client: '应用',
  oauth_provider: '身份源',
  apikey: 'API Key',
  tenant: '租户',
  config: '配置',
};

export function getOperationLabel(op: string): string {
  const key = (op || '').toUpperCase();
  return operationLabelMap[key] || key || '变更';
}

export function getResourceLabel(resourceType: string): string {
  const key = (resourceType || '').toUpperCase();
  return resourceLabelMap[key] || key || '—';
}

export function getTargetTypeLabel(targetType: string): string {
  const key = (targetType || '').toLowerCase();
  return targetTypeLabelMap[key] || key || '对象';
}

export function formatTargetLabel(target: { type?: string; id?: string; name?: string }): string {
  const typeLabel = getTargetTypeLabel(target.type || '');
  const display = target.name || (target.id ? `#${target.id}` : '');
  return display ? `${typeLabel}: ${display}` : typeLabel;
}

export function getOperationTagClass(op: string): string {
  switch ((op || '').toUpperCase()) {
    case 'CREATE':
      return 'bg-emerald-500/10 text-emerald-700 dark:text-emerald-300 border-emerald-500/20';
    case 'UPDATE':
      return 'bg-blue-500/10 text-blue-700 dark:text-blue-300 border-blue-500/20';
    case 'DELETE':
      return 'bg-red-500/10 text-red-700 dark:text-red-300 border-red-500/20';
    case 'ACTION':
      return 'bg-amber-500/10 text-amber-700 dark:text-amber-300 border-amber-500/20';
    default:
      return 'bg-muted/70 text-muted-foreground border-border/60';
  }
}

export function getOutcomeDotClass(outcome: string): string {
  return outcome === 'failed' ? 'bg-destructive' : 'bg-emerald-500';
}

export function getOutcomeTextClass(outcome: string): string {
  return outcome === 'failed' ? 'text-destructive' : 'text-foreground';
}

export function getOutcomeLabel(outcome: string): string {
  return outcome === 'failed' ? '失败' : '成功';
}

export const columns: ColumnDef<State>[] = [
  {
    accessorKey: 'summary',
    header: () => h('div', { class: 'font-medium' }, '操作事件'),
    size: 360,
    cell: ({ row }) => {
      const state = row.original;
      const op = (state.operationType || 'UPDATE').toUpperCase();
      return h('div', { class: 'flex min-w-0 items-center gap-2' }, [
        h(
          'span',
          {
            class: `inline-flex shrink-0 items-center rounded border px-1.5 py-0.5 text-[11px] font-medium leading-none ${getOperationTagClass(op)}`,
          },
          getOperationLabel(op)
        ),
        h('div', { class: 'min-w-0 flex-1' }, [
          h(
            'div',
            {
              class: 'max-w-[340px] truncate text-[13px] font-medium text-foreground',
              title: state.summary || state.eventType,
            },
            state.summary || state.eventType || '—'
          ),
          state.eventType &&
            h(
              'div',
              { class: 'truncate font-mono text-[11px] text-muted-foreground' },
              `${getResourceLabel(state.resourceType)} · ${state.eventType}`
            ),
        ]),
      ]);
    },
  },
  {
    accessorKey: 'targetName',
    header: () => h('div', { class: 'font-medium' }, '涉及对象'),
    size: 220,
    cell: ({ row }) => {
      const state = row.original;
      const primary = state.targets[0] || (state.targetType && state.targetId
        ? { type: state.targetType, id: state.targetId, name: state.targetName }
        : null);
      if (!primary) {
        return h('span', { class: 'text-xs text-muted-foreground' }, '—');
      }
      const extraCount = Math.max(0, state.targets.length - 1);
      return h('div', { class: 'flex min-w-0 items-center gap-1.5' }, [
        h(
          'span',
          {
            class:
              'inline-flex max-w-[180px] truncate rounded border border-[var(--hairline)] bg-muted/40 px-1.5 py-0.5 text-xs text-foreground',
            title: formatTargetLabel(primary),
          },
          formatTargetLabel(primary)
        ),
        extraCount > 0 &&
          h(
            'span',
            {
              class:
                'inline-flex shrink-0 items-center rounded bg-muted px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground',
            },
            `+${extraCount}`
          ),
      ]);
    },
  },
  {
    accessorKey: 'actorName',
    header: () => h('div', { class: 'font-medium' }, '操作人'),
    size: 150,
    cell: ({ row }) => {
      const name = row.original.actorName;
      return h(
        'span',
        { class: 'block max-w-[150px] truncate text-sm font-medium text-foreground', title: name || '系统' },
        name || '系统'
      );
    },
  },
  {
    accessorKey: 'ip',
    header: () => h('div', { class: 'font-medium' }, '来源 IP'),
    size: 140,
    cell: ({ row }) => {
      return h('span', { class: 'font-mono text-xs tabular-nums text-foreground/90' }, row.original.ip || '—');
    },
  },
  {
    accessorKey: 'outcome',
    header: () => h('div', { class: 'font-medium' }, '结果'),
    size: 88,
    cell: ({ row }) => {
      const outcome = row.original.outcome || 'success';
      return h('div', { class: 'inline-flex items-center gap-1.5' }, [
        h('span', { class: `size-1.5 shrink-0 rounded-full ${getOutcomeDotClass(outcome)}` }),
        h('span', { class: `text-xs ${getOutcomeTextClass(outcome)}` }, getOutcomeLabel(outcome)),
      ]);
    },
  },
  {
    accessorKey: 'createdAt',
    header: () => h('div', { class: 'font-medium' }, '操作时间'),
    size: 168,
    cell: ({ row }) => {
      return h(
        'span',
        { class: 'whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground' },
        row.original.createdAt || '—'
      );
    },
  },
];

export function createActionColumn(onView: (row: State) => void): ColumnDef<State> {
  return {
    id: 'actions',
    header: () => h('div', { class: 'text-right font-medium' }, '操作'),
    size: 72,
    cell: ({ row }) => {
      return h('div', { class: 'flex justify-end' }, [
        h(
          Button,
          {
            variant: 'ghost',
            size: 'sm',
            class: 'h-7 px-2 text-xs text-muted-foreground hover:text-foreground',
            onClick: () => onView(row.original),
          },
          { default: () => '详情' }
        ),
      ]);
    },
  };
}
