export interface AppAccessPolicy {
  mode: 'allow_all' | 'restricted';
  role_ids: string[];
  group_ids: string[];
  user_ids: string[];
}

function parseJsonObject(raw?: string): Record<string, unknown> | null {
  const trimmed = raw?.trim();
  if (!trimmed) return null;
  try {
    const parsed: unknown = JSON.parse(trimmed);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return parsed as Record<string, unknown>;
    }
  } catch {
    return null;
  }
  return null;
}

function toStringArray(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return Array.from(new Set(value.map((item) => String(item).trim()).filter(Boolean)));
}

export function createDefaultAppAccessPolicy(): AppAccessPolicy {
  return {
    mode: 'allow_all',
    role_ids: [],
    group_ids: [],
    user_ids: [],
  };
}

export function parseAppAccessPolicy(raw?: string): AppAccessPolicy {
  const defaults = createDefaultAppAccessPolicy();
  const obj = parseJsonObject(raw);
  if (!obj) return defaults;

  return {
    mode: obj.mode === 'restricted' ? 'restricted' : 'allow_all',
    role_ids: toStringArray(obj.role_ids),
    group_ids: toStringArray(obj.group_ids),
    user_ids: toStringArray(obj.user_ids),
  };
}
