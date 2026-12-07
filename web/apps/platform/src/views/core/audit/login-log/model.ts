import { h } from 'vue';
import type { ColumnDef } from '@tanstack/vue-table';

export const loginStatusOptions = [
  { value: 1, label: '成功' },
  { value: 2, label: '失败' },
];

export const userSecurityEventTypeOptions = [
  { value: 'session.login.success', label: '用户登录' },
  { value: 'session.login.failed', label: '登录失败' },
  { value: 'session.logout', label: '退出登录' },
  { value: 'session.password.reset_code_sent', label: '发送重置密码验证码' },
  { value: 'session.password.reset', label: '重置密码' },
  { value: 'session.password.changed', label: '修改密码' },
  { value: 'session.contacts.updated', label: '修改绑定手机/邮箱' },
  { value: 'session.oauth.bound', label: '绑定第三方账号' },
  { value: 'session.oauth.unbound', label: '解绑第三方账号' },
  { value: 'session.mfa.enabled', label: '启用多因素认证' },
  { value: 'session.mfa.disabled', label: '停用多因素认证' },
  { value: 'session.mfa.backup_codes_generated', label: '生成 MFA 备用码' },
  { value: 'session.account.locked', label: '账号触发锁定' },
  { value: 'session.account.unlocked', label: '账号解除锁定' },
  { value: 'session.invite.accepted', label: '接受邀请激活账号' },
] as const;

export class State {
  id = 0;
  eventType = '';
  eventLabel = '';
  username = '';
  loginIp = '';
  cityLabel = '';
  browser = '';
  os = '';
  status = 0;
  errMsg = '';
  loginAt = '';
  traceId = '';
  authMethod = '';
  sysLogId = 0;
}

export const columns: ColumnDef<State>[] = [
  {
    accessorKey: 'username',
    header: () => h('div', { class: 'font-medium' }, '账号 / 标识'),
    size: 160,
    cell: ({ row }) => {
      const name = row.original.username;
      return h('span', { class: 'text-sm font-medium text-foreground' }, name || '—');
    },
  },
  {
    accessorKey: 'eventLabel',
    header: () => h('div', { class: 'font-medium' }, '事件'),
    size: 168,
    cell: ({ row }) => {
      const label = row.original.eventLabel || row.original.eventType || '用户事件';
      return h(
        'span',
        {
          class:
            'inline-flex items-center rounded border border-[var(--hairline)] bg-muted/40 px-2 py-0.5 text-xs text-foreground',
        },
        label
      );
    },
  },
  {
    accessorKey: 'loginIp',
    header: () => h('div', { class: 'font-medium' }, '来源 IP'),
    size: 180,
    cell: ({ row }) => {
      const state = row.original;
      return h('div', { class: 'flex min-w-0 items-center gap-1.5 text-xs text-muted-foreground' }, [
        h('span', { class: 'font-mono tabular-nums text-foreground/90' }, state.loginIp || '—'),
        state.cityLabel &&
          h('span', { class: 'truncate text-muted-foreground', title: state.cityLabel }, `· ${state.cityLabel}`),
      ]);
    },
  },
  {
    accessorKey: 'browser',
    header: () => h('div', { class: 'font-medium' }, '客户端环境'),
    size: 160,
    cell: ({ row }) => {
      const browser = row.original.browser && row.original.browser !== 'Unknown' ? row.original.browser : '';
      const os = row.original.os && row.original.os !== 'Unknown' ? row.original.os : '';
      const env = [browser, os].filter(Boolean).join(' · ') || '—';
      return h('span', { class: 'text-xs text-muted-foreground' }, env);
    },
  },
  {
    accessorKey: 'status',
    header: () => h('div', { class: 'font-medium' }, '状态'),
    size: 88,
    cell: ({ row }) => {
      const status = row.original.status;
      if (status === 2) {
        return h('div', { class: 'inline-flex items-center gap-1.5' }, [
          h('span', { class: 'size-1.5 rounded-full bg-destructive' }),
          h('span', { class: 'text-xs text-destructive' }, '失败'),
        ]);
      }
      if (status === 1) {
        return h('div', { class: 'inline-flex items-center gap-1.5' }, [
          h('span', { class: 'size-1.5 rounded-full bg-emerald-500' }),
          h('span', { class: 'text-xs text-foreground' }, '成功'),
        ]);
      }
      return h('span', { class: 'text-xs text-muted-foreground' }, '—');
    },
  },
  {
    accessorKey: 'errMsg',
    header: () => h('div', { class: 'font-medium' }, '结果说明'),
    size: 200,
    cell: ({ row }) => {
      const { errMsg, status, eventLabel } = row.original;
      if (errMsg) {
        return h('span', { class: 'block max-w-[220px] truncate text-xs text-destructive', title: errMsg }, errMsg);
      }
      if (status === 1) {
        return h('span', { class: 'text-xs text-muted-foreground' }, eventLabel || '成功');
      }
      return h('span', { class: 'text-xs text-muted-foreground' }, '—');
    },
  },
  {
    accessorKey: 'loginAt',
    header: () => h('div', { class: 'font-medium' }, '发生时间'),
    size: 168,
    cell: ({ row }) => {
      return h(
        'span',
        { class: 'whitespace-nowrap font-mono text-xs tabular-nums text-muted-foreground' },
        row.original.loginAt || '—'
      );
    },
  },
];
