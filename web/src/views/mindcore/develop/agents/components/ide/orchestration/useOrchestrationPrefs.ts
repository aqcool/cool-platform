import { ref, watch, type Ref } from 'vue';
import {
  parseToolsConfig,
  type OrchestrationToolsConfig,
} from './toolsConfig';

const STORAGE_PREFIX = 'mindcore.agent.orch.';

export function useOrchestrationPrefs(
  agentId: Ref<string>,
  toolsConfig?: Ref<string>,
) {
  const prefs = ref<OrchestrationToolsConfig>(parseToolsConfig(''));

  function load() {
    const fromForm = toolsConfig?.value?.trim();
    if (fromForm) {
      prefs.value = parseToolsConfig(fromForm);
      return;
    }
    if (!agentId.value) {
      prefs.value = parseToolsConfig('');
      return;
    }
    try {
      const raw = localStorage.getItem(STORAGE_PREFIX + agentId.value);
      prefs.value = parseToolsConfig(raw || '');
    } catch {
      prefs.value = parseToolsConfig('');
    }
  }

  function patch(patch: Partial<OrchestrationToolsConfig>) {
    prefs.value = { ...prefs.value, ...patch };
    const json = JSON.stringify(prefs.value);
    if (agentId.value) {
      try {
        localStorage.setItem(STORAGE_PREFIX + agentId.value, json);
      } catch {
        /* ignore quota */
      }
    }
    return json;
  }

  watch([agentId, toolsConfig], load, { immediate: true });

  return { prefs, patch, load };
}
