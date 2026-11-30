export type RuntimeNavigationQuery = Record<string, unknown>;

export interface RuntimeNavigationIds {
  sessionId?: string | number;
  agentRunId?: string | number;
  workflowExecutionId?: string | number;
}

function firstQueryValue(value: unknown): string {
  if (Array.isArray(value)) return String(value[0] || '');
  return String(value || '');
}

export function resolveRuntimeNavigation(query: RuntimeNavigationQuery) {
  const agentRunId = firstQueryValue(query.agent_run_id);
  const workflowExecutionId = firstQueryValue(query.workflow_execution_id);
  return {
    agentRunId,
    workflowExecutionId,
  };
}

export function buildRuntimeNavigationQuery(
  base: RuntimeNavigationQuery,
  ids: RuntimeNavigationIds
): RuntimeNavigationQuery {
  const query = { ...base };
  delete query.run_id;

  const values = [
    ['session_id', ids.sessionId],
    ['agent_run_id', ids.agentRunId],
    ['workflow_execution_id', ids.workflowExecutionId],
  ] as const;
  for (const [key, value] of values) {
    const normalized = String(value || '');
    if (normalized) query[key] = normalized;
    else delete query[key];
  }
  return query;
}
