/**
 * Pagination types for list data
 */

export interface PaginationParams {
  page: number;
  page_size: number;
}

export interface PaginatedResponse<T> {
  items: T[];
  total: number;
  page: number;
  page_size: number;
}

export interface PaginationState {
  page: number;
  pageSize: number;
  itemCount: number;
}

export function createDefaultPagination(): PaginationState {
  return {
    page: 1,
    pageSize: 10,
    itemCount: 0,
  };
}
