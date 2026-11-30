import { cloneDeep } from 'lodash-es';
import type { ApiIdInput } from '@/api/shared/types';

export class PermissionState {
  public id: ApiIdInput = 0;
  public name = '';
  public code = '';
  public group_id: ApiIdInput = 0;
  /** 1: view, 2: create, 3: edit, 4: delete, 5: other */
  public type = 1;
  public resource = '';
  public action = '';
  public path = '';
  public method = '';
  public description = '';
  public sort = 0;
  /** 0: disabled, 1: enabled */
  public status = 1;
  public created_at = '';
  public updated_at = '';

  constructor(state?: Partial<PermissionState>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newPermissionState(state: PermissionState | Record<string, any> | null): PermissionState {
  if (state !== null) {
    if (state instanceof PermissionState) {
      return cloneDeep(state);
    }
    return new PermissionState(state);
  }
  return new PermissionState();
}

export class PermissionGroupState {
  public id: ApiIdInput = 0;
  public name = '';
  public code = '';
  public description = '';
  public sort = 0;
  /** 0: disabled, 1: enabled */
  public status = 1;
  public created_at = '';
  public updated_at = '';

  constructor(state?: Partial<PermissionGroupState>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newPermissionGroupState(state: PermissionGroupState | Record<string, any> | null): PermissionGroupState {
  if (state !== null) {
    if (state instanceof PermissionGroupState) {
      return cloneDeep(state);
    }
    return new PermissionGroupState(state);
  }
  return new PermissionGroupState();
}

/** 权限类型选项 */
export const permissionTypeOptions = [
  { value: 1, label: '查看' },
  { value: 2, label: '新增' },
  { value: 3, label: '编辑' },
  { value: 4, label: '删除' },
  { value: 5, label: '其他' },
];

/** HTTP 方法选项 */
export const httpMethodOptions = [
  { value: 'GET', label: 'GET' },
  { value: 'POST', label: 'POST' },
  { value: 'PUT', label: 'PUT' },
  { value: 'DELETE', label: 'DELETE' },
  { value: 'PATCH', label: 'PATCH' },
];
