import { mindcoreAlova } from '@/api/shared/alova';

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
  status: number;
  table_desc?: string;
  icon_uri?: string;
  field_list?: DatabaseField[];
  rw_mode?: number;
  prompt_disabled?: boolean;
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

export interface DatabaseSet {
  items: Database[];
  total: number;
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
  prompt_disabled?: boolean;
}

export interface UpdateDatabaseRequest {
  name?: string;
  type?: string;
  host?: string;
  port?: number;
  username?: string;
  password?: string;
  database?: string;
  status?: number;
  table_desc?: string;
  icon_uri?: string;
  field_list?: DatabaseField[];
  rw_mode?: number;
  prompt_disabled?: boolean;
}

export interface ConnectionTestResult {
  success: boolean;
  message: string;
  version?: string;
  latency_ms?: number;
}

export function CreateDatabase(params: CreateDatabaseRequest) {
  return mindcoreAlova.Post<Database>('/v1/database/create', params);
}

export function GetDatabase(id: string | number) {
  return mindcoreAlova.Get<Database>('/v1/database/detail', { params: { id } });
}

export function UpdateDatabase(id: string | number, params: UpdateDatabaseRequest) {
  return mindcoreAlova.Post<Database>('/v1/database/update', { id, ...params });
}

export function ListDatabases(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<DatabaseSet>('/v1/database/list', { params });
}

export function DeleteDatabase(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/database/delete', { id });
}

export function TestDatabaseConnection(id: string | number) {
  return mindcoreAlova.Post<ConnectionTestResult>('/v1/database/test', { id });
}

export function TestDatabaseConfig(params: CreateDatabaseRequest) {
  return mindcoreAlova.Post<ConnectionTestResult>('/v1/database/test-config', params);
}

export function ListDatabaseRecords(databaseId: string | number, params?: {
  page?: number;
  page_size?: number;
  table_type?: 'draft' | 'online';
}) {
  const tableType = params?.table_type === 'online' ? 1 : 0;
  return mindcoreAlova.Get<DatabaseRecordSet>('/v1/database/records', {
    params: { database_id: databaseId, table_type: tableType, ...params },
  });
}

export function UpdateDatabaseRecords(databaseId: string | number, params: {
  record_data_add?: DatabaseRecord[];
  record_data_alter?: DatabaseRecord[];
  record_data_delete?: DatabaseRecord[];
  table_type?: 'draft' | 'online';
}) {
  const tableType = params.table_type === 'online' ? 1 : 0;
  return mindcoreAlova.Post<DatabaseRecordSet>('/v1/database/update-records', {
    database_id: databaseId,
    table_type: tableType,
    ...params,
  });
}

/**
 * 清空数据表记录
 * @param databaseId 数据表 ID
 * @param tableType 表类型：draft=测试数据，online=线上数据
 */
export function ResetDatabaseRecords(databaseId: string | number, tableType: 'draft' | 'online' = 'draft') {
  return mindcoreAlova.Post<void>('/v1/database/reset', {
    database_id: databaseId,
    table_type: tableType,
  });
}
