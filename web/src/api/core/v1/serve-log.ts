/**
 * ServeLog API - 服务日志
 *
 * 接口状态：
 * - /v1/serve-log/* - 外部日志查询代理
 *
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * 服务日志信息
 */
export interface ServeLog {
  id: number;
  service_name: string;
  method: string;
  path: string;
  status: number;
  latency?: number;
  ip?: string;
  user_id?: number;
  request_body?: string;
  response_body?: string;
  error_message?: string;
  created_at?: string;
}

/**
 * 服务日志列表响应
 */
export interface ServeLogList {
  items: ServeLog[];
  total?: number;
}

/**
 * 服务日志详情响应
 */
export interface ServeLogView {
  id: number;
  detail: string;
}

/**
 * 获取服务日志列表
 * GET /v1/serve-log/list
 */
export function List(params?: {
  page?: number;
  pageSize?: number;
  service_name?: string;
  method?: string;
  status?: number;
}) {
  return coreAlova.Get<{
    list: ServeLog[];
    totalCount?: number;
    page?: number;
    message?: string;
  }>('/v1/serve-log/list', {
    params,
  });
}

/**
 * 外部日志不支持从 core 删除。
 */
export function Delete(params: { ids: number[] } | any) {
  void params;
  return Promise.reject(new Error('外部日志不支持删除'));
}

/**
 * 查看服务日志详情
 * GET /v1/serve-log/detail
 */
export function View(params: { id: number }) {
  return coreAlova.Get<ServeLogView>('/v1/serve-log/detail', { params });
}

/**
 * 导出服务日志
 * 直接下载文件
 */
export function Export(params?: any) {
  return `/v1/serve-log/export?${new URLSearchParams(params as Record<string, string>).toString()}`;
}
