import { cloneDeep } from 'lodash-es';
import type { DictData as ApiDictData } from '@/api/core/v1/dict';
import type { ApiIdInput } from '@/api/shared/types';

// 字典类型状态
export class DictType {
  public id: ApiIdInput = 0;
  public pid: ApiIdInput = 0;
  public name = '';
  public type = '';
  public sort = 0;
  public status = 1;
  public key = '';
  public label = '';
  public children?: DictType[];

  constructor(state?: Partial<DictType>) {
    if (state) {
      Object.assign(this, state);
    }
  }
}

export function newDictType(state: DictType | Record<string, any> | null): DictType {
  if (state !== null) {
    if (state instanceof DictType) {
      return cloneDeep(state);
    }
    return new DictType(state);
  }
  return new DictType();
}

// 字典数据状态（使用 API 类型）
export type DictData = ApiDictData;

export function newDictData(state: Partial<DictData> | null): DictData {
  const base: DictData = {
    id: '0',
    label: '',
    value: '',
    value_type: 'string',
    type: '',
    is_default: 0,
    sort: 0,
    remark: '',
    status: 1,
    created_at: '',
    updated_at: '',
  };
  if (!state) return base;
  return { ...base, ...state, value_type: state.value_type || 'string' };
}
