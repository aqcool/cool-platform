import { mindcoreAlova } from '@/api/shared/alova';

export interface Integration {
  id: number;
  tenant_id: number;
  category: string;
  integration_type: string;
  provider_type: string;
  provider_key: string;
  name: string;
  description: string;
  config: string;
  secret: string;
  status: number;
  last_test_status: number;
  last_test_message: string;
  last_test_at: string;
  last_error_code: string;
  metadata: string;
  items?: IntegrationItem[];
  created_at: string;
  updated_at: string;
}

export interface IntegrationItem {
  id: number;
  tenant_id: number;
  integration_id: number;
  item_key: string;
  name: string;
  description: string;
  status: number;
  is_default: boolean;
  priority: number;
  data: string;
  created_at: string;
  updated_at: string;
}

export interface IntegrationCatalogItem {
  integration_type: string;
  integration_name: string;
  integration_description: string;
  category: string;
  provider_type: string;
  provider_key: string;
  configurable: boolean;
  config_schema: string;
  secret_schema: string;
  item_schema: string;
  provider_name: string;
  provider_description: string;
}

export interface IntegrationSet {
  items: Integration[];
  total: number;
}

export interface IntegrationCatalogSet {
  items: IntegrationCatalogItem[];
}

export interface TestConnectionResponse {
  success: boolean;
  message: string;
  error_code: string;
  latency_ms: number;
}

export interface ModelConfig {
  name: string;
  max_tokens: number;
  thinking_mode: boolean;
  image_support: boolean;
  tool_calling: boolean;
}

export function ListIntegrationCatalog(params?: { category?: string }) {
  return mindcoreAlova.Get<IntegrationCatalogSet>('/v1/integration/catalog', { params });
}

export function GetIntegration(id: string | number) {
  return mindcoreAlova.Get<Integration>('/v1/integration/detail', { params: { id } });
}

export function CreateIntegration(params: {
  integration_type: string;
  name: string;
  description?: string;
  provider_type: string;
  provider_key?: string;
  config?: string;
  secret?: string;
  metadata?: string;
  items?: Array<{
    item_key: string;
    name: string;
    description?: string;
    status?: number;
    is_default?: boolean;
    priority?: number;
    data?: string;
  }>;
}) {
  return mindcoreAlova.Post<Integration>('/v1/integration/create', params);
}

export function UpdateIntegration(
  id: string | number,
  params: {
    name?: string;
    description?: string;
    config?: string;
    secret?: string;
    status?: number;
    provider_key?: string;
    metadata?: string;
  }
) {
  return mindcoreAlova.Post<Integration>('/v1/integration/update', { id, ...params });
}

export function ListIntegrations(params?: {
  page?: number;
  page_size?: number;
  category?: string;
  integration_type?: string;
  provider_type?: string;
  status?: number;
  keyword?: string;
}) {
  return mindcoreAlova.Get<IntegrationSet>('/v1/integration/list', { params });
}

export const ListModels = ListIntegrations;

export function DeleteIntegration(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/integration/delete', { id });
}

export function TestIntegrationConnection(id: string | number) {
  return mindcoreAlova.Post<TestConnectionResponse>('/v1/integration/test', { id });
}

export function ListIntegrationItems(integration_id: string | number) {
  return mindcoreAlova.Get<{ items: IntegrationItem[]; total: number }>('/v1/integration/item/list', { params: { integration_id } });
}

export function CreateIntegrationItem(params: {
  integration_id: string | number;
  item_key: string;
  name: string;
  description?: string;
  status?: number;
  is_default?: boolean;
  priority?: number;
  data?: string;
}) {
  return mindcoreAlova.Post<IntegrationItem>('/v1/integration/item/create', params);
}

export function UpdateIntegrationItem(
  id: string | number,
  params: {
    item_key?: string;
    name?: string;
    description?: string;
    status?: number;
    is_default?: boolean;
    priority?: number;
    data?: string;
  }
) {
  return mindcoreAlova.Post<IntegrationItem>('/v1/integration/item/update', { id, ...params });
}

export function DeleteIntegrationItem(id: string | number) {
  return mindcoreAlova.Post<IntegrationItem>('/v1/integration/item/delete', { id });
}

export function SetDefaultIntegrationItem(id: string | number) {
  return mindcoreAlova.Post<IntegrationItem>('/v1/integration/item/set-default', { id });
}
