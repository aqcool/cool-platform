const toString = Object.prototype.toString;

/**
 * @description: 判断值是否未某个类型
 */
export function is(val: unknown, type: string) {
  return toString.call(val) === `[object ${type}]`;
}

/**
 * @description:  是否为函数
 */
export function isFunction<T = Function>(val: unknown): val is T {
  return is(val, 'Function') || is(val, 'AsyncFunction');
}

/**
 * @description: 是否为对象
 */
export const isObject = (val: any): val is Record<any, any> => {
  return val !== null && is(val, 'Object');
};

/**
 * @description:  是否为字符串
 */
export function isString(val: unknown): val is string {
  return is(val, 'String');
}

/**
 * @description:  是否为数组
 */
export function isArray(val: any): val is Array<any> {
  return val && Array.isArray(val);
}

/**
 * @description:  是否为字符串数组
 */
export function isArrayString(val: any): val is Array<any> {
  return Array.isArray(val) && val.every((item: any) => typeof item === 'string');
}

/**
 * @description:  是否为转为string的json
 */
export function isJsonString(value: any) {
  try {
    const toObj = JSON.parse(value);
    if (toObj && typeof toObj === 'object') {
      return true;
    }
  } catch (error) {
    console.warn('Failed to parse JSON string:', error);
  }
  return false;
}

export function isNullObject(value: any) {
  return (
    isNullOrUnDef(value) ||
    JSON.stringify(value) === '{}' ||
    JSON.stringify(value) === '[]' ||
    value === ''
  );
}

export function isNullOrUnDef(val: unknown): val is null | undefined {
  return isUnDef(val) || isNull(val);
}

export function isNull(val: unknown): val is null {
  return val === null;
}

export const isUnDef = <T = unknown>(val?: T): val is T => {
  return typeof val === 'undefined';
};

// 判断是否为微信浏览器
export function isWechatBrowser(): boolean {
  return /micromessenger/.test(navigator.userAgent.toLowerCase()) ? true : false;
}
