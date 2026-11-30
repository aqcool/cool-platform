<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Check, ChevronDown, Cpu } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@/components/ui/command';
import { cn } from '@/lib/utils';
import { ListIntegrations } from '@/api/mindcore/v1/integration';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    /** header：编排区模型块标题栏右侧紧凑选择器 */
    variant?: 'default' | 'header';
  }>(),
  { variant: 'default' },
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

interface ModelOption {
  id: string;
  label: string;
  provider: string;
  modelName: string;
}

const open = ref(false);

const {
  loading,
  data: integrationsRes,
  send: loadModels,
} = useMindcoreRequest(
  () => ListIntegrations({ integration_type: 'model', status: 1, page_size: 100 }),
  { initialData: { items: [] as any[] } }
);

const options = computed<ModelOption[]>(() => {
  const items = integrationsRes.value?.items || [];
  const models: ModelOption[] = [];
  for (const item of items) {
    try {
      const providerLabel = item.provider_type || item.name;
      if (item.items && item.items.length > 0) {
        for (const modelItem of item.items) {
          const data = JSON.parse(modelItem.data || '{}');
          if (data.type && data.type !== 'chat_model') continue;
          models.push({
            id: `${providerLabel}/${modelItem.item_key}`,
            label: `${providerLabel} / ${modelItem.name}`,
            provider: providerLabel,
            modelName: modelItem.name,
          });
        }
        continue;
      }
      const config = JSON.parse(item.config || '{}');
      if (config.models && Array.isArray(config.models)) {
        for (const m of config.models) {
          models.push({
            id: `${providerLabel}/${m.name}`,
            label: `${providerLabel} / ${m.name}`,
            provider: providerLabel,
            modelName: m.name,
          });
        }
      } else if (config.default_model) {
        models.push({
          id: config.default_model,
          label: `${providerLabel} / ${config.default_model}`,
          provider: providerLabel,
          modelName: config.default_model,
        });
      }
    } catch {
      // skip invalid config
    }
  }
  return models;
});

function select(option: ModelOption) {
  emit('update:modelValue', option.id);
  open.value = false;
}

const selectedOption = computed(() => options.value.find((o) => o.id === props.modelValue));

const selectedLabel = computed(
  () => selectedOption.value?.label || props.modelValue || '选择模型',
);

const selectedShortLabel = computed(() => {
  if (selectedOption.value?.modelName) return selectedOption.value.modelName;
  const raw = props.modelValue?.trim();
  if (!raw) return '选择模型';
  const parts = raw.split('/');
  return parts[parts.length - 1] || raw;
});

onMounted(loadModels);
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <button
        v-if="variant === 'header'"
        type="button"
        :class="
          cn(
            'inline-flex max-w-[200px] items-center gap-1.5 rounded-lg border border-solid px-1.5 py-1 text-left transition-colors',
            open
              ? 'border-[#6b5cff] bg-[rgba(107,92,255,0.06)]'
              : 'border-[rgba(28,29,35,0.12)] bg-[rgba(46,46,56,0.02)] hover:bg-[rgba(46,46,56,0.06)]',
          )
        "
        @click.stop
      >
        <span
          class="inline-flex size-4 shrink-0 items-center justify-center overflow-hidden rounded bg-[#eef3ff]"
        >
          <Cpu class="size-2.5 text-[#5a5cf5]" />
        </span>
        <span class="truncate text-xs font-medium text-[#1d2129]">
          {{ selectedShortLabel }}
        </span>
        <ChevronDown class="size-3.5 shrink-0 text-[#86909c]" />
      </button>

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
      :align="variant === 'header' ? 'end' : 'start'"
      class="w-[320px] p-0"
      @click.stop
    >
      <Command>
        <CommandInput placeholder="搜索模型..." class="h-9" />
        <CommandList>
          <CommandEmpty>{{ loading ? '加载中...' : '无可用模型' }}</CommandEmpty>
          <CommandGroup>
            <CommandItem
              v-for="option in options"
              :key="option.id"
              :value="option.id"
              @click="select(option)"
            >
              <Check
                class="mr-2 size-4 shrink-0"
                :class="modelValue === option.id ? 'opacity-100' : 'opacity-0'"
              />
              <span class="truncate">{{ option.label }}</span>
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
