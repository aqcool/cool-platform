import {
  getConfigurationByGroup,
  getPublicLoginConfig as getPublicLoginConfigMethod,
  saveGroupConfig as saveGroupConfigMethod,
  type GroupConfigMap,
} from '@cool/api/polaris/v1/configuration';
import { LoginConfigSchema, parseGroupConfig } from '@cool/api/polaris/v1/configuration-schema';
import type { ConfigGroup } from '@cool/api/constants/configuration';

export async function fetchGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup
): Promise<GroupConfigMap[TGroup]> {
  const response = await getConfigurationByGroup(group);
  return parseGroupConfig(group, response);
}

export async function getPublicLoginConfig() {
  const response = await getPublicLoginConfigMethod();
  const raw = (response && typeof response === 'object' ? response : {}) as Record<string, unknown>;
  // proto3 JSON 会省略 false 布尔值、0 整数与空数组，且开启 UseProtoNames 后返回 snake_case（如 project_name）
  return LoginConfigSchema.parse({
    ...raw,
    projectName: raw.projectName ?? raw.project_name,
    captcha_type: raw.captcha_type ?? 0,
    i18n_switch: Boolean(raw.i18n_switch),
    dark_mode_enable: Boolean(raw.dark_mode_enable),
    social_login_enable: Boolean(raw.social_login_enable),
    passkey_enable: Boolean(raw.passkey_enable),
    sso_enable: Boolean(raw.sso_enable),
    signup_require_password: Boolean(raw.signup_require_password),
    signup_verify_required: Boolean(raw.signup_verify_required),
    auto_detect_language: Boolean(raw.auto_detect_language),
    forgot_password_methods: Array.isArray(raw.forgot_password_methods)
      ? raw.forgot_password_methods
      : [],
  });
}

export function saveGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup,
  values: GroupConfigMap[TGroup]
) {
  return saveGroupConfigMethod(group, values);
}
