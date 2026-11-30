import type { App } from '@/api/mindcore/v1/app';

export interface AppState {
  id: string;
  name: string;
  description: string;
  icon_uri: string;
  default_workflow_id: string;
  /** 状态: 1草稿 2已发布 3已下线 4已删除 */
  status: number;
  published_version: number;
  created_at: string;
  updated_at: string;
}

export function appToState(app: App): AppState {
  return {
    id: String(app.id || ''),
    name: app.name || '',
    description: app.description || '',
    icon_uri: app.icon_uri || '',
    default_workflow_id: String(app.default_workflow_id || ''),
    status: app.status || 1,
    published_version: app.published_version || 0,
    created_at: app.created_at || '',
    updated_at: app.updated_at || '',
  };
}

export const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '草稿', color: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', color: 'bg-green-100 text-green-600' },
  3: { label: '已下线', color: 'bg-yellow-100 text-yellow-600' },
  4: { label: '已删除', color: 'bg-red-100 text-red-600' },
};
