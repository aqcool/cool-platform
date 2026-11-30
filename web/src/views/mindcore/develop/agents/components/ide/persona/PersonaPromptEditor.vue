<script setup lang="ts">
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { BookOpen } from 'lucide-vue-next';
import { DEFAULT_PERSONA_TEMPLATE } from './personaDefaultTemplate';
import { highlightPromptHtml } from './promptHighlight';
import { cozeAgentTheme as t } from '../cozeAgentTheme';

const props = defineProps<{
  modelValue: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
  focus: [];
  blur: [];
}>();

const scrollerRef = ref<HTMLElement | null>(null);
const backdropRef = ref<HTMLElement | null>(null);
const textareaRef = ref<HTMLTextAreaElement | null>(null);

const isEmpty = computed(() => !props.modelValue.trim());
const highlightedHtml = computed(() => highlightPromptHtml(props.modelValue || ''));

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLTextAreaElement).value);
  nextTick(syncEditorHeight);
}

function insertTemplate() {
  emit('update:modelValue', DEFAULT_PERSONA_TEMPLATE);
  nextTick(() => {
    syncEditorHeight();
    textareaRef.value?.focus();
  });
}

function syncEditorHeight() {
  const ta = textareaRef.value;
  const bd = backdropRef.value;
  if (!ta || !bd) return;
  const contentHeight = Math.max(bd.offsetHeight, 320);
  ta.style.height = `${contentHeight}px`;
}

watch(
  () => props.modelValue,
  () => nextTick(syncEditorHeight),
  { immediate: true },
);

onMounted(() => {
  syncEditorHeight();
  window.addEventListener('resize', syncEditorHeight);
});

onUnmounted(() => {
  window.removeEventListener('resize', syncEditorHeight);
});
</script>

<template>
  <div class="bot-debug-system flex min-h-0 flex-1 flex-col overflow-hidden">
    <div
      ref="scrollerRef"
      class="agent-ide-prompt-editor min-h-0 flex-1 overflow-y-auto overscroll-contain px-2 pt-3"
    >
      <div class="relative px-3">
        <div
          ref="backdropRef"
          class="pointer-events-none whitespace-pre-wrap break-words pb-8 text-sm leading-[1.65]"
          :style="{ color: t.textPrimary }"
          aria-hidden="true"
          v-html="highlightedHtml"
        />
        <textarea
          ref="textareaRef"
          :value="modelValue"
          class="absolute left-0 top-0 w-full resize-none overflow-hidden border-0 bg-transparent px-3 pb-8 text-sm leading-[1.65] outline-none"
          :style="{
            color: 'transparent',
            WebkitTextFillColor: 'transparent',
            caretColor: t.textPrimary,
          }"
          spellcheck="false"
          @input="onInput"
          @focus="emit('focus')"
          @blur="emit('blur')"
        />
      </div>
    </div>

    <div v-if="isEmpty" class="shrink-0 px-4 pb-4">
      <div
        class="rounded-xl border bg-white p-3 shadow-sm"
        :style="{ borderColor: t.iconBorder }"
      >
        <div class="mb-2 text-xs font-medium" :style="{ color: t.textSecondary }">
          推荐模板
        </div>
        <button
          type="button"
          class="flex w-full items-start gap-2.5 rounded-lg border p-2.5 text-left transition-colors hover:bg-[#f7f8fa]"
          :style="{ borderColor: t.iconBorder }"
          @click="insertTemplate"
        >
          <div class="flex size-8 shrink-0 items-center justify-center rounded-md bg-[#f2f3f5]">
            <BookOpen class="size-4 text-[#86909c]" stroke-width="1.75" />
          </div>
          <div class="min-w-0">
            <div class="text-[13px] font-medium" :style="{ color: t.textPrimary }">
              人物角色设定模板
            </div>
            <div
              class="mt-0.5 line-clamp-2 text-xs leading-relaxed"
              :style="{ color: t.textSecondary }"
            >
              包含人物基本信息、性格、语言风格等结构化占位符，适合角色扮演类智能体
            </div>
          </div>
        </button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.agent-ide-prompt-editor :deep(strong) {
  font-weight: 600;
}
</style>
