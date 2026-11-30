/**
 * Post API - 岗位管理
 */
import { coreAlova } from '@/api/shared/alova';
import type { ApiId, ApiIdInput, PageRequest } from '@/api/shared/types';

export interface Post {
  id: ApiId;
  code: string;
  name: string;
  remark: string;
  sort: number;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface PostSet {
  items: Post[];
  total?: number;
}

/**
 * 岗位列表
 * GET /v1/post/list
 */
export function listPosts(params?: PageRequest) {
  return coreAlova.Get<PostSet>('/v1/post/list', { params });
}

/**
 * 获取岗位详情
 * GET /v1/post/detail
 */
export function getPost(id: ApiIdInput) {
  return coreAlova.Get<Post>('/v1/post/detail', { params: { id } });
}

/**
 * 创建岗位
 * POST /v1/post/create
 */
export function createPost(post: Partial<Post>) {
  return coreAlova.Post<Post>('/v1/post/create', {
    code: post.code,
    name: post.name,
    remark: post.remark,
    sort: post.sort,
    status: post.status,
  });
}

/**
 * 更新岗位
 * POST /v1/post/update
 */
export function updatePost(id: ApiIdInput, post: Partial<Post>) {
  return coreAlova.Post<Post>('/v1/post/update', {
    id,
    code: post.code,
    name: post.name,
    remark: post.remark,
    sort: post.sort,
    status: post.status,
  });
}

/**
 * 删除岗位
 * POST /v1/post/delete
 */
export function deletePost(id: ApiIdInput) {
  return coreAlova.Post<void>('/v1/post/delete', { id });
}

// ==================== 旧版 API（待迁移） ====================

export function getPostList(params?: Record<string, any>) {
  return coreAlova.Get<{ list: any[] }>('/core/post/list', { params });
}

export function getPostOption(params?: Record<string, any>) {
  return getPostList(params);
}

export function Edit(params?: Record<string, any>) {
  return coreAlova.Post<void>('/core/post/edit', params);
}

export function Delete(params?: { ids: number[] }) {
  return coreAlova.Post<void>('/core/post/delete', params);
}
