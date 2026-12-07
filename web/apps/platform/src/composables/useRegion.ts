/**
 * useRegion - 中国行政区划查询 hook
 *
 * 基于 @vant/area-data 提供省市区三级数据查询，并扩展电话区号反查。
 * 数据库只存 city_code（行政区划代码），通过本 hook 反查完整的省/市/区信息和电话区号。
 */
import { computed } from 'vue';
import { areaList } from '@vant/area-data';
import { CITY_TEL_CODE, getTelCode } from '@/components/region-picker/city-tel';

export interface RegionNode {
  code: string;
  name: string;
}

export interface RegionInfo {
  /** 省级（直辖市时与 city 相同） */
  province: RegionNode | null;
  /** 地市级（含直辖市） */
  city: RegionNode | null;
  /** 区县级（可选） */
  district: RegionNode | null;
  /** 电话区号（如 027），按地市级反查 */
  tel: string;
  /** 完整名称拼接，如 "湖北省 / 武汉市 / 洪山区" */
  label: string;
}

/** 判定层级：2位=省，4位=市，6位=区 */
export type RegionLevel = 'province' | 'city' | 'district';

const provinceMap = areaList.province_list;
const cityMap = areaList.city_list;
const countyMap = areaList.county_list;

/**
 * @vant/area-data v2 的编码规则：
 * - 省：6 位，后 4 位为 0（如 420000 = 湖北）
 * - 市：6 位，后 2 位为 0（如 420100 = 武汉市）
 * - 区：6 位，无后缀 0（如 420111 = 洪山区）
 *
 * 本组件对外兼容 2/4/6 位短码与 6 位完整码：
 * - 2 位 "42"  → 省
 * - 4 位 "4201" → 市
 * - 6 位 "420100" → 按 @vant 数据判定为市（后2位为0）
 * - 6 位 "420111" → 区
 */

/** 把短码规范化为 6 位 @vant 编码（仅用于查 province/city map） */
function toProvinceKey(code: string): string {
  // 取前 2 位 + 补 0000
  return code.slice(0, 2).padEnd(6, '0');
}
function toCityKey(code: string): string {
  // 取前 4 位 + 补 00
  return code.slice(0, 4).padEnd(6, '0');
}

/** 行政区划代码 → 层级（兼容 2/4/6 位） */
export function getLevel(code: string): RegionLevel | null {
  if (!code) return null;
  // 优先按 6 位 @vant 数据判定
  if (/^\d{6}$/.test(code)) {
    if (countyMap[code]) return 'district';
    if (cityMap[code]) return 'city';
    if (provinceMap[code]) return 'province';
    // 未知 6 位码，按后缀推断
    if (code.endsWith('0000')) return 'province';
    if (code.endsWith('00')) return 'city';
    return 'district';
  }
  if (/^\d{4}$/.test(code)) return 'city';
  if (/^\d{2}$/.test(code)) return 'province';
  return null;
}

/**
 * 解析行政区划代码为完整的省/市/区信息
 *
 * @param code 2/4/6 位行政区划代码（兼容 @vant 6 位完整码）
 */
export function parseRegion(code: string): RegionInfo {
  const empty: RegionInfo = { province: null, city: null, district: null, tel: '', label: '' };
  if (!code) return empty;

  const level = getLevel(code);
  if (!level) return empty;

  // 推导省/市 key（始终为 6 位 @vant 格式）
  const provinceCode = toProvinceKey(code);
  const cityCode = toCityKey(code);

  const province = provinceMap[provinceCode]
    ? { code: provinceCode, name: provinceMap[provinceCode] }
    : null;
  const city = cityMap[cityCode]
    ? { code: cityCode, name: cityMap[cityCode] }
    : null;
  const district = level === 'district' && countyMap[code]
    ? { code, name: countyMap[code] }
    : null;

  const tel = getTelCode(cityCode);

  const parts: string[] = [];
  if (province) parts.push(province.name);
  // 直辖市避免重复显示（北京市 / 北京市）
  if (city && (!province || city.name !== province.name)) parts.push(city.name);
  if (district) parts.push(district.name);

  return { province, city, district, tel, label: parts.join(' / ') };
}

/**
 * 按电话区号反查首个匹配的地市级行政区划代码
 * 注意：同一区号可能对应多个地市，仅返回第一个匹配
 */
export function findCityCodeByTel(tel: string): string {
  if (!tel) return '';
  for (const [cityCode, t] of Object.entries(CITY_TEL_CODE)) {
    if (t === tel) return cityCode;
  }
  return '';
}

/**
 * 响应式查询 hook，输入行政码 ref，返回响应式 RegionInfo
 *
 * @example
 * const code = ref('420111')
 * const region = useRegion(code)
 * console.log(region.value.label) // "湖北省 / 武汉市 / 洪山区"
 * console.log(region.value.tel)   // "027"
 */
export function useRegion(codeRef: () => string) {
  return computed(() => parseRegion(codeRef()));
}

/** 获取省份列表 */
export function getProvinceList(): RegionNode[] {
  return Object.entries(provinceMap).map(([code, name]) => ({ code, name }));
}

/** 获取指定省下的地市列表 */
export function getCityList(provinceCode: string): RegionNode[] {
  if (!provinceCode) return [];
  // provinceCode 可能是 2 位短码或 6 位完整码，统一取前 2 位
  const prefix = provinceCode.slice(0, 2);
  return Object.entries(cityMap)
    .filter(([code]) => code.slice(0, 2) === prefix)
    .map(([code, name]) => ({ code, name }));
}

/** 获取指定地市下的区县列表 */
export function getDistrictList(cityCode: string): RegionNode[] {
  if (!cityCode) return [];
  // cityCode 可能是 4 位短码或 6 位完整码，统一取前 4 位
  const prefix = cityCode.slice(0, 4);
  return Object.entries(countyMap)
    .filter(([code]) => code.slice(0, 4) === prefix)
    .map(([code, name]) => ({ code, name }));
}

export { areaList };
