/**
 * AdminEvent API - IAM 管理审计事件
 *
 * 统一调用 /v1/audit/logs?log_type=admin_event
 * 数据来源：PostgreSQL admin_events，支持多目标对象（targets[]）关联检索。
 *
 * 注意：与项目惯例一致，不做 transformData，
 * usePagination 的 data 回调直接从 {items, total} 取数据并映射字段。
 */
import { coreAlova } from '../../shared/alova';

export interface AuditTargetItem {
  type: string;
  id: string;
  name?: string;
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

function formatAuditTime(triggerNs: unknown, fallback?: unknown): string {
  const raw = Number(triggerNs);
  if (Number.isFinite(raw) && raw > 0) {
    const ms = raw > 1e15 ? Math.floor(raw / 1_000_000) : raw > 1e12 ? raw : raw * 1000;
    const date = new Date(ms);
    if (!Number.isNaN(date.getTime())) {
      return `${date.getFullYear()}-${pad2(date.getMonth() + 1)}-${pad2(date.getDate())} ${pad2(date.getHours())}:${pad2(date.getMinutes())}:${pad2(date.getSeconds())}`;
    }
  }
  return String(fallback || '');
}

function normalizeTargets(raw: unknown): AuditTargetItem[] {
  if (!Array.isArray(raw)) return [];
  return raw
    .filter((item): item is Record<string, any> => Boolean(item && typeof item === 'object'))
    .map((item) => ({
      type: String(item.type || ''),
      id: String(item.id || ''),
      name: item.name ? String(item.name) : '',
    }))
    .filter((item) => item.type && item.id);
}

/**
 * 将 admin_events 投影映射为前端 camelCase 兼容对象
 */
export function normalizeAdminEvent(item: Record<string, any>): Record<string, any> {
  return {
    id: String(item.id ?? ''),
    eventType: String(item.event_type || ''),
    operationType: String(item.operation_type || ''),
    resourceType: String(item.resource_type || ''),
    actorId: String(item.actor_id ?? ''),
    actorType: String(item.actor_type || 'user'),
    actorName: String(item.actor_name || '') || '系统',
    targetType: String(item.target_type || ''),
    targetId: String(item.target_id || ''),
    targetName: String(item.target_name || ''),
    targets: normalizeTargets(item.targets),
    outcome: String(item.outcome || 'success'),
    summary: String(item.summary || item.event_type || ''),
    representation:
      item.representation && typeof item.representation === 'object'
        ? (item.representation as Record<string, any>)
        : null,
    ip: String(item.ip || ''),
    userAgent: String(item.user_agent || ''),
    traceId: String(item.trace_id || ''),
    timestamp: Number(item.trigger_ns) || 0,
    createdAt: formatAuditTime(item.trigger_ns, item.created_at),
    raw: item,
  };
}

// 兼容旧引用别名
export const normalizeAccessLog = normalizeAdminEvent;

/**
 * 获取管理审计事件列表
 * GET /v1/audit/logs?log_type=admin_event
 */
export function getLogList(params?: {
  page?: number;
  pageSize?: number;
  userId?: string;
  reqId?: string;
  keyword?: string;
  ip?: string;
  resourceType?: string;
  operationType?: string;
  eventType?: string;
  targetType?: string;
  targetId?: string;
  outcome?: string;
  startTime?: string | number;
  endTime?: string | number;
}) {
  const {
    page = 1,
    pageSize = 10,
    userId,
    reqId,
    keyword,
    ip,
    resourceType,
    operationType,
    eventType,
    targetType,
    targetId,
    outcome,
    startTime,
    endTime,
  } = params || {};
  return coreAlova.Get<{ items: Record<string, any>[]; total: number }>(
    '/core/v1/audit/logs',
    {
      params: {
        log_type: 'admin_event',
        page,
        page_size: pageSize,
        user_id: userId && userId !== 'all' ? userId : undefined,
        trace_id: reqId || undefined,
        keyword: keyword || undefined,
        ip: ip || undefined,
        resource_type: resourceType && resourceType !== 'all' ? resourceType : undefined,
        operation_type: operationType && operationType !== 'all' ? operationType : undefined,
        event_type: eventType && eventType !== 'all' ? eventType : undefined,
        target_type: targetType || undefined,
        target_id: targetId || undefined,
        outcome: outcome && outcome !== 'all' ? outcome : undefined,
        start_time: startTime ? String(startTime) : undefined,
        end_time: endTime ? String(endTime) : undefined,
      },
    }
  );
}

/**
 * 删除管理审计事件（按时间范围）
 * POST /v1/audit/logs/delete
 */
export function Delete(params: { startTime: number; endTime: number }) {
  return coreAlova.Post('/core/v1/audit/logs/delete', {
    log_type: 'admin_event',
    start_time: params.startTime,
    end_time: params.endTime,
  });
}

/**
 * 查看管理审计事件详情
 * GET /v1/audit/logs/detail?log_type=admin_event&log_id=xxx
 */
export function View(params: { id: number | string }) {
  return viewLog(params);
}

/**
 * 查看管理审计事件详情
 */
export function viewLog(params: { id: number | string }) {
  return coreAlova.Get<{ detail: Record<string, any> }>('/core/v1/audit/logs/detail', {
    params: {
      log_type: 'admin_event',
      log_id: String(params.id),
    },
  });
}
