import { mindcoreAlova } from '../../shared/alova';

export interface EvaluationSet {
  id: string;
  tenant_id: string;
  name: string;
  description: string;
  target_type: string;
  target_id: string;
  config_json: string;
  status: number;
  case_count: number;
  created_at?: string;
  updated_at?: string;
}

export interface EvaluationCase {
  id: string;
  tenant_id: string;
  eval_set_id: string;
  name: string;
  input_json: string;
  expected_json: string;
  rubrics_json: string;
  tool_fixture_json: string;
  metadata_json: string;
  status: number;
  created_at?: string;
  updated_at?: string;
}

export interface EvaluationRun {
  id: string;
  tenant_id: string;
  eval_set_id: string;
  target_type: string;
  target_id: string;
  status: number;
  metric_results_json: string;
  result_json: string;
  tool_trajectory_json: string;
  trace_id: string;
  span_id: string;
  error_message: string;
  duration_ms: string;
  created_at?: string;
  updated_at?: string;
  case_id: string;
}

export interface CreateEvaluationSetRequest {
  name: string;
  description?: string;
  target_type?: string;
  target_id?: string | number;
  config_json?: string;
}

export interface GetEvaluationSetResponse {
  set?: EvaluationSet;
  cases: EvaluationCase[];
}

export interface ListEvaluationSetsResponse {
  items: EvaluationSet[];
  total: number;
}

export interface AddEvaluationCaseRequest {
  eval_set_id: string | number;
  name: string;
  input_json?: string;
  expected_json?: string;
  rubrics_json?: string;
  tool_fixture_json?: string;
  metadata_json?: string;
}

export interface ListEvaluationCasesResponse {
  items: EvaluationCase[];
  total: number;
}

export interface CreateEvaluationRunRequest {
  eval_set_id: string | number;
  target_type?: string;
  target_id?: string | number;
  status?: number;
  metric_results_json?: string;
  result_json?: string;
  tool_trajectory_json?: string;
  trace_id?: string;
  span_id?: string;
  error_message?: string;
  duration_ms?: string | number;
  case_id?: string | number;
}

export interface ListEvaluationRunsResponse {
  items: EvaluationRun[];
  total: number;
}

export interface RunEvaluationSetRequest {
  eval_set_id: string | number;
  target_type?: string;
  target_id?: string | number;
  max_cases?: number;
  fail_fast?: boolean;
}

export interface RunEvaluationSetResponse {
  eval_set_id: string;
  status: number;
  total_cases: number;
  succeeded_cases: number;
  failed_cases: number;
  runs: EvaluationRun[];
  metric_passed_cases: number;
  metric_failed_cases: number;
  pass_rate: number;
}

export function CreateEvaluationSet(params: CreateEvaluationSetRequest) {
  return mindcoreAlova.Post<EvaluationSet>('/mindcore/v1/evaluation/set/create', params);
}

export function GetEvaluationSet(id: string | number, includeCases = false) {
  return mindcoreAlova.Get<GetEvaluationSetResponse>('/mindcore/v1/evaluation/set/detail', {
    params: { id, include_cases: includeCases },
  });
}

export function ListEvaluationSets(params?: {
  page?: number;
  page_size?: number;
  target_type?: string;
  target_id?: string | number;
  status?: number;
  keyword?: string;
}) {
  return mindcoreAlova.Get<ListEvaluationSetsResponse>('/mindcore/v1/evaluation/set/list', { params });
}

export function AddEvaluationCase(params: AddEvaluationCaseRequest) {
  return mindcoreAlova.Post<EvaluationCase>('/mindcore/v1/evaluation/case/add', params);
}

export function ListEvaluationCases(params: {
  eval_set_id: string | number;
  page?: number;
  page_size?: number;
  status?: number;
}) {
  return mindcoreAlova.Get<ListEvaluationCasesResponse>('/mindcore/v1/evaluation/case/list', { params });
}

export function CreateEvaluationRun(params: CreateEvaluationRunRequest) {
  return mindcoreAlova.Post<EvaluationRun>('/mindcore/v1/evaluation/run/create', params);
}

export function ListEvaluationRuns(params?: {
  eval_set_id?: string | number;
  target_type?: string;
  target_id?: string | number;
  status?: number;
  page?: number;
  page_size?: number;
  case_id?: string | number;
}) {
  return mindcoreAlova.Get<ListEvaluationRunsResponse>('/mindcore/v1/evaluation/run/list', { params });
}

export function RunEvaluationSet(params: RunEvaluationSetRequest) {
  return mindcoreAlova.Post<RunEvaluationSetResponse>('/mindcore/v1/evaluation/set/run', params);
}
