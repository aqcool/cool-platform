/**
 * 数据库字段常量定义
 * 对标 coze-studio database-v2-base/src/constants/database-field.tsx
 */

import type { DatabaseField, DatabaseFieldType } from '@/api/mindcore/v1/database';

/**
 * 字段类型选项
 */
export const FIELD_TYPE_OPTIONS: Array<{ value: DatabaseFieldType; label: string }> = [
  { value: 1, label: '文本' },
  { value: 2, label: '整数' },
  { value: 3, label: '日期' },
  { value: 4, label: '小数' },
  { value: 5, label: '布尔' },
];

/**
 * 读写模式配置
 */
export const RW_MODE_OPTIONS_CONFIG: Record<number, { tips: string; label: string }> = {
  1: { tips: '仅当前用户可读写，适合个人数据管理', label: '单用户读写' },
  2: { tips: '所有用户只读，适合共享数据展示', label: '只读' },
  3: { tips: '所有用户可读写，适合团队协作场景', label: '多人读写' },
};

/**
 * 读写模式选项
 */
export const RW_MODE_OPTIONS = [
  { value: 1, label: '单用户读写' },
  { value: 2, label: '只读' },
  { value: 3, label: '多人读写' },
];

/**
 * 平台来源选项 (connector)
 */
export const CONNECTOR_OPTIONS = [
  { value: 'wechat', label: '微信' },
  { value: 'feishu', label: '飞书' },
  { value: 'dingtalk', label: '钉钉' },
  { value: 'web', label: 'Web' },
];

/**
 * 系统内置字段：ID
 */
export const ID_FIELD: DatabaseField = {
  id: 'sys_id',
  name: 'id',
  desc: '数据 ID',
  type: 2,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段：平台来源
 */
export const PLATFORM_FIELD: DatabaseField = {
  id: 'sys_platform',
  name: 'sys_platform',
  desc: '平台来源',
  type: 1,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段：用户 ID
 */
export const USER_ID_FIELD: DatabaseField = {
  id: 'sys_uuid',
  name: 'uuid',
  desc: '用户 ID',
  type: 1,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段：创建时间
 */
export const CREATE_TIME_FIELD: DatabaseField = {
  id: 'sys_create_time',
  name: 'bstudio_create_time',
  desc: '创建时间',
  type: 3,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段列表
 * 多人读写模式下自动添加这些字段
 */
export const SYSTEM_FIELDS: DatabaseField[] = [
  ID_FIELD,
  PLATFORM_FIELD,
  USER_ID_FIELD,
  CREATE_TIME_FIELD,
];

/**
 * 模板信息：读书笔记
 */
export const TEMPLATE_BOOK_NOTES = {
  name: 'book_notes',
  desc: '读书笔记模板，记录书籍信息和个人笔记',
  field_list: [
    { name: 'name', desc: '书名', type: 1, must_required: true, is_system_field: false },
    { name: 'section', desc: '章节', type: 2, must_required: false, is_system_field: false },
    { name: 'note', desc: '笔记', type: 1, must_required: false, is_system_field: false },
  ] as DatabaseField[],
};

/**
 * 模板信息：客户档案
 */
export const TEMPLATE_CUSTOMER_PROFILE = {
  name: 'customer_profile',
  desc: '客户档案模板，管理客户基本信息',
  field_list: [
    { name: 'customer_name', desc: '客户姓名', type: 1, must_required: true, is_system_field: false },
    { name: 'phone', desc: '联系电话', type: 1, must_required: false, is_system_field: false },
    { name: 'email', desc: '邮箱', type: 1, must_required: false, is_system_field: false },
    { name: 'company', desc: '公司', type: 1, must_required: false, is_system_field: false },
    { name: 'notes', desc: '备注', type: 1, must_required: false, is_system_field: false },
  ] as DatabaseField[],
};

/**
 * 模板信息：任务清单
 */
export const TEMPLATE_TASK_LIST = {
  name: 'task_list',
  desc: '任务清单模板，跟踪任务进度',
  field_list: [
    { name: 'task_name', desc: '任务名称', type: 1, must_required: true, is_system_field: false },
    { name: 'status', desc: '状态', type: 1, must_required: false, is_system_field: false },
    { name: 'priority', desc: '优先级', type: 2, must_required: false, is_system_field: false },
    { name: 'due_date', desc: '截止日期', type: 3, must_required: false, is_system_field: false },
    { name: 'assignee', desc: '负责人', type: 1, must_required: false, is_system_field: false },
  ] as DatabaseField[],
};

/**
 * 所有可用模板
 */
export const TEMPLATE_LIST = [
  TEMPLATE_BOOK_NOTES,
  TEMPLATE_CUSTOMER_PROFILE,
  TEMPLATE_TASK_LIST,
];

/**
 * 获取字段类型标签
 */
export function getFieldTypeLabel(type: DatabaseFieldType): string {
  return FIELD_TYPE_OPTIONS.find(opt => opt.value === type)?.label ?? '文本';
}

/**
 * 获取读写模式标签
 */
export function getRwModeLabel(mode: number): string {
  return RW_MODE_OPTIONS_CONFIG[mode]?.label ?? '多人读写';
}

/**
 * 获取读写模式提示
 */
export function getRwModeTips(mode: number): string {
  return RW_MODE_OPTIONS_CONFIG[mode]?.tips ?? '';
}

/**
 * 检查是否为多人读写模式
 */
export function isMultiUserMode(rw_mode: number): boolean {
  return rw_mode === 3;
}

/**
 * 根据读写模式获取字段列表
 * 多人读写模式下自动添加系统字段
 */
export function getFieldListByMode(fieldList: DatabaseField[], rw_mode: number): DatabaseField[] {
  if (isMultiUserMode(rw_mode)) {
    // 检查是否已包含系统字段
    const hasSystemFields = fieldList.some(f => f.is_system_field);
    if (hasSystemFields) {
      return fieldList;
    }
    return [...SYSTEM_FIELDS, ...fieldList];
  }
  // 非多人模式，过滤掉系统字段
  return fieldList.filter(f => !f.is_system_field);
}
