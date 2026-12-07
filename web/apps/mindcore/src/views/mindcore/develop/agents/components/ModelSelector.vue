<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { Check, ChevronDown, Cpu, ExternalLink } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@cool/ui/components/ui/command';
import { cn } from '@cool/ui/lib/utils';
import { GetIntegration, ListIntegrations, type Integration } from '@cool/api/mindcore/v1/integration';
import {
  integrationToRuntimeModelOptions,
  matchesRuntimeModelOption,
  type RuntimeModelOption,
} from '@/views/mindcore/shared/model-options';
import { getModelIcon, usesDarkModelIconBackground } from '@/views/mindcore/shared/model-icons';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    modelType?: string;
    /** header：编排区模型块标题栏右侧紧凑选择器 */
    variant?: 'default' | 'header' | 'input' | 'node';
  }>(),
  { variant: 'default', modelType: 'chat' }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const router = useRouter();
const open = ref(false);

const loading = ref(false);
const loadError = ref('');
const integrations = ref<Integration[]>([]);

const options = computed<RuntimeModelOption[]>(() =>
  integrationToRuntimeModelOptions(integrations.value, {
    type: props.modelType,
    includeUnavailable: true,
  })
);

async function loadModels() {
  loading.value = true;
  loadError.value = '';
  try {
    const result = await ListIntegrations({
      page: 1,
      page_size: 100,
    }).send(true);
    integrations.value = await Promise.all(
      (result.items || []).map((item) => GetIntegration(item.id).send(true))
    );
  } catch {
    integrations.value = [];
    loadError.value = '模型能力加载失败';
  } finally {
    loading.value = false;
  }
}

function select(option: RuntimeModelOption) {
  if (!option.available) return;
  emit('update:modelValue', option.value);
  open.value = false;
}

function openIntegrations() {
  open.value = false;
  router.push('/mindcore/integrations');
}

const selectedOption = computed(() => {
  const value = props.modelValue?.trim() || '';
  return options.value.find((o) => matchesRuntimeModelOption(o, value));
});

function normalizeModelValue(value?: string) {
  return value?.trim() || '';
}

const selectedLabel = computed(
  () => selectedOption.value?.displayName || props.modelValue || '选择模型'
);

const selectedShortLabel = computed(() => {
  if (selectedOption.value?.displayName) return selectedOption.value.displayName;
  const raw = normalizeModelValue(props.modelValue);
  if (!raw) return '选择模型';
  const parts = raw.split('/');
  return parts[parts.length - 1] || raw;
});

const selectedIcon = computed(() => {
  const option = selectedOption.value;
  return option ? getModelIcon(option.modelName, option.providerKey) : undefined;
});

const selectedIconUsesDarkBackground = computed(() => {
  const option = selectedOption.value;
  return option ? usesDarkModelIconBackground(option.modelName, option.providerKey) : false;
});

function optionIcon(option: RuntimeModelOption) {
  return getModelIcon(option.modelName, option.providerKey);
}

function optionIconUsesDarkBackground(option: RuntimeModelOption) {
  return usesDarkModelIconBackground(option.modelName, option.providerKey);
}

function formatTokenCount(value?: number) {
  if (!value) return '';
  if (value >= 1_000_000) return `${Number((value / 1_000_000).toFixed(1))}M`;
  if (value >= 1_000) return `${Number((value / 1_000).toFixed(1))}K`;
  return String(value);
}

function formatOptionMetadata(option: RuntimeModelOption) {
  const metadata: string[] = [];
  if (option.contextWindow) metadata.push(`上下文 ${formatTokenCount(option.contextWindow)}`);
  if (option.maxOutputTokens) metadata.push(`输出 ${formatTokenCount(option.maxOutputTokens)}`);
  if (option.imageSupport) metadata.push('视觉');
  if (option.toolCalling) metadata.push('工具');
  if (option.thinkingMode) metadata.push('思考');
  return metadata.join(' · ');
}

function formatNodeOptionSubtitle(option: RuntimeModelOption) {
  const details = [option.provider];
  if (option.modelName !== option.displayName) details.push(option.modelName);
  const metadata = formatOptionMetadata(option);
  if (metadata) details.push(metadata);
  if (option.unavailableReason) details.push(option.unavailableReason);
  return details.join(' · ');
}

onMounted(loadModels);
watch(open, (value) => {
  if (value) void loadModels();
});
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        v-if="variant === 'header'"
        variant="outline"
        size="sm"
        :class="
          cn(
            'h-8 max-w-[220px] gap-1.5 rounded-xl px-2.5 text-left text-xs font-medium text-foreground shadow-none transition-colors',
            open
              ? 'border-ring/45 bg-surface'
              : 'border-[var(--hairline)] bg-canvas/55 hover:bg-surface-hover'
          )
        "
        @click.stop
      >
        <span
          :class="
            cn(
              'inline-flex size-4 shrink-0 items-center justify-center overflow-hidden rounded',
              selectedIconUsesDarkBackground ? 'bg-zinc-900' : 'bg-muted'
            )
          "
        >
          <img v-if="selectedIcon" :src="selectedIcon" alt="" class="size-3 object-contain" />
          <Cpu v-else class="size-2.5 text-muted-foreground" />
        </span>
        <span class="truncate text-xs font-medium text-foreground">
          {{ selectedShortLabel }}
        </span>
        <ChevronDown class="size-3.5 shrink-0 text-muted-foreground" />
      </Button>

      <Button
        v-else-if="variant === 'input'"
        variant="outline"
        role="combobox"
        class="h-10 w-full justify-between gap-3 rounded-xl border-[var(--hairline)] bg-canvas/55 px-3 text-left font-normal text-foreground hover:bg-surface-hover"
      >
        <span class="flex min-w-0 items-center gap-2">
          <span
            :class="
              cn(
                'inline-flex size-5 shrink-0 items-center justify-center overflow-hidden rounded-md',
                selectedIconUsesDarkBackground ? 'bg-zinc-900' : 'bg-muted'
              )
            "
          >
            <img v-if="selectedIcon" :src="selectedIcon" alt="" class="size-4 object-contain" />
            <Cpu v-else class="size-3.5 text-muted-foreground" />
          </span>
          <span class="truncate">{{ selectedShortLabel }}</span>
        </span>
        <ChevronDown class="size-4 shrink-0 text-muted-foreground" />
      </Button>

      <Button
        v-else-if="variant === 'node'"
        variant="outline"
        role="combobox"
        class="nodrag nowheel h-8 w-full justify-between gap-2 rounded-lg border-[var(--hairline)] bg-surface px-2.5 text-left text-xs font-normal"
        @click.stop
        @pointerdown.stop
      >
        <span class="flex min-w-0 items-center gap-2">
          <span
            :class="
              cn(
                'inline-flex size-4 shrink-0 items-center justify-center overflow-hidden rounded',
                selectedIconUsesDarkBackground ? 'bg-zinc-900' : 'bg-muted'
              )
            "
          >
            <img v-if="selectedIcon" :src="selectedIcon" alt="" class="size-3 object-contain" />
            <Cpu v-else class="size-3 text-muted-foreground" />
          </span>
          <span class="truncate">{{ selectedShortLabel }}</span>
        </span>
        <ChevronDown class="size-3.5 shrink-0 text-muted-foreground" />
      </Button>

      <Button
        v-else
        variant="outline"
        role="combobox"
        class="h-9 w-full justify-between text-sm font-normal"
      >
        <span class="truncate">{{ selectedLabel }}</span>
        <ChevronDown class="ml-2 size-4 shrink-0 opacity-50" />
      </Button>
    </PopoverTrigger>

    <PopoverContent
      align="start"
      :class="
        cn(
          'max-w-[calc(100vw-2rem)] rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]',
          variant === 'node'
            ? 'w-[var(--reka-popover-trigger-width)] min-w-56 max-w-72'
            : 'w-80'
        )
      "
      @click.stop
    >
      <Command>
        <CommandInput
          placeholder="搜索模型..."
          :wrapper-class="variant === 'node' ? 'h-7 gap-1 px-2' : undefined"
          :class="variant === 'node' ? 'h-7 py-1 text-xs' : 'h-8'"
        />
        <CommandList :class="variant === 'node' ? 'max-h-56' : undefined">
          <div
            v-if="loading || loadError || !options.length"
            class="space-y-2 px-4 py-6 text-center text-xs text-muted-foreground"
          >
            <div>{{ loading ? '加载中...' : loadError || '暂无模型能力' }}</div>
            <Button
              v-if="!loading"
              variant="ghost"
              size="sm"
              class="h-auto gap-1 rounded-lg px-2 py-1 text-xs text-pill-active-icon hover:bg-accent-soft hover:text-pill-active-icon"
              @click.stop="openIntegrations"
            >
              前往集成管理
              <ExternalLink data-icon="inline-end" />
            </Button>
          </div>
          <CommandEmpty v-else>
            <div class="space-y-2 py-3 text-center">
              <div>没有匹配的模型</div>
            </div>
          </CommandEmpty>
          <CommandGroup v-if="options.length">
            <CommandItem
              v-for="option in options"
              :key="option.id"
              :value="`${option.displayName} ${option.modelName} ${option.provider}`"
              :disabled="!option.available"
              :class="cn('gap-2', variant === 'node' ? 'items-center py-1' : 'items-start py-1.5')"
              @click="select(option)"
            >
              <span
                :class="
                  cn(
                    'inline-flex shrink-0 items-center justify-center overflow-hidden rounded-md',
                    variant === 'node' ? 'size-5' : 'mt-0.5 size-7',
                    optionIconUsesDarkBackground(option) ? 'bg-zinc-900' : 'bg-muted'
                  )
                "
              >
                <img
                  v-if="optionIcon(option)"
                  :src="optionIcon(option)"
                  alt=""
                  class="size-4 object-contain"
                />
                <Cpu v-else class="size-3.5 text-muted-foreground" />
              </span>
              <span class="min-w-0 flex-1">
                <span
                  :class="
                    cn(
                      'block truncate font-medium text-foreground',
                      variant === 'node' ? 'text-xs' : 'text-sm'
                    )
                  "
                  :title="option.displayName"
                >
                  {{ option.displayName }}
                  <span
                    v-if="option.unavailableReason"
                    class="ml-1 font-normal text-amber-600"
                  >
                    {{ option.unavailableReason }}
                  </span>
                </span>
                <span
                  v-if="variant === 'node'"
                  class="block truncate text-[10px] leading-4 text-muted-foreground"
                  :title="formatNodeOptionSubtitle(option)"
                >
                  {{ formatNodeOptionSubtitle(option) }}
                </span>
                <span
                  v-else
                  class="block truncate text-xs text-muted-foreground"
                  :title="option.modelName"
                >
                  {{ option.provider
                  }}<template v-if="option.modelName !== option.displayName">
                    · {{ option.modelName }}</template
                  >
                </span>
                <span v-if="variant !== 'node'" class="mt-1 flex flex-wrap gap-0.5">
                  <span
                    v-if="option.contextWindow"
                    class="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                  >
                    上下文 {{ formatTokenCount(option.contextWindow) }}
                  </span>
                  <span
                    v-if="option.maxOutputTokens"
                    class="rounded bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground"
                  >
                    输出 {{ formatTokenCount(option.maxOutputTokens) }}
                  </span>
                  <span
                    v-if="option.imageSupport"
                    class="rounded bg-violet-500/10 px-1.5 py-0.5 text-[10px] text-violet-600 dark:text-violet-400"
                  >
                    视觉
                  </span>
                  <span
                    v-if="option.toolCalling"
                    class="rounded bg-emerald-500/10 px-1.5 py-0.5 text-[10px] text-emerald-600 dark:text-emerald-400"
                  >
                    工具
                  </span>
                  <span
                    v-if="option.thinkingMode"
                    class="rounded bg-accent-soft px-1.5 py-0.5 text-[10px] text-pill-active-icon"
                  >
                    思考
                  </span>
                </span>
              </span>
              <Check
                class="mt-1 size-3.5 shrink-0"
                :class="matchesRuntimeModelOption(option, modelValue) ? 'opacity-100' : 'opacity-0'"
              />
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
