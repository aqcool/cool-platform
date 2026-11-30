<script setup lang="ts">
import { computed, ref } from 'vue';
import { ChevronDown, ChevronRight, Info } from 'lucide-vue-next';
import ModelSelector from '../ModelSelector.vue';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Slider } from '@/components/ui/slider';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  Tooltip,
  TooltipContent,
  TooltipProvider,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import { Collapsible, CollapsibleContent } from '@/components/ui/collapsible';
import type { OrchestrationToolsConfig } from './orchestration/toolsConfig';

const props = defineProps<{
  model: string;
  tools: OrchestrationToolsConfig;
}>();

const emit = defineEmits<{
  'update:model': [value: string];
  'update:tools': [value: Partial<OrchestrationToolsConfig>];
}>();

const modelOpen = ref(true);

const isResponsesMode = computed(() => (props.tools.protocol ?? 'chat') === 'responses');

function patchTools(patch: Partial<OrchestrationToolsConfig>) {
  emit('update:tools', patch);
}

function setProtocol(v: 'chat' | 'responses') {
  if (v === 'responses') {
    patchTools({
      protocol: v,
      storage_enabled: props.tools.storage_enabled ?? true,
      cache_enabled: props.tools.cache_enabled ?? false,
      cache_ttl_sec: props.tools.cache_ttl_sec ?? 259200,
    });
    return;
  }
  patchTools({ protocol: v });
}

const contextRounds = computed({
  get: () => props.tools.context_rounds ?? 10,
  set: (v: number) => patchTools({ context_rounds: v }),
});

const maxReplyLength = computed({
  get: () => props.tools.max_reply_length ?? 4096,
  set: (v: number) => patchTools({ max_reply_length: v }),
});

const storageEnabled = computed({
  get: () => !!props.tools.storage_enabled,
  set: (v: boolean) => patchTools({ storage_enabled: v }),
});

const cacheEnabled = computed({
  get: () => !!props.tools.cache_enabled,
  set: (v: boolean) => patchTools({ cache_enabled: v }),
});

const cacheTtlSec = computed({
  get: () => props.tools.cache_ttl_sec ?? (isResponsesMode.value ? 259200 : 3600),
  set: (v: number) => patchTools({ cache_ttl_sec: v }),
});

const injectCurrentTime = computed({
  get: () => !!props.tools.inject_current_time,
  set: (v: boolean) => patchTools({ inject_current_time: v }),
});

const injectSpSafety = computed({
  get: () => !!props.tools.inject_sp_safety,
  set: (v: boolean) => patchTools({ inject_sp_safety: v }),
});

const deepThinking = computed({
  get: () => !!props.tools.deep_thinking,
  set: (v: boolean) => patchTools({ deep_thinking: v }),
});

function toggleOpen() {
  modelOpen.value = !modelOpen.value;
}

function clamp(n: number, min: number, max: number) {
  return Math.min(max, Math.max(min, n));
}
</script>

<template>
  <Collapsible
    v-model:open="modelOpen"
    class="content-block collapse-panel-model overflow-hidden rounded-lg bg-[rgba(46,46,56,0.04)]"
  >
    <header
      class="header-content flex h-10 w-full items-center justify-between rounded-[3px] px-[7px] transition-colors"
      :class="modelOpen ? 'is-open' : ''"
    >
      <div
        class="header flex min-w-0 flex-1 cursor-pointer items-center"
        @click="toggleOpen"
      >
        <div class="header-icon-arrow mr-2 flex items-center justify-center p-px">
          <ChevronDown v-if="modelOpen" class="size-3.5 text-[#86909c]" />
          <ChevronRight v-else class="size-3.5 text-[#86909c]" />
        </div>
        <span class="shrink-0 text-sm font-semibold leading-5 text-[#1d2129]">模型</span>
      </div>

      <div class="action-button shrink-0 pl-2" @click.stop>
        <ModelSelector
          variant="header"
          :model-value="model"
          @update:model-value="emit('update:model', $event)"
        />
      </div>
    </header>

    <CollapsibleContent class="content px-[7px] pb-4 pt-1">
      <!-- 协议类型 -->
      <div class="model-section mb-4">
        <div class="mb-1.5 flex items-center gap-1">
          <Label class="text-xs text-[#86909c]">协议类型</Label>
          <TooltipProvider :delay-duration="200">
            <Tooltip>
              <TooltipTrigger as-child>
                <button type="button" class="inline-flex text-[#86909c]">
                  <Info class="size-3.5" />
                </button>
              </TooltipTrigger>
              <TooltipContent side="top" class="max-w-[240px] text-xs">
                Chat Api 适用于常规对话；Responses Api 支持上下文存储与更长的缓存周期。
              </TooltipContent>
            </Tooltip>
          </TooltipProvider>
        </div>
        <div class="flex gap-2">
          <button
            type="button"
            :class="[
              'rounded-md border px-3 py-1.5 text-xs transition-colors',
              !isResponsesMode
                ? 'border-[#5a5cf5] bg-[#eef3ff] text-[#5a5cf5]'
                : 'border-[#e5e6eb] text-[#4e5969] hover:bg-white',
            ]"
            @click="setProtocol('chat')"
          >
            Chat Api
          </button>
          <button
            type="button"
            :class="[
              'rounded-md border px-3 py-1.5 text-xs transition-colors',
              isResponsesMode
                ? 'border-[#5a5cf5] bg-[#eef3ff] text-[#5a5cf5]'
                : 'border-[#e5e6eb] text-[#4e5969] hover:bg-white',
            ]"
            @click="setProtocol('responses')"
          >
            Responses Api
          </button>
        </div>
      </div>

      <!-- 输入及输出设置（两种协议共有） -->
      <div class="model-section mb-4">
        <p class="mb-2 text-xs font-medium text-[#4e5969]">输入及输出设置</p>

        <div class="mb-3 space-y-1">
          <Label class="text-xs text-[#86909c]">携带上下文轮数</Label>
          <div class="flex items-center gap-3">
            <Slider
              :model-value="[contextRounds]"
              :min="0"
              :max="100"
              :step="1"
              class="flex-1"
              @update:model-value="(v) => (contextRounds = clamp(v[0] ?? 0, 0, 100))"
            />
            <Input
              type="number"
              min="0"
              max="100"
              class="h-8 w-16 shrink-0 border-[#e5e6eb] bg-white px-2 text-center text-sm"
              :model-value="String(contextRounds)"
              @update:model-value="contextRounds = clamp(Number($event) || 0, 0, 100)"
            />
          </div>
        </div>

        <div class="space-y-1">
          <Label class="text-xs text-[#86909c]">最大回复长度</Label>
          <div class="flex items-center gap-3">
            <Slider
              :model-value="[maxReplyLength]"
              :min="256"
              :max="32768"
              :step="256"
              class="flex-1"
              @update:model-value="(v) => (maxReplyLength = clamp(v[0] ?? 4096, 256, 32768))"
            />
            <Input
              type="number"
              min="256"
              class="h-8 w-20 shrink-0 border-[#e5e6eb] bg-white px-2 text-center text-sm"
              :model-value="String(maxReplyLength)"
              @update:model-value="maxReplyLength = clamp(Number($event) || 4096, 256, 32768)"
            />
          </div>
        </div>
      </div>

      <!-- Responses Api：上下文管理 -->
      <div v-if="isResponsesMode" class="model-section mb-4">
        <p class="mb-2 text-xs font-medium text-[#4e5969]">上下文管理</p>

        <div class="mb-2 flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
          <span class="text-xs text-[#4e5969]">存储</span>
          <Switch v-model:checked="storageEnabled" />
        </div>

        <div class="mb-3 flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
          <span class="text-xs text-[#4e5969]">缓存</span>
          <Switch v-model:checked="cacheEnabled" />
        </div>

        <div class="space-y-1">
          <Label class="text-xs text-[#86909c]">缓存/存储时长（s）</Label>
          <div class="flex items-center gap-3">
            <Slider
              :model-value="[cacheTtlSec]"
              :min="3600"
              :max="604800"
              :step="3600"
              class="flex-1"
              @update:model-value="(v) => (cacheTtlSec = clamp(v[0] ?? 259200, 3600, 604800))"
            />
            <Input
              type="number"
              min="3600"
              class="h-8 w-24 shrink-0 border-[#e5e6eb] bg-white px-2 text-center text-sm"
              :model-value="String(cacheTtlSec)"
              @update:model-value="cacheTtlSec = clamp(Number($event) || 259200, 3600, 604800)"
            />
          </div>
        </div>
      </div>

      <!-- Chat Api：简化缓存 -->
      <div v-else class="model-section mb-4">
        <div class="grid grid-cols-2 gap-3">
          <div class="flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
            <span class="text-xs text-[#4e5969]">缓存</span>
            <Switch v-model:checked="cacheEnabled" />
          </div>
          <div>
            <Label class="mb-1 block text-xs text-[#86909c]">缓存时长（s）</Label>
            <Input
              type="number"
              class="h-8 border-[#e5e6eb] bg-white text-sm"
              :disabled="!cacheEnabled"
              :model-value="String(cacheTtlSec)"
              @update:model-value="cacheTtlSec = Number($event) || 3600"
            />
          </div>
        </div>
      </div>

      <!-- 模型默认指令 -->
      <div class="model-section mb-4">
        <p class="mb-2 text-xs font-medium text-[#4e5969]">模型默认指令</p>
        <div class="space-y-2">
          <div class="flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
            <span class="text-xs text-[#4e5969]">当前时间</span>
            <Switch v-model:checked="injectCurrentTime" />
          </div>
          <div class="flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
            <span class="text-xs text-[#4e5969]">SP 防泄漏指令</span>
            <Switch v-model:checked="injectSpSafety" />
          </div>
        </div>
      </div>

      <!-- 深度思考 -->
      <div class="model-section">
        <p class="mb-2 text-xs font-medium text-[#4e5969]">深度思考</p>
        <div class="flex items-center justify-between rounded-md border border-[#e5e6eb] bg-white px-2.5 py-2">
          <span class="text-xs text-[#4e5969]">深度思考开关</span>
          <Select
            :model-value="deepThinking ? 'on' : 'off'"
            @update:model-value="deepThinking = $event === 'on'"
          >
            <SelectTrigger class="h-7 w-16 border-0 bg-transparent text-xs shadow-none">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="on">开启</SelectItem>
              <SelectItem value="off">关闭</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </CollapsibleContent>
  </Collapsible>
</template>

<style scoped>
.header-content.is-open:hover,
.header-content:hover {
  background-color: rgba(46, 46, 56, 0.04);
}

.header-content:active {
  background-color: rgba(46, 46, 56, 0.06);
}

.model-section + .model-section {
  border-top: 1px solid rgba(28, 29, 35, 0.06);
  padding-top: 12px;
}
</style>
