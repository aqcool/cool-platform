/**
 * Blacklist API - 黑名单管理
 */
import { coreAlova } from '@/api/shared/alova';
import type { PageRequest } from '@/api/shared/types';

export interface Blacklist {
  id: number;
  ip: string;
  remark: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface BlacklistSet {
  items: Blacklist[];
  total?: number;
}

/**
 * 黑名单列表
 * GET /v1/blacklist/list
 */
export function listBlacklists(params?: PageRequest) {
  return coreAlova.Get<BlacklistSet>('/v1/blacklist/list', { params });
}

/**
 * 获取黑名单详情
 * GET /v1/blacklist/detail
 */
export function getBlacklist(id: number) {
  return coreAlova.Get<Blacklist>('/v1/blacklist/detail', { params: { id } });
}

/**
 * 创建黑名单
 * POST /v1/blacklist/create
 */
export function createBlacklist(blacklist: Partial<Blacklist>) {
  return coreAlova.Post<Blacklist>('/v1/blacklist/create', {
    ip: blacklist.ip,
    remark: blacklist.remark,
    status: blacklist.status,
  });
}

/**
 * 删除黑名单
 * POST /v1/blacklist/delete
 */
export function deleteBlacklist(id: number) {
  return coreAlova.Post<void>('/v1/blacklist/delete', { id });
}

/**
 * 更新黑名单
 * POST /v1/blacklist/update
 */
export function updateBlacklist(data: Partial<Blacklist>) {
  return coreAlova.Post<Blacklist>('/v1/blacklist/update', {
    id: data.id,
    ip: data.ip,
    remark: data.remark,
    status: data.status,
  });
}
