<script setup lang="ts">
import { inject } from 'vue';
import { Check, LayoutGrid } from 'lucide-vue-next';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import type { AgentFormModel } from '@/api/mindcore/v1/agent';
import { useOrchestrationPrefs } from './orchestration/useOrchestrationPrefs';
import {
  ORCHESTRATION_TOOL_MENU,
  type OrchestrationToolKey,
  isToolVisible,
  toolHasValidData,
  toggleToolTabStatus,
} from './orchestration/orchestrationToolMenu';

const form = inject<AgentFormModel>('agentForm');
const injectedPrefs = inject<ReturnType<typeof useOrchestrationPrefs>>('orchestrationPrefs');

if (!injectedPrefs) {
  throw new Error('OrchestrationToolMenu requires orchestrationPrefs from AgentIDELayout');
}

const { prefs, patch } = injectedPrefs;

const iconBtn =
  'inline-flex size-7 items-center justify-center rounded-md text-[#86909c] transition-colors hover:bg-[#f2f3f5] hover:text-[#4e5969]';

function syncFormToolsConfig() {
  if (form) {
    form.tools_config = JSON.stringify(prefs.value);
  }
}

function onToggle(key: OrchestrationToolKey) {
  if (!form) return;
  const visible = isToolVisible(prefs.value, key);
  if (visible && toolHasValidData(key, form)) return;
  patch({
    tool_tab_status: toggleToolTabStatus(prefs.value, key),
  });
  syncFormToolsConfig();
}

function isChecked(key: OrchestrationToolKey) {
  return isToolVisible(prefs.value, key);
}

function isDisabled(key: OrchestrationToolKey) {
  if (!form) return false;
  return isChecked(key) && toolHasValidData(key, form);
}
</script>

<template>
  <Popover>
    <PopoverTrigger as-child>
      <button type="button" :class="iconBtn" title="模块显示设置">
        <LayoutGrid class="size-4" stroke-width="1.75" />
      </button>
    </PopoverTrigger>
    <PopoverContent
      align="end"
      class="tool-menu-dropdown-menu w-[210px] overflow-y-auto p-0"
      :side-offset="6"
    >
      <TooltipProvider :delay-duration="200">
        <ul role="menu" class="coz-menu py-1">
          <template v-for="(group, gi) in ORCHESTRATION_TOOL_MENU" :key="group.group">
            <li
              class="px-8 py-1.5 text-xs font-medium text-[#86909c]"
              role="presentation"
            >
              {{ group.label }}
            </li>
            <li v-for="item in group.items" :key="item.key" role="none">
              <Tooltip :disabled="!isDisabled(item.key)">
                <TooltipTrigger as-child>
                  <div
                    role="menuitemcheckbox"
                    :aria-checked="isChecked(item.key)"
                    :aria-disabled="isDisabled(item.key)"
                    tabindex="0"
                    class="flex w-full cursor-pointer items-center px-4 py-2 text-left text-sm text-[#1d2129] transition-colors hover:bg-[#f2f3f5] aria-disabled:cursor-not-allowed aria-disabled:opacity-50"
                    :class="{ 'pointer-events-none opacity-50': isDisabled(item.key) }"
                    @click="!isDisabled(item.key) && onToggle(item.key)"
                    @keydown.enter.prevent="!isDisabled(item.key) && onToggle(item.key)"
                    @keydown.space.prevent="!isDisabled(item.key) && onToggle(item.key)"
                  >
                    <span
                      class="mr-2 inline-flex size-4 shrink-0 items-center justify-center rounded-[2px] border transition-colors"
                      :class="
                        isChecked(item.key)
                          ? 'border-[#6b5cff] bg-[#6b5cff] text-white'
                          : 'border-[#c9cdd4] bg-white'
                      "
                      aria-hidden="true"
                    >
                      <Check v-if="isChecked(item.key)" class="size-3" stroke-width="3" />
                    </span>
                    <span>{{ item.label }}</span>
                  </div>
                </TooltipTrigger>
                <TooltipContent side="right" class="max-w-[200px] text-xs">
                  已配置内容，无法隐藏
                </TooltipContent>
              </Tooltip>
            </li>
            <li
              v-if="gi < ORCHESTRATION_TOOL_MENU.length - 1"
              role="separator"
              class="my-1 border-t border-[#e5e6eb]"
            />
          </template>
        </ul>
      </TooltipProvider>
    </PopoverContent>
  </Popover>
</template>

<style scoped>
.tool-menu-dropdown-menu {
  max-height: min(590px, calc(100vh - 120px));
}

@media (max-height: 750px) {
  .tool-menu-dropdown-menu {
    max-height: 400px;
  }
}
</style>
