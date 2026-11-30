/**
 * LoginLog API - 登录日志
 *
 * 统一调用 /v1/audit/logs?log_type=login_log
 * 数据来源：PostgreSQL session_events，由认证会话事件产出
 *
 * 注意：与项目惯例一致，不做 transformData，
 * usePagination 的 data 回调直接从 {items, total} 取数据并映射字段
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * 简单解析 User-Agent → browser / os
 */
function parseUA(ua: string): { browser: string; os: string } {
  let browser = 'Unknown';
  let os = 'Unknown';

  if (ua) {
    if (/Edg\//.test(ua)) browser = 'Edge';
    else if (/Chrome\//.test(ua)) browser = 'Chrome';
    else if (/Firefox\//.test(ua)) browser = 'Firefox';
    else if (/Safari\//.test(ua)) browser = 'Safari';

    if (/Windows NT 10/.test(ua)) os = 'Windows 10/11';
    else if (/Windows/.test(ua)) os = 'Windows';
    else if (/Mac OS X/.test(ua)) os = 'macOS';
    else if (/Android/.test(ua)) os = 'Android';
    else if (/iPhone|iPad/.test(ua)) os = 'iOS';
    else if (/Linux/.test(ua)) os = 'Linux';
  }

  return { browser, os };
}

/**
 * success → 1, failed → 2
 */
function mapStatus(status: unknown): number {
  if (status === 'success' || status === 1) return 1;
  if (status === 'failed' || status === 2) return 2;
  return 0;
}

/**
 * 将 PostgreSQL 登录审计投影映射为前端 login-log/model.ts State 兼容对象
 * 输出 camelCase 字段名，直接匹配 TanStack Table accessorKey
 */
export function normalizeLoginLog(item: Record<string, any>): Record<string, any> {
  const ua = item.user_agent || '';
  const { browser, os } = parseUA(ua);
  const status = mapStatus(item.status);

  return {
    id: Number(item.id) || 0,
    username: item.username || '',
    loginIp: item.login_ip || '',
    cityLabel: [item.geo_city, item.geo_country].filter(Boolean).join(' / '),
    browser,
    os,
    status,
    errMsg: status === 2 ? item.reason || '登录失败' : '',
    loginAt: item.created_at || '',
    sysLogId: 0,
  };
}

/**
 * 获取登录日志列表
 * GET /v1/audit/logs?log_type=login_log
 *
 * 返回原始 {items, total}，由页面 usePagination 的 data 回调调用 normalizeLoginLog
 */
export function List(params?: {
  page?: number;
  pageSize?: number;
  username?: string;
  loginIp?: string;
  status?: number;
}) {
  const { page = 1, pageSize = 10, username, loginIp } = params || {};
  return coreAlova.Get<{ items: Record<string, any>[]; total: number }>('/core/v1/audit/logs', {
    params: {
      log_type: 'login_log',
      page,
      page_size: pageSize,
      username: username || undefined,
      ip: loginIp || undefined,
    },
  });
}

/**
 * 删除登录日志（按时间范围）
 * POST /v1/audit/logs/delete
 */
export function Delete(params: { startTime: number; endTime: number }) {
  return coreAlova.Post('/core/v1/audit/logs/delete', {
    log_type: 'login_log',
    start_time: params.startTime,
    end_time: params.endTime,
  });
}

/**
 * 导出登录日志（暂不支持）
 */
export function Export(_params?: any): string {
  return '';
}
