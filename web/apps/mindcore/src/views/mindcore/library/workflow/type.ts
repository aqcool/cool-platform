import type { Workflow, WorkflowStatus } from '@cool/api/mindcore/v1/workflow';
import { getRunnableWorkflowDefinition } from '@cool/api/mindcore/v1/workflow';

export interface WorkflowState {
  id: string;
  name: string;
  description: string;
  owner_id: string;
  definition: string;
  /** 状态: 1可运行 3已删除 */
  status: WorkflowStatus;
  created_at: string;
  updated_at: string;
}

export function workflowToState(wf: Workflow): WorkflowState {
  return {
    id: String(wf.id || ''),
    name: wf.name || '',
    description: wf.description || '',
    owner_id: wf.owner_id || '',
    definition: getRunnableWorkflowDefinition(wf),
    status: wf.status ?? 1,
    created_at: wf.created_at || '',
    updated_at: wf.updated_at || '',
  };
}

export const statusMap: Record<number, { label: string; color: string }> = {
  1: { label: '可运行', color: 'bg-green-100 text-green-600' },
  3: { label: '已删除', color: 'bg-red-100 text-red-600' },
};
