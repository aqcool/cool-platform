import { mindcoreAlova } from '../../shared/alova';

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

export type PluginStatus = number | string;

export const PLUGIN_RUNTIME_STATUS = {
  UNSPECIFIED: 0,
  ACTIVE: 1,
  DISABLED: 2,
  DELETED: 3,
} as const;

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

export enum ToolValidationStatus {
  WAITING = 0,
  PASSED = 1,
}

export enum PluginToolAuthType {
  PLUGIN_TOOL_AUTH_REQUIRED = 0,
  PLUGIN_TOOL_AUTH_SUPPORTED = 1,
  PLUGIN_TOOL_AUTH_DISABLE = 2,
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

export interface ToolValidationExample {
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
  auth_type: AuthorizationType[];
  auth_config_json: string;
  creator: Creator;
  statistic_data: PluginStatisticData;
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
  status?: number;
  activated_status?: number;
  path?: string;
  method?: APIMethod;
  request_params?: PluginAPIParameter[];
  response_params?: PluginAPIParameter[];
  debug_status?: ToolValidationStatus;
  debug_example?: ToolValidationExample;
  api_extend?: APIExtend;
  run_mode?: RunMode;
  function_name?: string;
  api_schema_json?: string;
  created_at: string;
  updated_at: string;
}

export interface ToolSet {
  items: Tool[];
  total: number;
}

export function isPluginRuntimeEnabled(plugin?: { status?: PluginStatus | null } | null) {
  const status = plugin?.status;
  if (typeof status === 'string') {
    return status === 'PLUGIN_STATUS_ACTIVE' || status === String(PLUGIN_RUNTIME_STATUS.ACTIVE);
  }
  return Number(status) === PLUGIN_RUNTIME_STATUS.ACTIVE;
}

export function isToolRuntimeEnabled(tool?: Pick<Tool, 'status' | 'activated_status'> | null) {
  if (!tool) return false;
  const status = tool.status == null ? 1 : Number(tool.status);
  const activatedStatus = tool.activated_status == null ? 0 : Number(tool.activated_status);
  return status === 1 && activatedStatus === 0;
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
}) {
  return mindcoreAlova.Post<{ plugin_id: string }>('/mindcore/v1/plugin/register_meta', params);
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
}) {
  return mindcoreAlova.Post<{ plugin_id: string; openapi: string }>('/mindcore/v1/plugin/register', params);
}

/** 获取插件详情 */
export function GetPluginInfo(pluginId: string | number) {
  return mindcoreAlova.Post<{
    meta_info: PluginMetaInfo;
    ai_plugin: string;
    openapi: string;
    has_update: boolean;
    creator: Creator;
  }>('/mindcore/v1/plugin/info', { plugin_id: pluginId });
}

/** 获取插件 (简单) */
export function GetPlugin(id: string | number) {
  return mindcoreAlova.Get<Plugin>('/mindcore/v1/plugin/detail', { params: { id } });
}

/** 更新插件 */
export function UpdatePlugin(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    icon?: PluginIcon;
    status?: PluginStatus;
    auth_config_json?: string;
    ai_plugin?: string;
    openapi?: string;
  }
) {
  return mindcoreAlova.Post<Plugin>('/mindcore/v1/plugin/update', { id, ...params });
}

/** 插件列表 */
export function ListPlugins(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<PluginSet>('/mindcore/v1/plugin/list', { params });
}

/** 删除插件 */
export function DeletePlugin(id: string | number) {
  return mindcoreAlova.Post<Plugin>('/mindcore/v1/plugin/delete', { id });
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
  return mindcoreAlova.Post<{ api_id: string }>('/mindcore/v1/tool/create', params);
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
  }>('/mindcore/v1/tool/batch_create', params);
}

/** 获取工具列表 */
export function GetPluginAPIs(params: {
  plugin_id: string | number;
  api_ids?: string[];
  page?: number;
  page_size?: number;
}) {
  return mindcoreAlova.Post<{ tools: Tool[]; total: number }>('/mindcore/v1/tool/list', params);
}

/** 简单方式创建工具 */
export function CreateTool(
  pluginId: string | number,
  params: { name: string; description?: string; api_schema_json?: string }
) {
  return mindcoreAlova.Post<void>('/mindcore/v1/tool/create_simple', { plugin_id: pluginId, ...params });
}

/** 工具列表 (简单) */
export function ListTools(pluginId: string | number, params?: { page?: number; page_size?: number }) {
  return mindcoreAlova.Get<ToolSet>('/mindcore/v1/tool/list', {
    params: { plugin_id: pluginId, ...params },
  });
}

/** 获取工具 (简单) */
export function GetTool(id: string | number) {
  return mindcoreAlova.Get<Tool>('/mindcore/v1/tool/detail', { params: { id } });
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
  debug_example?: ToolValidationExample;
  save_example?: boolean;
}) {
  return mindcoreAlova.Post<void>('/mindcore/v1/tool/update', params);
}

/** 更新工具 (简单) */
export function UpdateTool(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    api_schema_json?: string;
  }
) {
  return mindcoreAlova.Post<void>('/mindcore/v1/tool/update_simple', { id, ...params });
}

/** 删除工具 */
export function DeleteAPI(params: { plugin_id: string | number; api_id: string | number }) {
  return mindcoreAlova.Post<void>('/mindcore/v1/tool/delete', params);
}

/** 删除工具 (简单) */
export function DeleteTool(id: string | number) {
  return mindcoreAlova.Post<Tool>('/mindcore/v1/tool/delete_simple', { id });
}

/** 插件工具运行验证操作。 */
export enum ToolValidationOperation {
  UNSPECIFIED = 0,
  RUN = 1,
  PARSE = 2,
}

/** 验证插件工具调用契约。 */
export function RunValidateTool(params: {
  plugin_id: string | number;
  api_id: string | number;
  parameters: string;
  operation?: ToolValidationOperation;
}) {
  return mindcoreAlova.Post<{
    success: boolean;
    resp: string;
    raw_resp: string;
    raw_req: string;
    reason: string;
    execution_id?: string | number;
  }>('/mindcore/v1/tool/debug', params);
}

export function GetPluginOauthInfo(confirmCode: string) {
  return mindcoreAlova.Post<{
    plugin_id: string | number;
    plugin_name: string;
    plugin_icon?: string;
  }>('/mindcore/v1/oauth/confirm-info', { confirm_code: confirmCode });
}

export function ConfirmPluginOauth(confirmCode: string) {
  return mindcoreAlova.Post<void>('/mindcore/v1/oauth/confirm', { confirm_code: confirmCode });
}

// ==================== 协议转换 API ====================

export function Convert2OpenAPI(params: {
  data: string;
  plugin_name?: string;
  plugin_url?: string;
  tenant_id?: string | number;
}) {
  return mindcoreAlova.Post<{
    openapi: string;
    ai_plugin: string;
  }>('/mindcore/v1/plugin/convert', params);
}
