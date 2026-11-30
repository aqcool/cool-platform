import type { ApiId, Timestamp } from './common';

/** 权限 */
export interface Permission {
  id: ApiId;
  name: string;
  code: string;
  group_id: ApiId;
  /** 1: view, 2: create, 3: edit, 4: delete, 5: other */
  type: number;
  resource: string;
  action: string;
  path: string;
  method: string;
  description: string;
  sort: number;
  /** 0: disabled, 1: enabled */
  status: number;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/** 权限列表响应 */
export interface PermissionSet {
  items: Permission[];
  total: number;
}

/** 权限分组 */
export interface PermissionGroup {
  id: ApiId;
  name: string;
  code: string;
  description: string;
  sort: number;
  /** 0: disabled, 1: enabled */
  status: number;
  created_at: Timestamp;
  updated_at: Timestamp;
}

/** 权限分组列表响应 */
export interface PermissionGroupSet {
  items: PermissionGroup[];
  total: number;
}
