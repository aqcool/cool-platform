import type { WorkflowCanvasData } from './types';

export type WorkflowPortDataType =
  | 'string'
  | 'number'
  | 'boolean'
  | 'object'
  | 'array'
  | 'model'
  | 'tool'
  | 'control'
  | 'any';

export interface WorkflowPortPresentation {
  id?: string;
  label: string;
  variable: string;
  dataType: WorkflowPortDataType;
  /** Stable authoring field consumed by input_bindings. */
  bindingField?: string;
  bindingMode?: 'reference' | 'template';
  bindingRequired?: boolean;
  multiple?: boolean;
}

export interface WorkflowFieldPresentation {
  label: string;
  value: string;
  /** Validation is enforced by the authoring/runtime gate; no decorative `*`. */
  required?: boolean;
  /** Concise field help rendered on demand, never as permanent instructional copy. */
  info?: string;
  /** Secondary authoring control, collapsed until the user asks for it. */
  advanced?: boolean;
  mono?: boolean;
  field?: string;
  control?:
    | 'text'
    | 'number'
    | 'textarea'
    | 'variable'
    | 'select'
    | 'model'
    | 'asset'
    | 'collection'
    | 'switch'
    | 'config'
    | 'readonly';
  options?: Array<{ label: string; value: string }>;
  assetKind?: 'knowledge' | 'database' | 'plugin' | 'tool' | 'workflow';
  parentField?: string;
  valueType?: 'string' | 'number' | 'boolean';
  placeholder?: string;
  min?: number;
  max?: number;
  step?: number;
  multiline?: boolean;
  multiple?: boolean;
  inputPort?: WorkflowPortPresentation;
  collection?: WorkflowCollectionPresentation;
}

export interface WorkflowCollectionColumn {
  field: string;
  label: string;
  control: 'text' | 'number' | 'variable' | 'template' | 'select';
  options?: Array<{ label: string; value: string }>;
  placeholder?: string;
  bindingKey?: string;
  valueType?: 'string' | 'number';
  mono?: boolean;
  multiline?: boolean;
  mirrorIfEmpty?: string[];
}

export interface WorkflowCollectionPresentation {
  field: string;
  itemLabel: string;
  addLabel: string;
  emptyText?: string;
  identityField?: string;
  identityPrefix: string;
  identityMirrorFields?: string[];
  defaultItem: Record<string, unknown>;
  columns: WorkflowCollectionColumn[];
}

export interface WorkflowNodePresentation {
  size: 'compact' | 'normal' | 'wide';
  inputs: WorkflowPortPresentation[];
  fields: WorkflowFieldPresentation[];
  outputs: WorkflowPortPresentation[];
}

interface StartVariable {
  id?: string;
  name?: string;
  type?: WorkflowPortDataType;
}

interface ConditionBranch {
  id?: string;
  name?: string;
  branch?: string;
  variable?: string;
  value?: string;
}

interface AggregationEntry {
  id: string;
  key: string;
  source: string;
}

function text(value: unknown, fallback: string) {
  const nextValue = String(value ?? '').trim();
  return nextValue || fallback;
}

function numberText(value: unknown, fallback: number) {
  if (value === null || value === undefined || value === '') return String(fallback);
  return String(value);
}

function objectValueText(value: unknown, fallback: string) {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return fallback;
  const items = Object.values(value as Record<string, unknown>)
    .map(String)
    .map((item) => item.trim())
    .filter(Boolean);
  return items.length ? items.join(', ') : fallback;
}

function structuredText(value: unknown, fallback = '') {
  if (typeof value === 'string') return value;
  if (value === null || value === undefined) return fallback;
  try {
    return JSON.stringify(value, null, 2);
  } catch {
    return fallback;
  }
}

function normalizePortType(value: unknown): WorkflowPortDataType {
  const normalized = String(value || '').toLowerCase();
  if (
    normalized === 'string' ||
    normalized === 'number' ||
    normalized === 'boolean' ||
    normalized === 'object' ||
    normalized === 'array' ||
    normalized === 'model' ||
    normalized === 'tool' ||
    normalized === 'control'
  ) {
    return normalized;
  }
  return 'any';
}

function collectTemplateVariables(value: unknown): string[] {
  if (typeof value === 'string') {
    return Array.from(value.matchAll(/\{\{\.([A-Za-z_][A-Za-z0-9_]*)\}\}/g))
      .map((match) => match[1])
      .filter((name): name is string => Boolean(name));
  }
  if (Array.isArray(value)) return value.flatMap(collectTemplateVariables);
  if (value && typeof value === 'object') {
    return Object.values(value as Record<string, unknown>).flatMap(collectTemplateVariables);
  }
  return [];
}

function templateFieldPort(
  value: unknown,
  field: string,
  fallback = '',
  label = '模板变量',
  dataType: WorkflowPortDataType = 'string'
): WorkflowPortPresentation {
  const variables = collectTemplateVariables(value).filter(
    (name, index, values) => values.indexOf(name) === index
  );
  if (!variables.length && fallback) variables.push(fallback);
  return {
    id: `input:${field}`,
    label,
    variable: variables.join(', ') || '未绑定',
    dataType,
    bindingField: field,
    bindingMode: 'template',
    bindingRequired: variables.length > 0,
    multiple: true,
  };
}

function variableFieldPort(
  value: unknown,
  field: string,
  label: string,
  dataType: WorkflowPortDataType = 'any'
): WorkflowPortPresentation {
  const variable = text(value, '');
  return {
    id: `input:${field}`,
    label,
    variable: variable || '未绑定',
    dataType,
    bindingField: field,
    bindingMode: 'reference',
    bindingRequired: Boolean(variable),
  };
}

function mappingInputPorts(
  value: unknown,
  field: string,
  label: string
): WorkflowPortPresentation[] {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return [];
  return Object.entries(value as Record<string, unknown>)
    .filter(([target]) => target.trim())
    .map(([target, source]) =>
      variableFieldPort(source, `${field}.${target}`, `${label} · ${target}`, 'any')
    );
}

function stringList(value: unknown): string[] {
  if (!Array.isArray(value)) return [];
  return value
    .map(String)
    .map((item) => item.trim())
    .filter(Boolean);
}

function aggregationEntries(value: unknown): AggregationEntry[] {
  if (!Array.isArray(value)) return [];
  return value.map((item, index) => {
    if (item && typeof item === 'object') {
      const entry = item as Record<string, unknown>;
      return {
        id: text(entry.id, `aggregate-input-${index + 1}`),
        key: text(entry.key, ''),
        source: text(entry.source, ''),
      };
    }
    const source = text(item, '');
    return { id: `aggregate-input-${index + 1}`, key: source, source };
  });
}

function mappingKeys(value: unknown): string[] {
  if (!value || typeof value !== 'object' || Array.isArray(value)) return [];
  return Object.keys(value as Record<string, unknown>)
    .map((item) => item.trim())
    .filter(Boolean);
}

function variablePorts(
  variables: string[],
  label: string,
  dataType: WorkflowPortDataType = 'any',
  field = 'input',
  multiple = false
): WorkflowPortPresentation[] {
  const normalized = variables
    .filter((name, index, values) => values.indexOf(name) === index)
    .map((variable) => variable.trim())
    .filter(Boolean);
  return [
    {
      id: `input:${field}`,
      label,
      variable: normalized.join(', ') || '未绑定',
      dataType,
      bindingField: field,
      bindingMode: 'reference',
      bindingRequired: normalized.length > 0,
      multiple: multiple || normalized.length > 1,
    },
  ];
}

function persistedOutputPortID(data: WorkflowCanvasData, index: number, fallback: string): string {
  const directIDs = Array.isArray(data.output_port_ids) ? data.output_port_ids.map(String) : [];
  const directID = directIDs[index]?.trim();
  if (directID) return `output:${directID}`;
  const declarations = Array.isArray(data.output_ports) ? data.output_ports : [];
  const declaration = declarations[index];
  if (declaration && typeof declaration === 'object') {
    const declaredID = String((declaration as Record<string, unknown>).id || '').trim();
    if (declaredID) return declaredID;
  }
  return fallback;
}

function conditionOutputs(data: WorkflowCanvasData): WorkflowPortPresentation[] {
  const conditions = (data.conditions as ConditionBranch[] | undefined) || [];
  const defaultBranch = text(data.default_branch, 'else');
  const outputs = conditions.map((condition, index) => {
    const label = text(condition.name, `条件 ${index + 1}`);
    return {
      id: text(condition.branch, label),
      label,
      variable: '匹配时',
      dataType: 'control' as const,
    };
  });
  if (!outputs.some((output) => output.id === defaultBranch)) {
    outputs.push({
      id: defaultBranch,
      label: defaultBranch,
      variable: '默认',
      dataType: 'control',
    });
  }
  return outputs;
}

function classifierOutputs(data: WorkflowCanvasData): WorkflowPortPresentation[] {
  const classes =
    (data.classes as Array<{ id?: string; branch?: string; name?: string }> | undefined) || [];
  const defaultClass = text(data.default_class, 'else');
  const outputs = classes
    .map((item, index) => ({
      id: text(item.branch || item.id || item.name, `classifier-branch-${index + 1}`),
      label: text(item.name, `分类 ${index + 1}`),
      variable: '命中时',
      dataType: 'control' as const,
    }))
    .filter((item, index, values) => values.findIndex((value) => value.id === item.id) === index);
  if (!outputs.some((output) => output.id === defaultClass)) {
    outputs.push({
      id: defaultClass,
      label: defaultClass,
      variable: '默认',
      dataType: 'control',
    });
  }
  return [
    ...outputs,
    {
      id: persistedOutputPortID(data, 0, 'output:classification'),
      label: '分类结果',
      variable: text(data.output_variable, 'classification'),
      dataType: 'string',
    },
  ];
}

function controlOutputs(data: WorkflowCanvasData): WorkflowPortPresentation[] {
  if (data.runtime_type === 'condition') return conditionOutputs(data);
  if (data.runtime_type === 'question_classifier') return classifierOutputs(data);
  if (data.runtime_type === 'loop') {
    const outputs: WorkflowPortPresentation[] = [
      {
        id: 'body',
        label: '循环体',
        variable: '逐项执行',
        dataType: 'control',
      },
      { id: 'done', label: '完成', variable: '结束后', dataType: 'control' },
      {
        id: 'output:item',
        label: '当前项',
        variable: text(
          data.current_item_variable,
          'loop_item'
        ),
        dataType: 'any',
      },
      {
        id: 'output:index',
        label: '索引',
        variable: 'loop_index',
        dataType: 'number',
      },
    ];
    return outputs;
  }
  return [];
}

function genericOutputs(data: WorkflowCanvasData): WorkflowPortPresentation[] {
  const outputTypes: Partial<Record<WorkflowCanvasData['runtime_type'], WorkflowPortDataType>> = {
    knowledge_retrieval: 'array',
    code: 'any',
    http: 'object',
    variable_assign: 'any',
    text_processor: 'string',
    prompt_template: 'string',
    database: 'array',
    plugin: 'object',
    sub_workflow: 'object',
    variable_aggregator: 'object',
    json_stringify: 'string',
    json_parser: 'object',
    knowledge_indexer: 'object',
    knowledge_deleter: 'object',
    agent: 'string',
  };
  const fallbackNames: Partial<Record<WorkflowCanvasData['runtime_type'], string>> = {
    knowledge_retrieval: 'knowledge_context',
    code: 'result',
    http: 'response',
    text_processor: 'text_result',
    prompt_template: 'prompt',
    database: 'database_result',
    plugin: 'plugin_result',
    sub_workflow: 'output',
    variable_aggregator: 'aggregated',
    json_stringify: 'json_str',
    json_parser: 'parsed',
    knowledge_indexer: 'index_result',
    knowledge_deleter: 'delete_result',
    agent: 'answer',
  };

  if (data.runtime_type === 'code') {
    const variables = stringList(data.output_variables).length
      ? stringList(data.output_variables)
      : [fallbackNames.code || 'result'];
    return variables.map((variable, index) => ({
      id: persistedOutputPortID(data, index, `output:code-${index + 1}`),
      label: '输出',
      variable,
      dataType: 'any',
    }));
  }
  if (data.runtime_type === 'variable_assign') {
    const assignments = Array.isArray(data.assignments) ? data.assignments : [];
    const targets = assignments
      .map((item) => {
        if (!item || typeof item !== 'object') return '';
        const assignment = item as Record<string, unknown>;
        const variable = text(assignment.target_variable || assignment.variable, '');
        return variable ? { assignment, variable } : undefined;
      })
      .filter((item): item is { assignment: Record<string, unknown>; variable: string } =>
        Boolean(item)
      );
    return targets.map(({ assignment, variable }, index) => {
      const assignmentID = String(assignment?.id || '').trim();
      return {
        id: persistedOutputPortID(
          data,
          index,
          assignmentID ? `output:${assignmentID}` : `output:assignment-${index + 1}`
        ),
        label: '赋值结果',
        variable,
        dataType: 'any' as const,
      };
    });
  }
  if (data.runtime_type === 'sub_workflow') {
    const outputs = mappingKeys(data.output_variables);
    return (outputs.length ? outputs : ['sub_workflow_output']).map((variable, index) => ({
      id: persistedOutputPortID(data, index, `output:sub-workflow-${index + 1}`),
      label: '工作流输出',
      variable,
      dataType: 'any',
    }));
  }
  if (data.runtime_type === 'break' || data.runtime_type === 'continue') return [];

  const outputType =
    data.runtime_type === 'text_processor' && data.operation === 'split'
      ? 'array'
      : outputTypes[data.runtime_type] || 'any';

  return [
    {
      id: persistedOutputPortID(data, 0, 'output:primary'),
      label: '输出',
      variable: text(data.output_variable, fallbackNames[data.runtime_type] || 'output'),
      dataType: outputType,
    },
  ];
}

function genericInputs(data: WorkflowCanvasData): WorkflowPortPresentation[] {
  switch (data.runtime_type) {
    case 'break':
    case 'continue':
      return [{ id: 'control:trigger', label: '执行', variable: '控制流', dataType: 'control' }];
    case 'knowledge_retrieval':
      return variablePorts([text(data.query_variable, '')], '查询变量', 'string', 'query_variable');
    case 'knowledge_indexer':
      return [
        variableFieldPort(data.content_variable, 'content_variable', '内容变量', 'string'),
        templateFieldPort(data.item_title, 'item_title', '', '内容标题变量'),
      ];
    case 'knowledge_deleter':
      if (Number(data.item_id || 0) > 0) {
        return [{ id: 'control:trigger', label: '执行', variable: '控制流', dataType: 'control' }];
      }
      return variablePorts(
        [text(data.item_id_variable, '')],
        '文档变量',
        'string',
        'item_id_variable'
      );
    case 'json_stringify':
      return variablePorts([text(data.input_variable, '')], '输入变量', 'object', 'input_variable');
    case 'json_parser':
      return variablePorts([text(data.input_variable, '')], '输入变量', 'string', 'input_variable');
    case 'text_processor': {
      const operation = text(data.operation, 'concat');
      const template = text(data.template, '');
      if (
        operation === 'template' ||
        ((operation === 'concat' || operation === 'join') && template)
      ) {
        return [templateFieldPort(data.template, 'template', '', '模板变量')];
      }
      if (operation === 'concat' || operation === 'join') {
        return variablePorts(
          stringList(data.input_variables),
          '文本输入',
          'string',
          'input_variables',
          true
        );
      }
      return [variableFieldPort(data.input_variable, 'input_variable', '文本输入', 'string')];
    }
    case 'http':
      return [
        templateFieldPort(data.url, 'url', '', '地址变量'),
        templateFieldPort(data.headers, 'headers', '', '请求头变量', 'object'),
        templateFieldPort(data.body, 'body', '', '请求体变量'),
      ];
    case 'code': {
      const ports = mappingInputPorts(data.input_variables, 'input_variables', '代码输入');
      return ports.length
        ? ports
        : [variableFieldPort('', 'input_variables.query', '代码输入 · query', 'any')];
    }
    case 'database':
      return [templateFieldPort(data.filter, 'filter', '', '运行参数变量')];
    case 'plugin':
      return [templateFieldPort(data.parameters, 'parameters', '', '参数变量')];
    case 'sub_workflow': {
      const ports = mappingInputPorts(data.input_variables, 'input_variables', '工作流输入');
      return ports.length
        ? ports
        : [variableFieldPort('', 'input_variables.query', '工作流输入 · query', 'any')];
    }
    case 'variable_aggregator': {
      const entries = aggregationEntries(data.variables);
      const normalizedEntries = entries.length
        ? entries
        : [{ id: 'aggregate-input-1', key: 'item_1', source: '' }];
      return normalizedEntries.map((entry, index) =>
        variableFieldPort(
          entry.source,
          `variables.${entry.id}`,
          entry.key ? `聚合项 · ${entry.key}` : `聚合项 ${index + 1}`,
          'any'
        )
      );
    }
    case 'variable_assign': {
      const assignments =
        Array.isArray(data.assignments) && data.assignments.length
          ? data.assignments
          : [
              {
                id: 'assignment-1',
                target_variable: 'result',
                source_variable: '',
                expression: '',
              },
            ];
      return assignments.flatMap((item, index) => {
        if (!item || typeof item !== 'object') return [];
        const assignment = item as Record<string, unknown>;
        const assignmentID = text(assignment.id, `assignment-${index + 1}`);
        const sourcePort = variableFieldPort(
          assignment.source_variable,
          `assignments.${assignmentID}.source_variable`,
          `来源变量 ${index + 1}`
        );
        const expressionPort = templateFieldPort(
          assignment.expression || assignment.value,
          `assignments.${assignmentID}.expression`,
          '',
          `表达式变量 ${index + 1}`
        );
        return expressionPort.bindingRequired ? [sourcePort, expressionPort] : [sourcePort];
      });
    }
    default:
      return [];
  }
}

function genericFields(
  data: WorkflowCanvasData,
  inputPorts: WorkflowPortPresentation[]
): WorkflowFieldPresentation[] {
  const inputPort = inputPorts[0];
  const portFor = (field: string) => inputPorts.find((port) => port.bindingField === field);
  switch (data.runtime_type) {
    case 'knowledge_retrieval':
      return [
        {
          label: '知识库',
          value: data.knowledge_id ? String(data.knowledge_id) : '',
          field: 'knowledge_id',
          control: 'asset',
          assetKind: 'knowledge',
          valueType: 'number',
          required: true,
        },
        {
          label: '查询变量',
          value: text(data.query_variable, ''),
          field: 'query_variable',
          control: 'variable',
          mono: true,
          inputPort,
          required: true,
          info: '从已连接的上游节点选择查询内容。',
        },
        {
          label: 'Top K',
          advanced: true,
          value: numberText(data.top_k, 5),
          field: 'top_k',
          control: 'number',
          min: 1,
          step: 1,
        },
      ];
    case 'code':
      return [
        {
          label: '语言',
          value: text(data.language, 'python'),
          field: 'language',
          control: 'select',
          options: [
            { label: 'Python', value: 'python' },
            { label: 'JavaScript', value: 'javascript' },
          ],
        },
        { label: '代码与变量', value: '编辑', control: 'config' },
      ];
    case 'http':
      return [
        {
          label: '方法',
          value: text(data.method, 'GET'),
          field: 'method',
          control: 'select',
          options: ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'].map((value) => ({
            label: value,
            value,
          })),
        },
        {
          label: '地址',
          value: text(data.url, ''),
          field: 'url',
          control: 'textarea',
          multiline: false,
          placeholder: 'https://api.example.com；按 / 插入上游变量',
          mono: true,
          inputPort: portFor('url'),
          required: true,
          info: '可以输入固定地址，也可以按 / 插入上游变量。',
        },
        {
          label: '超时（秒）',
          advanced: true,
          value: numberText(data.timeout, 30),
          field: 'timeout',
          control: 'number',
          min: 1,
          step: 1,
        },
        ...(text(data.method, 'GET') !== 'GET'
          ? [
              {
                label: '请求体',
                value: text(data.body, ''),
                field: 'body',
                control: 'textarea' as const,
                placeholder: '输入 JSON，按 / 插入上游变量',
                inputPort: portFor('body'),
              },
            ]
          : []),
        {
          label: '请求头',
          value: Object.keys(
            data.headers && typeof data.headers === 'object' && !Array.isArray(data.headers)
              ? (data.headers as Record<string, unknown>)
              : {}
          ).length
            ? '管理请求头'
            : '添加请求头',
          control: 'config',
        },
        {
          label: '输出名称',
          advanced: true,
          value: text(data.output_variable, 'response'),
          field: 'output_variable',
          control: 'text',
          mono: true,
        },
      ];
    case 'variable_assign':
      return [
        {
          label: '赋值',
          value: String(Array.isArray(data.assignments) ? data.assignments.length : 0),
          control: 'collection',
          collection: {
            field: 'assignments',
            itemLabel: '赋值',
            addLabel: '添加赋值',
            emptyText: '添加一个上下文变量或表达式输出',
            identityPrefix: 'assignment',
            defaultItem: { target_variable: '', source_variable: '', expression: '' },
            columns: [
              {
                field: 'target_variable',
                label: '输出名称',
                control: 'text',
                placeholder: '例如 result',
                mono: true,
              },
              {
                field: 'source_variable',
                label: '上下文来源',
                control: 'variable',
                bindingKey: 'assignments.{id}.source_variable',
                placeholder: '按 / 选择上游变量',
              },
              {
                field: 'expression',
                label: '表达式',
                control: 'template',
                bindingKey: 'assignments.{id}.expression',
                placeholder: '输入文字，按 / 插入上下文变量',
              },
            ],
          },
        },
      ];
    case 'text_processor':
      return [
        {
          label: '操作',
          value: text(data.operation, 'concat'),
          field: 'operation',
          control: 'select',
          options: [
            { label: '拼接', value: 'concat' },
            { label: '分割', value: 'split' },
            { label: '替换', value: 'replace' },
            { label: '模板', value: 'template' },
          ],
        },
        ...(text(data.operation, 'concat') === 'template'
          ? [
              {
                label: '模板',
                value: text(data.template, ''),
                field: 'template',
                control: 'textarea' as const,
                placeholder: '输入文本，按 / 插入上下文变量',
                inputPort: portFor('template'),
              },
            ]
          : []),
        ...(text(data.operation, 'concat') === 'split'
          ? [
              {
                label: '输入',
                value: text(data.input_variable, ''),
                field: 'input_variable',
                control: 'variable' as const,
                placeholder: '按 / 选择文本变量',
                inputPort: portFor('input_variable'),
              },
              {
                label: '分隔符',
                value: text(data.separator, ','),
                field: 'separator',
                control: 'text' as const,
                placeholder: ',',
              },
            ]
          : []),
        ...(text(data.operation, 'concat') === 'replace'
          ? [
              {
                label: '输入',
                value: text(data.input_variable, ''),
                field: 'input_variable',
                control: 'variable' as const,
                placeholder: '按 / 选择文本变量',
                inputPort: portFor('input_variable'),
              },
              {
                label: '查找',
                value: text(data.search, ''),
                field: 'search',
                control: 'text' as const,
              },
              {
                label: '替换为',
                value: text(data.replacement, ''),
                field: 'replacement',
                control: 'text' as const,
              },
            ]
          : []),
        ...(text(data.operation, 'concat') === 'concat' || text(data.operation, 'concat') === 'join'
          ? [
              {
                label: '输入',
                value: stringList(data.input_variables).join(', '),
                field: 'input_variables',
                control: 'variable' as const,
                multiple: true,
                placeholder: '按 / 选择一个或多个上游变量',
                inputPort: portFor('input_variables'),
              },
              {
                label: '分隔符',
                value: text(data.separator, '\\n'),
                field: 'separator',
                control: 'text' as const,
                placeholder: '\\n',
              },
            ]
          : []),
      ];
    case 'prompt_template':
      return [
        {
          label: '模板',
          value: text(data.template, '{{.query}}'),
          field: 'template',
          control: 'textarea',
          mono: true,
          placeholder: '例如：请根据 {{.context}} 回答 {{.query}}',
          inputPort,
        },
        {
          label: '输出变量',
          advanced: true,
          value: text(data.output_variable, 'prompt'),
          field: 'output_variable',
          control: 'text',
          mono: true,
          placeholder: 'prompt',
        },
      ];
    case 'variable_aggregator':
      return [
        {
          label: '聚合项',
          value: String(Array.isArray(data.variables) ? data.variables.length : 0),
          control: 'collection',
          collection: {
            field: 'variables',
            itemLabel: '聚合项',
            addLabel: '添加聚合项',
            emptyText: '添加要汇合的上下文变量',
            identityPrefix: 'aggregate-input',
            defaultItem: { key: '', source: '' },
            columns: [
              {
                field: 'key',
                label: '结果字段',
                control: 'text',
                placeholder: '例如 context',
                mono: true,
              },
              {
                field: 'source',
                label: '上下文来源',
                control: 'variable',
                bindingKey: 'variables.{id}',
                placeholder: '按 / 选择上游变量',
              },
            ],
          },
        },
        {
          label: '输出名称',
          advanced: true,
          value: text(data.output_variable, 'aggregated'),
          field: 'output_variable',
          control: 'text',
          mono: true,
        },
      ];
    case 'json_stringify':
    case 'json_parser':
      return [
        {
          label: '输入变量',
          value: text(data.input_variable, ''),
          mono: true,
          field: 'input_variable',
          control: 'variable',
          inputPort,
        },
      ];
    case 'database':
      return [
        {
          label: '数据库',
          value: data.database_id ? String(data.database_id) : '',
          field: 'database_id',
          control: 'asset',
          assetKind: 'database',
          valueType: 'number',
          required: true,
        },
        {
          label: '操作',
          value: text(data.operation, 'query'),
          field: 'operation',
          control: 'select',
          options: [
            { label: '查询', value: 'query' },
            { label: '新增', value: 'insert' },
            { label: '更新', value: 'update' },
            { label: '删除', value: 'delete' },
          ],
        },
        {
          label: '运行参数',
          value: text(data.filter, ''),
          field: 'filter',
          control: 'textarea',
          placeholder: '输入筛选或写入参数，按 / 插入上游变量',
          inputPort: portFor('filter'),
        },
        {
          label: '输出名称',
          advanced: true,
          value: text(data.output_variable, 'database_result'),
          field: 'output_variable',
          control: 'text',
          mono: true,
        },
      ];
    case 'plugin':
      return [
        {
          label: '插件',
          value: data.plugin_id ? String(data.plugin_id) : '',
          field: 'plugin_id',
          control: 'asset',
          assetKind: 'plugin',
          valueType: 'number',
          required: true,
        },
        {
          label: '工具',
          value: data.tool_id ? String(data.tool_id) : '',
          field: 'tool_id',
          control: 'asset',
          assetKind: 'tool',
          parentField: 'plugin_id',
          valueType: 'number',
          required: true,
        },
        {
          label: '调用参数',
          value: structuredText(data.parameters, '{}'),
          field: 'parameters',
          control: 'textarea',
          placeholder: '输入 JSON，按 / 插入上游变量',
          inputPort: portFor('parameters'),
        },
        {
          label: '输出名称',
          advanced: true,
          value: text(data.output_variable, 'plugin_result'),
          field: 'output_variable',
          control: 'text',
          mono: true,
        },
      ];
    case 'sub_workflow':
      return [
        {
          label: '工作流',
          value: data.workflow_id ? String(data.workflow_id) : '',
          field: 'workflow_id',
          control: 'asset',
          assetKind: 'workflow',
          valueType: 'number',
          required: true,
        },
        {
          label: '变量映射',
          value: objectValueText(data.input_variables, '编辑'),
          control: 'config',
        },
      ];
    case 'knowledge_indexer':
      return [
        {
          label: '知识库',
          value: data.knowledge_id ? String(data.knowledge_id) : '',
          field: 'knowledge_id',
          control: 'asset',
          assetKind: 'knowledge',
          valueType: 'number',
          required: true,
        },
        {
          label: '内容变量',
          value: text(data.content_variable, ''),
          mono: true,
          field: 'content_variable',
          control: 'variable',
          inputPort: portFor('content_variable'),
          required: true,
        },
        {
          label: '内容标题',
          advanced: true,
          value: text(data.item_title, ''),
          field: 'item_title',
          control: 'textarea',
          multiline: false,
          placeholder: '可选；按 / 插入上游变量',
          inputPort: portFor('item_title'),
        },
      ];
    case 'knowledge_deleter':
      return [
        {
          label: '知识库',
          value: data.knowledge_id ? String(data.knowledge_id) : '',
          field: 'knowledge_id',
          control: 'asset',
          assetKind: 'knowledge',
          valueType: 'number',
          required: true,
        },
        ...(Number(data.item_id || 0) > 0
          ? [
              {
                label: '内容 ID',
                value: String(Number(data.item_id)),
                mono: true,
                field: 'item_id',
                control: 'number' as const,
                min: 0,
              },
            ]
          : [
              {
                label: '文档变量',
                value: text(data.item_id_variable, ''),
                mono: true,
                field: 'item_id_variable',
                control: 'variable' as const,
                inputPort,
              },
            ]),
      ];
    case 'break':
      return [{ label: '控制', value: '跳出当前循环' }];
    case 'continue':
      return [{ label: '控制', value: '进入下一轮' }];
    default:
      return [];
  }
}

export function resolveWorkflowNodePresentation(
  data: WorkflowCanvasData
): WorkflowNodePresentation {
  if (data.runtime_type === 'start') {
    const variables = (data.variables as StartVariable[] | undefined) || [];
    const validVariables = variables.filter((variable) => variable.name);
    return {
      size: 'normal',
      inputs: [],
      fields: [
        {
          label: '输入变量',
          value: String(validVariables.length),
          control: 'collection',
          collection: {
            field: 'variables',
            itemLabel: '输入',
            addLabel: '添加输入',
            emptyText: '添加工作流接收的第一个输入',
            identityPrefix: 'input',
            defaultItem: { name: '', type: 'string', source: '' },
            columns: [
              {
                field: 'name',
                label: '名称',
                control: 'text',
                placeholder: '例如 query',
                mono: true,
                mirrorIfEmpty: ['source'],
              },
              {
                field: 'type',
                label: '类型',
                control: 'select',
                options: [
                  { label: '字符串', value: 'string' },
                  { label: '数字', value: 'number' },
                  { label: '布尔', value: 'boolean' },
                  { label: '对象', value: 'object' },
                  { label: '数组', value: 'array' },
                ],
              },
            ],
          },
        },
      ],
      outputs: validVariables.length
        ? validVariables.map((variable, index) => ({
            id: `output:${text(variable.id, `input-${index + 1}`)}`,
            label: '运行输入',
            variable: text(variable.name, 'query'),
            dataType: normalizePortType(variable.type || 'string'),
          }))
        : [],
    };
  }

  if (data.runtime_type === 'llm' || data.runtime_type === 'agent') {
    const systemPromptPort = templateFieldPort(data.system_prompt, 'system_prompt', '', '系统指令');
    const promptPort = templateFieldPort(
      data.user_prompt_template,
      'user_prompt_template',
      '',
      '运行输入'
    );
    return {
      size: 'normal',
      inputs: [systemPromptPort, promptPort],
      fields: [
        {
          label: '模型',
			value: text(data.model_ref, ''),
			field: 'model_ref',
			control: 'model',
			required: true,
			info: '选择当前租户能力集成中的模型。',
        },
        {
          label: '系统指令',
          value: text(data.system_prompt, ''),
          field: 'system_prompt',
          control: 'textarea',
          placeholder: '留空时继承 Agent；输入 / 插入上游变量',
          multiline: true,
          inputPort: systemPromptPort,
        },
        {
          label: '运行输入',
          value: text(data.user_prompt_template, ''),
          field: 'user_prompt_template',
          control: 'textarea',
          placeholder: '输入内容，按 / 插入上游变量',
          multiline: true,
          inputPort: promptPort,
          required: true,
          info: '正文可直接输入；按 / 插入上游节点产生的上下文变量。',
        },
        {
          label: '温度',
          advanced: true,
          value: numberText(data.temperature, 0.7),
          field: 'temperature',
          control: 'number',
          min: 0,
          max: 1,
          step: 0.1,
        },
        ...(data.runtime_type === 'llm'
          ? [
              {
                label: '模型思考',
                advanced: true,
                value: data.enable_thinking ? 'true' : '',
                field: 'enable_thinking',
                control: 'switch' as const,
              },
            ]
          : []),
        ...(data.runtime_type === 'agent'
          ? [
              {
                label: '工具与函数',
                advanced: true,
                value: structuredText(data.tools, '继承运行上下文工具'),
                field: 'tools',
                control: 'collection' as const,
                info: 'Agent 可调用的函数和工具；留空时继承运行上下文中的已授权能力。',
                collection: {
                  field: 'tools',
                  itemLabel: '工具',
                  addLabel: '添加工具',
                  emptyText: '未指定工具，将继承运行上下文能力',
                  identityPrefix: 'agent-tool',
                  defaultItem: { tool_id: '' },
                  columns: [
                    { field: 'tool_id', label: '工具 ID', control: 'text' as const, placeholder: '已授权工具 ID', mono: true },
                  ],
                },
              },
              {
                label: '技能',
                advanced: true,
                value: structuredText(data.skills, '继承运行上下文技能'),
                field: 'skills',
                control: 'collection' as const,
                info: 'Agent 可按需加载的技能；留空时继承运行上下文中的技能绑定。',
                collection: {
                  field: 'skills',
                  itemLabel: '技能',
                  addLabel: '添加技能',
                  emptyText: '未指定技能，将继承运行上下文技能',
                  identityPrefix: 'agent-skill',
                  defaultItem: { name: '' },
                  columns: [
                    { field: 'name', label: '技能名称', control: 'text' as const, placeholder: '已发布技能名称', mono: true },
                  ],
                },
              },
              {
                label: '最大迭代次数',
                advanced: true,
                value: numberText(data.max_iterations, 5),
                field: 'max_iterations',
                control: 'number' as const,
                min: 1,
                max: 20,
                step: 1,
              },
            ]
          : []),
      ],
      outputs: [
        {
          id: persistedOutputPortID(data, 0, 'output:primary'),
          label: '响应',
          variable: text(data.output_variable, 'answer'),
          dataType: 'string',
        },
      ],
    };
  }

  if (data.runtime_type === 'prompt_template') {
    const templatePort = templateFieldPort(data.template, 'template');
    return {
      size: 'normal',
      inputs: [templatePort],
      fields: [
        {
          label: '模板',
          value: text(data.template, ''),
          field: 'template',
          control: 'textarea',
          mono: true,
          placeholder: '例如：请根据 {{.context}} 回答 {{.query}}',
          inputPort: templatePort,
          required: true,
        },
        {
          label: '输出变量',
          advanced: true,
          value: text(data.output_variable, 'prompt'),
          field: 'output_variable',
          control: 'text',
          mono: true,
          placeholder: 'prompt',
        },
      ],
      outputs: [
        {
          id: persistedOutputPortID(data, 0, 'output:primary'),
          label: '提示词',
          variable: text(data.output_variable, 'prompt'),
          dataType: 'string',
        },
      ],
    };
  }

  if (data.runtime_type === 'end') {
    const resultPort = variableFieldPort(
      text(data.output_variable, ''),
      'output_variable',
      '结果',
      'any'
    );
    return {
      size: 'compact',
      inputs: [resultPort],
      fields: [
        {
          label: '输出变量',
          value: text(data.output_variable, ''),
          mono: true,
          field: 'output_variable',
          control: 'variable',
          placeholder: '输入 / 选择上游变量',
          inputPort: resultPort,
          required: true,
          info: '只能选择上游节点已经声明的输出端口。',
        },
      ],
      outputs: [],
    };
  }

  if (data.runtime_type === 'condition') {
    const conditions = (data.conditions as ConditionBranch[] | undefined) || [];
    const conditionInputs = conditions.flatMap((condition, index) => {
        const identity = text(condition.id || condition.branch, `condition-${index + 1}`);
        const variablePort = variableFieldPort(
          condition.variable,
          `conditions.${identity}.variable`,
          `条件变量 ${index + 1}`
        );
        const valuePort = templateFieldPort(
          condition.value,
          `conditions.${identity}.value`,
          '',
          `比较值 ${index + 1}`
        );
        return valuePort.bindingRequired ? [variablePort, valuePort] : [variablePort];
      });
    return {
      size: 'wide',
      inputs: conditionInputs.length
        ? conditionInputs
        : [{ id: 'control:trigger', label: '执行', variable: '控制流', dataType: 'control' }],
      fields: [
        {
          label: '条件',
          value: String(conditions.length),
          control: 'collection',
          required: true,
          collection: {
            field: 'conditions',
            itemLabel: '条件',
            addLabel: '添加条件',
            emptyText: '添加第一个判断条件',
            identityPrefix: 'condition-branch',
            identityMirrorFields: ['branch'],
            defaultItem: {
              name: '条件 {index}',
              variable: '',
              operator: 'equals',
              value: '',
            },
            columns: [
              {
                field: 'name',
                label: '分支名称',
                control: 'text',
                placeholder: '例如 已通过',
              },
              {
                field: 'variable',
                label: '上下文变量',
                control: 'variable',
                bindingKey: 'conditions.{id}.variable',
                placeholder: '按 / 选择上游变量',
              },
              {
                field: 'operator',
                label: '判断',
                control: 'select',
                options: [
                  { label: '等于', value: 'equals' },
                  { label: '不等于', value: 'ne' },
                  { label: '包含', value: 'contains' },
                  { label: '不包含', value: 'not_contains' },
                  { label: '大于', value: 'gt' },
                  { label: '大于等于', value: 'gte' },
                  { label: '小于', value: 'lt' },
                  { label: '小于等于', value: 'lte' },
                  { label: '为空', value: 'empty' },
                  { label: '不为空', value: 'not_empty' },
                ],
              },
              {
                field: 'value',
                label: '比较值',
                control: 'template',
                bindingKey: 'conditions.{id}.value',
                placeholder: '输入值，按 / 插入上游变量',
              },
            ],
          },
        },
        {
          label: '默认分支',
          value: text(data.default_branch, 'else'),
          field: 'default_branch',
          control: 'text',
          mono: true,
        },
      ],
      outputs: conditionOutputs(data),
    };
  }

  const branchOutputs = controlOutputs(data);
  if (branchOutputs.length) {
    const inputPort: WorkflowPortPresentation =
      data.runtime_type === 'question_classifier'
        ? variableFieldPort(
            text(data.question_variable, ''),
            'question_variable',
            '输入变量',
            'string'
          )
        : data.runtime_type === 'loop' && data.loop_type === 'while'
          ? variableFieldPort(
              text(data.initial_condition_variable || data.condition_variable, ''),
              'initial_condition_variable',
              '初始条件',
              'boolean'
            )
          : data.runtime_type === 'loop' && data.loop_type !== 'forEach'
            ? {
                id: 'control:trigger',
                label: '执行',
                variable: '控制流',
                dataType: 'control',
              }
            : variableFieldPort(
                text(data.items_variable, ''),
                'items_variable',
                '列表变量',
                'array'
              );
    let fields: WorkflowFieldPresentation[];
    if (data.runtime_type === 'question_classifier') {
      fields = [
        {
          label: '输入变量',
          value: text(data.question_variable, ''),
          mono: true,
          field: 'question_variable',
          control: 'variable',
          inputPort,
        },
        {
          label: '分类',
          value: String(Array.isArray(data.classes) ? data.classes.length : 0),
          control: 'collection',
          collection: {
            field: 'classes',
            itemLabel: '分类',
            addLabel: '添加分类',
            emptyText: '添加第一个意图分类',
            identityPrefix: 'classifier-branch',
            identityMirrorFields: ['branch'],
            defaultItem: { name: '分类 {index}', keyword: '' },
            columns: [
              {
                field: 'name',
                label: '分支名称',
                control: 'text',
                placeholder: '例如 售后咨询',
              },
              {
                field: 'keyword',
                label: '关键词',
                control: 'text',
                placeholder: '命中关键词时进入该分支',
              },
            ],
          },
        },
        {
          label: '输出名称',
          advanced: true,
          value: text(data.output_variable, 'classification'),
          field: 'output_variable',
          control: 'text',
          mono: true,
        },
        {
          label: '未命中时使用 LLM',
          advanced: true,
          value: data.use_llm ? 'true' : '',
          field: 'use_llm',
          control: 'switch',
          valueType: 'boolean',
        },
      ];
    } else if (data.loop_type === 'while') {
      fields = [
        {
          label: '初始条件',
          value: text(data.initial_condition_variable || data.condition_variable, ''),
          mono: true,
          field: 'initial_condition_variable',
          control: 'variable',
          inputPort,
        },
        {
          label: '循环体条件',
          value: text(data.loop_condition_variable, ''),
          mono: true,
          field: 'loop_condition_variable',
          control: 'variable',
          inputPort: variableFieldPort(
            text(data.loop_condition_variable, ''),
            'loop_condition_variable',
            '循环体条件',
            'boolean',
          ),
        },
        {
          label: '循环类型',
          value: 'while',
          field: 'loop_type',
          control: 'readonly',
        },
      ];
    } else if (data.loop_type === 'forEach') {
      fields = [
        {
          label: '循环类型',
          value: 'forEach',
          field: 'loop_type',
          control: 'select',
          options: [
            { label: '固定次数', value: 'for' },
            { label: '遍历列表', value: 'forEach' },
            { label: '条件循环', value: 'while' },
          ],
        },
        {
          label: '列表变量',
          value: text(data.items_variable, ''),
          mono: true,
          field: 'items_variable',
          control: 'variable',
          inputPort,
        },
        {
          label: '当前项名称',
          advanced: true,
          value: text(data.current_item_variable, 'loop_item'),
          field: 'current_item_variable',
          control: 'text',
          mono: true,
        },
        {
          label: '最多循环',
          advanced: true,
          value: numberText(data.max_iterations, 1000),
          field: 'max_iterations',
          control: 'number',
          min: 1,
          step: 1,
        },
      ];
    } else {
      fields = [
        {
          label: '循环类型',
          value: 'for',
          field: 'loop_type',
          control: 'select',
          options: [
            { label: '固定次数', value: 'for' },
            { label: '遍历列表', value: 'forEach' },
            { label: '条件循环', value: 'while' },
          ],
        },
        {
          label: '循环次数',
          value: numberText(data.iterations, 10),
          field: 'iterations',
          control: 'number',
          min: 1,
          step: 1,
        },
        {
          label: '最多循环',
          advanced: true,
          value: numberText(data.max_iterations, 1000),
          field: 'max_iterations',
          control: 'number',
          min: 1,
          step: 1,
        },
      ];
    }
    return {
      size: 'wide',
      inputs: [inputPort],
      fields,
      outputs: branchOutputs,
    };
  }

  if (data.runtime_type === 'comment') {
    return { size: 'wide', inputs: [], fields: [], outputs: [] };
  }

  const inputPorts = genericInputs(data);
  return {
    size: 'normal',
    inputs: inputPorts,
    fields: genericFields(data, inputPorts),
    outputs:
      data.runtime_type === 'break' || data.runtime_type === 'continue' ? [] : genericOutputs(data),
  };
}

export function summarizeWorkflowPorts(ports: WorkflowPortPresentation[], fallback: string) {
  if (!ports.length) return fallback;
  return (
    ports
      .map((port) => port.variable)
      .filter(Boolean)
      .join(', ') || fallback
  );
}
