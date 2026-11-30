import { mindcoreAlova } from '@/api/shared/alova';

export interface Workflow {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  icon_uri: string;
  owner_id: string;
  app_id?: number;
  draft_definition: string;
  current_version: number;
  status: number;
  flow_mode?: string;
  created_at: string;
  updated_at: string;
}

export interface WorkflowSet {
  items: Workflow[];
  total: number;
}

export interface WorkflowVersion {
  id: string;
  workflow_id: string;
  version: number;
  definition: string;
  change_log: string;
  published_by: string;
  published_at: string;
}

export interface PublishWorkflowResponse {
  version: WorkflowVersion;
}

export interface RunWorkflowResponse {
  run_id: string;
  output_json: string;
}

export function CreateWorkflow(params: {
  name: string;
  description?: string;
  draft_definition?: string;
  icon_uri?: string;
  app_id?: number;
}) {
  return mindcoreAlova.Post<Workflow>('/v1/workflow/create', params);
}

export function GetWorkflow(id: string | number) {
  return mindcoreAlova.Get<Workflow>('/v1/workflow/detail', { params: { id } });
}

export function SaveWorkflow(
  id: string | number,
  params: { draft_definition: string; name?: string; description?: string; icon_uri?: string }
) {
  return mindcoreAlova.Post<Workflow>('/v1/workflow/save', { id, ...params });
}

export function UpdateWorkflowMeta(
  id: string | number,
  params: { name?: string; description?: string; icon_uri?: string }
) {
  return mindcoreAlova.Post<Workflow>('/v1/workflow/update', { id, ...params });
}

export function ListWorkflows(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<WorkflowSet>('/v1/workflow/list', { params });
}

export function DeleteWorkflow(id: string | number) {
  return mindcoreAlova.Post<void>('/v1/workflow/delete', { id });
}

export function PublishWorkflow(
  id: string | number,
  params: { version_number?: string; change_log?: string }
) {
  return mindcoreAlova.Post<PublishWorkflowResponse>('/v1/workflow/publish', { id, ...params });
}

export function RunWorkflow(
  id: string | number,
  params: { input_json?: string; async?: boolean }
) {
  return mindcoreAlova.Post<RunWorkflowResponse>('/v1/workflow/run', { id, ...params });
}

export function CancelWorkflowRun(runId: string | number) {
  return mindcoreAlova.Post<void>('/v1/workflow-run/cancel', { run_id: runId });
}

export interface ValidationError {
  node_id: string;
  node_type: string;
  error_type: string;
  message: string;
  field_path: string;
}

export interface ValidateWorkflowDefinitionResponse {
  is_valid: boolean;
  errors: ValidationError[];
}

export function ValidateWorkflowDefinition(params: {
  workflow_id?: string | number;
  definition?: string;
}) {
  return mindcoreAlova.Post<ValidateWorkflowDefinitionResponse>('/v1/workflow/validate', params);
}

export interface NodeExecutionResult {
  node_id: string;
  node_type: string;
  node_name: string;
  status: number;
  input_json: string;
  output_json: string;
  error_info: string;
  duration_ms: number;
  started_at: string;
  ended_at: string;
}

export interface TestRunWorkflowResponse {
  run_id: string;
  node_results: NodeExecutionResult[];
  output_json: string;
  error_message: string;
}

export function TestRunWorkflow(
  workflowId: string | number,
  params: { input_json?: string; definition?: string }
) {
  return mindcoreAlova.Post<TestRunWorkflowResponse>('/v1/workflow/test-run', {
    workflow_id: workflowId,
    ...params,
  });
}

export interface DebugWorkflowNodeResponse {
  node_id: string;
  output_json: string;
  error_info: string;
  duration_ms: number;
}

export function DebugWorkflowNode(
  workflowId: string | number,
  nodeId: string,
  params: { input_json?: string; definition?: string }
) {
  return mindcoreAlova.Post<DebugWorkflowNodeResponse>('/v1/workflow/node-debug', {
    workflow_id: workflowId,
    node_id: nodeId,
    ...params,
  });
}

export interface CopyWorkflowResponse {
  workflow: Workflow;
}

export function CopyWorkflow(
  workflowId: string | number,
  params?: { name?: string }
) {
  return mindcoreAlova.Post<CopyWorkflowResponse>('/v1/workflow/copy', {
    workflow_id: workflowId,
    ...(params || {}),
  });
}

export interface NodeTemplate {
  id: string;
  type: string;
  name: string;
  description: string;
  icon_uri: string;
  support_batch: boolean;
}

export interface NodeTemplateListResponse {
  templates: NodeTemplate[];
}

export function NodeTemplateList(params?: { type?: string }) {
  return mindcoreAlova.Get<NodeTemplateListResponse>('/v1/workflow/node-templates', { params });
}

export function GetWorkflowVersion(
  workflowId: string | number,
  version: number
) {
  return mindcoreAlova.Get<WorkflowVersion>('/v1/workflow/version', {
    params: { workflow_id: workflowId, version },
  });
}

export interface GetWorkflowDetailInfoResponse {
  workflows: Workflow[];
}

export function GetWorkflowDetailInfo(workflowIds: (string | number)[]) {
  return mindcoreAlova.Post<GetWorkflowDetailInfoResponse>('/v1/workflow/batch', {
    workflow_ids: workflowIds,
  });
}

export interface ListWorkflowVersionsResponse {
  items: WorkflowVersion[];
  total: number;
}

export function ListWorkflowVersions(
  workflowId: string | number,
  params?: { page?: number; page_size?: number }
) {
  return mindcoreAlova.Get<ListWorkflowVersionsResponse>('/v1/workflow/versions', {
    params: { workflow_id: workflowId, ...params },
  });
}

export interface WorkflowReference {
  ref_type: string;
  ref_id: string;
  ref_name: string;
}

export interface GetWorkflowReferencesResponse {
  references: WorkflowReference[];
}

export function GetWorkflowReferences(workflowId: string | number) {
  return mindcoreAlova.Get<GetWorkflowReferencesResponse>('/v1/workflow/references', {
    params: { workflow_id: workflowId },
  });
}

export interface QueryWorkflowNodeTypesResponse {
  node_types: string[];
}

export function QueryWorkflowNodeTypes(workflowId: string | number) {
  return mindcoreAlova.Get<QueryWorkflowNodeTypesResponse>('/v1/workflow/node-types', {
    params: { workflow_id: workflowId },
  });
}

export interface NodePanelSearchResult {
  id: string;
  resource_type: string;
  name: string;
  description: string;
  icon_uri: string;
}

export interface NodePanelSearchResponse {
  items: NodePanelSearchResult[];
  total: number;
}

export function NodePanelSearch(params: {
  keyword?: string;
  resource_type?: string;
  page?: number;
  page_size?: number;
}) {
  return mindcoreAlova.Get<NodePanelSearchResponse>('/v1/workflow/node-panel/search', { params });
}
