import { z } from 'zod';

import {
  CONFIG_GROUP_BASIC,
  CONFIG_GROUP_LOGIN,
  CONFIG_GROUP_PREVIEW,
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

const StringRecordSchema = z.record(z.string(), z.string());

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
  .transform((item): NormalizedConfigurationItem => ({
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
  }));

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
  captcha_type: IntegerLikeSchema.default(1),
  avatar: z.string().default(''),
  role_id: z.union([IntegerLikeSchema, z.null()]).default(null),
  dept_id: z.union([IntegerLikeSchema, z.null()]).default(null),
  post_ids: z.array(IntegerLikeSchema).default([]),
  protocol: z.string().default(''),
  policy: z.string().default(''),
  sso_enable: IntegerLikeSchema.default(2),
  sso_method: z.string().default(''),
  redirect_url: z.string().default(''),
  sso_jwt_secret: z.string().default(''),
  i18n_switch: BooleanLikeSchema.default(false),
  default_language: z.string().default('zh-CN'),
  projectName: z.string().default('Cool Platform'),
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
});

export const PreviewConfigSchema = z.object({
  onlyoffice_endpoint: z.string().default(''),
  onlyoffice_jwt_secret: z.string().default(''),
  preview_prefix: z.string().default(''),
});

export type BasicConfig = z.infer<typeof BasicConfigSchema>;
export type LoginConfig = z.infer<typeof LoginConfigSchema>;
export type StorageConfig = z.infer<typeof StorageConfigSchema>;
export type PreviewConfig = z.infer<typeof PreviewConfigSchema>;

type GroupConfigMap = {
  [CONFIG_GROUP_BASIC]: BasicConfig;
  [CONFIG_GROUP_LOGIN]: LoginConfig;
  [CONFIG_GROUP_STORAGE]: StorageConfig;
  [CONFIG_GROUP_PREVIEW]: PreviewConfig;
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
  { field: 'register_enable', key: 'login.register_enable', type: 'int', defaultValue: 1, name: '注册开关', tip: '控制用户是否可以自助注册。', sort: 1 },
  { field: 'captcha_enable', key: 'login.captcha_enable', type: 'int', defaultValue: 1, name: '登录验证码', tip: '登录流程是否启用验证码校验。', sort: 2 },
  { field: 'captcha_type', key: 'login.captcha_type', type: 'int', defaultValue: 1, name: '验证码方式', tip: '选择字符验证码或算数验证码。', sort: 3 },
  { field: 'avatar', key: 'login.avatar', type: 'string', defaultValue: '', name: '默认注册头像', tip: '新注册用户默认使用的头像。', sort: 4 },
  { field: 'role_id', key: 'login.role_id', type: 'int', defaultValue: null, name: '默认注册角色', tip: '新用户会自动绑定到选定角色。', sort: 5 },
  { field: 'dept_id', key: 'login.dept_id', type: 'int', defaultValue: null, name: '默认注册部门', tip: '新用户默认归属的部门节点。', sort: 6 },
  { field: 'post_ids', key: 'login.post_ids', type: 'array', defaultValue: [], name: '默认注册岗位', tip: '可选，为新用户预置一个或多个岗位。', sort: 7 },
  { field: 'protocol', key: 'login.protocol', type: 'string', defaultValue: '', name: '用户协议', tip: '注册流程中展示的用户协议。', sort: 8 },
  { field: 'policy', key: 'login.policy', type: 'string', defaultValue: '', name: '隐私政策', tip: '注册流程中展示的隐私政策。', sort: 9 },
  { field: 'sso_enable', key: 'login.sso_enable', type: 'int', defaultValue: 2, name: 'SSO 开关', tip: '决定是否启用单点登录能力。', sort: 10 },
  { field: 'sso_method', key: 'login.sso_method', type: 'string', defaultValue: '', name: 'SSO 方法', tip: 'SSO 集成方法。', sort: 11 },
  { field: 'redirect_url', key: 'login.redirect_url', type: 'string', defaultValue: '', name: 'SSO 重定向 URL', tip: 'SSO 重定向地址。', sort: 12 },
  { field: 'sso_jwt_secret', key: 'login.sso_jwt_secret', type: 'string', defaultValue: '', name: 'SSO JWT 密钥', tip: 'SSO JWT 验证密钥。', sort: 13 },
  { field: 'i18n_switch', key: 'login.i18n_switch', type: 'bool', defaultValue: false, name: '国际化开关', tip: '是否显示语言切换入口。', sort: 14 },
  { field: 'default_language', key: 'login.default_language', type: 'string', defaultValue: 'zh-CN', name: '默认语言', tip: '默认界面语言。', sort: 15 },
  { field: 'projectName', key: 'login.project_name', type: 'string', defaultValue: 'Cool Platform', name: '项目名称', tip: '登录页和导航中显示的项目名。', sort: 16 },
];

const storageEntries: ConfigEntry[] = [
  { field: 'max_size', key: 'storage.max_size', type: 'int', defaultValue: 10, name: '文件大小限制', tip: '上传文件允许的最大体积，单位 MB。', sort: 1 },
  { field: 'file_type', key: 'storage.file_type', type: 'string', defaultValue: '', name: '文件类型限制', tip: '允许上传的文件类型。', sort: 2 },
  { field: 'access_key', key: 'storage.access_key', type: 'string', defaultValue: '', name: 'AccessKey ID', tip: '对象存储 AccessKey ID。', sort: 3 },
  { field: 'secret_key', key: 'storage.secret_key', type: 'string', defaultValue: '', name: 'AccessKey Secret', tip: '对象存储 AccessKey Secret。', sort: 4 },
  { field: 'endpoint', key: 'storage.endpoint', type: 'string', defaultValue: '', name: 'Endpoint', tip: '对象存储服务地址。', sort: 5 },
  { field: 'use_ssl', key: 'storage.use_ssl', type: 'int', defaultValue: 2, name: 'SSL', tip: '对象存储是否启用 SSL。', sort: 6 },
  { field: 'path', key: 'storage.path', type: 'string', defaultValue: '', name: '存储路径', tip: '对象存储路径前缀。', sort: 7 },
  { field: 'bucket', key: 'storage.bucket', type: 'string', defaultValue: '', name: '存储桶名称', tip: '对象存储 Bucket 名称。', sort: 8 },
  { field: 'domain', key: 'storage.domain', type: 'string', defaultValue: '', name: '访问域名', tip: '文件访问域名。', sort: 9 },
];

const previewEntries: ConfigEntry[] = [
  { field: 'onlyoffice_endpoint', key: 'preview.onlyoffice_endpoint', type: 'string', defaultValue: '', name: 'OnlyOffice 预览服务地址', tip: 'OnlyOffice Document Server 的访问地址。', sort: 1 },
  { field: 'onlyoffice_jwt_secret', key: 'preview.onlyoffice_jwt_secret', type: 'string', defaultValue: '', name: 'OnlyOffice JWT 密钥', tip: 'OnlyOffice JWT 验证密钥。', sort: 2 },
  { field: 'preview_prefix', key: 'preview.preview_prefix', type: 'string', defaultValue: '', name: '预览文件路径前缀', tip: '用于预览的文件访问路径前缀。', sort: 3 },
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
      return String(value ?? 0);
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
  return entries.map((entry): BatchUpdateItem => ({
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
  }));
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
    case CONFIG_GROUP_PREVIEW:
      return parseSimpleGroup(list, previewEntries, PreviewConfigSchema) as GroupConfigMap[TGroup];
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
    case CONFIG_GROUP_PREVIEW:
      return {
        items: buildSimpleGroupBatch(group, PreviewConfigSchema.parse(values), previewEntries),
      };
    default:
      throw new Error(`Unsupported config group: ${String(group)}`);
  }
}
