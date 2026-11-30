import { coreAlova } from '@/api/shared/alova';
import type { ApiIdInput, PageRequest } from '@/types/api';
import type {
  Account,
  AccountAccess,
  ChangePasswordRequest,
  Contact,
  CreateAccountRequest,
  ListAccountsResponse,
  ListContactsResponse,
  PasswordPolicyStatus,
} from '@/api/types/core/v1/account';

export type { Contact, ListContactsResponse };
import type { ListRolesResponse } from '@/api/types/core/v1/role';

type AccountWritePayload = Partial<CreateAccountRequest & Account> & {
  dept_id?: ApiIdInput | null;
  role_ids?: ApiIdInput[];
  post_ids?: ApiIdInput[];
};

/**
 * 获取用户资料
 * GET /v1/account/profile
 */
export function getProfile() {
  return coreAlova.Get<Account>('/core/v1/account/profile');
}

/**
 * 获取用户访问资源（菜单+权限+角色）
 * GET /v1/account/access
 */
export function getAccess() {
  return coreAlova.Get<AccountAccess>('/core/v1/account/access');
}

/**
 * 获取当前租户联系人公开列表（任意登录用户可访问，供 IM/协作选人）
 * GET /v1/account/contacts
 */
export function listContacts(params?: { page?: number; page_size?: number; keyword?: string }) {
  return coreAlova.Get<ListContactsResponse>('/core/v1/account/contacts', { params });
}

/**
 * 修改当前登录用户密码
 * POST /v1/account/change-password
 */
export function changePassword(data: ChangePasswordRequest) {
  return coreAlova.Post<void>('/core/v1/account/change-password', data);
}

/**
 * 获取当前账号的密码策略及到期状态
 * GET /v1/account/password-policy
 */
export function getPasswordPolicyStatus() {
  return coreAlova.Get<PasswordPolicyStatus>('/core/v1/account/password-policy');
}

/**
 * 用户列表
 * GET /v1/account/list
 */
export function listAccounts(params?: PageRequest) {
  return coreAlova.Get<ListAccountsResponse>('/core/v1/account/list', { params });
}

/**
 * 获取用户详情
 * GET /v1/account/detail
 */
export function getAccount(id: ApiIdInput) {
  return coreAlova.Get<Account>('/core/v1/account/detail', { params: { id } });
}

/**
 * 创建用户
 * POST /v1/account/create
 */
export function createAccount(account: AccountWritePayload) {
  return coreAlova.Post<Account>('/core/v1/account/create', {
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
    role_ids: account.role_ids,
    post_ids: account.post_ids,
  });
}

/**
 * 更新用户
 * POST /v1/account/update
 * 注意: 密码修改不在此接口，应使用专门的密码修改接口
 */
export function updateAccount(id: ApiIdInput, account: AccountWritePayload) {
  return coreAlova.Post<Account>('/core/v1/account/update', {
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
    // 更新接口接收账号快照，超级管理员标记必须保留原值。
    is_super: account.is_super,
    role_ids: account.role_ids,
    post_ids: account.post_ids,
  });
}

/**
 * 删除用户
 * POST /v1/account/delete
 */
export function deleteAccount(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/account/delete', { id });
}

/**
 * 分配角色
 * POST /v1/account/roles
 */
export function assignRoles(accountId: ApiIdInput, roleIds: ApiIdInput[]) {
  return coreAlova.Post<void>('/core/v1/account/roles', {
    account_id: accountId,
    role_ids: roleIds,
  });
}

/**
 * 获取用户角色
 * GET /v1/account/roles
 */
export function getAccountRoles(accountId: ApiIdInput) {
  return coreAlova.Get<ListRolesResponse>('/core/v1/account/roles', { params: { account_id: accountId } });
}

/**
 * 管理员解锁账号
 * POST /v1/account/unlock
 */
export function unlockAccount(id: ApiIdInput) {
  return coreAlova.Post<void>('/core/v1/account/unlock', { id });
}
