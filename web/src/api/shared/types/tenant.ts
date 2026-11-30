import type { ApiId } from './common';

/**
 * 租户信息
 */
export interface Tenant {
  id: ApiId;
  name: string;
  slug: string;
  logo: string;
  /** 租户类型: 1=企业, 2=个人 */
  type: number;
  /** 状态: 1=正常, 2=暂停, 3=删除 */
  status: number;
  max_users: number;
  max_storage: number;
  expire_at?: string;
  db_driver: string;
  db_host: string;
  db_port: number;
  db_name: string;
  db_user: string;
  // 注意: db_password 是敏感字段，后端不返回，前端类型中已移除
  db_ssl_mode: string;
  db_pool_max_open: number;
  db_pool_max_idle: number;
  is_dedicated: boolean;
  created_at?: string;
  updated_at?: string;
}

/**
 * 租户集合
 */
export interface TenantSet {
  items: Tenant[];
  total?: number;
}
