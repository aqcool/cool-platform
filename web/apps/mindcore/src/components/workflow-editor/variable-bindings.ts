import type { InjectionKey } from 'vue';
import type { WorkflowTemplateSegment, WorkflowVariableReference } from './types';

export type WorkflowBindingAction = 'replace' | 'append' | 'remove';

export type WorkflowInputBindingRecorder = (
  targetField: string,
  reference: WorkflowVariableReference,
  action: WorkflowBindingAction
) => void;

export const WORKFLOW_INPUT_BINDING_RECORDER: InjectionKey<WorkflowInputBindingRecorder> = Symbol(
  'workflow-input-binding-recorder'
);

export interface WorkflowInputBindingAccess {
  read(targetField: string): WorkflowVariableReference[];
}

export const WORKFLOW_INPUT_BINDING_ACCESS: InjectionKey<WorkflowInputBindingAccess> = Symbol(
  'workflow-input-binding-access'
);

export interface WorkflowTemplateSegmentAccess {
  read(targetField: string): WorkflowTemplateSegment[];
  write(targetField: string, segments: WorkflowTemplateSegment[]): void;
}

export const WORKFLOW_TEMPLATE_SEGMENT_ACCESS: InjectionKey<WorkflowTemplateSegmentAccess> = Symbol(
  'workflow-template-segment-access'
);
