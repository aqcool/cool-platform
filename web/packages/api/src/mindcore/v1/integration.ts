import { mindcoreAlova } from "../../shared/alova";

export type IntegrationStatus =
  | "INTEGRATION_STATUS_DRAFT"
  | "INTEGRATION_STATUS_ACTIVE"
  | "INTEGRATION_STATUS_DISABLED"
  | "INTEGRATION_STATUS_ERROR";

export type IntegrationHealth =
  | "INTEGRATION_HEALTH_UNKNOWN"
  | "INTEGRATION_HEALTH_HEALTHY"
  | "INTEGRATION_HEALTH_UNHEALTHY";

export type CapabilityCategory =
  | "CAPABILITY_CATEGORY_MODEL"
  | "CAPABILITY_CATEGORY_PROCESSOR"
  | "CAPABILITY_CATEGORY_GENERATION";

export type CapabilityStatus =
  | "CAPABILITY_STATUS_ACTIVE"
  | "CAPABILITY_STATUS_DISABLED"
  | "CAPABILITY_STATUS_ERROR";

export type CapabilityExecutionMode =
  | "CAPABILITY_EXECUTION_MODE_SYNC"
  | "CAPABILITY_EXECUTION_MODE_ASYNC"
  | "CAPABILITY_EXECUTION_MODE_STREAMING";

export type CapabilityBillingMetric =
  | "CAPABILITY_BILLING_METRIC_REQUEST"
  | "CAPABILITY_BILLING_METRIC_INPUT_TOKENS"
  | "CAPABILITY_BILLING_METRIC_OUTPUT_TOKENS"
  | "CAPABILITY_BILLING_METRIC_IMAGE"
  | "CAPABILITY_BILLING_METRIC_VIDEO"
  | "CAPABILITY_BILLING_METRIC_AUDIO_DURATION_MS"
  | "CAPABILITY_BILLING_METRIC_CHARACTER"
  | "CAPABILITY_BILLING_METRIC_DOCUMENT_PAGE";

export interface CapabilityBillingRate {
  metric: CapabilityBillingMetric;
  unit_quantity: number;
  price?: number;
  currency: string;
}

export type IntegrationServiceType =
  | "INTEGRATION_SERVICE_TYPE_CHAT"
  | "INTEGRATION_SERVICE_TYPE_EMBEDDING"
  | "INTEGRATION_SERVICE_TYPE_RERANK"
  | "INTEGRATION_SERVICE_TYPE_IMAGE_GENERATION"
  | "INTEGRATION_SERVICE_TYPE_VIDEO_GENERATION"
  | "INTEGRATION_SERVICE_TYPE_ASR"
  | "INTEGRATION_SERVICE_TYPE_TTS"
  | "INTEGRATION_SERVICE_TYPE_OCR"
  | "INTEGRATION_SERVICE_TYPE_DOCUMENT_PARSE"
  | "INTEGRATION_SERVICE_TYPE_WEB_SEARCH"
  | "INTEGRATION_SERVICE_TYPE_MUSIC_GENERATION"
  | "INTEGRATION_SERVICE_TYPE_REALTIME_VOICE"
  | "INTEGRATION_SERVICE_TYPE_AUDIO_EVENT";

export interface IntegrationServiceDescriptor {
  type: IntegrationServiceType;
  category: CapabilityCategory;
  discoverable: boolean;
}

export interface IntegrationTemplate {
  key: string;
  name: string;
  description: string;
  icon: string;
  provider_key: string;
  definition_version: number;
  capability_categories: CapabilityCategory[];
  services: IntegrationServiceDescriptor[];
  config_schema: FormSchema;
  credential_schema: FormSchema;
  default_endpoint: string;
}

export interface FormSchema {
  fields?: FormSchemaField[];
}

export interface FormSchemaField {
  name: string;
  label?: string;
  type: "text" | "password" | "number" | "url" | "select" | string;
  required?: boolean;
  secret?: boolean;
  placeholder?: string;
  suffix?: string;
  default?: unknown;
  options?: Array<{ label: string; value: string }>;
  validation?: {
    pattern?: string;
    message?: string;
    minimum?: number;
    maximum?: number;
  };
}

export interface CredentialInput {
  name?: string;
  data: Record<string, unknown>;
}

export interface CredentialSummary {
  id: string;
  name: string;
  credential_type: string;
  display_hint: string;
  status: string;
  last_validated_at?: string;
}

export interface IntegrationCapability {
  id: string;
  integration_id: string;
  category: CapabilityCategory;
  capability_type: string;
  adapter_key: string;
  external_id: string;
  name: string;
  description: string;
  execution_mode: CapabilityExecutionMode;
  status: CapabilityStatus;
  is_default: boolean;
  priority: number;
  context_window?: number;
  max_output_tokens?: number;
  dimensions?: number;
  features: string[];
  input_modalities: string[];
  output_modalities: string[];
  supported_formats: string[];
  billing_rates: CapabilityBillingRate[];
  metadata_available: boolean;
  created_at: string;
  updated_at: string;
}

export interface IntegrationCapabilityInput {
  category: CapabilityCategory;
  capability_type: string;
  external_id: string;
  name: string;
  description?: string;
  execution_mode?: CapabilityExecutionMode;
  is_default?: boolean;
  priority?: number;
  context_window?: number;
  max_output_tokens?: number;
  dimensions?: number;
  features?: string[];
  input_modalities?: string[];
  output_modalities?: string[];
  supported_formats?: string[];
  billing_rates?: CapabilityBillingRate[];
  metadata_available?: boolean;
}

export type DiscoveredCapability = Pick<
  IntegrationCapability,
  | "category"
  | "capability_type"
  | "external_id"
  | "name"
  | "description"
  | "execution_mode"
  | "features"
  | "input_modalities"
  | "output_modalities"
  | "context_window"
  | "max_output_tokens"
> & {
  billing_rates: CapabilityBillingRate[];
  metadata_available: boolean;
};

export interface IntegrationSummary {
  id: string;
  template_key: string;
  provider_key: string;
  name: string;
  description: string;
  endpoint: string;
  region: string;
  status: IntegrationStatus;
  health: IntegrationHealth;
  capability_categories: CapabilityCategory[];
  capability_count: number;
  last_test_at?: string;
  created_at: string;
  updated_at: string;
}

export interface Integration extends IntegrationSummary {
  tenant_id: string;
  creator_id: string;
  definition_version: number;
  config: Record<string, unknown>;
  last_error_code: string;
  last_error_message: string;
  credential?: CredentialSummary;
  capabilities: IntegrationCapability[];
}

export interface UsageMetrics {
  request_count: string | number;
  success_count: string | number;
  failure_count: string | number;
  input_tokens: string | number;
  output_tokens: string | number;
  cached_tokens: string | number;
  reasoning_tokens: string | number;
  total_tokens: string | number;
  image_count: string | number;
  video_count: string | number;
  audio_duration_ms: string | number;
  character_count: string | number;
  document_page_count: string | number;
  total_duration_ms: string | number;
  average_duration_ms: string | number;
  total_cost_micros: string | number;
  currency: string;
}

export interface CapabilityUsageSummary {
  capability_id: string;
  capability_name: string;
  capability_type: string;
  category: CapabilityCategory;
  metrics: UsageMetrics;
}

export interface UsageSummary {
  total: UsageMetrics;
  capabilities: CapabilityUsageSummary[];
}

export interface TestIntegrationResponse {
  success: boolean;
  message: string;
  error_code: string;
  latency_ms: number;
}

export const INTEGRATION_STATUS = {
  DRAFT: "INTEGRATION_STATUS_DRAFT",
  ACTIVE: "INTEGRATION_STATUS_ACTIVE",
  DISABLED: "INTEGRATION_STATUS_DISABLED",
  ERROR: "INTEGRATION_STATUS_ERROR",
} as const satisfies Record<string, IntegrationStatus>;

export const INTEGRATION_HEALTH = {
  UNKNOWN: "INTEGRATION_HEALTH_UNKNOWN",
  HEALTHY: "INTEGRATION_HEALTH_HEALTHY",
  UNHEALTHY: "INTEGRATION_HEALTH_UNHEALTHY",
} as const satisfies Record<string, IntegrationHealth>;

export const CAPABILITY_CATEGORY = {
  MODEL: "CAPABILITY_CATEGORY_MODEL",
  PROCESSOR: "CAPABILITY_CATEGORY_PROCESSOR",
  GENERATION: "CAPABILITY_CATEGORY_GENERATION",
} as const satisfies Record<string, CapabilityCategory>;

export const CAPABILITY_STATUS = {
  ACTIVE: "CAPABILITY_STATUS_ACTIVE",
  DISABLED: "CAPABILITY_STATUS_DISABLED",
  ERROR: "CAPABILITY_STATUS_ERROR",
} as const satisfies Record<string, CapabilityStatus>;

export function ListIntegrationTemplates(params?: {
  keyword?: string;
  category?: CapabilityCategory;
  service_types?: IntegrationServiceType[];
}) {
  return mindcoreAlova.Get<{ items: IntegrationTemplate[] }>(
    "/mindcore/v1/integration/template/list",
    { params }
  );
}

export function GetIntegration(id: string) {
  return mindcoreAlova.Get<Integration>("/mindcore/v1/integration/detail", { params: { id } });
}

export function ListIntegrations(params?: {
  page?: number;
  page_size?: number;
  status?: IntegrationStatus;
  health?: IntegrationHealth;
  category?: CapabilityCategory;
  keyword?: string;
}) {
  return mindcoreAlova.Get<{ items: IntegrationSummary[]; total: number }>(
    "/mindcore/v1/integration/list",
    { params }
  );
}

export function CreateIntegration(params: {
  template_key: string;
  name: string;
  description?: string;
  endpoint?: string;
  region?: string;
  config?: Record<string, unknown>;
  credential?: CredentialInput;
  capabilities?: IntegrationCapabilityInput[];
  validate_connection?: boolean;
}) {
  return mindcoreAlova.Post<Integration>("/mindcore/v1/integration/create", params);
}

export function UpdateIntegration(
  id: string,
  params: {
    name?: string;
    description?: string;
    endpoint?: string;
    region?: string;
    config?: Record<string, unknown>;
    credential?: CredentialInput;
  }
) {
  return mindcoreAlova.Post<Integration>("/mindcore/v1/integration/update", { id, ...params });
}

export function DeleteIntegration(id: string) {
  return mindcoreAlova.Post<void>("/mindcore/v1/integration/delete", { id });
}

export function EnableIntegration(id: string) {
  return mindcoreAlova.Post<Integration>("/mindcore/v1/integration/enable", { id });
}

export function DisableIntegration(id: string) {
  return mindcoreAlova.Post<Integration>("/mindcore/v1/integration/disable", { id });
}

export function TestIntegration(id: string) {
  return mindcoreAlova.Post<TestIntegrationResponse>("/mindcore/v1/integration/test", {
    integration_id: id,
  });
}

export function TestIntegrationInput(input: {
  template_key: string;
  endpoint?: string;
  region?: string;
  config?: Record<string, unknown>;
  credential?: CredentialInput;
}) {
  return mindcoreAlova.Post<TestIntegrationResponse>("/mindcore/v1/integration/test", { input });
}

export function ListIntegrationCapabilities(
  integration_id: string,
  params?: {
    category?: CapabilityCategory;
    status?: CapabilityStatus;
    keyword?: string;
  }
) {
  return mindcoreAlova.Get<{ items: IntegrationCapability[]; total: number }>(
    "/mindcore/v1/integration/capability/list",
    {
      params: { integration_id, ...params },
    }
  );
}

export function CreateIntegrationCapability(params: {
  integration_id: string;
  category: CapabilityCategory;
  capability_type: string;
  external_id: string;
  name: string;
  description?: string;
  execution_mode?: CapabilityExecutionMode;
  is_default?: boolean;
  priority?: number;
  context_window?: number;
  max_output_tokens?: number;
  dimensions?: number;
  features?: string[];
  input_modalities?: string[];
  output_modalities?: string[];
  supported_formats?: string[];
  billing_rates?: CapabilityBillingRate[];
  metadata_available?: boolean;
}) {
  return mindcoreAlova.Post<IntegrationCapability>(
    "/mindcore/v1/integration/capability/create",
    params
  );
}

export function UpdateIntegrationCapability(
  id: string,
  params: Partial<
    Omit<
      IntegrationCapability,
      "id" | "integration_id" | "category" | "status" | "created_at" | "updated_at"
    >
  >
) {
  return mindcoreAlova.Post<IntegrationCapability>("/mindcore/v1/integration/capability/update", {
    id,
    ...params,
  });
}

export function DeleteIntegrationCapability(id: string) {
  return mindcoreAlova.Post<void>("/mindcore/v1/integration/capability/delete", { id });
}

export function EnableIntegrationCapability(id: string) {
  return mindcoreAlova.Post<IntegrationCapability>("/mindcore/v1/integration/capability/enable", {
    id,
  });
}

export function DisableIntegrationCapability(id: string) {
  return mindcoreAlova.Post<IntegrationCapability>("/mindcore/v1/integration/capability/disable", {
    id,
  });
}

export function DiscoverIntegrationCapabilities(integration_id: string) {
  return mindcoreAlova.Post<{ items: DiscoveredCapability[] }>(
    "/mindcore/v1/integration/capability/discover",
    { integration_id }
  );
}

export function DiscoverIntegrationCapabilitiesInput(input: {
  template_key: string;
  endpoint?: string;
  region?: string;
  config?: Record<string, unknown>;
  credential?: CredentialInput;
}) {
  return mindcoreAlova.Post<{ items: DiscoveredCapability[] }>(
    "/mindcore/v1/integration/capability/discover",
    { input }
  );
}

export function GetIntegrationUsageSummary(params: {
  integration_id: string;
  capability_id?: string;
  start_at: string;
  end_at: string;
  timezone?: string;
}) {
  return mindcoreAlova.Get<UsageSummary>("/mindcore/v1/integration/usage/summary", { params });
}

export function GetIntegrationUsageTrend(params: {
  integration_id: string;
  capability_id?: string;
  start_at: string;
  end_at: string;
  granularity?: "USAGE_GRANULARITY_HOUR" | "USAGE_GRANULARITY_DAY";
  timezone?: string;
}) {
  return mindcoreAlova.Get<{ items: Array<{ bucket_start: string; metrics: UsageMetrics }> }>(
    "/mindcore/v1/integration/usage/trend",
    { params }
  );
}

export function isIntegrationRuntimeEnabled(
  integration?: Pick<IntegrationSummary, "status" | "health"> | null
) {
  return (
    integration?.status === INTEGRATION_STATUS.ACTIVE &&
    integration.health === INTEGRATION_HEALTH.HEALTHY
  );
}

export function isCapabilityRuntimeEnabled(
  capability?: Pick<IntegrationCapability, "status"> | null
) {
  return capability?.status === CAPABILITY_STATUS.ACTIVE;
}
