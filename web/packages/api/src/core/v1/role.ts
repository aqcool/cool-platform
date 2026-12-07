/**
 * Role API - 角色管理
 */
import { coreAlova } from '../../shared/alova';
import type { ApiIdInput, PageRequest } from '../../common-types';
import type { Role, ListRolesResponse } from '../../types/core/v1/role';

/**
 * 角色列表
 * GET /v1/role/list
 */
export function listRoles(params?: PageRequest & { app_id?: ApiIdInput }) {
  return coreAlova.Get<ListRolesResponse>('/core/v1/role/list', { params });
}

/**
 * 获取角色详情
 * GET /v1/role/detail
 */
export function getRole(id: ApiIdInput) {
  return coreAlova.Get<Role>('/core/v1/role/detail', { params: { id } });
}

/**
 * 创建角色
 * POST /v1/role/create
 */
export function createRole(role: Partial<Role>) {
  return coreAlova.Post<Role>('/core/v1/role/create', {
    app_id: role.app_id ?? '0',
    name: role.name,
    key: role.key,
    valid_from: role.valid_from || undefined,
    valid_until: role.valid_until || undefined,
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
  return coreAlova.Post<Role>('/core/v1/role/update', {
    id,
    app_id: role.app_id,
    name: role.name,
    key: role.key,
    valid_from: role.valid_from || undefined,
    valid_until: role.valid_until || undefined,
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
  return coreAlova.Post<void>('/core/v1/role/delete', { id });
}

/**
 * 分配权限
 * POST /v1/role/permissions
 */
export function assignPermissions(roleId: ApiIdInput, codes: string[]) {
  return coreAlova.Post<void>('/core/v1/role/permissions', {
    role_id: roleId,
    codes,
  });
}

/**
 * 获取角色权限
 * GET /v1/role/permissions
 */
export function getRolePermissions(roleId: ApiIdInput) {
  return coreAlova.Get<{ codes: string[] }>('/core/v1/role/permissions', { params: { role_id: roleId } });
}

/**
 * 获取复合角色直接包含的子角色 ID 列表
 * GET /v1/role/included-roles
 */
export function getIncludedRoles(roleId: ApiIdInput) {
  return coreAlova.Get<{ included_role_ids: string[] }>('/core/v1/role/included-roles', {
    params: { role_id: roleId },
  });
}

/**
 * 设置复合角色直接包含的子角色 ID 列表
 * POST /v1/role/included-roles
 */
export function setIncludedRoles(roleId: ApiIdInput, includedRoleIds: ApiIdInput[]) {
  return coreAlova.Post<void>('/core/v1/role/included-roles', {
    role_id: roleId,
    included_role_ids: includedRoleIds,
  });
}

/**
 * 获取角色已分配的用户 ID 列表
 * GET /v1/role/users
 */
export function getRoleUsers(roleId: ApiIdInput) {
  return coreAlova.Get<{ user_ids: string[]; group_ids?: string[] }>('/core/v1/role/users', {
    params: { role_id: roleId },
  });
}

/**
 * 为角色批量分配用户
 * POST /v1/role/users
 */
export function assignRoleToUser(roleId: ApiIdInput, userIds: ApiIdInput[]) {
  return coreAlova.Post<void>('/core/v1/role/users', {
    role_id: roleId,
    user_ids: userIds,
  });
}

/**
 * 从角色中移除单个用户
 * POST /v1/role/users/delete
 */
export function revokeRoleFromUser(roleId: ApiIdInput, userId: ApiIdInput) {
  // 后端 Proto 未配置 body: "*"，Kratos HTTP Handler 通过 BindQuery 解析参数。
  return coreAlova.Post<void>(
    '/core/v1/role/users/delete',
    {},
    { params: { role_id: roleId, user_id: userId } }
  );
}
