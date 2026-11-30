import { mindcoreAlova } from '@/api/shared/alova';

// ==================== 枚举类型 ====================

export enum PluginCategoryType {
  PLUGIN_TYPE_UNSPECIFIED = 0,
  PLUGIN_TYPE_HTTP = 1,
  PLUGIN_TYPE_APP = 2,
  PLUGIN_TYPE_FUNC = 3,
  PLUGIN_TYPE_WORKFLOW = 4,
  PLUGIN_TYPE_IMAGEFLOW = 5,
  PLUGIN_TYPE_LOCAL = 6,
}

export enum PluginStatus {
  PLUGIN_STATUS_DRAFT = 0,
  PLUGIN_STATUS_SUBMITTED = 1,
  PLUGIN_STATUS_REVIEWING = 2,
  PLUGIN_STATUS_PREPARED = 3,
  PLUGIN_STATUS_PUBLISHED = 4,
  PLUGIN_STATUS_OFFLINE = 5,
  PLUGIN_STATUS_BANNED = 6,
}

export enum AuthorizationType {
  AUTH_TYPE_NONE = 0,
  AUTH_TYPE_SERVICE = 1,
  AUTH_TYPE_OAUTH = 3,
}

export enum APIMethod {
  API_METHOD_UNSPECIFIED = 0,
  API_METHOD_GET = 1,
  API_METHOD_POST = 2,
  API_METHOD_PUT = 3,
  API_METHOD_DELETE = 4,
  API_METHOD_PATCH = 5,
}

export enum PluginParamType {
  PLUGIN_PARAM_TYPE_UNSPECIFIED = 0,
  PLUGIN_PARAM_TYPE_STRING = 1,
  PLUGIN_PARAM_TYPE_INTEGER = 2,
  PLUGIN_PARAM_TYPE_NUMBER = 3,
  PLUGIN_PARAM_TYPE_OBJECT = 4,
  PLUGIN_PARAM_TYPE_ARRAY = 5,
  PLUGIN_PARAM_TYPE_BOOL = 6,
}

export enum PluginParamLocation {
  PLUGIN_PARAM_LOCATION_UNSPECIFIED = 0,
  PLUGIN_PARAM_LOCATION_PATH = 1,
  PLUGIN_PARAM_LOCATION_QUERY = 2,
  PLUGIN_PARAM_LOCATION_BODY = 3,
  PLUGIN_PARAM_LOCATION_HEADER = 4,
}

export enum RunMode {
  RUN_MODE_DEFAULT_TO_SYNC = 0,
  RUN_MODE_SYNC = 1,
  RUN_MODE_ASYNC = 2,
  RUN_MODE_STREAMING = 3,
}

export enum OnlineStatus {
  ONLINE_STATUS_UNSPECIFIED = 0,
  ONLINE_STATUS_OFFLINE = 1,
  ONLINE_STATUS_ONLINE = 2,
}

export enum APIDebugStatus {
  API_DEBUG_WAITING = 0,
  API_DEBUG_PASSED = 1,
}

export enum PluginToolAuthType {
  PLUGIN_TOOL_AUTH_REQUIRED = 0,
  PLUGIN_TOOL_AUTH_SUPPORTED = 1,
  PLUGIN_TOOL_AUTH_DISABLE = 2,
}

export enum CreationMethod {
  CREATION_METHOD_COZE = 0,
  CREATION_METHOD_IDE = 1,
}

export enum ProductStatus {
  PRODUCT_STATUS_NEVER_LISTED = 0,
  PRODUCT_STATUS_LISTED = 1,
  PRODUCT_STATUS_UNLISTED = 2,
  PRODUCT_STATUS_BANNED = 3,
}

export enum OrderBy {
  ORDER_BY_CREATE_TIME = 0,
  ORDER_BY_UPDATE_TIME = 1,
  ORDER_BY_PUBLISH_TIME = 2,
  ORDER_BY_HOT = 3,
}

export enum OAuthStatus {
  OAUTH_STATUS_UNSPECIFIED = 0,
  OAUTH_STATUS_AUTHORIZED = 1,
  OAUTH_STATUS_UNAUTHORIZED = 2,
}

// ==================== 核心类型 ====================

export interface PluginIcon {
  uri: string;
  url: string;
}

export interface PluginAPIParameter {
  id: string;
  name: string;
  desc: string;
  type: PluginParamType;
  sub_type: PluginParamType;
  location: PluginParamLocation;
  is_required: boolean;
  sub_parameters: PluginAPIParameter[];
  global_default: string;
  global_disable: boolean;
  local_default: string;
  local_disable: boolean;
  variable_ref: string;
}

export interface DebugExample {
  req_example: string;
  resp_example: string;
}

export interface APIExtend {
  auth_mode: PluginToolAuthType;
}

export interface CommonParamSchema {
  name: string;
  value: string;
}

export interface Creator {
  id: string;
  name: string;
  avatar_url: string;
  self: boolean;
}

export interface PluginStatisticData {
  bot_quote: number;
}

export interface PluginMetaInfo {
  name: string;
  desc: string;
  url: string;
  icon: PluginIcon;
  auth_type: AuthorizationType[];
  location: AuthorizationServiceLocation;
  key: string;
  service_token: string;
  oauth_info: string;
  common_params: Record<number, CommonParamSchema>;
  sub_auth_type: number;
}

export enum AuthorizationServiceLocation {
  AUTH_LOCATION_UNSPECIFIED = 0,
  AUTH_LOCATION_HEADER = 1,
  AUTH_LOCATION_QUERY = 2,
}

// ==================== 实体类型 ====================

export interface Plugin {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  icon: PluginIcon;
  plugin_type: PluginCategoryType;
  status: PluginStatus;
  version_ts: string;
  version_name: string;
  auth_type: AuthorizationType[];
  auth_config_json: string;
  creator: Creator;
  statistic_data: PluginStatisticData;
  product_status: ProductStatus;
  creation_method: CreationMethod;
  is_official: boolean;
  project_id: string;
  created_at: string;
  updated_at: string;
}

export interface PluginSet {
  items: Plugin[];
  total: number;
}

export interface Tool {
  id: string;
  plugin_id: string;
  name: string;
  desc: string;
  path?: string;
  method?: APIMethod;
  request_params?: PluginAPIParameter[];
  response_params?: PluginAPIParameter[];
  online_status?: OnlineStatus;
  debug_status?: APIDebugStatus;
  debug_example?: DebugExample;
  api_extend?: APIExtend;
  run_mode?: RunMode;
  function_name?: string;
  created_at: string;
  updated_at: string;
}

export interface ToolSet {
  items: Tool[];
  total: number;
}

export interface PluginVersion {
  id: string;
  tenant_id: string;
  plugin_id: string;
  version_number: number;
  manifest_json: string;
  openapi_json: string;
  change_log: string;
  published_by: string;
  published_at: string;
  created_at: string;
  updated_at: string;
}

export interface PluginVersionSet {
  items: PluginVersion[];
  total: number;
}

export interface ToolVersion {
  id: string;
  tenant_id: string;
  tool_id: string;
  version_number: number;
  config_json: string;
  change_log: string;
  published_by: string;
  published_at: string;
  created_at: string;
  updated_at: string;
}

export interface ToolVersionSet {
  items: ToolVersion[];
  total: number;
}

// ==================== 插件管理 API ====================

/** UI 方式创建插件 */
export function RegisterPluginMeta(params: {
  name: string;
  desc: string;
  url?: string;
  icon?: PluginIcon;
  auth_type?: AuthorizationType;
  location?: AuthorizationServiceLocation;
  key?: string;
  service_token?: string;
  oauth_info?: string;
  tenant_id: string | number;
  sub_auth_type?: number;
  project_id?: string | number;
}) {
  return mindcoreAlova.Post<{ plugin_id: string }>('/v1/plugin/register_meta', params);
}

/** 代码方式创建插件 */
export function RegisterPlugin(params: {
  ai_plugin: string;
  openapi: string;
  client_id?: string;
  client_secret?: string;
  service_token?: string;
  tenant_id: string | number;
  plugin_type?: PluginCategoryType;
  project_id?: string | number;
}) {
  return mindcoreAlova.Post<{ plugin_id: string; openapi: string }>('/v1/plugin/register', params);
}

/** 获取插件详情 */
export function GetPluginInfo(pluginId: string | number) {
  return mindcoreAlova.Post<{
    meta_info: PluginMetaInfo;
    ai_plugin: string;
    openapi: string;
    has_update: boolean;
    published: boolean;
    creator: Creator;
  }>('/v1/plugin/info', { plugin_id: pluginId });
}

/** 获取插件 (简单) */
export function GetPlugin(id: string | number) {
  return mindcoreAlova.Get<Plugin>('/v1/plugin/detail', { params: { id } });
}

/** 更新插件 */
export function UpdatePlugin(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    icon?: PluginIcon;
    version?: string;
    status?: PluginStatus;
    auth_config_json?: string;
    ai_plugin?: string;
    openapi?: string;
  }
) {
  return mindcoreAlova.Post<Plugin>('/v1/plugin/update', { id, ...params });
}

/** 插件列表 */
export function ListPlugins(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<PluginSet>('/v1/plugin/list', { params });
}

/** 删除插件 */
export function DeletePlugin(id: string | number) {
  return mindcoreAlova.Post<Plugin>('/v1/plugin/delete', { id });
}

/** 开发者插件列表 */
export function GetDevPluginList(params: {
  tenant_id: string | number;
  dev_id: string | number;
  status?: PluginStatus[];
  page?: number;
  page_size?: number;
  order_by?: OrderBy;
  publish_status?: boolean;
  name?: string;
  plugin_ids?: string[];
}) {
  return mindcoreAlova.Post<{ plugins: Plugin[]; total: number }>('/v1/plugin/dev_list', params);
}

/** 发布插件 */
export function PublishPlugin(params: {
  plugin_id: string | number;
  privacy_status?: boolean;
  privacy_info?: string;
  version_name?: string;
  version_desc?: string;
}) {
  return mindcoreAlova.Post<{ version_ts: string }>('/v1/plugin/publish', params);
}

// ==================== 工具管理 API ====================

/** 创建工具 */
export function CreateAPI(params: {
  plugin_id: string | number;
  name: string;
  desc: string;
  path?: string;
  method?: APIMethod;
  request_params?: PluginAPIParameter[];
  response_params?: PluginAPIParameter[];
  api_extend?: APIExtend;
}) {
  return mindcoreAlova.Post<{ api_id: string }>('/v1/tool/create', params);
}

/** 批量创建工具 */
export function BatchCreateAPI(params: {
  plugin_id: string | number;
  ai_plugin: string;
  openapi: string;
  tenant_id: string | number;
  replace_same_paths?: boolean;
}) {
  return mindcoreAlova.Post<{
    paths_duplicated: Tool[];
    paths_created: Tool[];
    edit_version: number;
  }>('/v1/tool/batch_create', params);
}

/** 获取工具列表 */
export function GetPluginAPIs(params: {
  plugin_id: string | number;
  api_ids?: string[];
  page?: number;
  page_size?: number;
}) {
  return mindcoreAlova.Post<{ tools: Tool[]; total: number }>('/v1/tool/list', params);
}

/** 简单方式创建工具 */
export function CreateTool(
  pluginId: string | number,
  params: { name: string; description?: string; api_schema_json?: string }
) {
  return mindcoreAlova.Post<Tool>('/v1/tool/create_simple', { plugin_id: pluginId, ...params });
}

/** 工具列表 (简单) */
export function ListTools(pluginId: string | number, params?: { page?: number; page_size?: number }) {
  return mindcoreAlova.Get<ToolSet>('/v1/tool/list', {
    params: { plugin_id: pluginId, ...params },
  });
}

/** 获取工具 (简单) */
export function GetTool(id: string | number) {
  return mindcoreAlova.Get<Tool>('/v1/tool/detail', { params: { id } });
}

/** 更新工具 */
export function UpdateAPI(params: {
  plugin_id: string | number;
  api_id: string | number;
  name?: string;
  desc?: string;
  path?: string;
  method?: APIMethod;
  request_params?: PluginAPIParameter[];
  response_params?: PluginAPIParameter[];
  api_extend?: APIExtend;
  debug_example?: DebugExample;
  save_example?: boolean;
}) {
  return mindcoreAlova.Post<{ edit_version: number }>('/v1/tool/update', params);
}

/** 更新工具 (简单) */
export function UpdateTool(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    api_schema_json?: string;
    status?: OnlineStatus;
  }
) {
  return mindcoreAlova.Post<Tool>('/v1/tool/update_simple', { id, ...params });
}

/** 删除工具 */
export function DeleteAPI(params: { plugin_id: string | number; api_id: string | number }) {
  return mindcoreAlova.Post<void>('/v1/tool/delete', params);
}

/** 删除工具 (简单) */
export function DeleteTool(id: string | number) {
  return mindcoreAlova.Post<Tool>('/v1/tool/delete_simple', { id });
}

/** 调试操作 */
export enum DebugOperation {
  UNSPECIFIED = 0,
  RUN = 1,
  PARSE = 2,
}

/** 调试工具 */
export function DebugAPI(params: {
  plugin_id: string | number;
  api_id: string | number;
  parameters: string;
  operation?: DebugOperation;
}) {
  return mindcoreAlova.Post<{
    success: boolean;
    resp: string;
    raw_resp: string;
    raw_req: string;
    reason: string;
  }>('/v1/tool/debug', params);
}

export function GetBotDefaultParams(params: {
  bot_id: string | number;
  plugin_id: string | number;
  api_name: string;
}) {
  return mindcoreAlova.Post<{
    request_params: PluginAPIParameter[];
    response_params: PluginAPIParameter[];
  }>('/v1/plugin/bot-default-params', params);
}

export function UpdateBotDefaultParams(params: {
  bot_id?: string | number;
  plugin_id: string | number;
  api_id: string | number;
  request_params?: PluginAPIParameter[];
  response_params?: PluginAPIParameter[];
}) {
  return mindcoreAlova.Post<void>('/v1/plugin/bot-default-params/update', params);
}

export function GetPluginOauthInfo(confirmCode: string) {
  return mindcoreAlova.Post<{
    plugin_id: string | number;
    plugin_name: string;
    plugin_icon?: string;
  }>('/v1/oauth/confirm-info', { confirm_code: confirmCode });
}

export function ConfirmPluginOauth(confirmCode: string) {
  return mindcoreAlova.Post<void>('/v1/oauth/confirm', { confirm_code: confirmCode });
}

// ==================== OAuth 授权 API ====================

/** 获取 OAuth Schema */
export function GetOAuthSchema() {
  return mindcoreAlova.Post<{ oauth_schema: string; ide_conf: string }>('/v1/oauth/schema', {});
}

/** 获取 OAuth 状态 */
export function GetOAuthStatus(pluginId: string | number) {
  return mindcoreAlova.Post<{
    is_oauth: boolean;
    status: OAuthStatus;
    content: string;
  }>('/v1/oauth/status', { plugin_id: pluginId });
}

/** 撤销授权令牌 */
export function RevokeAuthToken(params: { plugin_id: string | number; bot_id?: string | number }) {
  return mindcoreAlova.Post<void>('/v1/oauth/revoke', params);
}

// ==================== 编辑锁定 API ====================

/** 检查并锁定插件编辑 */
export function CheckAndLockPluginEdit(pluginId: string | number) {
  return mindcoreAlova.Post<{
    occupied: boolean;
    user: Creator;
    seized: boolean;
  }>('/v1/plugin/lock_edit', { plugin_id: pluginId });
}

/** 解除插件编辑锁定 */
export function UnlockPluginEdit(pluginId: string | number) {
  return mindcoreAlova.Post<{ released: boolean }>('/v1/plugin/unlock_edit', { plugin_id: pluginId });
}

// ==================== 版本管理 API ====================

/** 获取插件下一版本号 */
export function GetPluginNextVersion(params: { plugin_id: string | number; tenant_id: string | number }) {
  return mindcoreAlova.Post<{ next_version_name: string }>('/v1/plugin/next_version', params);
}

/** 创建插件版本 */
export function CreatePluginVersion(
  pluginId: string | number,
  params: { manifest_json?: string; openapi_json?: string; change_log?: string }
) {
  return mindcoreAlova.Post<PluginVersion>('/v1/plugin-version/create', {
    plugin_id: pluginId,
    ...params,
  });
}

/** 获取插件版本 */
export function GetPluginVersion(id: string | number) {
  return mindcoreAlova.Get<PluginVersion>('/v1/plugin-version/detail', { params: { id } });
}

/** 插件版本列表 */
export function ListPluginVersions(
  pluginId: string | number,
  params?: { page?: number; page_size?: number }
) {
  return mindcoreAlova.Get<PluginVersionSet>('/v1/plugin-version/list', {
    params: { plugin_id: pluginId, ...params },
  });
}

/** 创建工具版本 */
export function CreateToolVersion(
  toolId: string | number,
  params: { config_json?: string; change_log?: string }
) {
  return mindcoreAlova.Post<ToolVersion>('/v1/tool-version/create', {
    tool_id: toolId,
    ...params,
  });
}

/** 获取工具版本 */
export function GetToolVersion(id: string | number) {
  return mindcoreAlova.Get<ToolVersion>('/v1/tool-version/detail', { params: { id } });
}

/** 工具版本列表 */
export function ListToolVersions(toolId: string | number, params?: { page?: number; page_size?: number }) {
  return mindcoreAlova.Get<ToolVersionSet>('/v1/tool-version/list', {
    params: { tool_id: toolId, ...params },
  });
}

// ==================== 协议转换 API ====================

/** 转换为 OpenAPI */
export function GetQueriedOAuthPluginList(botId: string | number) {
  return mindcoreAlova.Post<{ oauth_plugin_list: Array<{
    plugin_id: string | number;
    status: number;
    name: string;
    plugin_icon?: string;
  }> }>('/v1/oauth/queried-plugin-list', { bot_id: botId });
}

export function SavePluginOAuthToken(params: {
  plugin_id: string | number;
  access_token: string;
  refresh_token?: string;
  expires_in?: number;
}) {
  return mindcoreAlova.Post<void>('/v1/oauth/save-token', params);
}

export function ExchangePluginOAuthCode(params: {
  plugin_id: string | number;
  code: string;
  redirect_uri?: string;
}) {
  return mindcoreAlova.Post<{ is_oauth?: boolean; status?: number; content?: string }>(
    '/v1/oauth/exchange',
    params
  );
}

export function Convert2OpenAPI(params: {
  data: string;
  plugin_name?: string;
  plugin_url?: string;
  tenant_id?: string | number;
}) {
  return mindcoreAlova.Post<{
    openapi: string;
    ai_plugin: string;
  }>('/v1/plugin/convert', params);
}
