<script setup lang="ts">
import { computed } from 'vue';
import { Bot, Info, Settings2 } from 'lucide-vue-next';
import { Input } from '@/components/ui/input';
import { Switch } from '@/components/ui/switch';
import { Slider } from '@/components/ui/slider';
import { Textarea } from '@/components/ui/textarea';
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
import type { OrchestrationToolsConfig } from './orchestration/toolsConfig';
import type { KnowledgeSourceType } from './orchestration/knowledgeSource';
import {
  clampMinScore,
  clampTopK,
  KNOWLEDGE_MIN_SCORE_MAX,
  KNOWLEDGE_MIN_SCORE_MIN,
  KNOWLEDGE_TOP_K_MAX,
  KNOWLEDGE_TOP_K_MIN,
  resolveKnowledgeSettings,
  type KnowledgeNoRecallReplyMode,
  type KnowledgeSearchStrategy,
} from './orchestration/knowledgeSettings';

const props = defineProps<{
  tools: OrchestrationToolsConfig;
  knowledgeSource: KnowledgeSourceType;
}>();

const emit = defineEmits<{
  'update:tools': [value: Partial<OrchestrationToolsConfig>];
}>();

const settings = computed(() =>
  resolveKnowledgeSettings({
    search_strategy: props.tools.knowledge_search_strategy,
    top_k: props.tools.knowledge_top_k,
    min_score: props.tools.knowledge_min_score,
    use_rewrite: props.tools.knowledge_use_rewrite,
    use_rerank: props.tools.knowledge_use_rerank,
    no_recall_reply_mode: props.tools.knowledge_no_recall_reply_mode,
    no_recall_custom_prompt: props.tools.knowledge_no_recall_custom_prompt,
    show_source: props.tools.knowledge_show_source,
  }),
);

/** 火山/三方来源仅调用方式生效 */
const cozeScoped = computed(() => props.knowledgeSource === 'coze');

const autoInvoke = computed({
  get: () => props.tools.knowledge_auto_invoke !== false,
  set: (v: boolean) => patch({ knowledge_auto_invoke: v }),
});

function patch(p: Partial<OrchestrationToolsConfig>) {
  emit('update:tools', p);
}

function setSearchStrategy(v: KnowledgeSearchStrategy) {
  patch({ knowledge_search_strategy: v });
}

function setNoRecallMode(v: KnowledgeNoRecallReplyMode) {
  patch({
    knowledge_no_recall_reply_mode: v,
    ...(v === 'custom' && !props.tools.knowledge_no_recall_custom_prompt
      ? {
          knowledge_no_recall_custom_prompt:
            '抱歉，您的问题超出了我的知识范围，暂时无法回答。',
        }
      : {}),
  });
}

function setUseRerank(v: boolean) {
  patch({
    knowledge_use_rerank: v,
    knowledge_min_score: v ? settings.value.min_score || 0.5 : 0,
  });
}

const topK = computed({
  get: () => settings.value.top_k,
  set: (v: number) => patch({ knowledge_top_k: clampTopK(v) }),
});

const minScore = computed({
  get: () => settings.value.min_score,
  set: (v: number) => patch({ knowledge_min_score: clampMinScore(v) }),
});

const useRewrite = computed({
  get: () => settings.value.use_rewrite,
  set: (v: boolean) => patch({ knowledge_use_rewrite: v }),
});

const useRerank = computed({
  get: () => settings.value.use_rerank,
  set: setUseRerank,
});

const showSource = computed({
  get: () => settings.value.show_source,
  set: (v: boolean) => patch({ knowledge_show_source: v }),
});

const customPrompt = computed({
  get: () => settings.value.no_recall_custom_prompt,
  set: (v: string) => patch({ knowledge_no_recall_custom_prompt: v }),
});

const invokeLabel = computed(() => (autoInvoke.value ? '自动调用' : '按需调用'));

const callMethodOptions = [
  { value: 'auto', label: '自动调用' },
  { value: 'manual', label: '按需调用' },
] as const;

const searchStrategyOptions: {
  value: KnowledgeSearchStrategy;
  label: string;
  tip: string;
}[] = [
  {
    value: 'hybrid',
    label: '混合',
    tip: '结合全文检索与语义检索的优势，并对结果进行综合排序',
  },
  {
    value: 'semantic',
    label: '语义',
    tip: '基于向量的文本相关性查询，推荐在需要理解语义关联度和跨语言查询的场景使用。',
  },
  {
    value: 'full_text',
    label: '全文',
    tip: '依赖于关键词的全文搜索，推荐在搜索具有特定名称、缩写词、短语或 ID 的场景使用。',
  },
];

const noRecallOptions = [
  { value: 'default', label: '默认' },
  { value: 'custom', label: '自定义' },
] as const;
</script>

<template>
  <Popover>
    <PopoverTrigger as-child>
      <button
        type="button"
        data-testid="bot.knowledge.auto_matic.btn"
        class="setting-trigger inline-flex h-6 items-center gap-1 rounded-md border-0 bg-transparent px-1.5 text-xs font-semibold text-[#4d53e8] hover:bg-[rgba(46,46,56,0.06)] data-[state=open]:bg-[rgba(46,46,56,0.06)]"
        title="知识库设置"
      >
        <Bot class="size-3.5 shrink-0 text-[#5a5cf5]" />
        <span class="pointer-events-none select-none">{{ invokeLabel }}</span>
        <Settings2 class="size-3.5 shrink-0 text-[#86909c]" />
      </button>
    </PopoverTrigger>
    <PopoverContent
      align="end"
      :side-offset="6"
      class="knowledge-settings-panel w-[611px] max-w-[calc(100vw-24px)] border-0 p-0 shadow-lg"
    >
      <div
        class="setting max-h-[454px] overflow-y-auto rounded-xl bg-[#f7f7fa] p-6 text-sm text-[#1f2329]"
      >
        <div class="pb-6 text-lg font-semibold leading-6">知识库设置</div>

        <p
          v-if="!cozeScoped"
          class="mb-4 rounded-lg border border-[#d9dcfa] bg-[#f1f2fd] px-3 py-2 text-xs leading-5 text-[#4e5969]"
        >
          以下设置对扣子知识库均生效，仅调用方式设置对火山知识库生效
        </p>

        <div class="mt-4 text-base font-semibold leading-[22px] text-[#1d1c24]">召回</div>

        <div class="mt-4 flex items-start justify-between gap-4">
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">调用方式</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  自动调用：每轮对话将自动从所有关联的知识库中进行召回。按需调用：由模型判断是否需要检索知识库。
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <div class="flex w-[346px] shrink-0 gap-6">
            <label
              v-for="opt in callMethodOptions"
              :key="opt.value"
              class="inline-flex cursor-pointer items-center gap-2"
              @click="autoInvoke = opt.value === 'auto'"
            >
              <span
                class="inline-flex size-4 items-center justify-center rounded-full border"
                :class="
                  (autoInvoke ? 'auto' : 'manual') === opt.value
                    ? 'border-[#4d53e8]'
                    : 'border-[#c9cdd4]'
                "
              >
                <span
                  v-if="(autoInvoke ? 'auto' : 'manual') === opt.value"
                  class="size-2 rounded-full bg-[#4d53e8]"
                />
              </span>
              <span class="text-sm font-semibold">{{ opt.label }}</span>
            </label>
          </div>
        </div>

        <div
          class="mt-4 flex items-start justify-between gap-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">搜索策略</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  选择知识库检索时使用的搜索策略
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <div class="flex w-[346px] shrink-0 gap-6">
            <TooltipProvider
              v-for="opt in searchStrategyOptions"
              :key="opt.value"
              :delay-duration="200"
            >
              <Tooltip>
                <TooltipTrigger as-child>
                  <label
                    class="inline-flex cursor-pointer items-center gap-2"
                    @click="setSearchStrategy(opt.value)"
                  >
                    <span
                      class="inline-flex size-4 items-center justify-center rounded-full border"
                      :class="
                        settings.search_strategy === opt.value
                          ? 'border-[#4d53e8]'
                          : 'border-[#c9cdd4]'
                      "
                    >
                      <span
                        v-if="settings.search_strategy === opt.value"
                        class="size-2 rounded-full bg-[#4d53e8]"
                      />
                    </span>
                    <span class="text-sm font-semibold">{{ opt.label }}</span>
                  </label>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  {{ opt.tip }}
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
        </div>

        <div
          class="mt-4 flex items-start justify-between gap-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">最大召回数量</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  从知识库召回的最大切片数量
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <div class="w-[346px] shrink-0">
            <div class="flex items-center gap-6">
              <Slider
                :model-value="[topK]"
                :min="KNOWLEDGE_TOP_K_MIN"
                :max="KNOWLEDGE_TOP_K_MAX"
                :step="1"
                class="w-[210px]"
                @update:model-value="(v) => (topK = clampTopK(v[0] ?? 5))"
              />
              <Input
                type="number"
                :min="KNOWLEDGE_TOP_K_MIN"
                :max="KNOWLEDGE_TOP_K_MAX"
                class="h-8 w-[108px] border-[#e5e6eb] bg-white px-2 text-center text-sm"
                :model-value="String(topK)"
                @update:model-value="topK = clampTopK(Number($event) || 5)"
              />
            </div>
            <div
              class="mt-1 flex w-[210px] justify-between px-3 text-xs text-black opacity-0 hover:opacity-100"
            >
              <span>{{ KNOWLEDGE_TOP_K_MIN }}</span>
              <span>{{ KNOWLEDGE_TOP_K_MAX }}</span>
            </div>
          </div>
        </div>

        <div
          v-if="useRerank"
          class="mt-4 flex items-start justify-between gap-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">最小匹配度</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  召回切片与查询的相关性阈值，低于此值的切片不会被引用
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <div class="w-[346px] shrink-0">
            <div class="flex items-center gap-6">
              <Slider
                :model-value="[minScore]"
                :min="KNOWLEDGE_MIN_SCORE_MIN"
                :max="KNOWLEDGE_MIN_SCORE_MAX"
                :step="0.01"
                class="w-[210px]"
                @update:model-value="(v) => (minScore = clampMinScore(v[0] ?? 0.5))"
              />
              <Input
                type="number"
                :min="KNOWLEDGE_MIN_SCORE_MIN"
                :max="KNOWLEDGE_MIN_SCORE_MAX"
                step="0.01"
                class="h-8 w-[108px] border-[#e5e6eb] bg-white px-2 text-center text-sm"
                :model-value="minScore.toFixed(2)"
                @update:model-value="minScore = clampMinScore(Number($event) || 0.5)"
              />
            </div>
            <div
              class="mt-1 flex w-[210px] justify-between px-3 text-xs text-black opacity-0 hover:opacity-100"
            >
              <span>{{ KNOWLEDGE_MIN_SCORE_MIN }}</span>
              <span>{{ KNOWLEDGE_MIN_SCORE_MAX }}</span>
            </div>
          </div>
        </div>

        <div
          class="mt-4 flex items-center justify-between gap-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">查询改写</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  对用户查询进行改写优化，提升知识库召回效果
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <Switch v-model:checked="useRewrite" class="data-[state=checked]:bg-[#4d53e8]" />
        </div>

        <div
          class="mt-4 flex items-center justify-between gap-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="flex w-[220px] shrink-0 items-center gap-1.5">
            <span class="text-sm leading-[22px] text-[#1c1d23]">结果重排</span>
            <TooltipProvider :delay-duration="200">
              <Tooltip>
                <TooltipTrigger as-child>
                  <button type="button" class="inline-flex text-[#a7a9b0]">
                    <Info class="size-3.5" />
                  </button>
                </TooltipTrigger>
                <TooltipContent side="top" class="max-w-[280px] text-xs">
                  通过分析用户查询意图重新排序切片，使最相关内容排在前面
                </TooltipContent>
              </Tooltip>
            </TooltipProvider>
          </div>
          <Switch v-model:checked="useRerank" class="data-[state=checked]:bg-[#4d53e8]" />
        </div>

        <div
          class="mt-4 border-t border-[rgba(29,28,35,0.08)] pt-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="text-base font-semibold leading-[22px] text-[#1d1c24]">回复</div>

          <div class="mt-4 flex items-start justify-between gap-4">
            <div class="flex w-[220px] shrink-0 items-center gap-1.5">
              <span class="text-sm leading-[22px] text-[#1c1d23]">无召回回复</span>
              <TooltipProvider :delay-duration="200">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button type="button" class="inline-flex text-[#a7a9b0]">
                      <Info class="size-3.5" />
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="top" class="max-w-[280px] text-xs">
                    当知识库未召回相关内容时，智能体的回复方式
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>
            <div class="flex w-[346px] shrink-0 gap-6">
              <label
                v-for="opt in noRecallOptions"
                :key="opt.value"
                class="inline-flex cursor-pointer items-center gap-2"
                @click="setNoRecallMode(opt.value)"
              >
                <span
                  class="inline-flex size-4 items-center justify-center rounded-full border"
                  :class="
                    settings.no_recall_reply_mode === opt.value
                      ? 'border-[#4d53e8]'
                      : 'border-[#c9cdd4]'
                  "
                >
                  <span
                    v-if="settings.no_recall_reply_mode === opt.value"
                    class="size-2 rounded-full bg-[#4d53e8]"
                  />
                </span>
                <span class="text-sm font-semibold">{{ opt.label }}</span>
              </label>
            </div>
          </div>

          <Textarea
            v-if="settings.no_recall_reply_mode === 'custom'"
            v-model="customPrompt"
            rows="2"
            maxlength="500"
            placeholder="请输入自定义回复"
            class="mt-3 w-full resize-none border-[#e5e6eb] bg-white text-sm"
          />
        </div>

        <div
          class="mt-4 border-t border-[rgba(29,28,35,0.08)] pt-4"
          :class="!cozeScoped ? 'pointer-events-none opacity-40' : ''"
        >
          <div class="text-base font-semibold leading-[22px] text-[#1d1c24]">来源</div>

          <div class="mt-4 flex items-center justify-between gap-4">
            <div class="flex w-[220px] shrink-0 items-center gap-1.5">
              <span class="text-sm leading-[22px] text-[#1c1d23]">显示来源</span>
              <TooltipProvider :delay-duration="200">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <button type="button" class="inline-flex text-[#a7a9b0]">
                      <Info class="size-3.5" />
                    </button>
                  </TooltipTrigger>
                  <TooltipContent side="top" class="max-w-[320px] text-xs">
                    将召回的知识库原始切片呈现给最终用户并支持他们查看源文件
                  </TooltipContent>
                </Tooltip>
              </TooltipProvider>
            </div>
            <Switch v-model:checked="showSource" class="data-[state=checked]:bg-[#4d53e8]" />
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>
