import type { MenuNodeSet } from './menu';
import type { ApiId, ApiIdInput } from './common';

/**
 * 角色信息
 */
export interface Role {
  id: ApiId;
  name: string;
  key: string;
  data_scope: number;
  custom_dept?: CustomDept;
  pid: ApiId;
  level: number;
  tree: string;
  remark: string;
  sort: number;
  status: number;
  created_at?: string;
  updated_at?: string;
}

/**
 * 自定义部门权限
 */
export interface CustomDept {
  dept_ids: ApiId[];
}

/**
 * 角色集合
 */
export interface RoleSet {
  items: Role[];
  total?: number;
}

/**
 * 角色树节点
 */
export interface RoleTree {
  role: Role;
  children?: RoleTree[];
}

/**
 * 分配菜单请求
 */
export interface AssignMenusRequest {
  role_id: ApiIdInput;
  menu_ids: ApiIdInput[];
}

/**
 * 获取角色菜单响应
 */
export type GetRoleMenusResponse = MenuNodeSet;
