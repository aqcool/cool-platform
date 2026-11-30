import { coreAlova } from '@/api/shared/alova';

/**
 * 操作日志信息
 */
export interface OperationLog {
  id: number;
  user_id: number;
  username: string;
  action: string;
  resource: string;
  ip: string;
  status: number;
  message?: string;
  created_at?: string;
}

/**
 * 操作日志列表响应
 */
export interface OperationLogList {
  items: OperationLog[];
  total?: number;
}

/**
 * 操作日志详情响应
 */
export interface OperationLogView {
  id: number;
  detail: string;
}

/**
 * 获取操作日志列表
 * GET /v1/audit-log/list
 */
export function getLogList(params?: {
  page?: number;
  pageSize?: number;
  username?: string;
  action?: string;
  status?: number;
}) {
  return coreAlova.Get<{
    list: OperationLog[];
    totalCount?: number;
    page?: number;
    message?: string;
  }>('/v1/audit-log/list', { params });
}

/**
 * 外部日志不支持从 core 删除。
 */
export function Delete(params: { ids: number[] }) {
  void params;
  return Promise.reject(new Error('外部日志不支持删除'));
}

/**
 * 查看操作日志详情
 * GET /v1/audit-log/detail
 */
export function View(params: { id: number }) {
  return viewLog(params);
}

/**
 * 查看操作日志详情
 * GET /v1/audit-log/detail
 */
export function viewLog(params: { id: number }) {
  return coreAlova.Get<OperationLogView>('/v1/audit-log/detail', { params });
}
