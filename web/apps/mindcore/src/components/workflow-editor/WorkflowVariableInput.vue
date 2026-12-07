<script setup lang="ts">
import { computed, inject, shallowRef } from 'vue';
import {
  Braces,
  Check,
  ChevronDown,
  Hash,
  ListTree,
  SearchX,
  ToggleLeft,
  Type,
  Waypoints,
  X,
} from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from '@cool/ui/components/ui/command';
import { Popover, PopoverAnchor, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import type { WorkflowContextVariable } from './context-variables';
import type { WorkflowVariableReference } from './types';
import WorkflowIconBadge from './WorkflowIconBadge.vue';
import WorkflowTemplateEditor from './WorkflowTemplateEditor.vue';
import {
  WORKFLOW_INPUT_BINDING_ACCESS,
  WORKFLOW_INPUT_BINDING_RECORDER,
  WORKFLOW_TEMPLATE_SEGMENT_ACCESS,
} from './variable-bindings';
import { reconcileTemplateSegments } from './template-segments';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    options: WorkflowContextVariable[];
    mode?: 'reference' | 'template';
    multiple?: boolean;
    multiline?: boolean;
    placeholder?: string;
    bindingKey?: string;
  }>(),
  {
    mode: 'reference',
    multiline: true,
    placeholder: '输入 / 选择变量',
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
  'select:reference': [reference: WorkflowVariableReference];
}>();

const open = shallowRef(false);
const recordBinding = inject(WORKFLOW_INPUT_BINDING_RECORDER, undefined);
const bindingAccess = inject(WORKFLOW_INPUT_BINDING_ACCESS, undefined);
const templateSegments = inject(WORKFLOW_TEMPLATE_SEGMENT_ACCESS, undefined);
const templateEditorRef = shallowRef<InstanceType<typeof WorkflowTemplateEditor> | null>(null);
const selectedVariables = computed(
  () =>
    new Set(
      props.multiple
        ? props.modelValue
            .split(/[,，\n]/)
            .map((item) => item.trim())
            .filter(Boolean)
        : [props.modelValue].filter(Boolean)
    )
);
const referenceKey = (reference: WorkflowVariableReference) =>
  `${reference.source_node_id}:${reference.source_port_id}`;
const selectedReferences = computed(() =>
  props.bindingKey ? bindingAccess?.read(props.bindingKey) || [] : []
);
const selectedReferenceKeys = computed(() => new Set(selectedReferences.value.map(referenceKey)));
const usesStableBinding = computed(() => Boolean(props.bindingKey && bindingAccess));
const displayValue = computed(() => {
  if (usesStableBinding.value) {
    const values = Array.from(
      new Set(
        selectedReferences.value
          .map((reference) => reference.display_name?.trim())
          .filter((value): value is string => Boolean(value))
      )
    );
    if (props.multiple && selectedReferences.value.length > 2) {
      return `已选择 ${selectedReferences.value.length} 个变量`;
    }
    if (values.length) return values.join(', ');
    return '';
  }
  if (!props.multiple) return props.modelValue;
  const values = Array.from(selectedVariables.value);
  if (!values.length) return '';
  if (values.length <= 2) return values.join(', ');
  return `已选择 ${values.length} 个变量`;
});
const hasUnboundDisplayValue = computed(
  () =>
    usesStableBinding.value && Boolean(props.modelValue.trim()) && !selectedReferences.value.length
);
const groupedOptions = computed(() => {
  const groups = new Map<string, WorkflowContextVariable[]>();
  for (const option of props.options) {
    const items = groups.get(option.nodeId) || [];
    items.push(option);
    groups.set(option.nodeId, items);
  }
  return Array.from(groups.values());
});

function variableTypeIcon(dataType: string) {
  switch (dataType) {
    case 'string':
      return Type;
    case 'number':
      return Hash;
    case 'boolean':
      return ToggleLeft;
    case 'array':
      return ListTree;
    default:
      return Braces;
  }
}

function variableTypeTone(dataType: string) {
  switch (dataType) {
    case 'string':
      return 'border-violet-200/90 bg-violet-50 text-violet-700 dark:border-violet-800 dark:bg-violet-950/70 dark:text-violet-300';
    case 'number':
      return 'border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950/70 dark:text-amber-300';
    case 'boolean':
      return 'border-emerald-200/90 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/70 dark:text-emerald-300';
    case 'array':
      return 'border-cyan-200/90 bg-cyan-50 text-cyan-700 dark:border-cyan-800 dark:bg-cyan-950/70 dark:text-cyan-300';
    default:
      return 'border-blue-200/90 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-950/70 dark:text-blue-300';
  }
}

function isVariableSelected(option: WorkflowContextVariable) {
  return (
    selectedReferenceKeys.value.has(referenceKey(option.reference)) ||
    (!usesStableBinding.value && selectedVariables.value.has(option.variable))
  );
}

function openVariablePicker() {
  open.value = true;
}

const currentTemplateSegments = computed(() => {
  if (!props.bindingKey) return reconcileTemplateSegments(props.modelValue, []);
  return templateSegments?.read(props.bindingKey) || [];
});

function updateTemplateSegments(segments: import('./types').WorkflowTemplateSegment[]) {
  if (props.bindingKey) {
    templateSegments?.write(props.bindingKey, segments);
  }
}

function selectVariable(option: WorkflowContextVariable) {
  if (props.mode === 'template') {
    emit('select:reference', option.reference);
    open.value = false;
    templateEditorRef.value?.insertReference(option.reference);
    return;
  }
  if (props.multiple) {
    const optionKey = referenceKey(option.reference);
    const hasStableBindings = usesStableBinding.value;
    const removing = hasStableBindings
      ? selectedReferenceKeys.value.has(optionKey)
      : selectedVariables.value.has(option.variable);
    const nextReferences = hasStableBindings
      ? removing
        ? selectedReferences.value.filter((reference) => referenceKey(reference) !== optionKey)
        : [...selectedReferences.value, option.reference]
      : [];
    const nextValues = hasStableBindings
      ? Array.from(
          new Set(
            nextReferences
              .map((reference) => reference.display_name?.trim())
              .filter((value): value is string => Boolean(value))
          )
        )
      : Array.from(selectedVariables.value);
    if (!hasStableBindings) {
      if (removing) nextValues.splice(nextValues.indexOf(option.variable), 1);
      else nextValues.push(option.variable);
    }
    emit('update:modelValue', nextValues.join(', '));
    emit('select:reference', option.reference);
    if (props.bindingKey) {
      recordBinding?.(props.bindingKey, option.reference, removing ? 'remove' : 'append');
    }
    return;
  }
  emit('update:modelValue', option.variable);
  emit('select:reference', option.reference);
  if (props.bindingKey) recordBinding?.(props.bindingKey, option.reference, 'replace');
  open.value = false;
}

function clearReference(event: Event) {
  event.preventDefault();
  event.stopPropagation();
  emit('update:modelValue', '');
  for (const reference of selectedReferences.value) {
    if (props.bindingKey) recordBinding?.(props.bindingKey, reference, 'remove');
  }
  open.value = false;
}
</script>

<template>
  <Popover v-model:open="open">
    <template v-if="mode === 'template'">
      <PopoverAnchor as-child>
        <WorkflowTemplateEditor
          ref="templateEditorRef"
          :model-value="modelValue"
          :segments="currentTemplateSegments"
          :multiline="multiline"
          :placeholder="placeholder"
          @request-picker="openVariablePicker"
          @update:model-value="emit('update:modelValue', $event)"
          @update:segments="updateTemplateSegments"
        />
      </PopoverAnchor>
    </template>
    <PopoverTrigger v-else as-child>
      <Button
        variant="outline"
        role="combobox"
        :aria-expanded="open"
        :aria-invalid="hasUnboundDisplayValue || undefined"
        class="nodrag nowheel h-9 w-full justify-between gap-2 rounded-lg border-border/80 bg-background px-2 text-left text-xs font-normal shadow-[0_1px_2px_rgba(15,23,42,0.04)] hover:bg-muted/35"
        :class="hasUnboundDisplayValue && 'border-destructive/50'"
        @keydown.slash.prevent="openVariablePicker"
        @pointerdown.stop
      >
        <span class="flex min-w-0 items-center gap-2">
          <span
            class="flex size-6 shrink-0 items-center justify-center rounded-md border border-indigo-200/80 bg-indigo-50 text-indigo-600 dark:border-indigo-800 dark:bg-indigo-950/70 dark:text-indigo-300"
          >
            <Braces class="size-3.5" :stroke-width="1.9" />
          </span>
          <span class="truncate font-mono" :class="!displayValue && 'text-muted-foreground'">
            {{ displayValue || placeholder }}
          </span>
        </span>
        <span class="flex shrink-0 items-center gap-1 text-muted-foreground">
          <span
            v-if="displayValue"
            role="button"
            tabindex="0"
            class="inline-flex size-5 items-center justify-center rounded-sm hover:bg-muted hover:text-foreground"
            aria-label="清除变量引用"
            @click="clearReference"
            @keydown.enter="clearReference"
          >
            <X class="size-3" />
          </span>
          <ChevronDown class="size-3.5" />
        </span>
      </Button>
    </PopoverTrigger>

    <PopoverContent
      align="start"
      :side-offset="6"
      class="w-[var(--reka-popover-trigger-width)] max-w-[calc(100vw-24px)] overflow-hidden rounded-xl border-border/80 bg-popover p-0 shadow-[0_14px_35px_rgba(15,23,42,0.13),0_2px_8px_rgba(15,23,42,0.06)]"
      @click.stop
    >
      <Command class="rounded-xl">
        <div class="flex items-center justify-between gap-3 px-3 pb-2 pt-3">
          <div>
            <div class="text-xs font-semibold text-foreground">选择上游变量</div>
            <div class="mt-0.5 text-[10px] text-muted-foreground">引用已连接节点的输出</div>
          </div>
          <span
            class="rounded-md bg-muted px-1.5 py-0.5 text-[10px] text-muted-foreground tabular-nums"
          >
            {{ options.length }} 个可用
          </span>
        </div>
        <CommandInput
          placeholder="搜索变量或节点"
          class="h-8 py-2 text-xs"
          wrapper-class="mx-2.5 h-9 rounded-lg border border-border/70 bg-muted/30 px-2.5"
        />
        <CommandList class="max-h-72 px-1.5 pb-2 pt-1">
          <CommandEmpty class="px-4 py-8 text-xs text-muted-foreground">
            <SearchX class="mx-auto mb-2 size-5 opacity-50" />
            没有匹配的上游变量
          </CommandEmpty>
          <CommandGroup
            v-for="group in groupedOptions"
            :key="group[0]?.nodeId"
            :heading="group[0]?.nodeTitle"
            class="p-0 py-1 [&_[data-slot=command-group-heading]]:px-2 [&_[data-slot=command-group-heading]]:pb-1 [&_[data-slot=command-group-heading]]:pt-1.5"
          >
            <template #heading>
              <span class="flex min-w-0 items-center gap-1.5">
                <Waypoints class="size-3.5 shrink-0 text-primary/70" :stroke-width="1.8" />
                <span class="truncate text-[11px] font-semibold text-foreground">
                  {{ group[0]?.nodeTitle }}
                </span>
                <span class="ml-auto text-[10px] font-normal text-muted-foreground tabular-nums">
                  {{ group.length }}
                </span>
              </span>
            </template>
            <CommandItem
              v-for="option in group"
              :key="`${option.nodeId}:${option.portId}`"
              :value="`${option.variable} ${option.nodeTitle} ${option.outputLabel}`"
              class="group/variable mb-0.5 gap-2.5 rounded-lg border px-2 py-2 data-[highlighted]:border-border/80 data-[highlighted]:bg-muted/60"
              :class="
                isVariableSelected(option)
                  ? 'border-primary/15 bg-primary/[0.06]'
                  : 'border-transparent'
              "
              @select="selectVariable(option)"
            >
              <WorkflowIconBadge
                :icon="variableTypeIcon(option.dataType)"
                :tone="variableTypeTone(option.dataType)"
                size="sm"
              />
              <div class="min-w-0 flex-1">
                <div class="flex min-w-0 items-center gap-1.5">
                  <span class="truncate font-mono text-xs font-semibold text-foreground">
                    {{ option.variable }}
                  </span>
                  <span
                    class="shrink-0 rounded bg-muted px-1 py-0.5 font-mono text-[9px] leading-none text-muted-foreground"
                  >
                    {{ option.dataType }}
                  </span>
                </div>
                <div class="mt-0.5 truncate text-[11px] text-muted-foreground">
                  {{ option.outputLabel }}
                </div>
              </div>
              <span
                v-if="mode === 'reference'"
                class="flex size-5 shrink-0 items-center justify-center rounded-full transition-colors"
                :class="
                  isVariableSelected(option)
                    ? 'bg-primary text-primary-foreground'
                    : 'bg-muted text-transparent group-data-[highlighted]/variable:text-muted-foreground'
                "
              >
                <Check class="size-3" :stroke-width="2.5" />
              </span>
            </CommandItem>
          </CommandGroup>
        </CommandList>
      </Command>
    </PopoverContent>
  </Popover>
</template>
