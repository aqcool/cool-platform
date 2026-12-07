export function createWorkflowPortIdentity(prefix: string, existing: string[] = []): string {
  const used = new Set(existing.map(String).filter(Boolean));
  const randomUUID = globalThis.crypto?.randomUUID?.();
  if (randomUUID) return `${prefix}-${randomUUID}`;
  let index = 1;
  while (used.has(`${prefix}-${index}`)) index += 1;
  return `${prefix}-${index}`;
}

export function normalizeWorkflowPortIdentities(
  prefix: string,
  count: number,
  value: unknown,
): string[] {
  const candidates = Array.isArray(value) ? value.map(String) : [];
  const used = new Set<string>();
  const result: string[] = [];
  for (let index = 0; index < count; index += 1) {
    const candidate = candidates[index]?.trim();
    if (candidate && !used.has(candidate)) {
      used.add(candidate);
      result.push(candidate);
      continue;
    }
    let suffix = index + 1;
    while (used.has(`${prefix}-${suffix}`)) suffix += 1;
    const generated = `${prefix}-${suffix}`;
    used.add(generated);
    result.push(generated);
  }
  return result;
}
