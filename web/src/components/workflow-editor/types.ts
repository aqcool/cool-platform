import type { Edge, Node } from '@vue-flow/core';
import type { Component } from 'vue';

// 可执行节点类型 — 与后端 infra/workflow registry 对齐
export type ExecutableNodeType =
  | 'start'
  | 'end'
  | 'llm'
  | 'knowledge_retrieval'
  | 'condition'
  | 'http'
  | 'variable_assign'
  | 'code'
  | 'loop'
  | 'question_classifier'
  | 'sub_workflow'
  | 'text_processor'
  | 'json_stringify'
  | 'json_parser'
  | 'plugin'
  | 'database'
  | 'question'
  | 'input'
  | 'output'
  | 'variable_aggregator'
  | 'knowledge_indexer'
  | 'knowledge_deleter'
  | 'create_conversation'
  | 'conversation_history'
  | 'clear_conversation_history'
  | 'create_message'
  | 'batch'
  | 'break'
  | 'continue';

// 画布注解节点（保存允许，执行时跳过）
export type AnnotationNodeType = 'comment' | 'variable';

// 遗留别名（映射到 variable_assign）
export type LegacyNodeType = 'set_variable';

export type CandidateNodeType = never;

// 所有节点类型
export type RuntimeNodeType = ExecutableNodeType | AnnotationNodeType | LegacyNodeType;

// 节点分类（对齐 Coze 展示顺序）
export type NodeCategory = 'basic' | 'logic' | 'data' | 'integration' | 'ai' | 'database' | 'messaging' | 'cloud' | 'developer' | 'utility' | 'memory';

export interface RuntimeNode {
  id: string;
  type: RuntimeNodeType;
  title?: string;
  data?: Record<string, unknown>;
}

export interface RuntimeEdge {
  source: string;
  target: string;
  label?: string;
}

export interface WorkflowDefinition {
  nodes: RuntimeNode[];
  edges: RuntimeEdge[];
}

export interface WorkflowCanvasData extends Record<string, unknown> {
  runtime_type: RuntimeNodeType;
  title: string;
  description: string;
  position?: { x: number; y: number };
}

export type WorkflowCanvasNode = Node<WorkflowCanvasData>;
export type WorkflowCanvasEdge = Edge;

// 变量定义
export interface VariableDefinition {
  id: string;
  name: string;
  type: 'string' | 'number' | 'boolean' | 'object' | 'array';
  source: string; // 来源节点 ID
  sourceType: 'input' | 'output';
  description?: string;
}

// Trace 结果
export interface TraceResult {
  runId: string;
  nodeId: string;
  status: 'pending' | 'running' | 'success' | 'failed';
  input: Record<string, unknown>;
  output: Record<string, unknown>;
  error?: string;
  duration?: number;
  startedAt?: number;
  endedAt?: number;
}

// 节点注册项
export interface NodeRegistryItem {
  type: RuntimeNodeType;
  title: string;
  description: string;
  icon: Component;
  category: NodeCategory;
  tone: string;
  defaultData: Record<string, unknown>;
  executable: boolean;
}
