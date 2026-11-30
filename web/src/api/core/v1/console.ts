/**
 * Console API - 控制台统计
 *
 * 接口状态：
 * - /v1/console/stat - 后端观测配置代理；未配置时返回空态数据
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * 控制台统计数据
 */
export interface ConsoleStat {
  userCount?: number;
  deptCount?: number;
  roleCount?: number;
  menuCount?: number;
  [key: string]: any;
}

/**
 * 获取主控台信息
 * GET /v1/console/stat
 */
export function getConsoleInfo() {
  return coreAlova.Get<ConsoleStat>('/v1/console/stat');
}
