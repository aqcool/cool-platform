import {
  getConfigurationByGroup,
  getPublicLoginConfig as getPublicLoginConfigMethod,
  saveGroupConfig as saveGroupConfigMethod,
  type GroupConfigMap,
} from '@/api/core/v1/configuration';
import { LoginConfigSchema, parseGroupConfig } from '@/api/core/v1/configuration-schema';
import type { ConfigGroup } from '@/constants/configuration';

export async function fetchGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup
): Promise<GroupConfigMap[TGroup]> {
  const response = await getConfigurationByGroup(group);
  return parseGroupConfig(group, response);
}

export async function getPublicLoginConfig() {
  const response = await getPublicLoginConfigMethod();
  return LoginConfigSchema.parse(response);
}

export function saveGroupConfig<TGroup extends ConfigGroup>(
  group: TGroup,
  values: GroupConfigMap[TGroup]
) {
  return saveGroupConfigMethod(group, values);
}
