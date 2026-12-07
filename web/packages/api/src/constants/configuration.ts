export const CONFIG_GROUP_BASIC = 'basic' as const;
export const CONFIG_GROUP_LOGIN = 'login' as const;
export const CONFIG_GROUP_STORAGE = 'storage' as const;
export const CONFIG_GROUP_SECURITY = 'security' as const;
export const CONFIG_GROUP_EMAIL = 'email' as const;
export const CONFIG_GROUP_SMS = 'sms' as const;

export const CONFIG_GROUPS = [
  CONFIG_GROUP_BASIC,
  CONFIG_GROUP_LOGIN,
  CONFIG_GROUP_STORAGE,
  CONFIG_GROUP_SECURITY,
  CONFIG_GROUP_EMAIL,
  CONFIG_GROUP_SMS,
] as const;

export type ConfigGroup = (typeof CONFIG_GROUPS)[number];
