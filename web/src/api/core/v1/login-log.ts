import { coreAlova } from '@/api/shared/alova';

/**
 * 登录日志信息
 */
export interface LoginLog {
  id: number;
  user_id: number;
  username: string;
  ip: string;
  location?: string;
  browser?: string;
  os?: string;
  status: number;
  message?: string;
  login_time?: string;
}

/**
 * 登录日志列表响应
 */
export interface LoginLogList {
  items: LoginLog[];
  total?: number;
}

/**
 * 获取登录日志列表
 * GET /v1/login-log/list
 */
export function List(params?: {
  page?: number;
  pageSize?: number;
  username?: string;
  status?: number;
}) {
  return coreAlova.Get<{
    list: LoginLog[];
    totalCount?: number;
    page?: number;
    message?: string;
  }>('/v1/login-log/list', { params });
}

/**
 * 外部日志不支持从 core 删除。
 */
export function Delete(params: { ids: number[] }) {
  void params;
  return Promise.reject(new Error('外部日志不支持删除'));
}

/**
 * 导出登录日志
 * 直接下载文件，不返回数据
 */
export function Export(params?: { username?: string; status?: number }) {
  return `/v1/login-log/export?${new URLSearchParams(params as Record<string, string>).toString()}`;
}
