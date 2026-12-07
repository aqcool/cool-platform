/**
 * 表单 Schema 类型定义（本地版本）
 * 用于定义表单字段配置
 */

export interface FormSchema {
  /** 字段名称 */
  field: string;
  /** 字段标签 */
  label: string;
  /** 组件名称（已废弃，保留用于类型兼容） */
  component: string;
  /** 组件属性 */
  componentProps?: Record<string, any>;
  /** 默认值 */
  defaultValue?: any;
  /** 验证规则 */
  rules?: any[];
  /** 是否必填 */
  required?: boolean;
  /** 字段类型 */
  type?: string;
  /** 占位符 */
  placeholder?: string;
  /** 选项列表（用于 Select 等） */
  options?: Array<{ label: string; value: any }>;
}
