import type {
  ExecutableNodeType,
  RuntimeEdge,
  RuntimeNode,
  RuntimeNodeType,
  WorkflowCanvasData,
  WorkflowCanvasEdge,
  WorkflowCanvasNode,
  WorkflowDefinition,
  WorkflowInputBindings,
  WorkflowInputSegments,
  WorkflowOutputPortDefinition,
  WorkflowTemplateSegment,
  WorkflowVariableReference,
} from './types';
import { workflowComponentFor } from './component-catalog';

export const EXECUTABLE_NODE_TYPES: ExecutableNodeType[] = [
  'start',
  'end',
  'llm',
  'agent',
  'knowledge_retrieval',
  'condition',
  'http',
  'variable_assign',
  'code',
  'loop',
  'question_classifier',
  'sub_workflow',
  'text_processor',
  'prompt_template',
  'json_stringify',
  'json_parser',
  'plugin',
  'database',
  'variable_aggregator',
  'knowledge_indexer',
  'knowledge_deleter',
  'break',
  'continue',
];

const EXECUTABLE_NODE_TYPE_SET = new Set<string>(EXECUTABLE_NODE_TYPES);
const ANNOTATION_NODE_TYPE_SET = new Set<string>(['comment', 'variable']);
const DEFAULT_POSITIONS: Partial<Record<RuntimeNodeType, { x: number; y: number }>> = {
  start: { x: 160, y: 260 },
  knowledge_retrieval: { x: 620, y: 210 },
  llm: { x: 620, y: 260 },
  agent: { x: 620, y: 340 },
  end: { x: 1080, y: 420 },
};

function isKnownComponent(type: string): type is RuntimeNodeType {
  return EXECUTABLE_NODE_TYPE_SET.has(type) || ANNOTATION_NODE_TYPE_SET.has(type);
}

function componentOutputs(type: RuntimeNodeType): WorkflowOutputPortDefinition[] {
  return (workflowComponentFor(type)?.outputs || []).map((port) => ({
    id: `output:${port.name}`,
    display_name: port.display_name,
    data_type: port.data_type,
  }));
}

function clone<T>(value: T): T {
  return JSON.parse(JSON.stringify(value)) as T;
}

function positionFor(type: RuntimeNodeType, index = 0) {
  return DEFAULT_POSITIONS[type] || { x: 420 + (index % 3) * 360, y: 180 + Math.floor(index / 3) * 260 };
}

function defaultTemplate(type: RuntimeNodeType) {
  const component = workflowComponentFor(type);
  if (!component) throw new Error(`workflow component ${type} is not loaded`);
  return clone(component.defaultData);
}

export function createNodeId(type: RuntimeNodeType) {
  return `${type}_${Date.now()}_${Math.floor(Math.random() * 1000)}`;
}

export function createDefaultNode(
  type: RuntimeNodeType,
  id = createNodeId(type),
  position = positionFor(type)
): RuntimeNode {
  const component = workflowComponentFor(type);
  if (!component) throw new Error(`workflow component ${type} is not loaded`);
  return {
    id,
    component: type,
    display_name: component.title,
    template: defaultTemplate(type),
    outputs: componentOutputs(type),
    position,
  };
}

function reference(
  sourceNodeID: string,
  sourcePortID: string,
  displayName: string,
  dataType: string
): WorkflowVariableReference {
  return {
    source_node_id: sourceNodeID,
    source_port_id: sourcePortID,
    display_name: displayName,
    data_type: dataType,
  };
}

function withBinding(node: RuntimeNode, field: string, ref: WorkflowVariableReference): RuntimeNode {
  return {
    ...node,
    bindings: {
      ...node.bindings,
      inputs: { ...node.bindings?.inputs, [field]: [ref] },
    },
  };
}

function withTemplateBinding(
  node: RuntimeNode,
  field: string,
  segments: WorkflowTemplateSegment[]
): RuntimeNode {
  const refs = segments
    .filter((segment): segment is Extract<WorkflowTemplateSegment, { kind: 'reference' }> => segment.kind === 'reference' && Boolean(segment.reference))
    .map((segment) => segment.reference)
    .filter((item, index, values) => values.findIndex((value) => value.source_node_id === item.source_node_id && value.source_port_id === item.source_port_id) === index);
  return {
    ...node,
    bindings: {
      ...node.bindings,
      inputs: { ...node.bindings?.inputs, [field]: refs },
      segments: { ...node.bindings?.segments, [field]: segments },
    },
  };
}

export function createDefaultWorkflowDefinition(): WorkflowDefinition {
  const start = createDefaultNode('start', 'start_1', positionFor('start'));
  start.template.variables = [{ id: 'input-1', name: 'query', type: 'string', source: 'query' }];
  start.outputs = [{ id: 'output:input-1', display_name: 'query', data_type: 'string' }];
  const llm = withTemplateBinding(
    createDefaultNode('llm', 'llm_1', positionFor('llm')),
    'user_prompt_template',
    [{ kind: 'reference', reference: reference('start_1', 'output:input-1', 'query', 'string') }]
  );
  const end = withBinding(
    createDefaultNode('end', 'end_1', positionFor('end')),
    'output_variable',
    reference('llm_1', 'output:response', 'response', 'string')
  );
  return {
    nodes: [start, llm, end],
    edges: [
      { source: start.id, target: llm.id, kind: 'data', source_handle: 'output:input-1', target_handle: 'input:user_prompt_template' },
      { source: llm.id, target: end.id, kind: 'data', source_handle: 'output:response', target_handle: 'input:output_variable' },
    ],
  };
}

export function createRagWorkflowDefinition(): WorkflowDefinition {
  const definition = createDefaultWorkflowDefinition();
  const knowledge = createDefaultNode('knowledge_retrieval', 'knowledge_1', positionFor('knowledge_retrieval'));
  knowledge.bindings = {
    inputs: { query_variable: [reference('start_1', 'output:input-1', 'query', 'string')] },
  };
  const llm = definition.nodes.find((node) => node.id === 'llm_1')!;
  llm.bindings = {
    inputs: {
      ...llm.bindings?.inputs,
      user_prompt_template: [reference('knowledge_1', 'output:result', 'knowledge', 'array')],
    },
  };
  definition.nodes.splice(1, 0, knowledge);
  definition.edges = [
    { source: 'start_1', target: 'knowledge_1', kind: 'data', source_handle: 'output:input-1', target_handle: 'input:query_variable' },
    { source: 'knowledge_1', target: 'llm_1', kind: 'data', source_handle: 'output:result', target_handle: 'input:user_prompt_template' },
    { source: 'llm_1', target: 'end_1', kind: 'data', source_handle: 'output:response', target_handle: 'input:output_variable' },
  ];
  return definition;
}

export function definitionToFlow(definition: WorkflowDefinition) {
  const nodes: WorkflowCanvasNode[] = definition.nodes.map((node, index) => {
    const type = node.component;
    if (!isKnownComponent(type)) throw new Error(`unknown workflow component ${type}`);
    const component = workflowComponentFor(type);
    if (!Array.isArray(node.outputs)) throw new Error(`workflow component ${node.id} is missing outputs`);
    const position = node.position || positionFor(type, index);
    const data: WorkflowCanvasData = {
      ...clone(node.template || {}),
      input_bindings: clone(node.bindings?.inputs || {}),
      input_segments: clone(node.bindings?.segments || {}),
      output_ports: clone(node.outputs),
      runtime_type: type,
      title: node.display_name || component?.title || type,
      description: component?.description || '',
      position,
    };
    return { id: node.id, type: 'workflowNode', position, data };
  });
  const nodeIDs = new Set(nodes.map((node) => node.id));
  const edges: WorkflowCanvasEdge[] = definition.edges
    .filter((edge) => nodeIDs.has(edge.source) && nodeIDs.has(edge.target))
    .map((edge) => (Object.assign({id:`edge_${edge.source}_${edge.target}_${edge.source_handle||edge.target_handle||``}`,source:edge.source,target:edge.target,type:`default`,animated:false}, edge.label?{label:edge.label}:{}, edge.source_handle?{sourceHandle:edge.source_handle}:{}, edge.target_handle?{targetHandle:edge.target_handle}:{})));
  return { nodes, edges };
}

function canvasOutputPorts(data: WorkflowCanvasData): WorkflowOutputPortDefinition[] {
  if (data.runtime_type === 'start') {
    const variables = Array.isArray(data.variables) ? data.variables : [];
    return variables.flatMap((item, index) => {
      if (!item || typeof item !== 'object') return [];
      const variable = item as Record<string, unknown>;
      const name = String(variable.name || '').trim();
      if (!name) return [];
      const identity = String(variable.id || `input-${index + 1}`).trim();
      return [{
        id: `output:${identity}`,
        display_name: name,
        data_type: String(variable.type || 'string'),
      }];
    });
  }
  if (!Array.isArray(data.output_ports)) throw new Error('workflow component is missing output_ports');
  return data.output_ports
    .filter((port): port is Record<string, unknown> => Boolean(port && typeof port === 'object'))
    .map((port, index) => ({
      id: String(port.id || `output:${index + 1}`),
      display_name: String(port.display_name || port.variable || port.id || `输出${index + 1}`),
      data_type: String(port.data_type || 'any'),
    }));
}

export function flowToDefinition(nodes: WorkflowCanvasNode[], edges: WorkflowCanvasEdge[]): WorkflowDefinition {
  const persisted = nodes.filter((node) => isKnownComponent(String(node.data?.runtime_type)));
  const executableIDs = new Set(
    persisted.filter((node) => EXECUTABLE_NODE_TYPE_SET.has(String(node.data?.runtime_type))).map((node) => node.id)
  );
  return {
    nodes: persisted.map((node) => {
      const data = node.data || ({} as WorkflowCanvasData);
      const type = String(data.runtime_type) as RuntimeNodeType;
      const { runtime_type: _runtimeType, title, description: _description, position: _position, input_bindings, input_segments, output_ports: _outputPorts, ui_collapsed: _collapsed, ui_visible_fields: _visibleFields, ...template } = data;
      return {
        id: node.id,
        component: type,
        display_name: String(title || getNodeTitle(type)),
        template,
        bindings: {
          inputs: clone((input_bindings || {}) as WorkflowInputBindings),
          segments: clone((input_segments || {}) as WorkflowInputSegments),
        },
        outputs: canvasOutputPorts(data),
        position: { x: node.position.x, y: node.position.y },
      };
    }),
    edges: edges
      .filter((edge) => executableIDs.has(String(edge.source)) && executableIDs.has(String(edge.target)))
      .map((edge): RuntimeEdge => {
        const result: RuntimeEdge = {
          source: String(edge.source),
          target: String(edge.target),
          kind:
            String(edge.sourceHandle || '').includes('control') ||
            String(edge.targetHandle || '').includes('control')
              ? 'control'
              : 'data',
        };
        if (edge.label) result.label = String(edge.label);
        if (edge.sourceHandle) result.source_handle = String(edge.sourceHandle);
        if (edge.targetHandle) result.target_handle = String(edge.targetHandle);
        return result;
      }),
  };
}

export function parseWorkflowDefinition(raw?: string): WorkflowDefinition {
  if (!raw?.trim()) return createDefaultWorkflowDefinition();
  const definition = JSON.parse(raw) as WorkflowDefinition;
  if (!Array.isArray(definition.nodes) || !Array.isArray(definition.edges)) throw new Error('workflow definition requires nodes and edges');
  return definition;
}

export function validateWorkflowDefinition(definition: WorkflowDefinition): string[] {
  const errors: string[] = [];
  const ids = new Set<string>();
  let starts = 0;
  let ends = 0;
  for (const node of definition.nodes) {
    if (ids.has(node.id)) errors.push(`节点 ID 重复: ${node.id}`);
    ids.add(node.id);
    if (!isKnownComponent(node.component)) errors.push(`不支持的 Component: ${node.component}`);
    if (node.component === 'start') starts += 1;
    if (node.component === 'end') ends += 1;
    if (!node.template || typeof node.template !== 'object') errors.push(`Component ${node.id} 缺少 template`);
  }
  if (starts !== 1) errors.push('工作流必须有且只有一个 start Component');
  if (ends < 1) errors.push('工作流至少需要一个 end Component');
  const edgeKeys = new Set<string>();
  for (const edge of definition.edges) {
    if (!ids.has(edge.source) || !ids.has(edge.target)) errors.push(`连线引用了不存在的 Component: ${edge.source} -> ${edge.target}`);
    const key = `${edge.source}:${edge.source_handle || ''}->${edge.target}:${edge.target_handle || ''}`;
    if (edgeKeys.has(key)) errors.push(`重复连线: ${key}`);
    edgeKeys.add(key);
  }
  return errors;
}

export function collectInputVariables(definition: WorkflowDefinition): string[] {
  const start = definition.nodes.find((node) => node.component === 'start');
  const variables = start?.template?.variables;
  if (!Array.isArray(variables)) return [];
  return variables
    .map((variable) => (variable && typeof variable === 'object' ? String((variable as Record<string, unknown>).name || '') : ''))
    .filter(Boolean);
}

export function getNodeTitle(type: RuntimeNodeType) {
  return workflowComponentFor(type)?.title || type;
}

export function getNodeDescription(type: RuntimeNodeType) {
  return workflowComponentFor(type)?.description || '';
}
