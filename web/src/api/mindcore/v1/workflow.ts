import { mindcoreAlova, getAccessToken, refreshAccessToken } from '@/api/shared/alova';

const MINDCORE_RUNTIME_TIMEOUT = 120000;

export interface Workflow {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  icon_uri: string;
  owner_id: string;
  definition: string;
  status: WorkflowStatus;
  created_at: string;
  updated_at: string;
}

export type WorkflowStatus = number | string;

export const WORKFLOW_RUNTIME_STATUS = {
  ACTIVE: 1,
  DELETED: 3,
} as const;

export interface WorkflowSet {
  items: Workflow[];
  total: number;
}

export interface RunWorkflowResponse {
  run_id: string;
  output_json: string;
  session_id?: string;
  status: WorkflowExecutionStatus;
}

export const WORKFLOW_EXECUTION_STATUS = {
  RUNNING: 1,
  SUCCESS: 2,
  FAILED: 3,
  CANCELLED: 4,
  INTERRUPTED: 5,
} as const;

export type WorkflowExecutionStatus =
  (typeof WORKFLOW_EXECUTION_STATUS)[keyof typeof WORKFLOW_EXECUTION_STATUS];

export function CreateWorkflow(params: {
  name: string;
  description?: string;
  definition?: string;
  icon_uri?: string;
}) {
  return mindcoreAlova.Post<Workflow>('/mindcore/v1/workflow/create', params);
}

export function GetWorkflow(id: string | number) {
  return mindcoreAlova.Get<Workflow>('/mindcore/v1/workflow/detail', { params: { id } });
}

export function SaveWorkflow(
  id: string | number,
  params: { definition: string; name?: string; description?: string; icon_uri?: string }
) {
  return mindcoreAlova.Post<Workflow>('/mindcore/v1/workflow/save', { id, ...params });
}

export function getRunnableWorkflowDefinition(workflow?: Pick<Workflow, 'definition'> | null) {
  return workflow?.definition || '';
}

export function UpdateWorkflowMeta(
  id: string | number,
  params: { name?: string; description?: string; icon_uri?: string }
) {
  return mindcoreAlova.Post<Workflow>('/mindcore/v1/workflow/update-meta', { id, ...params });
}

export function ListWorkflows(params?: {
  page?: number;
  page_size?: number;
  filter?: string;
  order_by?: string;
}) {
  return mindcoreAlova.Get<WorkflowSet>('/mindcore/v1/workflow/list', { params });
}

export function DeleteWorkflow(id: string | number) {
  return mindcoreAlova.Post<void>('/mindcore/v1/workflow/delete', { id });
}

export function isWorkflowRuntimeEnabled(workflow?: Pick<Workflow, 'status'> | null) {
  const status = workflow?.status;
  if (typeof status === 'string') {
    return status === String(WORKFLOW_RUNTIME_STATUS.ACTIVE) || status === 'WORKFLOW_STATUS_ACTIVE';
  }
  return Number(status) === WORKFLOW_RUNTIME_STATUS.ACTIVE;
}

export function RunWorkflow(
  id: string | number,
  params: { input_json?: string; session_id?: string }
) {
  return mindcoreAlova.Post<RunWorkflowResponse>(
    '/mindcore/v1/workflow/run',
    { id, ...params },
    { timeout: MINDCORE_RUNTIME_TIMEOUT }
  );
}

export type WorkflowRunEventName =
  | 'workflow.started'
  | 'node.started'
  | 'message.delta'
  | 'tool.started'
  | 'tool.completed'
  | 'knowledge.started'
  | 'knowledge.retrieved'
  | 'skill.started'
  | 'skill.completed'
  | 'database.started'
  | 'database.completed'
  | 'reasoning.delta'
  | 'plan.updated'
  | 'artifact.created'
  | 'workflow.event'
  | 'workflow.paused'
  | 'workflow.error'
  | 'workflow.completed';

export interface WorkflowRunEvent {
  event: WorkflowRunEventName;
  run_id?: string | number;
  session_id?: string;
  node_id?: string;
  content?: string;
  data?: Record<string, unknown>;
}

function parseWorkflowSSEChunk(buffer: string, onEvent: (event: WorkflowRunEvent) => void) {
  const records = buffer.split('\n\n');
  const remainder = records.pop() || '';
  for (const record of records) {
    let eventName = 'message';
    const dataLines: string[] = [];
    for (const line of record.split('\n')) {
      if (line.startsWith('event:')) eventName = line.slice(6).trim() || 'message';
      if (line.startsWith('data:')) dataLines.push(line.slice(5).trim());
    }
    const data = dataLines.join('\n');
    if (!data) continue;
    try {
      const parsed = JSON.parse(data) as Partial<WorkflowRunEvent> & { message?: string };
      // Kratos v3 原生 SSE 在流启动后发生错误会发送 event: error（Kratos Status JSON）
      if (eventName === 'error' && !parsed.event) {
        onEvent({
          event: 'workflow.error',
          data: { message: parsed.message || 'Workflow 运行流执行失败' },
        });
        continue;
      }
      if (!parsed.event) continue;
      onEvent(parsed as WorkflowRunEvent);
    } catch {
      throw new Error('Workflow 运行流返回了无效事件');
    }
  }
  return remainder;
}

async function workflowRunError(response: Response) {
  const fallback = `Workflow 运行请求失败（${response.status}）`;
  const text = (await response.text()).trim();
  if (!text || text.startsWith('<')) return fallback;
  try {
    const payload = JSON.parse(text) as {
      message?: unknown;
      error?: { message?: unknown };
      data?: { message?: unknown };
    };
    const message = payload.message || payload.error?.message || payload.data?.message;
    return typeof message === 'string' && message.trim() ? message.trim() : fallback;
  } catch {
    return text;
  }
}

export async function RunWorkflowStream(
  id: string | number,
  params: { input_json?: string; session_id?: string },
  onEvent: (event: WorkflowRunEvent) => void,
  signal?: AbortSignal,
) {
  const body = JSON.stringify({ id: Number(id), ...params });
  const doRequest = (accessToken: string) =>
    fetch('/mindcore/v1/workflow/run-stream', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        Accept: 'text/event-stream',
        ...(accessToken ? { Authorization: `Bearer ${accessToken}` } : {}),
      },
      body,
      signal,
    });

  const accessToken = getAccessToken();
  let response = await doRequest(accessToken);
  if (response.status === 401) {
    const refreshed = await refreshAccessToken(accessToken);
    response = await doRequest(refreshed);
  }
  if (!response.ok) throw new Error(await workflowRunError(response));
  if (!response.body) throw new Error('Workflow 运行流不可用');

  const reader = response.body.getReader();
  const decoder = new TextDecoder();
  let buffer = '';
  try {
    while (true) {
      // SSE chunks are ordered and must be consumed sequentially.
      // eslint-disable-next-line no-await-in-loop
      const { done, value } = await reader.read();
      if (done) break;
      buffer += decoder.decode(value, { stream: true }).replace(/\r\n/g, '\n');
      buffer = parseWorkflowSSEChunk(buffer, onEvent);
    }
    buffer += decoder.decode();
    if (buffer.trim()) parseWorkflowSSEChunk(`${buffer}\n\n`, onEvent);
  } finally {
    reader.releaseLock();
  }
}

export function PauseWorkflowRun(runId: string | number) {
  return mindcoreAlova.Post<void>('/mindcore/v1/workflow/pause-run', { run_id: runId });
}

export interface ResumeWorkflowRunResponse {
  run_id: string;
  output_json: string;
  status: WorkflowExecutionStatus;
}

export function ResumeWorkflowRun(
  runId: string | number,
  params?: { resume_json?: string; resume_values_json?: string }
) {
  return mindcoreAlova.Post<ResumeWorkflowRunResponse>(
    '/mindcore/v1/workflow/resume-run',
    { run_id: runId, ...params },
    { timeout: MINDCORE_RUNTIME_TIMEOUT }
  );
}

export interface ValidationError {
  node_id: string;
  node_type: string;
  error_type: string;
  message: string;
  field_path: string;
  rule: string;
}

export interface ValidateWorkflowDefinitionResponse {
  is_valid: boolean;
  errors: ValidationError[];
}

export interface WorkflowComponentInput {
  name: string;
  display_name: string;
  data_type: string;
  control: string;
  default_json: string;
  options: string[];
  required: boolean;
  advanced: boolean;
  allow_connection: boolean;
  multiple: boolean;
  info: string;
  validation_tag: string;
}

export interface WorkflowComponentOutput {
  name: string;
  display_name: string;
  data_type: string;
  group_outputs: boolean;
}

export interface WorkflowComponent {
  type: string;
  display_name: string;
  description: string;
  category: string;
  icon: string;
  executable: boolean;
  inputs: WorkflowComponentInput[];
  outputs: WorkflowComponentOutput[];
}

export interface ListWorkflowComponentsResponse {
  components: WorkflowComponent[];
}

export function ListWorkflowComponents(type?: string) {
  return mindcoreAlova.Get<ListWorkflowComponentsResponse>(
    '/mindcore/v1/workflow/components',
    { params: type ? { type } : undefined }
  );
}

export function ValidateWorkflowDefinition(params: {
  workflow_id?: string | number;
  definition?: string;
}) {
  return mindcoreAlova.Post<ValidateWorkflowDefinitionResponse>(
    '/mindcore/v1/workflow/validate',
    params
  );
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

export interface ToolExecutionResult {
  id: string;
  tool_id: string;
  plugin_id: string;
  agent_id: string;
  workflow_id: string;
  execution_id: string;
  tool_name: string;
  request_json: string;
  response_json: string;
  status: number;
  error_code: string;
  error_message: string;
  duration_ms: number;
  started_at: string;
  ended_at: string;
}

export interface DatabaseQueryResult {
  id: string;
  source_id: string;
  table_id: string;
  agent_id: string;
  workflow_id: string;
  execution_id: string;
  operation: string;
  query: string;
  input_json: string;
  output_json: string;
  status: number;
  error_code: string;
  error_message: string;
  duration_ms: number;
  started_at: string;
  ended_at: string;
}

export interface GetRunTraceResponse {
  run_id: string;
  workflow_id: string;
  status: number;
  input_json: string;
  output_json: string;
  duration_ms: number;
  fail_reason: string;
  node_results: NodeExecutionResult[];
  tool_results: ToolExecutionResult[];
  database_results: DatabaseQueryResult[];
}

export function GetRunTrace(runId: string | number) {
  return mindcoreAlova.Get<GetRunTraceResponse>('/mindcore/v1/workflow/run-trace', {
    params: { run_id: runId },
  });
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
  return mindcoreAlova.Post<TestRunWorkflowResponse>(
    '/mindcore/v1/workflow/test-run',
    {
      workflow_id: workflowId,
      ...params,
    },
    { timeout: MINDCORE_RUNTIME_TIMEOUT }
  );
}
