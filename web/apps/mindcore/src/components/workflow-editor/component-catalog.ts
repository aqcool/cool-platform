import { shallowRef } from 'vue';
import { ListWorkflowComponents, type WorkflowComponent } from '@cool/api/mindcore/v1/workflow';
import { getLucideIconComponent } from '@cool/shared/utils/icons';
import type { WorkflowComponentView, RuntimeNodeType } from './types';

const components = shallowRef<WorkflowComponentView[]>([]);
let loading: Promise<void> | null = null;

const categoryTones: Record<string, string> = {
  inputs:
    'border-emerald-200/90 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300',
  outputs:
    'border-slate-200 bg-slate-100 text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300',
  models:
    'border-blue-200/90 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950/70 dark:text-blue-300',
  prompts:
    'border-violet-200/90 bg-violet-50 text-violet-700 dark:border-violet-800 dark:bg-violet-950/70 dark:text-violet-300',
  data: 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950/70 dark:text-amber-300',
  tools:
    'border-orange-200/90 bg-orange-50 text-orange-700 dark:border-orange-800 dark:bg-orange-950/70 dark:text-orange-300',
  processing:
    'border-indigo-200/90 bg-indigo-50 text-indigo-700 dark:border-indigo-800 dark:bg-indigo-950/70 dark:text-indigo-300',
  flow_controls:
    'border-rose-200/90 bg-rose-50 text-rose-700 dark:border-rose-800 dark:bg-rose-950/70 dark:text-rose-300',
  utilities:
    'border-slate-200 bg-slate-50 text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300',
};

const editorCategory: Record<string, WorkflowComponentView['category']> = {
  inputs: 'basic',
  outputs: 'basic',
  models: 'ai',
  prompts: 'ai',
  data: 'data',
  tools: 'integration',
  processing: 'data',
  flow_controls: 'logic',
  utilities: 'utility',
};

const workflowIconNameOverrides: Partial<Record<RuntimeNodeType, string>> = {
  start: 'circle-play',
  end: 'circle-stop',
  llm: 'brain-circuit',
  agent: 'bot',
  knowledge_retrieval: 'book-search',
  knowledge_indexer: 'book-plus',
  knowledge_deleter: 'book-x',
  json_stringify: 'braces',
  json_parser: 'file-json-2',
};

function parseDefault(value: string) {
  if (!value) return undefined;
  try {
    return JSON.parse(value) as unknown;
  } catch {
    return undefined;
  }
}

function toView(component: WorkflowComponent): WorkflowComponentView {
  const type = component.type as RuntimeNodeType;
  const defaultData = Object.fromEntries(
    (component.inputs || [])
      .map((input) => [input.name, parseDefault(input.default_json)] as const)
      .filter(([, value]) => value !== undefined)
  );
  return {
    type,
    title: component.display_name,
    description: component.description,
    icon: getLucideIconComponent(workflowIconNameOverrides[type] || component.icon),
    category: editorCategory[component.category] || 'utility',
    tone: categoryTones[component.category] || categoryTones.utilities,
    defaultData,
    inputs: component.inputs || [],
    outputs: component.outputs || [],
    executable: component.executable,
  };
}

export function useWorkflowComponentCatalog() {
  async function load() {
    if (components.value.length || loading) return loading;
    loading = ListWorkflowComponents()
      .then((response) => {
        components.value = (response.components || []).map(toView);
      })
      .finally(() => {
        loading = null;
      });
    return loading;
  }

  function componentFor(type: string) {
    return components.value.find((item) => item.type === type);
  }

  return { components, load, componentFor };
}

export function workflowComponentFor(type: string) {
  return components.value.find((item) => item.type === type);
}
