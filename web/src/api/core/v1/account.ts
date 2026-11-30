import { coreAlova } from '@/api/shared/alova';
import type {
  ApiIdInput,
  Account,
  AccountSet,
  AccountAccess,
  PageRequest,
} from '@/api/shared/types';
import type { RoleSet } from '@/api/shared/types/role';

/**
 * 获取用户资料
 * GET /v1/account/profile
 */
export function getProfile() {
  return coreAlova.Get<Account>('/v1/account/profile');
}

/**
 * 获取用户访问资源（菜单+权限+角色）
 * GET /v1/account/access
 */
export function getAccess() {
  return coreAlova.Get<AccountAccess>('/v1/account/access');
}

/**
 * 用户列表
 * GET /v1/account/list
 */
export function listAccounts(params?: PageRequest) {
  return coreAlova.Get<AccountSet>('/v1/account/list', { params });
}

/**
 * 获取用户详情
 * GET /v1/account/detail
 */
export function getAccount(id: ApiIdInput) {
  return coreAlova.Get<Account>('/v1/account/detail', { params: { id } });
}

/**
 * 创建用户
 * POST /v1/account/create
 * 注意: 创建用户时需要提供 password 字段
 */
export function createAccount(account: Partial<Account>) {
  return coreAlova.Post<Account>('/v1/account/create', {
    tenant_id: account.tenant_id,
    dept_id: account.dept_id,
    real_name: account.real_name,
    username: account.username,
    password: account.password,
    avatar: account.avatar,
    sex: account.sex,
    email: account.email,
    mobile: account.mobile,
    remark: account.remark,
    status: account.status,
    name: account.name,
    access: account.access,
  });
}

/**
 * 更新用户
 * POST /v1/account/update
 * 注意: 密码修改不在此接口，应使用专门的密码修改接口
 */
export function updateAccount(id: ApiIdInput, account: Partial<Account>) {
  return coreAlova.Post<Account>('/v1/account/update', {
    id,
    tenant_id: account.tenant_id,
    dept_id: account.dept_id,
    real_name: account.real_name,
    username: account.username,
    // password 字段已移除，密码修改需通过专门接口
    avatar: account.avatar,
    sex: account.sex,
    email: account.email,
    mobile: account.mobile,
    remark: account.remark,
    status: account.status,
    name: account.name,
    access: account.access,
  });
}

/**
 * 删除用户
 * POST /v1/account/delete
 */
export function deleteAccount(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/account/delete', { id });
}

/**
 * 分配角色
 * POST /v1/account/roles
 */
export function assignRoles(accountId: ApiIdInput, roleIds: ApiIdInput[]) {
  return coreAlova.Post<void>('/v1/account/roles', {
    account_id: accountId,
    role_ids: roleIds,
  });
}

/**
 * 获取用户角色
 * GET /v1/account/roles
 */
export function getAccountRoles(accountId: ApiIdInput) {
  return coreAlova.Get<RoleSet>('/v1/account/roles', { params: { id: accountId } });
}
