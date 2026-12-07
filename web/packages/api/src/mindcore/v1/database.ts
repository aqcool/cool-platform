import { mindcoreAlova } from '../../shared/alova';

export interface Database {
  id: string;
  tenant_id: string;
  name: string;
  type: string;
  host: string;
  port: number;
  username: string;
  password: string;
  database: string;
  status: DatabaseStatus;
  table_desc?: string;
  icon_uri?: string;
  field_list?: DatabaseField[];
  rw_mode?: number;
  runtime_access_disabled?: boolean;
  record_count?: number;
  creator_id?: string;
  version?: string;
  created_at: string;
  updated_at: string;
}

export type DatabaseFieldType = 1 | 2 | 3 | 4 | 5;

export interface DatabaseField {
  id?: string | number;
  name: string;
  desc?: string;
  type: DatabaseFieldType;
  must_required?: boolean;
  is_system_field?: boolean;
}

export interface DatabaseRecord {
  id?: string;
  values: Record<string, string>;
}

export interface DatabaseRecordSet {
  items: DatabaseRecord[];
  total: number;
  has_more?: boolean;
}

export interface DatabaseRuntimeValidationResult {
  success: boolean;
  message: string;
  operation: 'query' | 'insert' | 'update' | 'delete' | string;
  duration_ms: number;
  affected_count: number;
  items: DatabaseRecord[];
  audit_table?: string;
  audit_id?: string | number;
}

export interface DatabaseSet {
  items: Database[];
  total: number;
}

export type DatabaseStatus = number | string;

export const DATABASE_RUNTIME_STATUS = {
  ACTIVE: 1,
  DISABLED: 2,
  DELETED: 3,
} as const;

export function normalizeDatabaseStatus(status?: DatabaseStatus | null) {
  if (typeof status === 'string') {
    const numeric = Number(status);
    if (Number.isFinite(numeric)) return numeric;
    const normalized = status.toUpperCase();
    if (normalized.endsWith('ACTIVE') || normalized.endsWith('ENABLED')) return DATABASE_RUNTIME_STATUS.ACTIVE;
    if (normalized.endsWith('DISABLED')) return DATABASE_RUNTIME_STATUS.DISABLED;
    if (normalized.endsWith('DELETED')) return DATABASE_RUNTIME_STATUS.DELETED;
    return DATABASE_RUNTIME_STATUS.ACTIVE;
  }
  return Number(status ?? DATABASE_RUNTIME_STATUS.ACTIVE);
}

export interface CreateDatabaseRequest {
  name: string;
  type?: string;
  host?: string;
  port?: number;
  username?: string;
  password?: string;
  database?: string;
  table_desc?: string;
  icon_uri?: string;
  field_list?: DatabaseField[];
  rw_mode?: number;
  runtime_access_disabled?: boolean;
}

export interface UpdateDatabaseRequest {
  name?: string;
  type?: string;
  host?: string;
  port?: number;
  username?: string;
  password?: string;
  database?: string;
  status?: DatabaseStatus;
  table_desc?: string;
  icon_uri?: string;
  field_list?: DatabaseField[];
  rw_mode?: number;
  runtime_access_disabled?: boolean;
}

export interface ConnectionTestResult {
  success: boolean;
  message: string;
  version?: string;
  latency_ms?: number;
}

export function CreateDatabase(params: CreateDatabaseRequest) {
  return mindcoreAlova.Post<Database>('/mindcore/v1/database/create', params);
}

export function GetDatabase(id: string | number) {
  return mindcoreAlova.Get<Database>('/mindcore/v1/database/detail', { params: { id } });
}

export function UpdateDatabase(id: string | number, params: UpdateDatabaseRequest) {
  return mindcoreAlova.Post<Database>('/mindcore/v1/database/update', { id, ...params });
}

export function ListDatabases(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<DatabaseSet>('/mindcore/v1/database/list', { params });
}

export function DeleteDatabase(id: string | number) {
  return mindcoreAlova.Post<void>('/mindcore/v1/database/delete', { id });
}

export function TestDatabaseConnection(id: string | number) {
  return mindcoreAlova.Post<ConnectionTestResult>('/mindcore/v1/database/test-connection', { id });
}

export function TestDatabaseConfig(params: CreateDatabaseRequest) {
  return mindcoreAlova.Post<ConnectionTestResult>('/mindcore/v1/database/test-config', params);
}

export function isDatabaseRuntimeAccessDisabled(database?: Pick<Database, 'runtime_access_disabled' | 'status'> | null) {
  return !database || normalizeDatabaseStatus(database.status) !== DATABASE_RUNTIME_STATUS.ACTIVE || !!database.runtime_access_disabled;
}

export function isDatabaseRuntimeWritable(database?: Pick<Database, 'runtime_access_disabled' | 'status' | 'rw_mode'> | null) {
  return !isDatabaseRuntimeAccessDisabled(database) && Number(database?.rw_mode ?? 1) !== 2;
}

export function ListDatabaseRecords(databaseId: string | number, params?: {
  page?: number;
  page_size?: number;
}) {
  return mindcoreAlova.Get<DatabaseRecordSet>('/mindcore/v1/database/records', {
    params: { database_id: databaseId, ...params },
  });
}

export function UpdateDatabaseRecords(databaseId: string | number, params: {
  record_data_add?: DatabaseRecord[];
  record_data_alter?: DatabaseRecord[];
  record_data_delete?: DatabaseRecord[];
}) {
  return mindcoreAlova.Post<DatabaseRecordSet>('/mindcore/v1/database/update-records', {
    database_id: databaseId,
    ...params,
  });
}

export function ResetDatabaseRecords(databaseId: string | number) {
  return mindcoreAlova.Post<void>('/mindcore/v1/database/reset', {
    database_id: databaseId,
  });
}

export function RunDatabaseValidation(params: {
  database_id: string | number;
  operation?: string;
  filter?: string;
  limit?: number;
  record_id?: string;
  values_json?: string;
}) {
  return mindcoreAlova.Post<DatabaseRuntimeValidationResult>('/mindcore/v1/database/runtime-validate', params);
}
