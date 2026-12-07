<script setup lang="ts">
import { computed, ref, shallowRef, watch } from 'vue';
import { BookOpen, Check, ChevronDown, Database, LoaderCircle, Plug, Workflow, Wrench } from 'lucide-vue-next';
import {
  isDatabaseRuntimeAccessDisabled,
  ListDatabases,
} from '@cool/api/mindcore/v1/database';
import {
  isKnowledgeRuntimeEnabled,
  ListKnowledges,
} from '@cool/api/mindcore/v1/knowledge';
import {
  isPluginRuntimeEnabled,
  isToolRuntimeEnabled,
  ListPlugins,
  ListTools,
} from '@cool/api/mindcore/v1/plugin';
import {
  isWorkflowRuntimeEnabled,
  ListWorkflows,
} from '@cool/api/mindcore/v1/workflow';
import { Button } from '@cool/ui/components/ui/button';
import { Command, CommandEmpty, CommandGroup, CommandInput, CommandItem, CommandList } from '@cool/ui/components/ui/command';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';

export type WorkflowAssetKind = 'knowledge' | 'database' | 'plugin' | 'tool' | 'workflow';

interface AssetOption {
  id: string;
  label: string;
}

const props = defineProps<{
  modelValue: string | number;
  kind: WorkflowAssetKind;
  parentId?: string | number;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const options = shallowRef<AssetOption[]>([]);
const loading = shallowRef(false);
const loadFailed = shallowRef(false);
const open = ref(false);
let requestSerial = 0;

const labels: Record<WorkflowAssetKind, string> = {
  knowledge: '知识库',
  database: '数据库',
  plugin: '插件',
  tool: '工具',
  workflow: '工作流',
};

const icons = {
  knowledge: BookOpen,
  database: Database,
  plugin: Plug,
  tool: Wrench,
  workflow: Workflow,
};

const selectedValue = computed(() => String(props.modelValue || ''));
const selectedMissing = computed(
  () => Boolean(selectedValue.value && !options.value.some((option) => option.id === selectedValue.value))
);
const selectedOption = computed(() => options.value.find((option) => option.id === selectedValue.value));
const placeholder = computed(() => {
  if (loading.value) return `加载${labels[props.kind]}...`;
  if (loadFailed.value) return `${labels[props.kind]}加载失败`;
  if (props.kind === 'tool' && !props.parentId) return '先选择插件';
  return `选择${labels[props.kind]}`;
});
const iconComponent = computed(() => icons[props.kind]);

async function fetchOptions(): Promise<AssetOption[]> {
  switch (props.kind) {
    case 'knowledge': {
      const result = await ListKnowledges({ page: 1, page_size: 100 });
      return (result.items || [])
        .filter(isKnowledgeRuntimeEnabled)
        .map((item) => ({ id: String(item.id), label: item.name }));
    }
    case 'database': {
      const result = await ListDatabases({ page: 1, page_size: 100 });
      return (result.items || [])
        .filter((item) => !isDatabaseRuntimeAccessDisabled(item))
        .map((item) => ({ id: String(item.id), label: item.name }));
    }
    case 'plugin': {
      const result = await ListPlugins({ page: 1, page_size: 100 });
      return (result.items || [])
        .filter(isPluginRuntimeEnabled)
        .map((item) => ({ id: String(item.id), label: item.name }));
    }
    case 'tool': {
      if (!props.parentId) return [];
      const result = await ListTools(props.parentId, { page: 1, page_size: 100 });
      return (result.items || [])
        .filter(isToolRuntimeEnabled)
        .map((item) => ({ id: String(item.id), label: item.name }));
    }
    case 'workflow': {
      const result = await ListWorkflows({ page: 1, page_size: 100 });
      return (result.items || [])
        .filter(isWorkflowRuntimeEnabled)
        .map((item) => ({ id: String(item.id), label: item.name }));
    }
  }
}

async function loadOptions() {
  const currentRequest = ++requestSerial;
  loading.value = true;
  loadFailed.value = false;
  try {
    const nextOptions = await fetchOptions();
    if (currentRequest === requestSerial) options.value = nextOptions;
  } catch {
    if (currentRequest === requestSerial) {
      options.value = [];
      loadFailed.value = true;
    }
  } finally {
    if (currentRequest === requestSerial) loading.value = false;
  }
}

function updateValue(value: unknown) {
  const nextValue = String(value || '');
  if (!nextValue) return;
  emit('update:modelValue', nextValue);
  open.value = false;
}

watch(
  () => [props.kind, props.parentId] as const,
  () => void loadOptions(),
  { immediate: true }
);
</script>

<template>
  <Popover v-model:open="open">
    <PopoverTrigger as-child>
      <Button
        variant="outline"
        role="combobox"
        class="nodrag nowheel h-8 w-full justify-between gap-2 px-2.5 text-left text-xs font-normal"
        :disabled="loading || (kind === 'tool' && !parentId)"
        @pointerdown.stop
      >
        <span class="flex min-w-0 items-center gap-2">
          <component :is="iconComponent" class="size-3.5 shrink-0 text-muted-foreground" />
          <span class="truncate" :class="!selectedOption && 'text-muted-foreground'">
            {{ selectedOption?.label || (selectedMissing ? `${labels[kind]}已不可用` : placeholder) }}
          </span>
        </span>
        <LoaderCircle v-if="loading" class="size-3.5 shrink-0 animate-spin text-muted-foreground" />
        <ChevronDown v-else class="size-3.5 shrink-0 text-muted-foreground" />
      </Button>
    </PopoverTrigger>

    <PopoverContent align="start" class="w-[280px] p-0" @click.stop>
      <Command>
        <CommandInput :placeholder="`搜索${labels[kind]}...`" class="h-9" />
        <CommandList class="max-h-56">
          <CommandEmpty>
            {{ loadFailed ? `${labels[kind]}加载失败` : `暂无可用${labels[kind]}` }}
          </CommandEmpty>
          <CommandGroup>
            <CommandItem
              v-for="option in options"
              :key="option.id"
              :value="option.label"
              class="gap-2"
              @click="updateValue(option.id)"
            >
              <component :is="iconComponent" class="size-3.5 shrink-0 text-muted-foreground" />
              <span class="min-w-0 flex-1 truncate">{{ option.label }}</span>
              <Check
                class="size-4 shrink-0"
                :class="option.id === selectedValue ? 'opacity-100' : 'opacity-0'"
              />
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
