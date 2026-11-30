import { storageAlova } from '@/api/shared/alova';

export interface TenantStorageConfig {
  id: number;
  tenant_id: number;
  endpoint: string;
  access_key: string;
  secret_key: string;
  bucket: string;
  region: string;
  use_ssl: boolean;
  upload_expire: number;
  download_expire: number;
  is_custom: boolean;
  created_at?: string;
  updated_at?: string;
}

export function getTenantStorageConfig(tenantId: number) {
  return storageAlova.Get<TenantStorageConfig>('/v1/tenant-storage-config/detail', {
    params: { tenant_id: tenantId },
  });
}

export function updateTenantStorageConfig(config: Partial<TenantStorageConfig>) {
  return storageAlova.Post<TenantStorageConfig>('/v1/tenant-storage-config/update', {
    tenant_id: config.tenant_id,
    endpoint: config.endpoint,
    access_key: config.access_key,
    secret_key: config.secret_key,
    bucket: config.bucket,
    region: config.region,
    use_ssl: config.use_ssl,
    upload_expire: config.upload_expire,
    download_expire: config.download_expire,
    is_custom: config.is_custom,
  });
}

export function deleteTenantStorageConfig(tenantId: number) {
  return storageAlova.Post<void>('/v1/tenant-storage-config/delete', { tenant_id: tenantId });
}
