import type { ApiId, ApiIdInput } from './common';

/**
 * 部门信息
 */
export interface Dept {
  id: ApiId;
  pid: ApiId;
  name: string;
  code: string;
  type: string;
  leader: string;
  phone: string;
  email: string;
  level: number;
  tree: string;
  sort: number;
  status: number;
  created_at?: string;
  updated_at?: string;
}

/**
 * 部门集合
 */
export interface DeptSet {
  items: Dept[];
  total?: number;
}

/**
 * 部门树节点
 */
export interface DeptTree {
  dept: Dept;
  children?: DeptTree[];
}

/**
 * 移动部门请求
 */
export interface MoveDeptRequest {
  id: ApiIdInput;
  new_parent_id: ApiIdInput;
}
