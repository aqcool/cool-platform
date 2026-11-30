import { useWorkflowComponentCatalog } from './component-catalog';
import type { WorkflowComponentView } from './types';

// Runtime contract is now the backend Component Catalog. This module remains
// as the editor-facing access point, and it contains no second node registry.
export function useWorkflowRuntimeContract() {
  const catalog = useWorkflowComponentCatalog();

  function isAuthoringNode(component: WorkflowComponentView) {
    return component.executable;
  }

  return {
    components: catalog.components,
    load: catalog.load,
    componentFor: catalog.componentFor,
    isAuthoringNode,
  };
}
