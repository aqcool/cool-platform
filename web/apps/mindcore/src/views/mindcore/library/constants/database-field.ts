/**
 * 数据库字段常量定义
 */

import type { DatabaseField, DatabaseFieldType } from "@cool/api/mindcore/v1/database";

/**
 * 字段类型选项
 */
export const FIELD_TYPE_OPTIONS: Array<{ value: DatabaseFieldType; label: string }> = [
  { value: 1, label: "文本" },
  { value: 2, label: "整数" },
  { value: 3, label: "日期" },
  { value: 4, label: "小数" },
  { value: 5, label: "布尔" },
];

/**
 * 读写模式配置
 */
export const RW_MODE_OPTIONS_CONFIG: Record<number, { tips: string; label: string }> = {
  1: { tips: "仅创建者和授权运行链路可读写，适合私有业务数据", label: "私有读写" },
  2: { tips: "团队成员和运行链路只读，适合共享参考数据", label: "共享只读" },
  3: { tips: "团队成员和授权运行链路可读写，适合协作业务数据", label: "协作读写" },
};

/**
 * 读写模式选项
 */
export const RW_MODE_OPTIONS = [
  { value: 1, label: "私有读写" },
  { value: 2, label: "共享只读" },
  { value: 3, label: "协作读写" },
];

/**
 * 系统内置字段：ID
 */
export const ID_FIELD: DatabaseField = {
  id: "sys_id",
  name: "id",
  desc: "数据 ID",
  type: 2,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段：主体 ID
 */
export const USER_ID_FIELD: DatabaseField = {
  id: "sys_uuid",
  name: "uuid",
  desc: "主体 ID",
  type: 1,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段：创建时间
 */
export const CREATE_TIME_FIELD: DatabaseField = {
  id: "sys_create_time",
  name: "bstudio_create_time",
  desc: "创建时间",
  type: 3,
  must_required: true,
  is_system_field: true,
};

/**
 * 系统内置字段列表
 * 协作读写模式下自动添加这些字段
 */
export const SYSTEM_FIELDS: DatabaseField[] = [ID_FIELD, USER_ID_FIELD, CREATE_TIME_FIELD];

/**
 * 获取字段类型标签
 */
export function getFieldTypeLabel(type: DatabaseFieldType): string {
  return FIELD_TYPE_OPTIONS.find((opt) => opt.value === type)?.label ?? "文本";
}

/**
 * 获取读写模式标签
 */
export function getRwModeLabel(mode: number): string {
  return RW_MODE_OPTIONS_CONFIG[mode]?.label ?? "协作读写";
}

/**
 * 获取读写模式提示
 */
export function getRwModeTips(mode: number): string {
  return RW_MODE_OPTIONS_CONFIG[mode]?.tips ?? "";
}

/**
 * 检查是否为协作读写模式
 */
export function isMultiUserMode(rw_mode: number): boolean {
  return rw_mode === 3;
}

/**
 * 根据读写模式获取字段列表
 * 协作读写模式下自动添加系统字段
 */
export function getFieldListByMode(fieldList: DatabaseField[], rw_mode: number): DatabaseField[] {
  if (isMultiUserMode(rw_mode)) {
    // 检查是否已包含系统字段
    const hasSystemFields = fieldList.some((f) => f.is_system_field);
    if (hasSystemFields) {
      return fieldList;
    }
    return [...SYSTEM_FIELDS, ...fieldList];
  }
  // 非多人模式，过滤掉系统字段
  return fieldList.filter((f) => !f.is_system_field);
}
