/**
 * Dept API - 部门管理
 */
import { coreAlova } from '@/api/shared/alova';
import type { ApiIdInput, Dept, DeptSet, DeptTree, PageRequest } from '@/api/shared/types';

/**
 * 部门列表
 * GET /v1/dept/list
 */
export function listDepts(params?: PageRequest) {
  return coreAlova.Get<DeptSet>('/v1/dept/list', { params });
}

/**
 * 获取部门详情
 * GET /v1/dept/detail
 */
export function getDept(id: ApiIdInput) {
  return coreAlova.Get<Dept>('/v1/dept/detail', { params: { id } });
}

/**
 * 获取部门树
 * GET /v1/dept/tree
 */
export function getDeptTree(rootId?: ApiIdInput) {
  return coreAlova.Get<DeptTree>('/v1/dept/tree', {
    params: rootId ? { root_id: rootId } : undefined,
  });
}

/**
 * 创建部门
 * POST /v1/dept/create
 */
export function createDept(dept: Partial<Dept>) {
  return coreAlova.Post<Dept>('/v1/dept/create', {
    pid: dept.pid,
    name: dept.name,
    code: dept.code,
    type: dept.type,
    leader: dept.leader,
    phone: dept.phone,
    email: dept.email,
    sort: dept.sort,
    status: dept.status,
  });
}

/**
 * 更新部门
 * POST /v1/dept/update
 */
export function updateDept(id: ApiIdInput, dept: Partial<Dept>) {
  return coreAlova.Post<Dept>('/v1/dept/update', {
    id,
    pid: dept.pid,
    name: dept.name,
    code: dept.code,
    type: dept.type,
    leader: dept.leader,
    phone: dept.phone,
    email: dept.email,
    sort: dept.sort,
    status: dept.status,
  });
}

/**
 * 删除部门
 * POST /v1/dept/delete
 */
export function deleteDept(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/dept/delete', { id });
}

/**
 * 移动部门
 * POST /v1/dept/move
 */
export function moveDept(id: ApiIdInput, newParentId: ApiIdInput) {
  return coreAlova.Post<Dept>('/v1/dept/move', {
    id,
    new_parent_id: newParentId,
  });
}
