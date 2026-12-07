import type { Edge, Node } from "@vue-flow/core";
import type { Component } from "vue";
import type { WorkflowComponentInput, WorkflowComponentOutput } from "@cool/api/mindcore/v1/workflow";

// 当前 typed authoring IR 可以编译到 trpc-agent-go graph 的节点。
export type TRPCExecutableNodeType =
  | "start"
  | "end"
  | "llm"
  | "agent"
  | "knowledge_retrieval"
  | "condition"
  | "http"
  | "variable_assign"
  | "code"
  | "loop"
  | "question_classifier"
  | "sub_workflow"
  | "prompt_template"
  | "text_processor"
  | "json_stringify"
  | "json_parser"
  | "plugin"
  | "database"
  | "variable_aggregator"
  | "knowledge_indexer"
  | "knowledge_deleter"
  | "break"
  | "continue";

// 可执行节点类型 — 与后端 infra/workflow registry 对齐。
export type ExecutableNodeType = TRPCExecutableNodeType;

// Canvas-only nodes are persisted for authoring, but never participate in runtime execution.
export type AnnotationNodeType = "comment" | "variable";

export type CandidateNodeType = never;

// 所有节点类型
export type RuntimeNodeType = ExecutableNodeType | AnnotationNodeType;

// 节点分类
export type NodeCategory =
  | "basic"
  | "logic"
  | "data"
  | "integration"
  | "ai"
  | "knowledge"
  | "database"
  | "developer"
  | "utility";

export interface RuntimeNode {
  id: string;
  component: RuntimeNodeType;
  display_name?: string;
  template: Record<string, unknown>;
  bindings?: {
    inputs?: WorkflowInputBindings;
    segments?: WorkflowInputSegments;
  };
  outputs?: WorkflowOutputPortDefinition[];
  position?: { x: number; y: number };
}

export interface RuntimeEdge {
  source: string;
  target: string;
  kind?: "data" | "control";
  label?: string;
  source_handle?: string;
  target_handle?: string;
}

export interface WorkflowDefinition {
  nodes: RuntimeNode[];
  edges: RuntimeEdge[];
}

export interface WorkflowVariableReference {
  source_node_id: string;
  source_port_id: string;
  display_name: string;
  data_type: string;
}

export type WorkflowTemplateSegment =
  | {
      kind: "text";
      text: string;
    }
  | {
      kind: "reference";
      reference: WorkflowVariableReference;
    };

export type WorkflowInputSegments = Record<string, WorkflowTemplateSegment[]>;

export interface WorkflowOutputPortDefinition {
  id: string;
  display_name: string;
  data_type: string;
}

export type WorkflowInputBindings = Record<string, WorkflowVariableReference[]>;

export interface WorkflowCanvasData extends Record<string, unknown> {
  runtime_type: RuntimeNodeType;
  title: string;
  description: string;
  input_bindings?: WorkflowInputBindings;
  input_segments?: WorkflowInputSegments;
  ui_visible_fields?: string[];
  position?: { x: number; y: number };
}

export type WorkflowNodeRunState =
  | "idle"
  | "pending"
  | "running"
  | "success"
  | "failed"
  | "cancelled"
  | "skipped";

/**
 * 仅用于画布反馈，不属于 Workflow definition，也不进入撤销历史。
 */
export interface WorkflowNodeFeedback {
  validationMessage?: string;
  runState?: WorkflowNodeRunState;
  durationMs?: number;
  error?: string;
}

export type WorkflowCanvasNode = Node<WorkflowCanvasData>;
export type WorkflowCanvasEdge = Edge;

// 变量定义
export interface VariableDefinition {
  id: string;
  name: string;
  type: "string" | "number" | "boolean" | "object" | "array";
  source: string; // 来源节点 ID
  sourceType: "input" | "output";
  description?: string;
}

// 运行证据结果
export interface EvidenceResult {
  runId: string;
  nodeId: string;
  status: "pending" | "running" | "success" | "failed";
  input: Record<string, unknown>;
  output: Record<string, unknown>;
  error?: string;
  duration?: number;
  startedAt?: number;
  endedAt?: number;
}

// Component 的前端投影只包含展示和默认值；Component 的业务契约来自后端目录接口。
export interface WorkflowComponentView {
  type: RuntimeNodeType;
  title: string;
  description: string;
  icon: Component;
  category: NodeCategory;
  tone: string;
  defaultData: Record<string, unknown>;
  inputs: WorkflowComponentInput[];
  outputs: WorkflowComponentOutput[];
  executable: boolean;
}
