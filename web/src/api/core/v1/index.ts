/**
 * Core 服务 API 导出
 *
 * 重要：由于多个模块存在同名导出（Delete, List, Edit, View, Status 等），
 * 请从具体文件导入，而不是从 index.ts 导入。
 *
 * 例如：
 *   import { Delete } from '@/api/core/v1/dept';
 *   import { List } from '@/api/core/v1/role';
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
  listAccounts,
  getAccount,
  createAccount,
  updateAccount,
  deleteAccount,
  assignRoles,
  getAccountRoles,
} from './account';

export {
  // auth
  login,
  logout,
  logoutAll,
  refreshToken,
  listSessions,
  revokeSession,
} from './auth';

export {
  // dept (新版)
  listDepts,
  getDept,
  getDeptTree,
  createDept,
  updateDept,
  deleteDept,
  moveDept,
} from './dept';

export {
  // role (新版)
  listRoles,
  getRole,
  getRoleTree,
  createRole,
  updateRole,
  deleteRole,
  moveRole,
  assignMenus,
  getRoleMenus,
} from './role';

export {
  // menu
  listMenus,
  getMenu,
  createMenu,
  updateMenu,
  deleteMenu,
} from './menu';

export {
  // post (新版)
  listPosts,
  getPost,
  createPost,
  updatePost,
  deletePost,
} from './post';

export {
  // configuration
  getConfiguration,
  getConfigurationByGroup,
  getPublicLoginConfig,
  saveGroupConfig,
  listConfigurations,
  createConfiguration,
  updateConfiguration,
  deleteConfiguration,
  batchUpdateConfigurations,
  getConfigurationValue,
} from './configuration';

export {
  // dict (合并 dict-type 和 dict-data)
  listDictTypes,
  getDictType,
  getDictTypeByType,
  createDictType,
  updateDictType,
  deleteDictType,
  listDictData,
  getDictData,
  createDictData,
  updateDictData,
  deleteDictData,
  listDictDataByType,
} from './dict';

export {
  // apikey (新版)
  listAPIKeys,
  getAPIKey,
  createAPIKey,
  updateAPIKey,
  deleteAPIKey,
} from './apikey';

export {
  // blacklist
  listBlacklists,
  getBlacklist,
  createBlacklist,
  updateBlacklist,
  deleteBlacklist,
} from './blacklist';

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
} from './oauth-client';

// 待后端实现的 API - 已删除
// member、monitor 服务后端未实现；模型服务已迁移到 @/api/mindcore/v1/model。

export { getConsoleInfo } from './console';

// monitor 服务后端未实现
// export { OnlineList, Offline, NetOnlineList, NetOffline, NetOption, getMonitorTrends, getMonitorRunInfo } from './monitor';

// 导出管理已迁移到 Storage ProcessTask API
// 如需使用，请从 @/api/storage/v1/process-task 导入

export {
  GetCaptcha,
  GetActionCaptcha,
  VerifyActionCaptcha,
  VerifyActionCaptchaClick,
  VerifyActionCaptchaSlide,
  VerifyActionCaptchaRotate,
} from './site';

export {
  List as ListServeLog,
  View as ViewServeLog,
  Export as ExportServeLog,
} from './serve-log';

export {
  getLogList,
  View as ViewLog,
  viewLog,
} from './log';

export {
  List as ListLoginLog,
  Export as ExportLoginLog,
} from './login-log';
