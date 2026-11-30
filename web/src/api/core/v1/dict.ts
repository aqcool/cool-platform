/**
 * Dict API - 字典管理（合并 dict-type 和 dict-data）
 */
import { coreAlova } from '@/api/shared/alova';
import type { ApiId, ApiIdInput, PageRequest } from '@/api/shared/types';

// ============== DictType 类型定义 ==============

export interface DictType {
  id: ApiId;
  pid: ApiId;
  name: string;
  type: string;
  sort: number;
  remark: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface DictTypeSet {
  items: DictType[];
  total?: number;
}

// ============== DictData 类型定义 ==============

export interface DictData {
  id: ApiId;
  label: string;
  value: string;
  value_type: string;
  type: string;
  is_default: number;
  sort: number;
  remark: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface DictDataSet {
  items: DictData[];
  total?: number;
}

// ============== DictType API ==============

/**
 * 字典类型列表
 * GET /v1/dict/type/list
 */
export function listDictTypes(params?: PageRequest) {
  return coreAlova.Get<DictTypeSet>('/v1/dict/type/list', { params });
}

/**
 * 获取字典类型详情
 * GET /v1/dict/type/detail
 */
export function getDictType(id: ApiIdInput) {
  return coreAlova.Get<DictType>('/v1/dict/type/detail', { params: { id } });
}

/**
 * 按类型码获取字典类型
 * GET /v1/dict/type/by-type
 */
export function getDictTypeByType(type: string) {
  return coreAlova.Get<DictType>('/v1/dict/type/by-type', { params: { type } });
}

/**
 * 创建字典类型
 * POST /v1/dict/type/create
 */
export function createDictType(dictType: Partial<DictType>) {
  return coreAlova.Post<DictType>('/v1/dict/type/create', {
    pid: dictType.pid,
    name: dictType.name,
    type: dictType.type,
    sort: dictType.sort,
    remark: dictType.remark,
    status: dictType.status,
  });
}

/**
 * 更新字典类型
 * POST /v1/dict/type/update
 */
export function updateDictType(id: ApiIdInput, dictType: Partial<DictType>) {
  return coreAlova.Post<DictType>('/v1/dict/type/update', {
    id,
    pid: dictType.pid,
    name: dictType.name,
    type: dictType.type,
    sort: dictType.sort,
    remark: dictType.remark,
    status: dictType.status,
  });
}

/**
 * 删除字典类型
 * POST /v1/dict/type/delete
 */
export function deleteDictType(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/dict/type/delete', { id });
}

// ============== DictData API ==============

/**
 * 字典数据列表
 * GET /v1/dict/data/list
 */
export function listDictData(params?: PageRequest) {
  return coreAlova.Get<DictDataSet>('/v1/dict/data/list', { params });
}

/**
 * 获取字典数据详情
 * GET /v1/dict/data/detail
 */
export function getDictData(id: ApiIdInput) {
  return coreAlova.Get<DictData>('/v1/dict/data/detail', { params: { id } });
}

/**
 * 按类型获取字典数据列表
 * GET /v1/dict/data/by-type
 */
export function listDictDataByType(type: string, pageSize?: number) {
  return coreAlova.Get<DictDataSet>('/v1/dict/data/by-type', {
    params: { type, page_size: pageSize || 100 },
  });
}

/**
 * 创建字典数据
 * POST /v1/dict/data/create
 */
export function createDictData(dictData: Partial<DictData>) {
  return coreAlova.Post<DictData>('/v1/dict/data/create', {
    label: dictData.label,
    value: dictData.value,
    value_type: dictData.value_type,
    type: dictData.type,
    is_default: dictData.is_default,
    sort: dictData.sort,
    remark: dictData.remark,
    status: dictData.status,
  });
}

/**
 * 更新字典数据
 * POST /v1/dict/data/update
 */
export function updateDictData(id: ApiIdInput, dictData: Partial<DictData>) {
  return coreAlova.Post<DictData>('/v1/dict/data/update', {
    id,
    label: dictData.label,
    value: dictData.value,
    value_type: dictData.value_type,
    type: dictData.type,
    is_default: dictData.is_default,
    sort: dictData.sort,
    remark: dictData.remark,
    status: dictData.status,
  });
}

/**
 * 删除字典数据
 * POST /v1/dict/data/delete
 */
export function deleteDictData(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/dict/data/delete', { id });
}
