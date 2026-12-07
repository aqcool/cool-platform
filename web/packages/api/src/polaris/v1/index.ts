/**
 * Core 服务 API 导出
 *
 * 重要：由于多个模块存在同名导出（Delete, List, Edit, View, Status 等），
 * 请从具体文件导入，而不是从 index.ts 导入。
 *
 * 例如：
 *   import { listGroups } from './group';
 *   import { listRoles } from './role';
 *
 * 接口状态：
 * - /v1/* - 已实现或由外部服务代理
 * - /core/* - 不再从 core API 聚合导出
 */

// 新版 API（已实现）- 仅导出唯一命名的函数
export {
  // account
  getProfile,
  getAccess,
  listContacts,
  listAccounts,
  getAccount,
  createAccount,
  updateAccount,
  deleteAccount,
  assignRoles,
  getAccountRoles,
  unlockAccount,
  batchImportAccounts,
  exportAccounts,
  requestAccountDeletion,
  cancelAccountDeletion,
  exportMyData,
} from './account';

export {
  listAttributeSchemas,
  createAttributeSchema,
  updateAttributeSchema,
  deleteAttributeSchema,
} from './attribute-schema';

export {
  listWebhooks,
  createWebhook,
  updateWebhook,
  deleteWebhook,
  listWebhookDeliveries,
  replayWebhookDelivery,
  testWebhook,
} from './webhook';

export {
  listSamlApps,
  createSamlApp,
  updateSamlApp,
  deleteSamlApp,
  getSamlIdpMetadata,
} from './saml';

export {
  listDomains,
  createDomain,
  verifyDomain,
  bindDomainProvider,
  deleteDomain,
  resolveHomeRealm,
} from './domain';

export {
  listScimTokens,
  createScimToken,
  revokeScimToken,
  triggerDirectorySync,
  listDirectorySyncLogs,
} from './directory-sync';

export {
  listAuthHooks,
  createAuthHook,
  updateAuthHook,
  deleteAuthHook,
  testAuthHook,
} from './auth-hook';

export {
  createInvitation,
  listInvitations,
  revokeInvitation,
  getInvitationInfo,
  acceptInvitation,
} from './invitation';

export {
  listCertificates,
  rotateCertificate,
  revokeCertificate,
} from './certificate';

export {
  // auth
  login,
  logout,
  logoutAll,
  refreshToken,
  listSessions,
  revokeSession,
  listTrustedDevices,
  removeTrustedDevice,
  generateBackupCodes,
} from './auth';

export {
  // webauthn / passkey
  startWebAuthnRegistration,
  finishWebAuthnRegistration,
  startWebAuthnAuthentication,
  finishWebAuthnAuthentication,
  listWebAuthnCredentials,
  updateWebAuthnCredential,
  deleteWebAuthnCredential,
  isWebAuthnSupported,
  base64UrlToUint8Array,
  bufferToBase64Url,
  parseCreationOptions,
  serializeRegistrationCredential,
  parseRequestOptions,
  serializeAuthenticationCredential,
  isWebAuthnDOMError,
  formatWebAuthnError,
} from './webauthn';

export {
  // role (新版)
  listRoles,
  getRole,
  createRole,
  updateRole,
  deleteRole,
  getRoleUsers,
  assignRoleToUser,
  revokeRoleFromUser,
  getIncludedRoles,
  setIncludedRoles,
} from './role';

export {
  // group (用户组)
  listGroups,
  getGroup,
  createGroup,
  updateGroup,
  deleteGroup,
  listGroupMembers,
  addGroupMembers,
  removeGroupMembers,
  getGroupRoles,
  setGroupRoles,
  setGroupMemberPrimary,
} from './group';

export {
  // configuration
  getConfiguration,
  getConfigurationByGroup,
  getPublicLoginConfig,
  saveGroupConfig,
  testEmailConfig,
  testSmsConfig,
  listConfigurations,
  createConfiguration,
  updateConfiguration,
  deleteConfiguration,
  batchUpdateConfigurations,
  getConfigurationValue,
} from './configuration';

export { uploadAsset } from './asset';

export {
  // apikey (新版)
  listAPIKeys,
  getAPIKey,
  createAPIKey,
  updateAPIKey,
  deleteAPIKey,
} from './apikey';

export {
  // tenant
  listTenants,
  getTenant,
  createTenant,
  updateTenant,
  updateTenantStatus,
  deleteTenant,
} from './tenant';

export {
  // oauth client
  listOAuthClients,
  getOAuthClient,
  createOAuthClient,
  updateOAuthClient,
  deleteOAuthClient,
  regenerateOAuthClientSecret,
  previewAuthorization,
  decideAuthorization,
  listOwnAuthorizations,
  revokeOwnAuthorization,
  listClientAuthorizations,
  revokeClientAuthorization,
} from './oauth-client';

export {
  // oauth provider
  listOAuthProviderConfigs,
  getOAuthProviderConfig,
  createOAuthProvider,
  updateOAuthProvider,
  deleteOAuthProvider,
  testOAuthProvider,
} from './oauth-provider';

// 待后端实现的 API - 已删除
// member、monitor 服务后端未实现；模型服务已迁移到 @/api/mindcore/v1/model。

export {
  GetCaptcha,
  GetActionCaptcha,
  VerifyActionCaptcha,
  VerifyActionCaptchaClick,
  VerifyActionCaptchaSlide,
  VerifyActionCaptchaRotate,
} from './site';

export { getLogList, View as ViewLog, viewLog } from './log';

export { List as ListLoginLog, Export as ExportLoginLog } from './login-log';
