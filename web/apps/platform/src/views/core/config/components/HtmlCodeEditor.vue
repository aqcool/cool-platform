<script lang="ts">
const VOID_HTML_TAGS = new Set([
  'area',
  'base',
  'br',
  'col',
  'embed',
  'hr',
  'img',
  'input',
  'link',
  'meta',
  'param',
  'source',
  'track',
  'wbr',
]);

const RAW_HTML_TAGS = new Set(['style', 'script', 'pre', 'textarea']);

interface HtmlToken {
  type: 'comment' | 'doctype' | 'close' | 'open' | 'self' | 'text';
  raw: string;
  tagName?: string;
}

function tokenizeHtml(source: string): HtmlToken[] {
  const tokenPattern =
    /<!--[\s\S]*?-->|<!DOCTYPE[^>]*>|<\/([a-zA-Z0-9:-]+)\s*>|<([a-zA-Z0-9:-]+)(?:"[^"]*"|'[^']*'|[^'">])*>/gi;
  const tokens: HtmlToken[] = [];
  let lastIndex = 0;

  for (const match of source.matchAll(tokenPattern)) {
    const index = match.index ?? 0;
    if (index > lastIndex) {
      tokens.push({ type: 'text', raw: source.slice(lastIndex, index) });
    }
    const raw = match[0];
    if (raw.startsWith('<!--')) {
      tokens.push({ type: 'comment', raw });
    } else if (/^<!doctype/i.test(raw)) {
      tokens.push({ type: 'doctype', raw });
    } else if (match[1]) {
      tokens.push({ type: 'close', raw, tagName: match[1].toLowerCase() });
    } else if (match[2]) {
      const tagName = match[2].toLowerCase();
      const isSelfClosing = raw.endsWith('/>') || VOID_HTML_TAGS.has(tagName);
      tokens.push({ type: isSelfClosing ? 'self' : 'open', raw, tagName });
    }
    lastIndex = index + raw.length;
  }

  if (lastIndex < source.length) {
    tokens.push({ type: 'text', raw: source.slice(lastIndex) });
  }
  return tokens;
}

/**
 * 轻量化 HTML 模板格式化函数：保持 `{{.var}}` 模板变量与属性原样不变，
 * 对块级嵌套结构按 2 空格缩进，短文本叶子标签保持单行紧凑输出。
 */
export function formatHtml(source: string): string {
  if (!source || !/<[a-z!/][^>]*>/i.test(source)) {
    return source;
  }

  const tokens = tokenizeHtml(source.trim());
  const lines: string[] = [];
  let indent = 0;
  let inRawTag: string | null = null;
  let rawBuffer = '';

  const pad = (level: number) => '  '.repeat(Math.max(0, level));

  for (let i = 0; i < tokens.length; i += 1) {
    const token = tokens[i]!;

    if (inRawTag) {
      if (token.type === 'close' && token.tagName === inRawTag) {
        if (rawBuffer.trim()) {
          lines.push(`${pad(indent)}${rawBuffer.trim()}`);
        }
        indent = Math.max(0, indent - 1);
        lines.push(`${pad(indent)}${token.raw}`);
        inRawTag = null;
        rawBuffer = '';
      } else {
        rawBuffer += token.raw;
      }
      continue;
    }

    if (token.type === 'text') {
      const trimmed = token.raw.trim();
      if (trimmed) {
        lines.push(`${pad(indent)}${trimmed}`);
      }
      continue;
    }

    if (token.type === 'comment' || token.type === 'doctype' || token.type === 'self') {
      lines.push(`${pad(indent)}${token.raw}`);
      continue;
    }

    if (token.type === 'open') {
      const next = tokens[i + 1];
      const afterNext = tokens[i + 2];

      // 空标签直接单行输出，如 <div></div>
      if (next?.type === 'close' && next.tagName === token.tagName) {
        lines.push(`${pad(indent)}${token.raw}${next.raw}`);
        i += 1;
        continue;
      }

      // 短文本叶子标签单行输出，如 <p>尊敬的 {{.username}}：</p>
      if (
        !RAW_HTML_TAGS.has(token.tagName ?? '') &&
        next?.type === 'text' &&
        afterNext?.type === 'close' &&
        afterNext.tagName === token.tagName
      ) {
        const inlineText = next.raw.trim();
        if (!inlineText.includes('\n') && inlineText.length <= 140) {
          lines.push(`${pad(indent)}${token.raw}${inlineText}${afterNext.raw}`);
          i += 2;
          continue;
        }
      }

      lines.push(`${pad(indent)}${token.raw}`);
      indent += 1;
      if (token.tagName && RAW_HTML_TAGS.has(token.tagName)) {
        inRawTag = token.tagName;
        rawBuffer = '';
      }
      continue;
    }

    if (token.type === 'close') {
      indent = Math.max(0, indent - 1);
      lines.push(`${pad(indent)}${token.raw}`);
    }
  }

  return lines.join('\n');
}
</script>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { html } from '@codemirror/lang-html';
import { HighlightStyle, syntaxHighlighting } from '@codemirror/language';
import { Compartment, EditorSelection, EditorState } from '@codemirror/state';
import {
  Decoration,
  EditorView,
  MatchDecorator,
  ViewPlugin,
  placeholder as codeMirrorPlaceholder,
} from '@codemirror/view';
import { tags } from '@lezer/highlight';
import { basicSetup } from 'codemirror';
import { AlignLeft, WrapText } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';

interface Props {
  modelValue: string;
  placeholder?: string;
  ariaLabel?: string;
}

const props = withDefaults(defineProps<Props>(), {
  placeholder: '',
  ariaLabel: 'HTML 模板编辑器',
});

const emit = defineEmits<{
  (event: 'update:modelValue', value: string): void;
}>();

const editorHost = ref<HTMLElement | null>(null);
const cursorLine = ref(1);
const cursorColumn = ref(1);
const lineWrappingEnabled = ref(true);
const lineWrappingCompartment = new Compartment();

let editorView: EditorView | null = null;
let syncingFromProps = false;

const goTemplateVarDecorator = new MatchDecorator({
  regexp: /\{\{\s*\.?[a-zA-Z0-9_]+\s*\}\}/g,
  decoration: () => Decoration.mark({ class: 'cm-go-template-var' }),
});

const goTemplateVarPlugin = ViewPlugin.fromClass(
  class {
    decorations;
    constructor(view: EditorView) {
      this.decorations = goTemplateVarDecorator.createDeco(view);
    }
    update(update: Parameters<typeof goTemplateVarDecorator.updateDeco>[0]) {
      this.decorations = goTemplateVarDecorator.updateDeco(update, this.decorations);
    }
  },
  {
    decorations: (plugin) => plugin.decorations,
  }
);

const htmlHighlightStyle = HighlightStyle.define([
  { tag: tags.tagName, color: 'var(--cm-tok-tag)' },
  { tag: tags.angleBracket, color: 'var(--cm-tok-bracket)' },
  { tag: tags.attributeName, color: 'var(--cm-tok-attr)' },
  { tag: [tags.attributeValue, tags.string], color: 'var(--cm-tok-string)' },
  { tag: [tags.propertyName, tags.definition(tags.propertyName)], color: 'var(--cm-tok-prop)' },
  { tag: [tags.keyword, tags.atom, tags.bool], color: 'var(--cm-tok-keyword)' },
  { tag: [tags.number, tags.unit, tags.color], color: 'var(--cm-tok-number)' },
  { tag: tags.comment, color: 'var(--cm-tok-comment)', fontStyle: 'italic' },
]);

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    color: 'var(--foreground)',
    backgroundColor: 'var(--background)',
    fontSize: '12.5px',
  },
  '&.cm-focused': {
    outline: 'none',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
    lineHeight: '1.65',
  },
  '.cm-content': {
    padding: '10px 0',
    caretColor: 'var(--foreground)',
  },
  '.cm-line': {
    padding: '0 12px',
  },
  '.cm-gutters': {
    color: 'var(--muted-foreground)',
    backgroundColor: 'var(--cm-gutter-bg)',
    borderRight: '1px solid var(--hairline)',
    userSelect: 'none',
  },
  '.cm-gutterElement': {
    padding: '0 10px 0 8px',
    minWidth: '34px',
  },
  '.cm-activeLine, .cm-activeLineGutter': {
    backgroundColor: 'var(--cm-active-line)',
  },
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground, ::selection': {
    backgroundColor: 'var(--cm-selection)',
  },
  '.cm-cursor, .cm-dropCursor': {
    borderLeftColor: 'var(--foreground)',
  },
  '.cm-go-template-var': {
    color: 'var(--cm-tok-var)',
    backgroundColor: 'var(--cm-tok-var-bg)',
    borderRadius: '3px',
    padding: '0 2px',
    fontWeight: '500',
  },
  '.cm-panels': {
    color: 'var(--foreground)',
    backgroundColor: 'var(--muted)',
  },
  '.cm-panels.cm-panels-top': {
    borderBottom: '1px solid var(--hairline)',
  },
});

function updateCursorStatus(state: EditorState) {
  const head = state.selection.main.head;
  const line = state.doc.lineAt(head);
  cursorLine.value = line.number;
  cursorColumn.value = head - line.from + 1;
}

function toggleLineWrapping() {
  lineWrappingEnabled.value = !lineWrappingEnabled.value;
  editorView?.dispatch({
    effects: lineWrappingCompartment.reconfigure(
      lineWrappingEnabled.value ? EditorView.lineWrapping : []
    ),
  });
  editorView?.focus();
}

function format() {
  const current = editorView ? editorView.state.doc.toString() : props.modelValue ?? '';
  const formatted = formatHtml(current);
  if (formatted === current) {
    editorView?.focus();
    return;
  }
  if (editorView) {
    syncingFromProps = true;
    editorView.dispatch({
      changes: { from: 0, to: editorView.state.doc.length, insert: formatted },
      selection: EditorSelection.cursor(0),
    });
    syncingFromProps = false;
    editorView.focus();
  }
  emit('update:modelValue', formatted);
}

function insertText(text: string) {
  if (!editorView) {
    emit('update:modelValue', `${props.modelValue ?? ''}${text}`);
    return;
  }
  const { from, to } = editorView.state.selection.main;
  editorView.dispatch({
    changes: { from, to, insert: text },
    selection: EditorSelection.cursor(from + text.length),
  });
  editorView.focus();
}

defineExpose({ format, insertText });

onMounted(() => {
  if (!editorHost.value) return;

  editorView = new EditorView({
    parent: editorHost.value,
    state: EditorState.create({
      doc: props.modelValue ?? '',
      extensions: [
        basicSetup,
        editorTheme,
        html({ matchClosingTags: true, autoCloseTags: true }),
        syntaxHighlighting(htmlHighlightStyle),
        goTemplateVarPlugin,
        lineWrappingCompartment.of(EditorView.lineWrapping),
        codeMirrorPlaceholder(props.placeholder),
        EditorView.contentAttributes.of({
          'aria-label': props.ariaLabel,
          spellcheck: 'false',
          autocapitalize: 'off',
          autocomplete: 'off',
        }),
        EditorView.updateListener.of((update) => {
          if (update.docChanged || update.selectionSet) updateCursorStatus(update.state);
          if (!update.docChanged || syncingFromProps) return;
          emit('update:modelValue', update.state.doc.toString());
        }),
      ],
    }),
  });
  updateCursorStatus(editorView.state);
  requestAnimationFrame(() => editorView?.requestMeasure());
});

watch(
  () => props.modelValue,
  (value) => {
    const nextValue = value ?? '';
    if (!editorView || editorView.state.doc.toString() === nextValue) return;
    syncingFromProps = true;
    editorView.dispatch({
      changes: { from: 0, to: editorView.state.doc.length, insert: nextValue },
      selection: EditorSelection.cursor(
        Math.min(editorView.state.selection.main.head, nextValue.length)
      ),
    });
    syncingFromProps = false;
  }
);

onBeforeUnmount(() => {
  editorView?.destroy();
  editorView = null;
});
</script>

<template>
  <div
    class="html-editor-shell overflow-hidden rounded-lg border border-[var(--hairline)] bg-background transition-colors focus-within:border-ring focus-within:ring-2 focus-within:ring-ring/20"
  >
    <div
      class="flex h-9 items-center justify-between gap-2 border-b border-[var(--hairline)] bg-muted/40 px-3"
    >
      <span class="font-mono text-xs font-medium text-foreground">HTML</span>
      <div class="flex items-center gap-1">
        <Button type="button" variant="ghost" size="sm" class="h-7 px-2 text-xs" @click="format">
          <AlignLeft class="mr-1 size-3.5" />
          格式化
        </Button>
        <Button
          type="button"
          :variant="lineWrappingEnabled ? 'secondary' : 'ghost'"
          size="sm"
          class="h-7 px-2 text-xs"
          @click="toggleLineWrapping"
        >
          <WrapText class="mr-1 size-3.5" />
          换行
        </Button>
      </div>
    </div>

    <div ref="editorHost" class="h-[320px]" />

    <div
      class="flex h-7 items-center justify-between border-t border-[var(--hairline)] bg-muted/30 px-3 font-mono text-[11px] text-muted-foreground"
    >
      <span>第 {{ cursorLine }} 行，第 {{ cursorColumn }} 列</span>
      <span>HTML · 2 空格</span>
    </div>
  </div>
</template>

<style scoped>
.html-editor-shell {
  --cm-gutter-bg: color-mix(in oklab, var(--muted) 45%, var(--background));
  --cm-active-line: color-mix(in oklab, var(--accent) 55%, transparent);
  --cm-selection: color-mix(in oklab, var(--primary) 18%, transparent);
  --cm-tok-tag: #0369a1;
  --cm-tok-bracket: #64748b;
  --cm-tok-attr: #7c3aed;
  --cm-tok-string: #047857;
  --cm-tok-prop: #0f766e;
  --cm-tok-keyword: #be185d;
  --cm-tok-number: #b45309;
  --cm-tok-comment: #64748b;
  --cm-tok-var: #b45309;
  --cm-tok-var-bg: rgba(245, 158, 11, 0.14);
}

:global(.dark) .html-editor-shell {
  --cm-gutter-bg: color-mix(in oklab, var(--muted) 35%, var(--background));
  --cm-active-line: color-mix(in oklab, var(--accent) 40%, transparent);
  --cm-selection: color-mix(in oklab, var(--primary) 28%, transparent);
  --cm-tok-tag: #38bdf8;
  --cm-tok-bracket: #94a3b8;
  --cm-tok-attr: #c084fc;
  --cm-tok-string: #34d399;
  --cm-tok-prop: #2dd4bf;
  --cm-tok-keyword: #f472b6;
  --cm-tok-number: #fbbf24;
  --cm-tok-comment: #64748b;
  --cm-tok-var: #fbbf24;
  --cm-tok-var-bg: rgba(245, 158, 11, 0.18);
}
</style>
