import { coreAlova } from '../../shared/alova';
import type { ApiIdInput, PageRequest } from '../../common-types';
import type { Permission, PermissionGroup, ListPermissionsResponse, ListPermissionGroupsResponse } from '../../types/core/v1/permission';

/**
 * 权限列表
 * GET /v1/permission/list
 */
export function listPermissions(params?: PageRequest & { app_id?: ApiIdInput }) {
  return coreAlova.Get<ListPermissionsResponse>('/core/v1/permission/list', { params });
}

/**
 * 获取权限详情
 * GET /v1/permission/detail
 */
export function getPermission(id: ApiIdInput) {
  return coreAlova.Get<Permission>('/core/v1/permission/detail', { params: { id } });
}

/**
 * 创建权限
 * POST /v1/permission/create
 */
export function createPermission(permission: Partial<Permission>) {
  return coreAlova.Post<Permission>('/core/v1/permission/create', {
    app_id: permission.app_id ?? '0',
    name: permission.name,
    code: permission.code,
    group_id: permission.group_id,
    type: permission.type,
    resource: permission.resource,
    action: permission.action,
    path: permission.path,
    method: permission.method,
    description: permission.description,
    sort: permission.sort,
    status: permission.status,
  });
}

/**
 * 更新权限
 * POST /v1/permission/update
 */
export function updatePermission(permission: Partial<Permission>) {
  return coreAlova.Post<Permission>('/core/v1/permission/update', {
    id: permission.id,
    app_id: permission.app_id,
    name: permission.name,
    code: permission.code,
    group_id: permission.group_id,
    type: permission.type,
    resource: permission.resource,
    action: permission.action,
    path: permission.path,
    method: permission.method,
    description: permission.description,
    sort: permission.sort,
    status: permission.status,
  });
}

/**
 * 删除权限
 * POST /v1/permission/delete
 */
export function deletePermission(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/permission/delete', { id });
}

// ===== 权限分组 =====

/**
 * 权限分组列表
 * GET /v1/permission/group/list
 */
export function listPermissionGroups(params?: PageRequest & { app_id?: ApiIdInput }) {
  return coreAlova.Get<ListPermissionGroupsResponse>('/core/v1/permission/group/list', { params });
}

/**
 * 获取权限分组详情
 * GET /v1/permission/group/detail
 */
export function getPermissionGroup(id: ApiIdInput) {
  return coreAlova.Get<PermissionGroup>('/core/v1/permission/group/detail', { params: { id } });
}

/**
 * 创建权限分组
 * POST /v1/permission/group/create
 */
export function createPermissionGroup(group: Partial<PermissionGroup>) {
  return coreAlova.Post<PermissionGroup>('/core/v1/permission/group/create', {
    app_id: group.app_id ?? '0',
    name: group.name,
    code: group.code,
    description: group.description,
    sort: group.sort,
  });
}

/**
 * 更新权限分组
 * POST /v1/permission/group/update
 */
export function updatePermissionGroup(group: Partial<PermissionGroup>) {
  return coreAlova.Post<PermissionGroup>('/core/v1/permission/group/update', {
    id: group.id,
    app_id: group.app_id,
    name: group.name,
    code: group.code,
    description: group.description,
    sort: group.sort,
  });
}

/**
 * 删除权限分组
 * POST /v1/permission/group/delete
 */
export function deletePermissionGroup(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/permission/group/delete', { id });
}
