<script setup lang="ts">
import { computed } from 'vue';
import { Check, ChevronDown } from 'lucide-vue-next';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  type KnowledgeSourceType,
  getKnowledgeSourceOption,
  KNOWLEDGE_SOURCE_OPTIONS,
} from './orchestration/knowledgeSource';

const props = defineProps<{
  modelValue: KnowledgeSourceType;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: KnowledgeSourceType];
  select: [value: KnowledgeSourceType];
}>();

const current = computed(() => getKnowledgeSourceOption(props.modelValue));

function choose(value: KnowledgeSourceType) {
  if (value === props.modelValue) return;
  emit('update:modelValue', value);
  emit('select', value);
}
</script>

<template>
  <Popover>
    <PopoverTrigger as-child>
      <button
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-md px-1.5 text-xs text-[#4e5969] hover:bg-[rgba(46,46,56,0.06)] data-[state=open]:bg-[rgba(46,46,56,0.06)]"
        title="知识库来源"
      >
        <span
          class="inline-flex size-4 items-center justify-center rounded"
          :style="{ backgroundColor: current.iconBg }"
        >
          <component
            :is="current.icon"
            class="size-2.5"
            :style="{ color: current.iconColor }"
          />
        </span>
        <span>{{ current.label }}</span>
        <ChevronDown class="size-3 text-[#86909c]" />
      </button>
    </PopoverTrigger>
    <PopoverContent
      align="start"
      :side-offset="6"
      class="select-knowledge-item-dropdown w-[438px] p-1"
    >
      <ul role="listbox" class="flex flex-col">
        <li v-for="opt in KNOWLEDGE_SOURCE_OPTIONS" :key="opt.value" role="option">
          <button
            type="button"
            class="flex w-full items-start gap-2 rounded-md px-2 py-2.5 text-left transition-colors hover:bg-[rgba(46,46,56,0.04)]"
            :class="modelValue === opt.value ? 'bg-[#eef3ff]' : ''"
            :aria-selected="modelValue === opt.value"
            @click="choose(opt.value)"
          >
            <span class="mt-0.5 flex w-4 shrink-0 justify-center">
              <Check
                v-if="modelValue === opt.value"
                class="size-3.5 text-[#6b5cff]"
                stroke-width="2.5"
              />
            </span>
            <span
              class="inline-flex size-8 shrink-0 items-center justify-center rounded-md"
              :style="{ backgroundColor: opt.iconBg }"
            >
              <component
                :is="opt.icon"
                class="size-4"
                :style="{ color: opt.iconColor }"
              />
            </span>
            <span class="min-w-0 flex-1 pt-0.5">
              <span class="block text-sm font-medium leading-snug text-[#1d2129]">
                {{ opt.label }}
              </span>
              <span class="mt-1 block text-xs leading-[1.5] text-[#86909c]">
                {{ opt.description }}
              </span>
            </span>
          </button>
        </li>
      </ul>
    </PopoverContent>
  </Popover>
</template>
