import { coreAlova } from '../../shared/alova';
import type { PageRequest } from '../../common-types';
import type { ConfigGroup } from '../../constants/configuration';
import {
  buildGroupBatchUpdate,
  type BasicConfig,
  type EmailConfig,
  type LoginConfig,
  type SecurityConfig,
  type SmsConfig,
  type StorageConfig,
} from './configuration-schema';

export interface Configuration {
  id: number;
  group: string;
  name: string;
  type: string;
  key: string;
  config_value: string;
  default_value: string;
  sort: number;
  tip: string;
  is_default: boolean;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface ConfigurationList {
  items: Configuration[];
  total?: number;
}

export interface ConfigurationValue {
  value: string;
  type: string;
}

export type GroupConfigMap = {
  basic: BasicConfig;
  login: LoginConfig;
  storage: StorageConfig;
  security: SecurityConfig;
  email: EmailConfig;
  sms: SmsConfig;
};

/**
 * 获取配置详情
 * GET /v1/configuration/detail
 */
export function getConfiguration(key: string) {
  return coreAlova.Get<Configuration>('/core/v1/configuration/detail', { params: { key } });
}

/**
 * 按组获取配置
 * GET /v1/configuration/by-group
 */
export function getConfigurationByGroup(group: ConfigGroup) {
  return coreAlova.Get<ConfigurationList>('/core/v1/configuration/by-group', {
    params: { group },
  });
}

/**
 * 配置列表
 * GET /v1/configuration/list
 */
export function listConfigurations(
  params?: PageRequest & {
    group?: string;
    key?: string;
    name?: string;
    status?: number;
  }
) {
  return coreAlova.Get<ConfigurationList>('/core/v1/configuration/list', { params });
}

/**
 * 创建配置
 * POST /v1/configuration/create
 */
export function createConfiguration(configuration: Partial<Configuration>) {
  return coreAlova.Post<Configuration>('/core/v1/configuration/create', {
    group: configuration.group,
    name: configuration.name,
    type: configuration.type,
    key: configuration.key,
    config_value: configuration.config_value,
    default_value: configuration.default_value,
    sort: configuration.sort,
    tip: configuration.tip,
    is_default: configuration.is_default,
    status: configuration.status,
  });
}

/**
 * 更新配置
 * POST /v1/configuration/update
 */
export function updateConfiguration(key: string, configuration: Partial<Configuration>) {
  return coreAlova.Post<Configuration>('/core/v1/configuration/update', {
    id: configuration.id,
    group: configuration.group,
    name: configuration.name,
    type: configuration.type,
    key: configuration.key || key,
    config_value: configuration.config_value,
    default_value: configuration.default_value,
    sort: configuration.sort,
    tip: configuration.tip,
    is_default: configuration.is_default,
    status: configuration.status,
  });
}

/**
 * 删除配置
 * POST /v1/configuration/delete
 */
export function deleteConfiguration(key: string) {
  return coreAlova.Post<void>('/core/v1/configuration/delete', { key });
}

/**
 * 批量更新配置
 * POST /v1/configuration/batch-update
 */
export function batchUpdateConfigurations(items: Record<string, unknown>[]) {
  return coreAlova.Post<ConfigurationList>('/core/v1/configuration/batch-update', {
    items,
  });
}

/**
 * 获取配置值
 * GET /v1/configuration/value
 */
export function getConfigurationValue(key: string, defaultValue?: string) {
  return coreAlova.Get<ConfigurationValue>('/core/v1/configuration/value', {
    params: { key, default: defaultValue },
  });
}

export function getPublicLoginConfig() {
  return coreAlova.Get<unknown>('/core/v1/public/configuration/login', { meta: { auth: 'none' } });
}

export function saveGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup,
  values: GroupConfigMap[TGroup]
) {
  const payload = buildGroupBatchUpdate(group, values);
  return batchUpdateConfigurations(payload.items);
}

/**
 * 使用当前生效的邮件配置发送测试邮件
 * POST /v1/configuration/email/test
 */
export function testEmailConfig(params: {
  to: string;
  subject?: string;
  content?: string;
}) {
  return coreAlova.Post<void>('/core/v1/configuration/email/test', {
    to: params.to,
    subject: params.subject,
    content: params.content,
  });
}

/**
 * 使用当前生效的短信配置发送测试短信
 * POST /v1/configuration/sms/test
 */
export function testSmsConfig(params: {
  phone: string;
  content?: string;
  template_code?: string;
  template_params?: Record<string, string>;
}) {
  return coreAlova.Post<void>('/core/v1/configuration/sms/test', {
    phone: params.phone,
    content: params.content,
    template_code: params.template_code,
    template_params: params.template_params,
  });
}
