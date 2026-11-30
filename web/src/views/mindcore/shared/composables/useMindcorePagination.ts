import { usePagination } from 'alova/client';
import type { Method } from 'alova';

type ListResponse<T> = { items?: T[]; total?: number };

export interface MindcorePaginationOptions<TItem, TResponse extends ListResponse<TItem>> {
  initialPage?: number;
  initialPageSize?: number;
  data?: (response: TResponse) => TItem[];
  total?: (response: TResponse) => number;
  watchingStates?: unknown[];
  immediate?: boolean;
}

/**
 * MindCore 分页列表：基于 alova/client usePagination，与 Core 管理页保持一致。
 */
export function useMindcorePagination<TItem, TResponse extends ListResponse<TItem>>(
  handler: (page: number, pageSize: number) => Method<any, any, TResponse, any, any, any, any>,
  options: MindcorePaginationOptions<TItem, TResponse> = {}
) {
  const {
    initialPage = 1,
    initialPageSize = 10,
    data = (res) => (res.items ?? []) as TItem[],
    total = (res) => Number(res.total ?? 0),
    watchingStates = [],
    immediate = true,
  } = options;

  return usePagination(handler, {
    initialData: { items: [], total: 0 } as TResponse,
    initialPage,
    initialPageSize,
    data,
    total,
    watchingStates,
    immediate,
    preloadPreviousPage: false,
    preloadNextPage: false,
  });
}
