import { z } from 'zod';

import {
  CONFIG_GROUP_BASIC,
  CONFIG_GROUP_LOGIN,
  CONFIG_GROUP_SECURITY,
  CONFIG_GROUP_STORAGE,
  type ConfigGroup,
} from '@/constants/configuration';

type ConfigValueType = 'string' | 'int' | 'bool' | 'array' | 'json';

type NormalizedConfigurationItem = {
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
};

type ConfigEntry = {
  field: string;
  key: string;
  type: ConfigValueType;
  defaultValue: unknown;
  name: string;
  tip: string;
  sort: number;
};

type BatchUpdateItem = {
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
};

const NumberLikeSchema = z.union([
  z.number(),
  z.string().transform((value, ctx) => {
    const parsed = Number(value);
    if (Number.isNaN(parsed)) {
      ctx.addIssue({ code: z.ZodIssueCode.custom, message: 'Expected number' });
      return z.NEVER;
    }
    return parsed;
  }),
]);

const IntegerLikeSchema = NumberLikeSchema.transform((value) => Math.trunc(value));

const BooleanLikeSchema = z.union([
  z.boolean(),
  z.number().transform((value) => value === 1),
  z.string().transform((value) => {
    const normalized = value.trim().toLowerCase();
    return normalized === 'true' || normalized === '1';
  }),
]);

export const ConfigurationItemSchema = z
  .object({
    id: IntegerLikeSchema.default(0),
    group: z.string(),
    name: z.string().default(''),
    type: z.string().default('string'),
    key: z.string(),
    config_value: z.string().optional(),
    default_value: z.string().optional(),
    sort: IntegerLikeSchema.default(0),
    tip: z.string().default(''),
    is_default: BooleanLikeSchema.optional(),
    status: IntegerLikeSchema.default(1),
    created_at: z.string().optional(),
    updated_at: z.string().optional(),
  })
  .transform(
    (item): NormalizedConfigurationItem => ({
      id: item.id,
      group: item.group,
      name: item.name,
      type: item.type,
      key: item.key,
      config_value: item.config_value ?? '',
      default_value: item.default_value ?? '',
      sort: item.sort,
      tip: item.tip,
      is_default: item.is_default ?? false,
      status: item.status,
      created_at: item.created_at,
      updated_at: item.updated_at,
    })
  );

export const ConfigurationListSchema = z.object({
  items: z.array(ConfigurationItemSchema).default([]),
  total: IntegerLikeSchema.optional(),
});

export const BasicConfigSchema = z.object({
  basicName: z.string().default(''),
  basicLogo: z.string().default(''),
  basicDomain: z.string().default(''),
  basicCopyright: z.string().default(''),
  basicIcpCode: z.string().default(''),
});

export const LoginConfigSchema = z.object({
  register_enable: IntegerLikeSchema.default(1),
  captcha_enable: IntegerLikeSchema.default(1),
  captcha_type: IntegerLikeSchema.default(0),
  avatar: z.string().default(''),
  role_id: z.union([IntegerLikeSchema, z.null()]).default(null),
  dept_id: z.union([IntegerLikeSchema, z.null()]).default(null),
  post_ids: z.array(IntegerLikeSchema).default([]),
  i18n_switch: BooleanLikeSchema.default(false),
  default_language: z.string().default('zh-CN'),
  projectName: z.string().default('Cool Platform'),
  // MFA 配置
  mfa_enable: IntegerLikeSchema.default(2),
  mfa_trigger_new_device: IntegerLikeSchema.default(1),
  mfa_trigger_new_ip: IntegerLikeSchema.default(0),
  mfa_trigger_blacklist: IntegerLikeSchema.default(1),
  mfa_risk_threshold: IntegerLikeSchema.default(50),
  mfa_sensitive_actions: z.string().default('transfer,delete_account'),
  mfa_methods: z.string().default('totp'),
  mfa_trust_days: IntegerLikeSchema.default(30),
});

export const StorageConfigSchema = z.object({
  max_size: IntegerLikeSchema.default(10),
  file_type: z.string().default(''),
  access_key: z.string().default(''),
  secret_key: z.string().default(''),
  endpoint: z.string().default(''),
  use_ssl: IntegerLikeSchema.default(2),
  path: z.string().default(''),
  bucket: z.string().default(''),
  domain: z.string().default(''),
  region: z.string().default(''),
  upload_expire: IntegerLikeSchema.default(3600),
  download_expire: IntegerLikeSchema.default(3600),
  is_custom: BooleanLikeSchema.default(false),
});

export const SecurityConfigSchema = z.object({
  ip_blacklist: z.array(z.string()).default([]),
  ip_whitelist: z.array(z.string()).default([]),
  max_login_attempts: IntegerLikeSchema.default(5),
  lockout_duration: IntegerLikeSchema.default(30),
  session_timeout: IntegerLikeSchema.default(120),
  password_min_length: IntegerLikeSchema.default(8),
  password_require_special: BooleanLikeSchema.default(false),
  password_history_count: IntegerLikeSchema.default(5),
  password_max_age_days: IntegerLikeSchema.default(90),
  password_reminder_days: IntegerLikeSchema.default(14),
});

export type BasicConfig = z.infer<typeof BasicConfigSchema>;
export type LoginConfig = z.infer<typeof LoginConfigSchema>;
export type StorageConfig = z.infer<typeof StorageConfigSchema>;
export type SecurityConfig = z.infer<typeof SecurityConfigSchema>;

type GroupConfigMap = {
  [CONFIG_GROUP_BASIC]: BasicConfig;
  [CONFIG_GROUP_LOGIN]: LoginConfig;
  [CONFIG_GROUP_STORAGE]: StorageConfig;
  [CONFIG_GROUP_SECURITY]: SecurityConfig;
};

const basicEntries: ConfigEntry[] = [
  {
    field: 'basicName',
    key: 'basic.basic_name',
    type: 'string',
    defaultValue: '',
    name: '网站名称',
    tip: '网站名称将显示在浏览器标签页和登录页面。',
    sort: 1,
  },
  {
    field: 'basicLogo',
    key: 'basic.basic_logo',
    type: 'string',
    defaultValue: '',
    name: '网站 Logo',
    tip: '网站 Logo 图片地址。',
    sort: 2,
  },
  {
    field: 'basicDomain',
    key: 'basic.basic_domain',
    type: 'string',
    defaultValue: '',
    name: '网站域名',
    tip: '完整的网站访问地址。',
    sort: 3,
  },
  {
    field: 'basicCopyright',
    key: 'basic.basic_copyright',
    type: 'string',
    defaultValue: '',
    name: '版权信息',
    tip: '显示在页面底部的版权信息。',
    sort: 4,
  },
  {
    field: 'basicIcpCode',
    key: 'basic.basic_icp_code',
    type: 'string',
    defaultValue: '',
    name: '备案编号',
    tip: '网站 ICP 备案号。',
    sort: 5,
  },
];

const loginEntries: ConfigEntry[] = [
  {
    field: 'register_enable',
    key: 'login.register_enable',
    type: 'int',
    defaultValue: 1,
    name: '注册开关',
    tip: '控制用户是否可以自助注册。',
    sort: 1,
  },
  {
    field: 'captcha_enable',
    key: 'login.captcha_enable',
    type: 'int',
    defaultValue: 1,
    name: '登录验证码',
    tip: '登录流程是否启用验证码校验。',
    sort: 2,
  },
  {
    field: 'captcha_type',
    key: 'login.captcha_type',
    type: 'int',
    defaultValue: 0,
    name: '验证码方式',
    tip: '选择固定验证码类型，或随机从全部类型中选取。',
    sort: 3,
  },
  {
    field: 'avatar',
    key: 'login.avatar',
    type: 'string',
    defaultValue: '',
    name: '默认注册头像',
    tip: '新注册用户默认使用的头像。',
    sort: 4,
  },
  {
    field: 'role_id',
    key: 'login.role_id',
    type: 'int',
    defaultValue: null,
    name: '默认注册角色',
    tip: '新用户会自动绑定到选定角色。',
    sort: 5,
  },
  {
    field: 'dept_id',
    key: 'login.dept_id',
    type: 'int',
    defaultValue: null,
    name: '默认注册部门',
    tip: '新用户默认归属的部门节点。',
    sort: 6,
  },
  {
    field: 'post_ids',
    key: 'login.post_ids',
    type: 'array',
    defaultValue: [],
    name: '默认注册岗位',
    tip: '可选，为新用户预置一个或多个岗位。',
    sort: 7,
  },
  {
    field: 'i18n_switch',
    key: 'login.i18n_switch',
    type: 'bool',
    defaultValue: false,
    name: '国际化开关',
    tip: '是否显示语言切换入口。',
    sort: 8,
  },
  {
    field: 'default_language',
    key: 'login.default_language',
    type: 'string',
    defaultValue: 'zh-CN',
    name: '默认语言',
    tip: '默认界面语言。',
    sort: 11,
  },
  {
    field: 'projectName',
    key: 'login.project_name',
    type: 'string',
    defaultValue: 'Cool Platform',
    name: '项目名称',
    tip: '登录页和导航中显示的项目名。',
    sort: 12,
  },
  // MFA 配置
  {
    field: 'mfa_enable',
    key: 'login.mfa_enable',
    type: 'int',
    defaultValue: 2,
    name: 'MFA 策略开关',
    tip: '是否启用自适应 MFA 策略评估。',
    sort: 17,
  },
  {
    field: 'mfa_trigger_new_device',
    key: 'login.mfa_trigger_new_device',
    type: 'int',
    defaultValue: 1,
    name: '新设备触发',
    tip: '检测到新设备时触发 MFA。',
    sort: 18,
  },
  {
    field: 'mfa_trigger_new_ip',
    key: 'login.mfa_trigger_new_ip',
    type: 'int',
    defaultValue: 0,
    name: '新 IP 触发',
    tip: '检测到新 IP 地址时触发 MFA。',
    sort: 19,
  },
  {
    field: 'mfa_trigger_blacklist',
    key: 'login.mfa_trigger_blacklist',
    type: 'int',
    defaultValue: 1,
    name: '黑名单触发',
    tip: 'IP 在黑名单时强制触发 MFA。',
    sort: 20,
  },
  {
    field: 'mfa_risk_threshold',
    key: 'login.mfa_risk_threshold',
    type: 'int',
    defaultValue: 50,
    name: '风险评分阈值',
    tip: '风险评分超过阈值时触发 MFA（0-100）。',
    sort: 21,
  },
  {
    field: 'mfa_sensitive_actions',
    key: 'login.mfa_sensitive_actions',
    type: 'string',
    defaultValue: 'transfer,delete_account',
    name: '敏感操作列表',
    tip: '执行敏感操作时强制触发 MFA。',
    sort: 22,
  },
  {
    field: 'mfa_methods',
    key: 'login.mfa_methods',
    type: 'string',
    defaultValue: 'totp',
    name: '验证方式',
    tip: '允许的 MFA 验证方式。',
    sort: 23,
  },
  {
    field: 'mfa_trust_days',
    key: 'login.mfa_trust_days',
    type: 'int',
    defaultValue: 30,
    name: '信任天数',
    tip: '可信设备有效期（天）。',
    sort: 24,
  },
];

const storageEntries: ConfigEntry[] = [
  {
    field: 'max_size',
    key: 'storage.max_size',
    type: 'int',
    defaultValue: 10,
    name: '文件大小限制',
    tip: '上传文件允许的最大体积，单位 MB。',
    sort: 1,
  },
  {
    field: 'file_type',
    key: 'storage.file_type',
    type: 'string',
    defaultValue: '',
    name: '文件类型限制',
    tip: '允许上传的文件类型。',
    sort: 2,
  },
  {
    field: 'access_key',
    key: 'storage.access_key',
    type: 'string',
    defaultValue: '',
    name: 'AccessKey ID',
    tip: '对象存储 AccessKey ID。',
    sort: 3,
  },
  {
    field: 'secret_key',
    key: 'storage.secret_key',
    type: 'string',
    defaultValue: '',
    name: 'AccessKey Secret',
    tip: '对象存储 AccessKey Secret。',
    sort: 4,
  },
  {
    field: 'endpoint',
    key: 'storage.endpoint',
    type: 'string',
    defaultValue: '',
    name: 'Endpoint',
    tip: '对象存储服务地址。',
    sort: 5,
  },
  {
    field: 'use_ssl',
    key: 'storage.use_ssl',
    type: 'int',
    defaultValue: 2,
    name: 'SSL',
    tip: '对象存储是否启用 SSL。',
    sort: 6,
  },
  {
    field: 'path',
    key: 'storage.path',
    type: 'string',
    defaultValue: '',
    name: '存储路径',
    tip: '对象存储路径前缀。',
    sort: 7,
  },
  {
    field: 'bucket',
    key: 'storage.bucket',
    type: 'string',
    defaultValue: '',
    name: '存储桶名称',
    tip: '对象存储 Bucket 名称。',
    sort: 8,
  },
  {
    field: 'domain',
    key: 'storage.domain',
    type: 'string',
    defaultValue: '',
    name: '访问域名',
    tip: '文件访问域名。',
    sort: 9,
  },
  {
    field: 'region',
    key: 'storage.region',
    type: 'string',
    defaultValue: '',
    name: '区域',
    tip: '对象存储区域，如 us-east-1。',
    sort: 10,
  },
  {
    field: 'upload_expire',
    key: 'storage.upload_expire',
    type: 'int',
    defaultValue: 3600,
    name: '上传过期时间',
    tip: '上传预签名 URL 过期时间（秒）。',
    sort: 11,
  },
  {
    field: 'download_expire',
    key: 'storage.download_expire',
    type: 'int',
    defaultValue: 3600,
    name: '下载过期时间',
    tip: '下载预签名 URL 过期时间（秒）。',
    sort: 12,
  },
  {
    field: 'is_custom',
    key: 'storage.is_custom',
    type: 'bool',
    defaultValue: false,
    name: '使用自定义配置',
    tip: '租户是否使用自定义存储配置，关闭则回退到全局默认。',
    sort: 13,
  },
];

const securityEntries: ConfigEntry[] = [
  {
    field: 'ip_blacklist',
    key: 'security.ip_blacklist',
    type: 'array',
    defaultValue: [],
    name: 'IP 黑名单',
    tip: '被封禁的 IP 地址列表，每行一个 IP 或 CIDR。',
    sort: 1,
  },
  {
    field: 'ip_whitelist',
    key: 'security.ip_whitelist',
    type: 'array',
    defaultValue: [],
    name: 'IP 白名单',
    tip: '免于安全检查的 IP 地址列表，每行一个 IP 或 CIDR。',
    sort: 2,
  },
  {
    field: 'max_login_attempts',
    key: 'security.max_login_attempts',
    type: 'int',
    defaultValue: 5,
    name: '最大登录尝试',
    tip: '连续登录失败超过此次数后锁定账户。',
    sort: 3,
  },
  {
    field: 'lockout_duration',
    key: 'security.lockout_duration',
    type: 'int',
    defaultValue: 30,
    name: '锁定时长',
    tip: '账户锁定持续时间（分钟）。',
    sort: 4,
  },
  {
    field: 'session_timeout',
    key: 'security.session_timeout',
    type: 'int',
    defaultValue: 120,
    name: '会话超时',
    tip: '会话空闲超时时间（分钟）。',
    sort: 5,
  },
  {
    field: 'password_min_length',
    key: 'security.password_min_length',
    type: 'int',
    defaultValue: 8,
    name: '密码最小长度',
    tip: '用户密码的最小字符数。',
    sort: 6,
  },
  {
    field: 'password_require_special',
    key: 'security.password_require_special',
    type: 'bool',
    defaultValue: false,
    name: '密码需含特殊字符',
    tip: '密码是否必须包含特殊字符。',
    sort: 7,
  },
  {
    field: 'password_history_count',
    key: 'security.password_history_count',
    type: 'int',
    defaultValue: 5,
    name: '密码历史数量',
    tip: '禁止用户复用的近期密码数量，0 表示关闭历史检查。',
    sort: 8,
  },
  {
    field: 'password_max_age_days',
    key: 'security.password_max_age_days',
    type: 'int',
    defaultValue: 90,
    name: '密码有效期',
    tip: '密码最长使用天数，0 表示关闭到期提醒。',
    sort: 9,
  },
  {
    field: 'password_reminder_days',
    key: 'security.password_reminder_days',
    type: 'int',
    defaultValue: 14,
    name: '到期提醒',
    tip: '密码到期前多少天开始提醒用户。',
    sort: 10,
  },
];

function normalizeConfigValue(item?: NormalizedConfigurationItem) {
  if (!item) return '';
  return item.config_value || item.default_value || '';
}

function parseArrayValue(value: string): string[] {
  if (!value) return [];
  try {
    const parsed = JSON.parse(value);
    if (Array.isArray(parsed)) {
      return parsed.map((item) => String(item));
    }
  } catch {
    return value
      .split(',')
      .map((item) => item.trim())
      .filter(Boolean);
  }
  return [];
}

function parseByType(type: ConfigValueType, value: string, fallback: unknown) {
  if (value === '') return fallback;

  switch (type) {
    case 'int': {
      const parsed = Number(value);
      return Number.isNaN(parsed) ? fallback : Math.trunc(parsed);
    }
    case 'bool': {
      const normalized = value.trim().toLowerCase();
      return normalized === 'true' || normalized === '1';
    }
    case 'array':
      return parseArrayValue(value);
    case 'json':
      try {
        return JSON.parse(value);
      } catch {
        return fallback;
      }
    default:
      return value;
  }
}

function serializeByType(type: ConfigValueType, value: unknown) {
  switch (type) {
    case 'int':
      return value == null ? '' : String(value);
    case 'bool':
      return String(Boolean(value));
    case 'array':
      return JSON.stringify(Array.isArray(value) ? value : []);
    case 'json':
      return JSON.stringify(value ?? {});
    default:
      return value == null ? '' : String(value);
  }
}

function indexItems(items: NormalizedConfigurationItem[]) {
  return new Map(items.map((item) => [item.key, item]));
}

function parseSimpleGroup<T>(
  items: NormalizedConfigurationItem[],
  entries: ConfigEntry[],
  schema: z.ZodType<T>
) {
  const indexed = indexItems(items);
  const values: Record<string, unknown> = {};
  for (const entry of entries) {
    const rawValue = normalizeConfigValue(indexed.get(entry.key));
    values[entry.field] = parseByType(entry.type, rawValue, entry.defaultValue);
  }
  return schema.parse(values);
}

function buildSimpleGroupBatch(
  group: ConfigGroup,
  values: Record<string, unknown>,
  entries: ConfigEntry[]
) {
  return entries.map(
    (entry): BatchUpdateItem => ({
      group,
      name: entry.name,
      type: entry.type,
      key: entry.key,
      config_value: serializeByType(entry.type, values[entry.field]),
      default_value: serializeByType(entry.type, entry.defaultValue),
      sort: entry.sort,
      tip: entry.tip,
      is_default: true,
      status: 1,
    })
  );
}

export function parseGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup,
  items: unknown
): GroupConfigMap[TGroup] {
  const parsed = ConfigurationListSchema.parse(items);
  const list = parsed.items;

  switch (group) {
    case CONFIG_GROUP_BASIC:
      return parseSimpleGroup(list, basicEntries, BasicConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_LOGIN:
      return parseSimpleGroup(list, loginEntries, LoginConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_STORAGE:
      return parseSimpleGroup(list, storageEntries, StorageConfigSchema) as GroupConfigMap[TGroup];
    case CONFIG_GROUP_SECURITY:
      return parseSimpleGroup(
        list,
        securityEntries,
        SecurityConfigSchema
      ) as GroupConfigMap[TGroup];
    default:
      throw new Error(`Unsupported config group: ${String(group)}`);
  }
}

export function buildGroupBatchUpdate<TGroup extends ConfigGroup>(
  group: TGroup,
  values: GroupConfigMap[TGroup]
) {
  switch (group) {
    case CONFIG_GROUP_BASIC:
      return { items: buildSimpleGroupBatch(group, BasicConfigSchema.parse(values), basicEntries) };
    case CONFIG_GROUP_LOGIN:
      return { items: buildSimpleGroupBatch(group, LoginConfigSchema.parse(values), loginEntries) };
    case CONFIG_GROUP_STORAGE:
      return {
        items: buildSimpleGroupBatch(group, StorageConfigSchema.parse(values), storageEntries),
      };
    case CONFIG_GROUP_SECURITY:
      return {
        items: buildSimpleGroupBatch(group, SecurityConfigSchema.parse(values), securityEntries),
      };
    default:
      throw new Error(`Unsupported config group: ${String(group)}`);
  }
}
