/**
 * ServeLog API - 服务日志
 *
 * 统一调用 /v1/audit/logs?log_type=serve_log
 * 数据来源：OTel → Loki，由 Core 服务的 slog 产出
 *
 * 注意：与项目惯例一致，不做 transformData，
 * usePagination 的 data 回调直接从 {items, total} 取数据并映射字段
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * OTel 输出 severity_text (INFO/WARN/ERROR) 或 detected_level (info/warn/error)
 */
function mapLevel(item: Record<string, any>): number {
  const lv = String(
    item.severity_text || item.detected_level || item.level || ''
  ).toUpperCase();
  switch (lv) {
    case 'DEBUG':
      return 1;
    case 'INFO':
      return 2;
    case 'WARN':
    case 'WARNING':
      return 3;
    case 'ERROR':
      return 4;
    default:
      return 0;
  }
}

/**
 * 将 Loki/OTel Struct 映射为前端 serve-log/model.ts State 兼容对象
 * 输出 camelCase 字段名，直接匹配 TanStack Table accessorKey
 */
export function normalizeServeLog(item: Record<string, any>): Record<string, any> {
  return {
    id: Number(item.id) || 0,
    traceId: item.trace_id || item.traceId || '',
    levelFormat: mapLevel(item),
    content: item.msg || item.content || item.message || '',
    triggerNs: Number(item.trigger_ns) || 0,
    createdAt: item.created_at || '',
    stack: JSON.stringify(item, null, 2),
    sysLogId: 0,
  };
}

/**
 * 获取服务日志列表
 * GET /v1/audit/logs?log_type=serve_log
 *
 * 返回原始 {items, total}，由页面 usePagination 的 data 回调调用 normalizeServeLog
 */
export function List(params?: {
  page?: number;
  pageSize?: number;
  traceId?: string;
  content?: string;
  levelFormat?: number;
}) {
  const { page = 1, pageSize = 10, traceId, content } = params || {};
  return coreAlova.Get<{ items: Record<string, any>[]; total: number }>(
    '/core/v1/audit/logs',
    {
      params: {
        log_type: 'serve_log',
        page,
        page_size: pageSize,
        trace_id: traceId || undefined,
        keyword: content || undefined,
      },
    }
  );
}

/**
 * 删除服务日志（按时间范围）
 * POST /v1/audit/logs/delete
 */
export function Delete(params: { startTime: number; endTime: number }) {
  return coreAlova.Post('/core/v1/audit/logs/delete', {
    log_type: 'serve_log',
    start_time: params.startTime,
    end_time: params.endTime,
  });
}

/**
 * 查看服务日志详情
 * GET /v1/audit/logs/detail?log_type=serve_log&log_id=xxx
 */
export function View(params: { id: number | string }) {
  return viewLog(params);
}

/**
 * 查看服务日志详情
 */
export function viewLog(params: { id: number | string }) {
  return coreAlova.Get<{ detail: Record<string, any> }>('/core/v1/audit/logs/detail', {
    params: {
      log_type: 'serve_log',
      log_id: String(params.id),
    },
  });
}

/**
 * 导出服务日志（暂不支持，Loki 无直接导出能力）
 */
export function Export(_params?: any): string {
  return '';
}
