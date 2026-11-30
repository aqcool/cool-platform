/**
 * Role API - 角色管理
 */
import { coreAlova } from '@/api/shared/alova';
import type { ApiIdInput, Role, RoleSet, RoleTree, PageRequest } from '@/api/shared/types';
import type { MenuNodeSet } from '@/api/shared/types/menu';

/**
 * 角色列表
 * GET /v1/role/list
 */
export function listRoles(params?: PageRequest) {
  return coreAlova.Get<RoleSet>('/v1/role/list', { params });
}

/**
 * 获取角色详情
 * GET /v1/role/detail
 */
export function getRole(id: ApiIdInput) {
  return coreAlova.Get<Role>('/v1/role/detail', { params: { id } });
}

/**
 * 获取角色树
 * GET /v1/role/tree
 */
export function getRoleTree(rootId?: ApiIdInput) {
  return coreAlova.Get<RoleTree>('/v1/role/tree', {
    params: rootId ? { root_id: rootId } : undefined,
  });
}

/**
 * 创建角色
 * POST /v1/role/create
 */
export function createRole(role: Partial<Role>) {
  return coreAlova.Post<Role>('/v1/role/create', {
    name: role.name,
    key: role.key,
    data_scope: role.data_scope,
    custom_dept: role.custom_dept,
    pid: role.pid,
    remark: role.remark,
    sort: role.sort,
    status: role.status,
  });
}

/**
 * 更新角色
 * POST /v1/role/update
 */
export function updateRole(id: ApiIdInput, role: Partial<Role>) {
  return coreAlova.Post<Role>('/v1/role/update', {
    id,
    name: role.name,
    key: role.key,
    data_scope: role.data_scope,
    custom_dept: role.custom_dept,
    pid: role.pid,
    remark: role.remark,
    sort: role.sort,
    status: role.status,
  });
}

/**
 * 删除角色
 * POST /v1/role/delete
 */
export function deleteRole(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/role/delete', { id });
}

/**
 * 移动角色
 * POST /v1/role/move
 */
export function moveRole(id: ApiIdInput, newParentId: ApiIdInput) {
  return coreAlova.Post<Role>('/v1/role/move', {
    id,
    new_parent_id: newParentId,
  });
}

/**
 * 分配菜单
 * POST /v1/role/menus
 */
export function assignMenus(roleId: ApiIdInput, menuIds: ApiIdInput[]) {
  return coreAlova.Post<void>('/v1/role/menus', {
    role_id: roleId,
    menu_ids: menuIds,
  });
}

/**
 * 获取角色菜单
 * GET /v1/role/menus
 */
export function getRoleMenus(roleId: ApiIdInput) {
  return coreAlova.Get<MenuNodeSet>('/v1/role/menus', { params: { role_id: roleId } });
}

/**
 * 分配权限
 * POST /v1/role/permissions
 */
export function assignPermissions(roleId: ApiIdInput, codes: string[]) {
  return coreAlova.Post<void>('/v1/role/permissions', {
    role_id: roleId,
    codes,
  });
}

/**
 * 获取角色权限
 * GET /v1/role/permissions
 */
export function getRolePermissions(roleId: ApiIdInput) {
  return coreAlova.Get<{ codes: string[] }>('/v1/role/permissions', { params: { role_id: roleId } });
}
