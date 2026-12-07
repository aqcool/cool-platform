<script setup lang="ts">
import { computed } from 'vue';
import { Label } from '@cool/ui/components/ui/label';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import { Separator } from '@cool/ui/components/ui/separator';
import { Slider } from '@cool/ui/components/ui/slider';
import { Switch } from '@cool/ui/components/ui/switch';
import {
  parseAgentRuntimeConfig,
  updateAgentRuntimeConfig,
  type AgentRuntimeConfig,
} from './agentRuntimeConfig';

const props = defineProps<{ botExtInfo?: string }>();

const emit = defineEmits<{
  'update:botExtInfo': [value: string];
}>();

const config = computed<AgentRuntimeConfig>(() => parseAgentRuntimeConfig(props.botExtInfo));

function patch(mutate: (next: AgentRuntimeConfig) => void) {
  const next: AgentRuntimeConfig = {
    planner: { ...config.value.planner },
    generation: { ...config.value.generation },
  };
  mutate(next);
  emit('update:botExtInfo', updateAgentRuntimeConfig(props.botExtInfo, next));
}

function updateTemperature(value: string | number) {
  const temperature = Math.min(2, Math.max(0, Number(value) || 0));
  patch((next) => {
    next.generation.temperature = Number(temperature.toFixed(1));
  });
}

function updateInteger(
  key: 'max_tokens' | 'max_iterations' | 'thinking_tokens',
  value: string | number | undefined
) {
  const number = Math.max(0, Math.round(Number(value) || 0));
  patch((next) => {
    if (key === 'thinking_tokens') next.planner.thinking_tokens = number;
    else next.generation[key] = number;
  });
}

const temperature = computed(() => [config.value.generation.temperature ?? 0.7]);
const reasoningEfforts = ['low', 'medium', 'high'] as const;
const reasoningEffortLabels = ['低', '中', '高'] as const;
const reasoningEffort = computed(() => {
  const index = reasoningEfforts.findIndex(
    (effort) => effort === config.value.planner.reasoning_effort
  );
  return [index >= 0 ? index : 1];
});
const reasoningEffortLabel = computed(
  () => reasoningEffortLabels[reasoningEffort.value[0] ?? 1] ?? '中'
);

function updateReasoningEffort(value?: number) {
  const index = Math.min(2, Math.max(0, Math.round(value ?? 1)));
  patch((next) => {
    next.planner.reasoning_effort = reasoningEfforts[index] ?? 'medium';
  });
}
</script>

<template>
  <div class="flex flex-col">
    <section class="flex flex-col gap-4">
      <div class="flex items-center justify-between gap-3">
        <h3 class="text-sm font-semibold text-foreground">规划</h3>
        <Switch
          :model-value="config.planner.enabled"
          aria-label="启用规划"
          @update:model-value="
            patch((next) => {
              next.planner.enabled = $event;
            })
          "
        />
      </div>

      <div
        v-if="config.planner.enabled"
        class="grid grid-cols-[5.5rem_minmax(0,1fr)] items-center gap-x-4 gap-y-4"
      >
        <Label for="planner-type" class="text-xs text-muted-foreground">规划方式</Label>
        <div class="flex items-center justify-between gap-3">
          <span class="text-xs text-foreground">
            {{ config.planner.type === 'react' ? '显式 ReAct' : '原生思考' }}
          </span>
          <Switch
            id="planner-type"
            :model-value="config.planner.type === 'react'"
            aria-label="规划方式"
            @update:model-value="
              patch((next) => {
                next.planner.type = $event ? 'react' : 'builtin';
              })
            "
          />
        </div>

        <Label for="reasoning-effort" class="text-xs text-muted-foreground">推理强度</Label>
        <div class="flex min-w-0 items-center gap-3">
          <Slider
            id="reasoning-effort"
            class="min-w-0 flex-1"
            :model-value="reasoningEffort"
            :min="0"
            :max="2"
            :step="1"
            aria-label="推理强度"
            @update:model-value="(value) => updateReasoningEffort(value?.[0])"
          />
          <span class="w-4 shrink-0 text-right text-xs text-foreground">
            {{ reasoningEffortLabel }}
          </span>
        </div>

        <Label for="thinking-enabled" class="text-xs text-muted-foreground">深度思考</Label>
        <div class="flex items-center justify-between gap-3">
          <span class="text-xs text-foreground">
            {{ config.planner.thinking_enabled ? '开启' : '关闭' }}
          </span>
          <Switch
            id="thinking-enabled"
            :model-value="config.planner.thinking_enabled"
            aria-label="启用深度思考"
            @update:model-value="
              patch((next) => {
                next.planner.thinking_enabled = $event;
              })
            "
          />
        </div>

        <template v-if="config.planner.thinking_enabled">
          <Label for="thinking-budget" class="text-xs text-muted-foreground">思考预算</Label>
          <NumberField
            :model-value="config.planner.thinking_tokens || undefined"
            :min="0"
            :step="256"
            @update:model-value="updateInteger('thinking_tokens', $event)"
          >
            <NumberFieldInput
              id="thinking-budget"
              placeholder="默认"
              class="h-8 border-[var(--hairline)] bg-canvas/55 px-3 text-left text-xs tabular-nums shadow-none focus-visible:bg-surface"
            />
          </NumberField>
        </template>
      </div>
    </section>

    <Separator class="my-4 bg-[var(--hairline)]" />

    <section class="flex flex-col gap-4">
      <h3 class="text-sm font-semibold text-foreground">生成</h3>

      <div class="grid grid-cols-[5.5rem_minmax(0,1fr)] items-center gap-x-4 gap-y-4">
        <Label for="temperature" class="text-xs text-muted-foreground">随机性</Label>
        <div class="flex min-w-0 items-center gap-3">
          <Slider
            id="temperature"
            class="min-w-0 flex-1"
            :model-value="temperature"
            :min="0"
            :max="2"
            :step="0.1"
            aria-label="随机性"
            @update:model-value="(value) => updateTemperature(value?.[0] ?? 0.7)"
          />
          <span class="w-7 shrink-0 text-right font-mono text-xs tabular-nums text-foreground">
            {{ Number(config.generation.temperature ?? 0.7).toFixed(1) }}
          </span>
        </div>

        <Label for="max-tokens" class="text-xs text-muted-foreground">输出上限</Label>
        <NumberField
          :model-value="config.generation.max_tokens || undefined"
          :min="0"
          :step="256"
          @update:model-value="updateInteger('max_tokens', $event)"
        >
          <NumberFieldInput
            id="max-tokens"
            placeholder="默认"
            class="h-8 border-[var(--hairline)] bg-canvas/55 px-3 text-left text-xs tabular-nums shadow-none focus-visible:bg-surface"
          />
        </NumberField>

        <Label for="max-iterations" class="text-xs text-muted-foreground">调用轮数</Label>
        <NumberField
          :model-value="config.generation.max_iterations || undefined"
          :min="0"
          :max="50"
          @update:model-value="updateInteger('max_iterations', $event)"
        >
          <NumberFieldInput
            id="max-iterations"
            placeholder="默认"
            class="h-8 border-[var(--hairline)] bg-canvas/55 px-3 text-left text-xs tabular-nums shadow-none focus-visible:bg-surface"
          />
        </NumberField>
      </div>
    </section>
  </div>
</template>
