import type { Workflow } from '@/api/mindcore/v1/workflow';

export interface WorkflowState {
  id: string;
  name: string;
  description: string;
  owner_id: string;
  draft_definition: string;
  current_version: number;
  /** 状态: 1草稿 2已发布 3已下线 4已删除 */
  status: number;
  created_at: string;
  updated_at: string;
}

export function workflowToState(wf: Workflow): WorkflowState {
  return {
    id: String(wf.id || ''),
    name: wf.name || '',
    description: wf.description || '',
    owner_id: wf.owner_id || '',
    draft_definition: wf.draft_definition || '',
    current_version: wf.current_version || 0,
    status: wf.status || 1,
    created_at: wf.created_at || '',
    updated_at: wf.updated_at || '',
  };
}

export const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '草稿', color: 'bg-gray-100 text-gray-600' },
  2: { label: '已发布', color: 'bg-green-100 text-green-600' },
  3: { label: '已下线', color: 'bg-yellow-100 text-yellow-600' },
  4: { label: '已删除', color: 'bg-red-100 text-red-600' },
};
