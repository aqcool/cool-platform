import dingtalkIcon from '@/assets/social/dingtalk.png';
import githubIcon from '@/assets/social/github.png';
import feishuIcon from '@/assets/social/lark.png';
import qqIcon from '@/assets/social/qq.png';
import wechatIcon from '@/assets/social/wechat.png';
import wecomIcon from '@/assets/social/wecom.png';

function svgIcon(svg: string): string {
  return `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`;
}

const googleIcon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#4285F4" d="M23.49 12.27c0-.79-.07-1.55-.2-2.27H12v4.3h6.45a5.52 5.52 0 0 1-2.39 3.62v3h3.87c2.26-2.08 3.56-5.15 3.56-8.65Z"/><path fill="#34A853" d="M12 24c3.24 0 5.95-1.07 7.93-2.91l-3.87-3c-1.07.72-2.45 1.15-4.06 1.15-3.12 0-5.77-2.11-6.72-4.96H1.28v3.11A12 12 0 0 0 12 24Z"/><path fill="#FBBC05" d="M5.28 14.28A7.2 7.2 0 0 1 4.9 12c0-.79.14-1.56.38-2.28V6.61H1.28A12 12 0 0 0 0 12c0 1.94.46 3.77 1.28 5.39l4-3.11Z"/><path fill="#EA4335" d="M12 4.76c1.76 0 3.34.61 4.58 1.8l3.44-3.44C17.94 1.19 15.23 0 12 0A12 12 0 0 0 1.28 6.61l4 3.11c.95-2.85 3.6-4.96 6.72-4.96Z"/></svg>`
);

const giteeIcon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#C71D23" d="M12 0A12 12 0 1 0 24 12 12 12 0 0 0 12 0Zm5.78 13.34a1.1 1.1 0 0 1-1.1 1.1H9.76a.56.56 0 0 0-.56.56v1.68a.56.56 0 0 0 .56.56h4.98a1.1 1.1 0 0 1 1.1 1.1v.55a1.1 1.1 0 0 1-1.1 1.1H7.56a1.1 1.1 0 0 1-1.1-1.1V8.66A3.66 3.66 0 0 1 10.12 5h7.12a1.1 1.1 0 0 1 1.1 1.1v.55a1.1 1.1 0 0 1-1.1 1.1h-7.12a.92.92 0 0 0-.92.92v2.45a.56.56 0 0 0 .56.56h6.9a1.1 1.1 0 0 1 1.1 1.1Z"/></svg>`
);

const gitlabIcon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#E24329" d="m12 21.8-4.4-13.5h8.8L12 21.8Z"/><path fill="#FC6D26" d="M12 21.8 7.6 8.3H1.4L12 21.8ZM12 21.8l4.4-13.5h6.2L12 21.8Z"/><path fill="#FCA326" d="M1.4 8.3.1 12.4a.9.9 0 0 0 .3 1L12 21.8 1.4 8.3ZM22.6 8.3l1.3 4.1a.9.9 0 0 1-.3 1L12 21.8l10.6-13.5Z"/><path fill="#E24329" d="M1.4 8.3h6.2L4.9 1.9a.5.5 0 0 0-.9 0L1.4 8.3ZM22.6 8.3h-6.2l2.7-6.4a.5.5 0 0 1 .9 0l2.6 6.4Z"/></svg>`
);

const microsoftIcon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><path fill="#F25022" d="M1 1h10.5v10.5H1z"/><path fill="#7FBA00" d="M12.5 1H23v10.5H12.5z"/><path fill="#00A4EF" d="M1 12.5h10.5V23H1z"/><path fill="#FFB900" d="M12.5 12.5H23V23H12.5z"/></svg>`
);

const oauth2Icon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none"><rect x="2" y="2" width="20" height="20" rx="6" fill="#3B82F6" fill-opacity="0.14"/><path d="M10.2 13.8a3.2 3.2 0 0 1 0-4.5l2.1-2.1a3.2 3.2 0 1 1 4.5 4.5l-.9.9" stroke="#2563EB" stroke-width="1.9" stroke-linecap="round"/><path d="M13.8 10.2a3.2 3.2 0 0 1 0 4.5l-2.1 2.1a3.2 3.2 0 0 1-4.5-4.5l.9-.9" stroke="#2563EB" stroke-width="1.9" stroke-linecap="round"/></svg>`
);

const oidcIcon = svgIcon(
  `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none"><rect x="2" y="2" width="20" height="20" rx="6" fill="#10B981" fill-opacity="0.14"/><path d="M12 4.8 18.2 8v5.1c0 3.2-2.6 5.5-6.2 6.6-3.6-1.1-6.2-3.4-6.2-6.6V8L12 4.8Z" fill="#059669" fill-opacity="0.18" stroke="#059669" stroke-width="1.75" stroke-linejoin="round"/><circle cx="12" cy="11.8" r="2" fill="#059669"/></svg>`
);

export type ProviderCategory = 'social' | 'enterprise';

export interface ProviderTypeMeta {
  value: string;
  name: string;
  category: ProviderCategory;
  icon: string;
  description: string;
  featured?: boolean;
}

export interface ProviderStructuredExtra {
  login_mode: string;
  agent_id: string;
  auth_url: string;
  token_url: string;
  userinfo_url: string;
  scope: string;
  base_url: string;
  tenant: string;
}

export type WeChatLoginModeKey =
  | 'pc_qr'
  | 'pc_miniprogram_qr'
  | 'mp_follow'
  | 'mobile_app'
  | 'app_launch_miniprogram'
  | 'mp_oauth'
  | 'miniprogram';

export interface ProviderLoginModeMeta {
  value: string;
  name: string;
  scene: string;
  supported: boolean;
  defaultName: string;
  defaultDisplayName: string;
  description: string;
}

export type WeChatLoginModeMeta = ProviderLoginModeMeta;

export const WECHAT_LOGIN_MODES: ProviderLoginModeMeta[] = [
  {
    value: 'pc_qr',
    name: 'PC 微信扫码',
    scene: 'Web 端',
    supported: true,
    defaultName: 'wechat_pc',
    defaultDisplayName: 'PC 微信扫码',
    description: '微信开放平台网站应用，PC 浏览器扫码授权登录。',
  },
  {
    value: 'pc_miniprogram_qr',
    name: 'PC 小程序扫码',
    scene: 'Web 端',
    supported: false,
    defaultName: 'wechat_pc_mini',
    defaultDisplayName: 'PC 小程序扫码',
    description: 'PC 端生成微信小程序码，微信扫码快捷登录。',
  },
  {
    value: 'mp_follow',
    name: '微信公众号关注',
    scene: 'Web 端',
    supported: false,
    defaultName: 'wechat_mp_follow',
    defaultDisplayName: '微信公众号关注',
    description: '微信扫码关注公众号后自动完成登录。',
  },
  {
    value: 'mobile_app',
    name: '微信移动端',
    scene: '移动 APP',
    supported: false,
    defaultName: 'wechat_mobile',
    defaultDisplayName: '微信移动端',
    description: '移动应用集成微信 SDK 拉起客户端授权登录。',
  },
  {
    value: 'app_launch_miniprogram',
    name: 'APP 拉起小程序',
    scene: '移动 APP',
    supported: false,
    defaultName: 'wechat_app_mini',
    defaultDisplayName: 'APP 拉起小程序',
    description: '移动应用拉起微信小程序完成身份认证。',
  },
  {
    value: 'mp_oauth',
    name: '微信网页授权',
    scene: '微信浏览器',
    supported: true,
    defaultName: 'wechat_mp',
    defaultDisplayName: '微信网页授权',
    description: '微信内 H5 页面通过公众号 OAuth 2.0 授权登录。',
  },
  {
    value: 'miniprogram',
    name: '微信小程序',
    scene: '小程序',
    supported: true,
    defaultName: 'wechat_miniprogram',
    defaultDisplayName: '微信小程序',
    description: '微信小程序通过 wx.login 凭证换取用户身份。',
  },
];

export const QQ_LOGIN_MODES: ProviderLoginModeMeta[] = [
  {
    value: 'web',
    name: '腾讯 QQ',
    scene: 'Web 端',
    supported: true,
    defaultName: 'qq_web',
    defaultDisplayName: '腾讯 QQ',
    description: 'QQ 互联网站应用，浏览器跳转 QQ 授权登录。',
  },
  {
    value: 'mobile_app',
    name: '腾讯 QQ 移动端',
    scene: '移动 APP',
    supported: false,
    defaultName: 'qq_mobile',
    defaultDisplayName: '腾讯 QQ 移动端',
    description: '移动应用集成 QQ 互联 SDK 拉起 QQ 客户端授权登录。',
  },
];

export const GITHUB_LOGIN_MODES: ProviderLoginModeMeta[] = [
  {
    value: 'web',
    name: 'GitHub',
    scene: 'Web 端',
    supported: true,
    defaultName: 'github',
    defaultDisplayName: 'GitHub',
    description: 'GitHub OAuth App 网页端授权登录。',
  },
  {
    value: 'mobile_app',
    name: 'GitHub 移动端',
    scene: '移动 APP',
    supported: false,
    defaultName: 'github_mobile',
    defaultDisplayName: 'GitHub 移动端',
    description: '移动应用集成 GitHub 授权拉起登录。',
  },
];

export const WECOM_LOGIN_MODES: ProviderLoginModeMeta[] = [
  {
    value: 'self_built',
    name: '企业微信自建应用扫码',
    scene: 'Web 端/企微浏览器',
    supported: true,
    defaultName: 'wecom',
    defaultDisplayName: '企业微信',
    description: '企业内部自建应用，支持 PC 扫码与企业微信内置浏览器授权登录。',
  },
  {
    value: 'self_built_agency',
    name: '企业微信自建应用扫码（代开发模式）',
    scene: 'Web 端',
    supported: false,
    defaultName: 'wecom_agency',
    defaultDisplayName: '企业微信（代开发）',
    description: '通过服务商代开发自建应用在 Web 端完成扫码登录。',
  },
  {
    value: 'service_provider_qr',
    name: '企业微信服务商应用扫码',
    scene: 'Web 端',
    supported: false,
    defaultName: 'wecom_isv',
    defaultDisplayName: '企业微信服务商',
    description: '企业微信第三方服务商应用，支持多企业扫码授权登录。',
  },
  {
    value: 'mobile_app',
    name: '企业微信移动端',
    scene: '移动 APP',
    supported: false,
    defaultName: 'wecom_mobile',
    defaultDisplayName: '企业微信移动端',
    description: '移动应用集成企业微信 SDK 拉起客户端授权登录。',
  },
  {
    value: 'mobile_app_agency',
    name: '企业微信移动端（代开发模式）',
    scene: '移动 APP',
    supported: false,
    defaultName: 'wecom_mobile_agency',
    defaultDisplayName: '企业微信移动端（代开发）',
    description: '移动应用通过代开发自建应用拉起企业微信客户端登录。',
  },
];

export const DINGTALK_LOGIN_MODES: ProviderLoginModeMeta[] = [
  {
    value: 'h5_app',
    name: '钉钉 H5 微应用（企业内部开发）',
    scene: 'Web 端',
    supported: true,
    defaultName: 'dingtalk',
    defaultDisplayName: '钉钉',
    description: '钉钉企业内部 H5 微应用，支持 Web 端扫码或账号授权登录。',
  },
  {
    value: 'mobile_app',
    name: '钉钉移动端',
    scene: '移动 APP',
    supported: false,
    defaultName: 'dingtalk_mobile',
    defaultDisplayName: '钉钉移动端',
    description: '移动应用集成钉钉 SDK 拉起钉钉客户端授权登录。',
  },
];

const PROVIDER_LOGIN_MODES_MAP = new Map<string, ProviderLoginModeMeta[]>([
  ['wechat', WECHAT_LOGIN_MODES],
  ['qq', QQ_LOGIN_MODES],
  ['github', GITHUB_LOGIN_MODES],
  ['wecom', WECOM_LOGIN_MODES],
  ['dingtalk', DINGTALK_LOGIN_MODES],
]);

export function getProviderLoginModes(providerType: string): ProviderLoginModeMeta[] {
  return PROVIDER_LOGIN_MODES_MAP.get(providerType) ?? [];
}

export function getProviderLoginModeMeta(
  providerType: string,
  mode?: string
): ProviderLoginModeMeta | null {
  const modes = getProviderLoginModes(providerType);
  if (modes.length === 0) return null;
  const key = mode?.trim();
  if (!key) return modes[0];
  return modes.find((item) => item.value === key) ?? modes[0];
}

export function getWeChatLoginModeMeta(mode?: string): ProviderLoginModeMeta {
  return getProviderLoginModeMeta('wechat', mode) ?? WECHAT_LOGIN_MODES[0];
}

export const categoryLabels: Record<ProviderCategory, string> = {
  social: '社交认证源',
  enterprise: '企业认证源',
};

export const categorySelectTitles: Record<ProviderCategory, string> = {
  social: '选择社交认证源',
  enterprise: '选择企业认证源',
};

export const providerTypes: ProviderTypeMeta[] = [
  {
    value: 'wechat',
    name: '微信',
    category: 'social',
    icon: wechatIcon,
    description: '通过微信扫码登录平台，支持账号绑定与免密快捷认证。',
    featured: true,
  },
  {
    value: 'qq',
    name: '腾讯 QQ',
    category: 'social',
    icon: qqIcon,
    description: '通过 QQ 账号快捷授权登录平台，适合面向外部用户的便捷接入。',
    featured: true,
  },
  {
    value: 'github',
    name: 'GitHub',
    category: 'social',
    icon: githubIcon,
    description: '面向开发者的高频身份源，支持使用 GitHub 账号快速授权登录。',
    featured: true,
  },
  {
    value: 'google',
    name: 'Google',
    category: 'social',
    icon: googleIcon,
    description: '通过 Google OAuth 2.0 登录，适合全球化用户与 Workspace 账号接入。',
  },
  {
    value: 'gitee',
    name: 'Gitee 码云',
    category: 'social',
    icon: giteeIcon,
    description: '通过 Gitee 账号快捷认证，适用于国内研发协作与开源社区接入。',
  },
  {
    value: 'gitlab',
    name: 'GitLab',
    category: 'social',
    icon: gitlabIcon,
    description: '支持 GitLab.com 与私有化部署实例的 OAuth 2.0 授权登录。',
  },
  {
    value: 'oauth2',
    name: '自定义 OAuth 2.0',
    category: 'social',
    icon: oauth2Icon,
    description: '接入任意遵循标准 OAuth 2.0 授权码模式的第三方身份服务。',
  },
  {
    value: 'wecom',
    name: '企业微信',
    category: 'enterprise',
    icon: wecomIcon,
    description: '通过企业微信扫码或工作台免登认证，适合企业内部协同接入。',
    featured: true,
  },
  {
    value: 'feishu',
    name: '飞书',
    category: 'enterprise',
    icon: feishuIcon,
    description: '通过飞书企业账号快捷登录，支持组织成员统一身份认证。',
    featured: true,
  },
  {
    value: 'dingtalk',
    name: '钉钉',
    category: 'enterprise',
    icon: dingtalkIcon,
    description: '通过钉钉扫码或客户端授权登录，适合企业团队统一接入。',
    featured: true,
  },
  {
    value: 'microsoft',
    name: 'Microsoft Entra ID',
    category: 'enterprise',
    icon: microsoftIcon,
    description: '接入微软企业目录或 Microsoft 账号，支持指定 Tenant 或通用登录。',
  },
  {
    value: 'oidc',
    name: '自定义 OIDC',
    category: 'enterprise',
    icon: oidcIcon,
    description: '接入遵循 OpenID Connect 标准协议的自建或第三方企业身份提供商。',
  },
];

export const providerTypeByValue = new Map(providerTypes.map((type) => [type.value, type]));

const CUSTOM_ENDPOINT_TYPES = new Set(['oauth2', 'oidc']);

const MANAGED_EXTRA_KEYS = [
  'login_mode',
  'agent_id',
  'auth_url',
  'token_url',
  'userinfo_url',
  'scope',
  'base_url',
  'tenant',
] as const;

export function resolveProviderCategory(raw: unknown): ProviderCategory {
  return raw === 'enterprise' ? 'enterprise' : 'social';
}

export function getCategoryProviderTypes(category: ProviderCategory): ProviderTypeMeta[] {
  return providerTypes.filter((type) => type.category === category);
}

export function getFeaturedCategoryProviderTypes(category: ProviderCategory): ProviderTypeMeta[] {
  const categoryList = getCategoryProviderTypes(category);
  const featuredList = categoryList.filter((item) => item.featured);
  return featuredList.length > 0 ? featuredList : categoryList;
}

export function isCustomEndpointProvider(providerType: string): boolean {
  return CUSTOM_ENDPOINT_TYPES.has(providerType);
}

export function isValidHttpUrl(raw: string): boolean {
  const trimmed = raw.trim();
  if (!trimmed) return false;
  try {
    const parsed = new URL(trimmed);
    return (parsed.protocol === 'http:' || parsed.protocol === 'https:') && Boolean(parsed.host);
  } catch {
    return false;
  }
}

export function createEmptyStructuredExtra(): ProviderStructuredExtra {
  return {
    login_mode: '',
    agent_id: '',
    auth_url: '',
    token_url: '',
    userinfo_url: '',
    scope: '',
    base_url: '',
    tenant: '',
  };
}

export function parseProviderExtraConfig(raw: string): ProviderStructuredExtra {
  const result = createEmptyStructuredExtra();
  const trimmed = raw.trim();
  if (!trimmed) return result;
  try {
    const parsed = JSON.parse(trimmed) as Record<string, unknown>;
    for (const key of MANAGED_EXTRA_KEYS) {
      const val = parsed[key];
      if (typeof val === 'string') {
        result[key] = val;
      }
    }
  } catch {
    // 非法 JSON 保留给表单提交通道报错
  }
  return result;
}

export function buildProviderExtraConfig(
  providerType: string,
  rawExtraConfig: string,
  structured: ProviderStructuredExtra
): string {
  const raw = rawExtraConfig.trim();
  const extraMap: Record<string, string> = raw ? (JSON.parse(raw) as Record<string, string>) : {};

  for (const key of MANAGED_EXTRA_KEYS) {
    delete extraMap[key];
  }

  const loginModes = getProviderLoginModes(providerType);
  if (loginModes.length > 0) {
    const mode = structured.login_mode.trim() || loginModes[0].value;
    extraMap.login_mode = mode;
    if (providerType === 'wechat' && mode === 'mp_oauth' && structured.scope.trim()) {
      extraMap.scope = structured.scope.trim();
    }
  }
  if (providerType === 'wecom' && structured.agent_id.trim()) {
    extraMap.agent_id = structured.agent_id.trim();
  }
  if (providerType === 'gitlab' && structured.base_url.trim()) {
    extraMap.base_url = structured.base_url.trim();
  }
  if (providerType === 'microsoft' && structured.tenant.trim()) {
    extraMap.tenant = structured.tenant.trim();
  }
  if (isCustomEndpointProvider(providerType)) {
    if (structured.auth_url.trim()) extraMap.auth_url = structured.auth_url.trim();
    if (structured.token_url.trim()) extraMap.token_url = structured.token_url.trim();
    if (structured.userinfo_url.trim()) extraMap.userinfo_url = structured.userinfo_url.trim();
    if (structured.scope.trim()) extraMap.scope = structured.scope.trim();
  }

  return Object.keys(extraMap).length > 0 ? JSON.stringify(extraMap) : '';
}
