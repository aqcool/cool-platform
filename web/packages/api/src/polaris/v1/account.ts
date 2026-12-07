import { polarisAlova } from '../../shared/alova';
import type { ApiIdInput, PageRequest } from '../../common-types';
import type {
  Account,
  AccountAccess,
  ChangePasswordRequest,
  Contact,
  CreateAccountRequest,
  ListAccountsResponse,
  ListContactsResponse,
  PasswordPolicyStatus,
  SendContactCodeRequest,
  SendContactCodeResponse,
  UpdateProfileRequest,
  VerifyContactRequest,
} from '../../types/polaris/v1/account';

export type { Contact, ListContactsResponse };
import type { ListRolesResponse } from '../../types/polaris/v1/role';

type AccountWritePayload = Partial<CreateAccountRequest & Account> & {
  role_ids?: ApiIdInput[];
  group_ids?: ApiIdInput[];
  primary_group_id?: ApiIdInput | null;
};

/**
 * 获取用户资料
 * GET /v1/account/profile
 */
export function getProfile() {
  return polarisAlova.Get<Account>('/v1/account/profile');
}

/**
 * 自助更新当前登录用户基础资料（real_name、avatar、remark）
 * POST /v1/account/profile
 */
export function updateProfile(data: UpdateProfileRequest) {
  return polarisAlova.Post<Account>('/v1/account/profile', data);
}

/**
 * 发送邮箱或手机号验证码（用于绑定或验证）
 * POST /v1/account/contact/send-code
 */
export function sendContactCode(data: SendContactCodeRequest) {
  return polarisAlova.Post<SendContactCodeResponse>('/v1/account/contact/send-code', data);
}

/**
 * 校验验证码并完成邮箱或手机号绑定/验证
 * POST /v1/account/contact/verify
 */
export function verifyContact(data: VerifyContactRequest) {
  return polarisAlova.Post<Account>('/v1/account/contact/verify', data);
}

/**
 * 获取用户访问资源（菜单+权限+角色）
 * GET /v1/account/access
 */
export function getAccess() {
  return polarisAlova.Get<AccountAccess>('/v1/account/access');
}

/**
 * 获取当前租户联系人公开列表（任意登录用户可访问，供 IM/协作选人）
 * GET /v1/account/contacts
 */
export function listContacts(params?: { page?: number; page_size?: number; keyword?: string }) {
  return polarisAlova.Get<ListContactsResponse>('/v1/account/contacts', { params });
}

/**
 * 修改当前登录用户密码
 * POST /v1/account/change-password
 */
export function changePassword(data: ChangePasswordRequest) {
  return polarisAlova.Post<void>('/v1/account/change-password', data);
}

/**
 * 获取当前账号的密码策略及到期状态
 * GET /v1/account/password-policy
 */
export function getPasswordPolicyStatus() {
  return polarisAlova.Get<PasswordPolicyStatus>('/v1/account/password-policy');
}

/**
 * 用户列表
 * GET /v1/account/list
 */
export function listAccounts(params?: PageRequest & { group_id?: ApiIdInput }) {
  return polarisAlova.Get<ListAccountsResponse>('/v1/account/list', { params });
}

/**
 * 获取用户详情
 * GET /v1/account/detail
 */
export function getAccount(id: ApiIdInput) {
  return polarisAlova.Get<Account>('/v1/account/detail', { params: { id } });
}

/**
 * 创建用户
 * POST /v1/account/create
 */
export function createAccount(account: AccountWritePayload) {
  return polarisAlova.Post<Account>('/v1/account/create', {
    tenant_id: account.tenant_id,
    real_name: account.real_name,
    username: account.username,
    password: account.send_invite ? undefined : account.password,
    avatar: account.avatar,
    email: account.email,
    mobile: account.mobile,
    remark: account.remark,
    status: account.status,
    name: account.name,
    role_ids: account.role_ids,
    group_ids: account.group_ids,
    primary_group_id: account.primary_group_id ?? '0',
    must_change_password: account.must_change_password ?? false,
    send_invite: account.send_invite ?? false,
  });
}

/**
 * 更新用户
 * POST /v1/account/update
 * 注意: 密码修改不在此接口，应使用专门的密码修改接口
 */
export function updateAccount(id: ApiIdInput, account: AccountWritePayload) {
  return polarisAlova.Post<Account>('/v1/account/update', {
    id,
    tenant_id: account.tenant_id,
    real_name: account.real_name,
    username: account.username,
    // password 字段已移除，密码修改需通过专门接口
    avatar: account.avatar,
    email: account.email,
    mobile: account.mobile,
    remark: account.remark,
    status: account.status,
    name: account.name,
    // 更新接口接收账号快照，超级管理员标记必须保留原值。
    is_super: account.is_super,
    role_ids: account.role_ids,
    group_ids: account.group_ids,
    primary_group_id: account.primary_group_id ?? '0',
  });
}

/**
 * 删除用户
 * POST /v1/account/delete
 */
export function deleteAccount(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/account/delete', { id });
}

/**
 * 分配角色
 * POST /v1/account/roles
 */
export function assignRoles(accountId: ApiIdInput, roleIds: ApiIdInput[]) {
  return polarisAlova.Post<void>('/v1/account/roles', {
    account_id: accountId,
    role_ids: roleIds,
  });
}

/**
 * 获取用户角色
 * GET /v1/account/roles
 */
export function getAccountRoles(accountId: ApiIdInput) {
  return polarisAlova.Get<ListRolesResponse>('/v1/account/roles', { params: { account_id: accountId } });
}

/**
 * 管理员解锁账号
 * POST /v1/account/unlock
 */
export function unlockAccount(id: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/account/unlock', { id });
}

/**
 * 管理员重置用户密码（可选要求下次登录修改密码）
 * POST /v1/account/reset-password
 */
export function resetAccountPassword(data: {
  account_id: ApiIdInput;
  new_password: string;
  must_change_password?: boolean;
}) {
  return polarisAlova.Post<void>('/v1/account/reset-password', {
    account_id: data.account_id,
    new_password: data.new_password,
    must_change_password: data.must_change_password ?? false,
  });
}

/**
 * 为未激活账号重发邀请激活链接
 * POST /v1/account/resend-invite
 */
export function resendAccountInvite(accountId: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/account/resend-invite', { account_id: accountId });
}

/**
 * 管理员强制重置用户两步验证 (MFA)
 * POST /v1/account/reset-mfa
 */
export function resetAccountMFA(accountId: ApiIdInput) {
  return polarisAlova.Post<void>('/v1/account/reset-mfa', { account_id: accountId });
}

/**
 * 批量导入账号
 * POST /v1/account/batch-import
 */
export function batchImportAccounts(data: {
  rows: Array<{
    username: string;
    real_name?: string;
    email?: string;
    mobile?: string;
    password?: string;
    role_ids?: ApiIdInput[];
    group_id?: ApiIdInput;
  }>;
  skip_existing?: boolean;
  must_change_password?: boolean;
}) {
  return polarisAlova.Post<{
    created_count: number;
    skipped_count: number;
    errors?: Array<{ row_index: number; username: string; message: string }>;
  }>('/v1/account/batch-import', data);
}

/**
 * 导出账号 CSV
 * GET /v1/account/export
 */
export function exportAccounts(params?: { keyword?: string; status?: number }) {
  return polarisAlova.Get<{
    filename: string;
    content_type: string;
    csv_content: string;
    total: number;
  }>('/v1/account/export', { params });
}

export function requestAccountDeletion(data?: { password?: string; reason?: string }) {
  return polarisAlova.Post<{ deletion_scheduled_at: string; cooldown_days: number }>(
    '/v1/account/deletion/request',
    data ?? {}
  );
}

export function cancelAccountDeletion() {
  return polarisAlova.Post<void>('/v1/account/deletion/cancel', {});
}

export function exportMyData() {
  return polarisAlova.Get<{
    filename: string;
    content_type: string;
    json_content: string;
  }>('/v1/account/export-my-data');
}
