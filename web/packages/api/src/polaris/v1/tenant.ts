/**
 * Tenant API - 租户管理
 */
import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput, PageRequest } from '../../common-types';
import type { Tenant, ListTenantsResponse } from '../../types/polaris/v1/tenant';

/**
 * 租户列表
 * GET /v1/tenant/list
 */
export function listTenants(params?: PageRequest) {
  return polarisAlova.Get<ListTenantsResponse>('/v1/tenant/list', { params });
}

/**
 * 获取租户详情
 * GET /v1/tenant/detail
 */
export function getTenant(id: ApiIdInput) {
  return polarisAlova.Get<Tenant>('/v1/tenant/detail', { params: { id } });
}

/**
 * 创建租户
 * POST /v1/tenant/create
 */
export function createTenant(tenant: Partial<Tenant>) {
  return polarisAlova.Post<Tenant>('/v1/tenant/create', tenant);
}

/**
 * 更新租户
 * POST /v1/tenant/update
 */
export function updateTenant(id: ApiIdInput, tenant: Partial<Tenant>) {
  return polarisAlova.Post<Tenant>('/v1/tenant/update', { id, ...tenant });
}

/**
 * 更新租户状态
 * POST /v1/tenant/update-status
 */
export function updateTenantStatus(id: ApiIdInput, status: number) {
  return polarisAlova.Post<Tenant>('/v1/tenant/update-status', { id, status });
}

/**
 * 删除租户
 * POST /v1/tenant/delete
 */
export function deleteTenant(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/tenant/delete', { id });
}
