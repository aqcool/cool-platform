import type {
  ExecutableNodeType,
  RuntimeEdge,
  RuntimeNode,
  RuntimeNodeType,
  WorkflowCanvasEdge,
  WorkflowCanvasNode,
  WorkflowDefinition,
} from './types';
import { NODE_REGISTRY } from './registry';

// 可执行节点类型白名单 — 与后端 infra/workflow registry 严格对齐
export const EXECUTABLE_NODE_TYPES: ExecutableNodeType[] = [
  'start', 'llm', 'knowledge_retrieval', 'end',
  'condition', 'http', 'variable_assign',
  'code', 'loop', 'question_classifier', 'sub_workflow',
  'text_processor', 'json_stringify', 'json_parser',
  'plugin', 'database', 'question', 'input', 'output', 'variable_aggregator',
  'knowledge_indexer', 'knowledge_deleter',
  'create_conversation', 'conversation_history', 'clear_conversation_history', 'create_message',
  'batch',
  'break',
  'continue',
];

const EXECUTABLE_NODE_TYPE_SET = new Set<RuntimeNodeType>(EXECUTABLE_NODE_TYPES);
const ANNOTATION_NODE_TYPE_SET = new Set<RuntimeNodeType>(['comment', 'variable']);

// 所有注册节点类型（可执行 + 候选），用于 normalizeNodeType 识别
const ALL_REGISTERED_TYPE_SET = new Set<string>([
  ...EXECUTABLE_NODE_TYPES,
  'code', 'loop', 'question_classifier', 'sub_workflow',
  'variable', 'set_variable', 'database', 'output', 'input',
  'text_processor', 'json_stringify', 'json_parser',   'plugin', 'variable_aggregator',
  'knowledge_indexer', 'knowledge_deleter',
  'create_conversation', 'conversation_history', 'clear_conversation_history', 'create_message',
  'batch', 'break', 'continue', 'comment', 'question',
  'set_variable',
]);

const NODE_TITLES: Partial<Record<RuntimeNodeType, string>> = {
  start: '开始',
  llm: 'LLM',
  knowledge_retrieval: '知识检索',
  end: '结束',
  condition: '条件分支',
  http: 'HTTP 请求',
  variable_assign: '变量赋值',
  comment: '注释',
};

const NODE_DESCRIPTIONS: Partial<Record<RuntimeNodeType, string>> = {
  start: '接收运行输入',
  llm: '调用模型生成结果',
  knowledge_retrieval: '按 query 检索知识库',
  end: '输出最终变量',
  condition: '根据条件执行不同分支',
  http: '发送 HTTP 请求调用外部 API',
  variable_assign: '为变量赋值或进行转换',
  comment: '画布注释',
};

const DEFAULT_POSITIONS: Partial<Record<RuntimeNodeType, { x: number; y: number }>> = {
  start: { x: 160, y: 260 },
  knowledge_retrieval: { x: 620, y: 210 },
  llm: { x: 620, y: 260 },
  end: { x: 1080, y: 420 },
  condition: { x: 620, y: 160 },
  http: { x: 620, y: 460 },
  variable_assign: { x: 620, y: 310 },
};

function isAnnotationNodeType(type: RuntimeNodeType) {
  return ANNOTATION_NODE_TYPE_SET.has(type);
}

export function createDefaultNode(type: RuntimeNodeType, id = createNodeId(type)): RuntimeNode {
  const reg = NODE_REGISTRY.find((n) => n.type === type);
  const legacy: Partial<Record<RuntimeNodeType, Record<string, unknown>>> = {
    start: { variables: [{ name: 'query', type: 'string', source: 'query' }] },
    llm: { model: '', system_prompt: '', user_prompt_template: '{{.query}}', output_variable: 'answer' },
    knowledge_retrieval: { knowledge_id: 0, query_variable: 'query', output_variable: 'knowledge_context', top_k: 5 },
    end: { output_variable: 'answer' },
    condition: { conditions: [], default_branch: 'else' },
    http: { url: '', method: 'GET', headers: {}, body: '', timeout: 30000, output_variable: 'response' },
    variable_assign: { assignments: [] },
    comment: { content: '' },
  };
  const regData = (reg?.defaultData as Record<string, unknown> | undefined) || {};

  return {
    id,
    type,
    title: NODE_TITLES[type] || reg?.title || type,
    data: { ...regData, ...(legacy[type] || {}) },
  };
}

export function createDefaultWorkflowDefinition(): WorkflowDefinition {
  return {
    nodes: [
      withPosition(createDefaultNode('start', 'start_1'), DEFAULT_POSITIONS.start!),
      withPosition(createDefaultNode('llm', 'llm_1'), DEFAULT_POSITIONS.llm!),
      withPosition(createDefaultNode('end', 'end_1'), DEFAULT_POSITIONS.end!),
    ],
    edges: [
      { source: 'start_1', target: 'llm_1' },
      { source: 'llm_1', target: 'end_1' },
    ],
  };
}

export function createRagWorkflowDefinition(): WorkflowDefinition {
  return {
    nodes: [
      withPosition(createDefaultNode('start', 'start_1'), DEFAULT_POSITIONS.start!),
      withPosition(createDefaultNode('knowledge_retrieval', 'knowledge_1'), DEFAULT_POSITIONS.knowledge_retrieval!),
      withPosition(createDefaultNode('llm', 'llm_1'), DEFAULT_POSITIONS.llm!),
      withPosition(createDefaultNode('end', 'end_1'), DEFAULT_POSITIONS.end!),
    ],
    edges: [
      { source: 'start_1', target: 'knowledge_1' },
      { source: 'knowledge_1', target: 'llm_1' },
      { source: 'llm_1', target: 'end_1' },
    ],
  };
}

export function parseWorkflowDefinition(raw?: string): WorkflowDefinition {
  if (!raw?.trim()) {
    return createDefaultWorkflowDefinition();
  }

  const parsed = JSON.parse(raw) as Partial<WorkflowDefinition>;
  return normalizeDefinition(parsed);
}

export function definitionToFlow(definition: WorkflowDefinition): {
  nodes: WorkflowCanvasNode[];
  edges: WorkflowCanvasEdge[];
} {
  return {
    nodes: definition.nodes.map((node, index) => {
      const runtimeType = normalizeNodeType(node.type);
      const position = readPosition(node.data || {}, runtimeType, index);
      const data = normalizeNodeData(runtimeType, { ...(node.data || {}), position });
      const reg = NODE_REGISTRY.find((n) => n.type === runtimeType);

      const parentId = typeof data.parent_id === 'string' ? data.parent_id : '';
      const canvasNode: WorkflowCanvasNode = {
        id: node.id,
        type: 'workflowNode',
        position,
        data: {
          ...data,
          runtime_type: runtimeType,
          title: node.title || NODE_TITLES[runtimeType] || reg?.title || runtimeType,
          description:
            (typeof data.description === 'string' && data.description) ||
            NODE_DESCRIPTIONS[runtimeType] ||
            reg?.description ||
            '',
          position,
        },
      };
      if (parentId) {
        canvasNode.parentNode = parentId;
        canvasNode.extent = 'parent';
      }
      return canvasNode;
    }),
    edges: definition.edges.map((edge, index) => ({
      id: `edge_${edge.source}_${edge.target}_${index}`,
      source: edge.source,
      target: edge.target,
      type: 'smoothstep',
      animated: true,
      ...(edge.label ? { label: edge.label, sourceHandle: edge.label } : {}),
    })),
  };
}

export function flowToDefinition(nodes: WorkflowCanvasNode[], edges: WorkflowCanvasEdge[]): WorkflowDefinition {
  return {
    nodes: nodes.map((node) => {
      const nodeData = node.data || {
        runtime_type: 'llm',
        title: NODE_TITLES.llm,
        description: NODE_DESCRIPTIONS.llm,
      };
      const runtimeType = normalizeNodeType(nodeData.runtime_type);
      const { runtime_type, title, description, ...rawData } = nodeData;
      const data = normalizeNodeData(runtimeType, {
        ...rawData,
        position: node.position,
      });
      const parentNode = (node as { parentNode?: string }).parentNode;
      if (parentNode) {
        data.parent_id = parentNode;
      }

      return {
        id: node.id,
        type: runtimeType,
        title: typeof title === 'string' ? title : NODE_TITLES[runtimeType],
        data,
      };
    }),
    edges: edges.map((edge) => {
      const result: RuntimeEdge = {
        source: String(edge.source),
        target: String(edge.target),
      };
      // sourceHandle (from condition branch handle) takes priority, then label
      const label = edge.sourceHandle || edge.label;
      if (label) {
        result.label = String(label);
      }
      return result;
    }),
  };
}

export function validateWorkflowDefinition(definition: WorkflowDefinition): string[] {
  const errors: string[] = [];
  const nodeIds = new Set(definition.nodes.map((node) => node.id));
  const startCount = definition.nodes.filter((node) => node.type === 'start').length;
  const endCount = definition.nodes.filter((node) => node.type === 'end').length;

  if (startCount === 0) errors.push('至少需要一个 start 节点');
  if (startCount > 1) errors.push('当前基础工作流只支持一个 start 节点');
  if (endCount === 0) errors.push('至少需要一个 end 节点');
  if (endCount > 1) errors.push('当前基础工作流只支持一个 end 节点');

  const edgeKeys = new Set<string>();
  for (const edge of definition.edges) {
    const edgeKey = `${edge.source}->${edge.target}`;
    if (edge.source === edge.target) errors.push(`节点 ${edge.source} 不能连接到自身`);
    if (edgeKeys.has(edgeKey)) errors.push(`重复连线: ${edgeKey}`);
    edgeKeys.add(edgeKey);
    if (!nodeIds.has(edge.source)) errors.push(`边引用了不存在的 source: ${edge.source}`);
    if (!nodeIds.has(edge.target)) errors.push(`边引用了不存在的 target: ${edge.target}`);
  }

  for (const node of definition.nodes) {
    if (!EXECUTABLE_NODE_TYPE_SET.has(node.type) && !isAnnotationNodeType(node.type)) {
      errors.push(`节点类型「${node.title || node.type}」暂不可执行，请移除后保存`);
    }
    if (isAnnotationNodeType(node.type)) {
      continue;
    }
    if (node.type === 'start' && definition.edges.some((edge) => edge.target === node.id)) {
      errors.push('start 节点不能有入边');
    }
    if (node.type === 'end' && definition.edges.some((edge) => edge.source === node.id)) {
      errors.push('end 节点不能有出边');
    }
    if (node.type === 'http') {
      const data = node.data || {};
      if (!data.url) errors.push(`HTTP 节点 ${node.title || node.id} 缺少 url`);
      if (!data.output_variable) errors.push(`HTTP 节点 ${node.title || node.id} 缺少 output_variable`);
    }
    if (node.type === 'condition') {
      const data = node.data || {};
      const conditions = data.conditions as unknown[];
      if (!conditions || conditions.length === 0) errors.push(`条件分支节点 ${node.title || node.id} 缺少条件配置`);
    }
    if (node.type === 'llm') {
      const data = node.data || {};
      if (!data.user_prompt_template) errors.push(`LLM 节点 ${node.title || node.id} 缺少 user_prompt_template`);
      if (!data.output_variable) errors.push(`LLM 节点 ${node.title || node.id} 缺少 output_variable`);
    }
    if (node.type === 'knowledge_retrieval') {
      const data = node.data || {};
      if (!Number(data.knowledge_id || 0)) errors.push(`知识检索节点 ${node.title || node.id} 缺少 knowledge_id`);
      if (!data.query_variable) errors.push(`知识检索节点 ${node.title || node.id} 缺少 query_variable`);
      if (!data.output_variable) errors.push(`知识检索节点 ${node.title || node.id} 缺少 output_variable`);
    }
    if (node.type === 'plugin') {
      const data = node.data || {};
      if (!Number(data.plugin_id || 0)) errors.push(`插件节点 ${node.title || node.id} 缺少 plugin_id`);
      if (!Number(data.tool_id || 0)) errors.push(`插件节点 ${node.title || node.id} 缺少 tool_id`);
    }
    if (node.type === 'database') {
      const data = node.data || {};
      if (!Number(data.database_id || 0)) errors.push(`数据库节点 ${node.title || node.id} 缺少 database_id`);
    }
    if (node.type === 'question_classifier') {
      const data = node.data || {};
      const classes = data.classes as unknown[];
      const useLlm = Boolean(data.use_llm);
      if ((!classes || classes.length === 0) && !useLlm) {
        errors.push(`问题分类器 ${node.title || node.id} 需配置分类规则或开启 LLM`);
      }
    }
    if (node.type === 'code') {
      const data = node.data || {};
      if (!String(data.code || '').trim()) errors.push(`代码节点 ${node.title || node.id} 缺少 code`);
    }
    if (node.type === 'text_processor') {
      const data = node.data || {};
      if (!data.output_variable) errors.push(`文本处理节点 ${node.title || node.id} 缺少 output_variable`);
    }
  }

  const connected = new Set<string>();
  for (const edge of definition.edges) {
    connected.add(edge.source);
    connected.add(edge.target);
  }
  for (const node of definition.nodes) {
    if (isAnnotationNodeType(node.type)) {
      continue;
    }
    if (definition.nodes.length > 1 && !connected.has(node.id)) {
      errors.push(`节点 ${node.title || node.id} 未连接`);
    }
  }

  return Array.from(new Set(errors));
}

export function collectInputVariables(definition: WorkflowDefinition): string[] {
  const variables = new Set<string>();
  for (const node of definition.nodes) {
    if (node.type !== 'start') continue;
    const vars = node.data?.variables as Array<{ name: string; type: string; source: string }> | undefined;
    if (Array.isArray(vars)) {
      for (const v of vars) {
        if (v.name?.trim()) variables.add(v.name.trim());
      }
    }
    // Legacy: input_variable string field
    const legacyVar = node.data?.input_variable;
    if (typeof legacyVar === 'string' && legacyVar.trim()) {
      variables.add(legacyVar.trim());
    }
  }
  if (variables.size === 0) variables.add('query');
  return Array.from(variables);
}

export function createNodeId(type: RuntimeNodeType): string {
  return `${type}_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
}

export function getNodeTitle(type: RuntimeNodeType): string {
  const reg = NODE_REGISTRY.find((n) => n.type === type);
  return NODE_TITLES[type] || reg?.title || type;
}

export function getNodeDescription(type: RuntimeNodeType): string {
  const reg = NODE_REGISTRY.find((n) => n.type === type);
  return NODE_DESCRIPTIONS[type] || reg?.description || '';
}

function normalizeDefinition(definition: Partial<WorkflowDefinition>): WorkflowDefinition {
  const nodes = Array.isArray(definition.nodes)
    ? definition.nodes
        .filter((node): node is RuntimeNode => Boolean(node?.id && node?.type))
        .map((node) => {
          const type = normalizeNodeType(node.type);
          return {
            id: node.id,
            type,
            title: node.title || NODE_TITLES[type],
            data: normalizeNodeData(type, node.data),
          };
        })
    : [];

  const nodeIds = new Set(nodes.map((node) => node.id));
  const edges = Array.isArray(definition.edges)
    ? definition.edges
        .filter((edge): edge is RuntimeEdge => Boolean(edge?.source && edge?.target))
        .filter((edge) => nodeIds.has(edge.source) && nodeIds.has(edge.target))
        .map((edge) => {
          const result: RuntimeEdge = { source: edge.source, target: edge.target };
          if (edge.label) result.label = edge.label;
          return result;
        })
    : [];

  return nodes.length > 0 ? { nodes, edges } : createDefaultWorkflowDefinition();
}

function normalizeNodeType(type: unknown): RuntimeNodeType {
  if (type === 'knowledge-retriever') return 'knowledge_retrieval';
  if (type === 'set_variable') return 'variable_assign';
  if (ALL_REGISTERED_TYPE_SET.has(type)) return type as RuntimeNodeType;
  return 'llm'; // fallback for legacy data
}

function normalizeNodeData(type: RuntimeNodeType, data?: Record<string, unknown>): Record<string, unknown> {
  const defaults = createDefaultNode(type).data || {};
  const next = { ...defaults, ...data };

  if ('user_prompt' in next && !('user_prompt_template' in next)) {
    next.user_prompt_template = next.user_prompt;
    delete next.user_prompt;
  }
  if (next.user_prompt_template === '{{input}}') {
    next.user_prompt_template = '{{.query}}';
  }
  if (type === 'knowledge_retrieval') {
    next.knowledge_id = Number(next.knowledge_id || 0);
    next.top_k = Number(next.top_k || 5);
    if (next.query && !next.query_variable) {
      next.query_variable = next.query;
      delete next.query;
    }
    if (!next.query_variable) next.query_variable = 'query';
  }
  if (type === 'database' && next.database_id != null) {
    next.database_id = Number(next.database_id) || 0;
  }

  // Migrate start node: input_variable/input_variables → variables array
  if (type === 'start' && !Array.isArray(next.variables)) {
    const migrated: Array<{ name: string; type: string; source: string }> = [];
    // Legacy: input_variables array [{ name, type }]
    const legacyVars = next.input_variables as Array<{ name: string; type?: string }> | undefined;
    if (Array.isArray(legacyVars) && legacyVars.length > 0) {
      for (const v of legacyVars) {
        migrated.push({ name: v.name, type: v.type || 'string', source: v.name });
      }
    } else if (typeof next.input_variable === 'string' && next.input_variable.trim()) {
      // Legacy: input_variable string
      migrated.push({ name: next.input_variable, type: 'string', source: next.input_variable });
    }
    if (migrated.length > 0) {
      next.variables = migrated;
    }
    delete next.input_variable;
    delete next.input_variables;
  }

  // Migrate variable_assign node: variable/value/operation → target_variable/source_variable/expression
  if (type === 'variable_assign' && Array.isArray(next.assignments)) {
    next.assignments = (next.assignments as Array<Record<string, unknown>>).map((a) => {
      if ('target_variable' in a) return a; // already migrated
      return {
        target_variable: a.variable || '',
        source_variable: '',
        expression: a.value || '',
      };
    });
  }

  return next;
}

function readPosition(data: Record<string, unknown>, type: RuntimeNodeType, index: number) {
  const value = data.position;
  if (isPosition(value)) return value;
  const fallback = DEFAULT_POSITIONS[type] || { x: 620, y: 260 };
  return {
    x: fallback.x + index * 30,
    y: fallback.y + index * 20,
  };
}

function isPosition(value: unknown): value is { x: number; y: number } {
  if (!value || typeof value !== 'object') return false;
  const position = value as { x?: unknown; y?: unknown };
  return typeof position.x === 'number' && typeof position.y === 'number';
}

function withPosition(node: RuntimeNode, position: { x: number; y: number }): RuntimeNode {
  return {
    ...node,
    data: {
      ...node.data,
      position,
    },
  };
}
