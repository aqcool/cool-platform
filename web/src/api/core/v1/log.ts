/**
 * OperationLog API - 操作日志（HTTP 访问日志）
 *
 * 统一调用 /v1/audit/logs?log_type=access_log
 * 数据来源：OTel → Loki，由 HTTP 访问日志中间件产出
 *
 * 注意：与项目惯例一致，不做 transformData，
 * usePagination 的 data 回调直接从 {items, total} 取数据并映射字段
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * 将 Loki/OTel Struct 映射为前端 log/model.ts State 兼容对象
 * 输出 camelCase 字段名，直接匹配 TanStack Table accessorKey
 */
export function normalizeAccessLog(item: Record<string, any>): Record<string, any> {
  const statusCode = Number(item.status_code) || 0;
  return {
    id: Number(item.id) || 0,
    reqId: item.trace_id || '',
    memberId: Number(item.member_id) || 0,
    memberName: item.member_name || '',
    method: item.method || '',
    url: item.url || '',
    ip: item.ip || '',
    errorCode: statusCode >= 400 ? statusCode : 0,
    errorMsg: statusCode >= 400 ? `HTTP ${statusCode}` : '成功',
    takeUpTime: Number(item.take_up_time) || 0,
    timestamp: Number(item.trigger_ns) || 0,
    createdAt: item.created_at || '',
    userAgent: item.user_agent || '',
    status: statusCode,
    cityLabel: '',
    description: '',
  };
}

/**
 * 获取操作日志列表
 * GET /v1/audit/logs?log_type=access_log
 *
 * 返回原始 {items, total}，由页面 usePagination 的 data 回调调用 normalizeAccessLog
 */
export function getLogList(params?: {
  page?: number;
  pageSize?: number;
  url?: string;
  keyword?: string;
  ip?: string;
  method?: string;
  errorCode?: string | number;
}) {
  const { page = 1, pageSize = 10, url, keyword, ip, method } = params || {};
  return coreAlova.Get<{ items: Record<string, any>[]; total: number }>(
    '/core/v1/audit/logs',
    {
      params: {
        log_type: 'access_log',
        page,
        page_size: pageSize,
        url: url || undefined,
        keyword: keyword || undefined,
        ip: ip || undefined,
        method: method && method !== 'all' ? method : undefined,
      },
    }
  );
}

/**
 * 删除操作日志（按时间范围）
 * POST /v1/audit/logs/delete
 */
export function Delete(params: { startTime: number; endTime: number }) {
  return coreAlova.Post('/core/v1/audit/logs/delete', {
    log_type: 'access_log',
    start_time: params.startTime,
    end_time: params.endTime,
  });
}

/**
 * 查看操作日志详情
 * GET /v1/audit/logs/detail?log_type=access_log&log_id=xxx
 */
export function View(params: { id: number | string }) {
  return viewLog(params);
}

/**
 * 查看操作日志详情
 */
export function viewLog(params: { id: number | string }) {
  return coreAlova.Get<{ detail: Record<string, any> }>('/core/v1/audit/logs/detail', {
    params: {
      log_type: 'access_log',
      log_id: String(params.id),
    },
  });
}
