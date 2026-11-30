/**
 * Protobuf int64 fields are encoded as strings in JSON responses.
 */
export type ApiId = string;

/**
 * Request path/body IDs may come from form state or response data.
 */
export type ApiIdInput = string | number;

/**
 * 通用分页请求参数
 */
export interface PageRequest {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}

/**
 * 通用分页响应
 */
export interface PageResponse {
  total?: number;
}
