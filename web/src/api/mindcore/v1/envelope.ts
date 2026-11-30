import { mindcoreAlova } from '@/api/shared/alova';

/** MindCore 兼容路由统一响应：{ code, msg, data } */
export interface MindcoreEnvelope<T> {
  code?: number;
  msg?: string;
  data?: T;
}

export function unwrapEnvelope<T>(res: MindcoreEnvelope<T> | T): T {
  if (res && typeof res === 'object' && 'data' in res && (res as MindcoreEnvelope<T>).data !== undefined) {
    return (res as MindcoreEnvelope<T>).data as T;
  }
  return res as T;
}

export async function postEnvelope<T>(path: string, body: Record<string, unknown>): Promise<T> {
  const res = await mindcoreAlova.Post<MindcoreEnvelope<T>>(path, body);
  if (res && typeof res === 'object' && 'code' in res && res.code !== 0 && res.code !== undefined) {
    throw new Error(res.msg || '请求失败');
  }
  return unwrapEnvelope(res);
}
