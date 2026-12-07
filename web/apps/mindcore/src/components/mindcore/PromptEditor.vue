<script setup lang="ts">
import type { HTMLAttributes } from 'vue';
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { markdown } from '@codemirror/lang-markdown';
import { EditorSelection, EditorState } from '@codemirror/state';
import {
  Decoration,
  EditorView,
  MatchDecorator,
  ViewPlugin,
  type DecorationSet,
  type ViewUpdate,
  placeholder as codeMirrorPlaceholder,
} from '@codemirror/view';
import { basicSetup } from 'codemirror';
import { marked } from 'marked';
import { cn } from '@cool/ui/lib/utils';
import { sanitizeMarkdown } from '@cool/shared/utils/xss';

interface Props {
  modelValue: string;
  placeholder?: string;
  ariaLabel?: string;
  class?: HTMLAttributes['class'];
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '',
  ariaLabel: '提示词内容',
});

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const editorHost = ref<HTMLElement | null>(null);
const editing = ref(!props.modelValue);
const focused = ref(false);
let editorView: EditorView | null = null;
let syncingFromProps = false;

function escapeHtml(value: string) {
  return value
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

const renderedMarkdown = computed(() => {
  const contentWithVariables = props.modelValue.replace(
    /\{\{[^{}\n]+\}\}/g,
    (variable) =>
      `<span class="prompt-template-variable">${escapeHtml(variable)}</span>`
  );
  const html = marked.parse(contentWithVariables, {
    async: false,
    breaks: true,
    gfm: true,
  });

  return sanitizeMarkdown(html);
});

async function startEditing() {
  if (editing.value) return;
  editing.value = true;
  await nextTick();
  editorView?.focus();
}

const templateVariableMatcher = new MatchDecorator({
  regexp: /\{\{[^{}\n]+\}\}/g,
  decoration: Decoration.mark({ class: 'cm-template-variable' }),
});

const templateVariableHighlight = ViewPlugin.fromClass(
  class {
    decorations: DecorationSet;

    constructor(view: EditorView) {
      this.decorations = templateVariableMatcher.createDeco(view);
    }

    update(update: ViewUpdate) {
      this.decorations = templateVariableMatcher.updateDeco(update, this.decorations);
    }
  },
  {
    decorations: (plugin) => plugin.decorations,
  }
);

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    color: 'var(--foreground)',
    backgroundColor: 'transparent',
    fontSize: '14px',
  },
  '&.cm-focused': {
    outline: 'none',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: 'inherit',
    lineHeight: '1.65',
  },
  '.cm-content': {
    minHeight: '100%',
    padding: '12px 14px',
    caretColor: 'var(--foreground)',
  },
  '.cm-line': {
    padding: '0',
  },
  '.cm-gutters': {
    display: 'none',
  },
  '.cm-activeLine': {
    backgroundColor: 'transparent',
  },
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground, ::selection': {
    backgroundColor: 'color-mix(in oklab, var(--primary) 18%, transparent)',
  },
  '.cm-cursor, .cm-dropCursor': {
    borderLeftColor: 'var(--foreground)',
  },
  '.cm-placeholder': {
    color: 'var(--muted-foreground)',
  },
  '.cm-template-variable': {
    color: 'var(--primary)',
    backgroundColor: 'color-mix(in oklab, var(--primary) 10%, transparent)',
    borderRadius: '4px',
    fontWeight: '600',
    padding: '0 2px',
  },
});

onMounted(() => {
  if (!editorHost.value) return;

  editorView = new EditorView({
    parent: editorHost.value,
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        basicSetup,
        markdown(),
        templateVariableHighlight,
        editorTheme,
        EditorView.lineWrapping,
        codeMirrorPlaceholder(props.placeholder),
        EditorView.contentAttributes.of({
          'aria-label': props.ariaLabel,
          spellcheck: 'false',
          autocapitalize: 'off',
          autocomplete: 'off',
        }),
        EditorView.domEventHandlers({
          focus: () => {
            focused.value = true;
            editing.value = true;
            return false;
          },
          blur: () => {
            focused.value = false;
            editing.value = !editorView?.state.doc.toString();
            return false;
          },
        }),
        EditorView.updateListener.of((update) => {
          if (!update.docChanged || syncingFromProps) return;
          emit('update:modelValue', update.state.doc.toString());
        }),
      ],
    }),
  });
});

watch(
  () => props.modelValue,
  (value) => {
    if (!editorView || editorView.state.doc.toString() === value) return;
    syncingFromProps = true;
    editorView.dispatch({
      changes: { from: 0, to: editorView.state.doc.length, insert: value },
      selection: EditorSelection.cursor(
        Math.min(editorView.state.selection.main.head, value.length)
      ),
    });
    syncingFromProps = false;
    if (!focused.value) {
      editing.value = !value;
    }
  }
);

onBeforeUnmount(() => {
  editorView?.destroy();
  editorView = null;
});
</script>

<template>
  <div
    :class="
      cn(
        'min-h-0 overflow-hidden rounded-lg border border-input bg-transparent shadow-xs transition-[color,box-shadow]',
        focused && 'border-ring/55 bg-surface ring-2 ring-ring/20',
        props.class
      )
    "
  >
    <div v-show="editing" ref="editorHost" class="h-full" />
    <div
      v-show="!editing"
      class="prompt-markdown-preview h-full cursor-text overflow-auto px-4 py-3 text-sm"
      role="textbox"
      tabindex="0"
      :aria-label="props.ariaLabel"
      aria-readonly="true"
      @click="startEditing"
      @keydown.enter.prevent="startEditing"
      @keydown.space.prevent="startEditing"
      v-html="renderedMarkdown"
    />
  </div>
</template>

<style scoped>
.prompt-markdown-preview {
  line-height: 1.65;
  overflow-wrap: anywhere;
}

.prompt-markdown-preview :deep(h1),
.prompt-markdown-preview :deep(h2),
.prompt-markdown-preview :deep(h3),
.prompt-markdown-preview :deep(h4),
.prompt-markdown-preview :deep(h5),
.prompt-markdown-preview :deep(h6) {
  margin-block: 1.15em 0.45em;
  color: var(--foreground);
  font-weight: 650;
  line-height: 1.35;
}

.prompt-markdown-preview :deep(h1) {
  font-size: 1.15rem;
}

.prompt-markdown-preview :deep(h2) {
  font-size: 1.05rem;
}

.prompt-markdown-preview :deep(h3),
.prompt-markdown-preview :deep(h4),
.prompt-markdown-preview :deep(h5),
.prompt-markdown-preview :deep(h6) {
  font-size: 0.95rem;
}

.prompt-markdown-preview :deep(p) {
  margin-block: 0.5em;
}

.prompt-markdown-preview :deep(ul),
.prompt-markdown-preview :deep(ol) {
  margin-block: 0.5em;
  padding-left: 1.4rem;
}

.prompt-markdown-preview :deep(ul) {
  list-style: disc;
}

.prompt-markdown-preview :deep(ol) {
  list-style: decimal;
}

.prompt-markdown-preview :deep(li + li) {
  margin-top: 0.2em;
}

.prompt-markdown-preview :deep(blockquote) {
  margin-block: 0.75em;
  border-left: 3px solid var(--border);
  padding-left: 0.85rem;
  color: var(--muted-foreground);
}

.prompt-markdown-preview :deep(pre) {
  margin-block: 0.75em;
  overflow-x: auto;
  border-radius: 0.5rem;
  background: var(--muted);
  padding: 0.75rem;
}

.prompt-markdown-preview :deep(code) {
  border-radius: 0.25rem;
  background: var(--muted);
  padding: 0.1rem 0.3rem;
  font-family: var(--font-mono);
  font-size: 0.9em;
}

.prompt-markdown-preview :deep(pre code) {
  background: transparent;
  padding: 0;
}

.prompt-markdown-preview :deep(a) {
  color: var(--primary);
  text-decoration: underline;
  text-underline-offset: 3px;
}

.prompt-markdown-preview :deep(.prompt-template-variable) {
  border-radius: 0.25rem;
  background: color-mix(in oklab, var(--primary) 10%, transparent);
  padding-inline: 0.18rem;
  color: var(--primary);
  font-weight: 600;
}

.prompt-markdown-preview :deep(:first-child) {
  margin-top: 0;
}

.prompt-markdown-preview :deep(:last-child) {
  margin-bottom: 0;
}
</style>
