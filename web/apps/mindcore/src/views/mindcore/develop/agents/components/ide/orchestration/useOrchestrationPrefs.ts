import { ref, watch, type Ref } from 'vue';
import {
  parseIDEConfig,
  type OrchestrationIDEConfig,
} from './ideConfig';

const STORAGE_PREFIX = 'mindcore.agent.orch.';

export function useOrchestrationPrefs(
  agentId: Ref<string>,
  ideConfig?: Ref<string>,
) {
  const prefs = ref<OrchestrationIDEConfig>(parseIDEConfig(''));

  function load() {
    const fromForm = ideConfig?.value?.trim();
    if (fromForm) {
      prefs.value = parseIDEConfig(fromForm);
      return;
    }
    if (!agentId.value) {
      prefs.value = parseIDEConfig('');
      return;
    }
    try {
      const raw = localStorage.getItem(STORAGE_PREFIX + agentId.value);
      prefs.value = parseIDEConfig(raw || '');
    } catch {
      prefs.value = parseIDEConfig('');
    }
  }

  function patch(patch: Partial<OrchestrationIDEConfig>) {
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

  watch([agentId, ideConfig], load, { immediate: true });

  return { prefs, patch, load };
}
