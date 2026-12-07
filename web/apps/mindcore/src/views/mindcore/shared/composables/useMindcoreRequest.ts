import { useRequest } from 'alova/client';
import type { Method } from 'alova';

export interface MindcoreRequestOptions<TData> {
  immediate?: boolean;
  initialData?: TData;
  watchingStates?: unknown[];
}

/**
 * MindCore 单次/按需请求：基于 alova/client useRequest，与 Core 管理页保持一致。
 */
export function useMindcoreRequest<TData>(
  handler: (...args: any[]) => Method,
  options: MindcoreRequestOptions<TData> = {}
) {
  const { immediate = false, initialData, watchingStates = [] } = options;

  return useRequest(handler, {
    immediate,
    initialData: initialData as never,
    watchingStates,
  }) as ReturnType<typeof useRequest> & { data: { value: TData } };
}
