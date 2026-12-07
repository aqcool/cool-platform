import {
  CAPABILITY_CATEGORY,
  INTEGRATION_STATUS,
  isCapabilityRuntimeEnabled,
  isIntegrationRuntimeEnabled,
  type Integration,
  type IntegrationCapability,
} from "@cool/api/mindcore/v1/integration";

export interface RuntimeModelOption {
  id: string;
  value: string;
  label: string;
  displayName: string;
  provider: string;
  providerKey: string;
  modelName: string;
  contextWindow?: number;
  maxOutputTokens?: number;
  toolCalling?: boolean;
  thinkingMode?: boolean;
  imageSupport?: boolean;
  videoSupport?: boolean;
  inputModalities?: string[];
  type: string;
  available: boolean;
  unavailableReason?: string;
}

export interface RuntimeModelReference {
  integration_id: string | number;
  capability_id: string | number;
  model: string;
}

export function runtimeModelReference(integration: Integration, capability: IntegrationCapability) {
  return JSON.stringify({
    integration_id: integration.id,
    capability_id: capability.id,
    model: capability.external_id,
  });
}

export function parseRuntimeModelReference(value?: string): RuntimeModelReference | undefined {
  const normalized = value?.trim() || "";
  if (!normalized.startsWith("{")) return undefined;
  try {
    const parsed = JSON.parse(normalized) as Partial<RuntimeModelReference>;
    if (
      !parsed ||
      typeof parsed !== "object" ||
      Array.isArray(parsed) ||
      Object.keys(parsed).toSorted().join(",") !== "capability_id,integration_id,model"
    ) {
      return undefined;
    }
    const integrationId = String(parsed.integration_id ?? "");
    const capabilityId = String(parsed.capability_id ?? "");
    if (
      (typeof parsed.integration_id !== "string" && typeof parsed.integration_id !== "number") ||
      (typeof parsed.capability_id !== "string" && typeof parsed.capability_id !== "number") ||
      !/^[1-9]\d*$/.test(integrationId) ||
      !/^[1-9]\d*$/.test(capabilityId) ||
      typeof parsed.model !== "string" ||
      !parsed.model.trim()
    ) {
      return undefined;
    }
    return {
      integration_id: parsed.integration_id,
      capability_id: parsed.capability_id,
      model: parsed.model.trim(),
    };
  } catch {
    return undefined;
  }
}

export function integrationToRuntimeModelOptions(
  integrations: Integration[] = [],
  options: { type?: string; includeUnavailable?: boolean } = {}
) {
  const models: RuntimeModelOption[] = [];

  for (const integration of integrations) {
    if (integration.status !== INTEGRATION_STATUS.ACTIVE) continue;
    const available = isIntegrationRuntimeEnabled(integration);
    if (!available && !options.includeUnavailable) continue;
    const provider = integration.name || integration.provider_key || "模型集成";
    for (const capability of integration.capabilities || []) {
      if (
        capability.category !== CAPABILITY_CATEGORY.MODEL ||
        !isCapabilityRuntimeEnabled(capability)
      )
        continue;
      if (options.type && capability.capability_type !== options.type) continue;
      if (!capability.external_id) continue;

      const features = new Set(capability.features || []);
      const displayName = capability.name || capability.external_id;
      models.push({
        id: `${integration.id}/${capability.id}`,
        value: runtimeModelReference(integration, capability),
        label: `${provider} / ${displayName}`,
        displayName,
        provider,
        providerKey: integration.provider_key,
        modelName: capability.external_id,
        contextWindow: capability.context_window,
        maxOutputTokens: capability.max_output_tokens,
        toolCalling: features.has("tool_calling") || features.has("tools"),
        thinkingMode: features.has("thinking") || features.has("reasoning"),
        imageSupport: features.has("vision") || capability.input_modalities?.includes("image"),
        videoSupport: features.has("video") || capability.input_modalities?.includes("video"),
        inputModalities: [...(capability.input_modalities || [])],
        type: capability.capability_type,
        available,
        ...(!available ? { unavailableReason: "集成连接异常" } : {}),
      });
    }
  }

  return models;
}

export function matchesRuntimeModelOption(option: RuntimeModelOption, value?: string) {
  const reference = parseRuntimeModelReference(value);
  if (!reference) return false;
  return (
    String(reference.integration_id) === String(option.id.split("/")[0]) &&
    String(reference.capability_id) === String(option.id.split("/")[1]) &&
    reference.model === option.modelName
  );
}
