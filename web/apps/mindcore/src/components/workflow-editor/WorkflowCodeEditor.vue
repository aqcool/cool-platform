<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue';
import { basicSetup } from 'codemirror';
import { python } from '@codemirror/lang-python';
import { StreamLanguage } from '@codemirror/language';
import { shell } from '@codemirror/legacy-modes/mode/shell';
import { Compartment, EditorSelection, EditorState, type Extension } from '@codemirror/state';
import { EditorView, placeholder as codeMirrorPlaceholder } from '@codemirror/view';
import { Maximize2, Minimize2, WrapText } from 'lucide-vue-next';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@cool/ui/components/ui/tooltip';
import { cn } from '@cool/ui/lib/utils';

type CodeLanguage = 'python' | 'bash';

interface Props {
  modelValue: string;
  language?: CodeLanguage;
  placeholder?: string;
  ariaLabel?: string;
  expanded?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  language: 'python',
  placeholder: '',
  ariaLabel: '代码编辑器',
  expanded: false,
});

const emit = defineEmits<{
  (event: 'update:modelValue', value: string): void;
  (event: 'update:expanded', value: boolean): void;
}>();

const editorHost = ref<HTMLElement | null>(null);
const cursorLine = ref(1);
const cursorColumn = ref(1);
const lineWrappingEnabled = ref(true);
const languageCompartment = new Compartment();
const lineWrappingCompartment = new Compartment();
let editorView: EditorView | null = null;
let syncingFromProps = false;

const fileName = computed(() => props.language === 'bash' ? 'script.sh' : 'main.py');
const languageLabel = computed(() => props.language === 'bash' ? 'Bash' : 'Python');

const editorTheme = EditorView.theme({
  '&': {
    height: '100%',
    color: 'var(--foreground)',
    backgroundColor: 'var(--background)',
    fontSize: '13px',
  },
  '&.cm-focused': {
    outline: 'none',
  },
  '.cm-scroller': {
    overflow: 'auto',
    fontFamily: 'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace',
    lineHeight: '1.6',
  },
  '.cm-content': {
    padding: '12px 0',
    caretColor: 'var(--foreground)',
  },
  '.cm-line': {
    padding: '0 12px',
  },
  '.cm-gutters': {
    color: 'var(--muted-foreground)',
    backgroundColor: 'var(--muted)',
    borderRight: '1px solid var(--border)',
  },
  '.cm-gutterElement': {
    padding: '0 10px 0 8px',
  },
  '.cm-activeLine, .cm-activeLineGutter': {
    backgroundColor: 'color-mix(in oklab, var(--accent) 65%, transparent)',
  },
  '.cm-selectionBackground, &.cm-focused .cm-selectionBackground, ::selection': {
    backgroundColor: 'color-mix(in oklab, var(--primary) 22%, transparent)',
  },
  '.cm-cursor, .cm-dropCursor': {
    borderLeftColor: 'var(--foreground)',
  },
  '.cm-panels': {
    color: 'var(--foreground)',
    backgroundColor: 'var(--muted)',
  },
  '.cm-panels.cm-panels-top': {
    borderBottom: '1px solid var(--border)',
  },
  '.cm-search': {
    display: 'flex',
    flexWrap: 'wrap',
    alignItems: 'center',
    gap: '6px',
    padding: '8px',
  },
  '.cm-search label': {
    display: 'inline-flex',
    alignItems: 'center',
    gap: '4px',
  },
  '.cm-textfield': {
    minHeight: '28px',
    color: 'var(--foreground)',
    backgroundColor: 'var(--background)',
    border: '1px solid var(--border)',
    borderRadius: 'calc(var(--radius) - 2px)',
    padding: '3px 8px',
    outline: 'none',
  },
  '.cm-button': {
    minHeight: '28px',
    color: 'var(--foreground)',
    backgroundImage: 'none',
    backgroundColor: 'var(--background)',
    border: '1px solid var(--border)',
    borderRadius: 'calc(var(--radius) - 2px)',
    padding: '3px 8px',
  },
  '.cm-tooltip': {
    color: 'var(--popover-foreground)',
    backgroundColor: 'var(--popover)',
    borderColor: 'var(--border)',
  },
});

function languageExtension(language: CodeLanguage): Extension {
  return language === 'bash' ? StreamLanguage.define(shell) : python();
}

function updateCursorStatus(state: EditorState) {
  const selection = state.selection.main.head;
  const line = state.doc.lineAt(selection);
  cursorLine.value = line.number;
  cursorColumn.value = selection - line.from + 1;
}

function toggleLineWrapping() {
  lineWrappingEnabled.value = !lineWrappingEnabled.value;
  editorView?.dispatch({
    effects: lineWrappingCompartment.reconfigure(
      lineWrappingEnabled.value ? EditorView.lineWrapping : [],
    ),
  });
  editorView?.focus();
}

function toggleExpanded() {
  emit('update:expanded', !props.expanded);
  requestAnimationFrame(() => editorView?.requestMeasure());
}

onMounted(() => {
  if (!editorHost.value) return;

  editorView = new EditorView({
    parent: editorHost.value,
    state: EditorState.create({
      doc: props.modelValue,
      extensions: [
        basicSetup,
        editorTheme,
        languageCompartment.of(languageExtension(props.language)),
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
});

watch(
  () => props.modelValue,
  (value) => {
    if (!editorView || editorView.state.doc.toString() === value) return;
    syncingFromProps = true;
    editorView.dispatch({
      changes: { from: 0, to: editorView.state.doc.length, insert: value },
      selection: EditorSelection.cursor(Math.min(editorView.state.selection.main.head, value.length)),
    });
    syncingFromProps = false;
  },
);

watch(
  () => props.expanded,
  () => requestAnimationFrame(() => editorView?.requestMeasure()),
);

watch(
  () => props.language,
  (language) => {
    editorView?.dispatch({
      effects: languageCompartment.reconfigure(languageExtension(language)),
    });
  },
);

onBeforeUnmount(() => {
  editorView?.destroy();
  editorView = null;
});
</script>

<template>
  <div class="overflow-hidden rounded-md border border-input bg-background shadow-xs transition-[color,box-shadow] focus-within:border-ring focus-within:ring-[3px] focus-within:ring-ring/50">
    <div class="flex h-9 items-center justify-between gap-3 border-b border-border bg-muted/60 px-2">
      <div class="flex min-w-0 items-center gap-2">
        <span class="truncate font-mono text-xs font-medium text-foreground">{{ fileName }}</span>
        <Badge variant="secondary" class="h-5 px-1.5 text-[10px] font-normal">{{ languageLabel }}</Badge>
      </div>
      <div class="flex shrink-0 items-center gap-0.5">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              :variant="lineWrappingEnabled ? 'secondary' : 'ghost'"
              size="icon-sm"
              :aria-label="lineWrappingEnabled ? '关闭自动换行' : '开启自动换行'"
              @click="toggleLineWrapping"
            >
              <WrapText />
            </Button>
          </TooltipTrigger>
          <TooltipContent>{{ lineWrappingEnabled ? '关闭自动换行' : '开启自动换行' }}</TooltipContent>
        </Tooltip>
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon-sm"
              :aria-label="expanded ? '退出全屏编辑' : '全屏编辑'"
              @click="toggleExpanded"
            >
              <Minimize2 v-if="expanded" />
              <Maximize2 v-else />
            </Button>
          </TooltipTrigger>
          <TooltipContent>{{ expanded ? '退出全屏编辑' : '全屏编辑' }}</TooltipContent>
        </Tooltip>
      </div>
    </div>
    <div
      ref="editorHost"
      :class="cn(expanded ? 'h-[calc(100vh-14rem)] min-h-96' : 'h-72')"
    />
    <div class="flex h-7 items-center justify-between gap-3 border-t border-border bg-muted/40 px-2.5 font-mono text-[10px] text-muted-foreground">
      <span>第 {{ cursorLine }} 行，第 {{ cursorColumn }} 列</span>
      <span>空格：4 · UTF-8</span>
    </div>
  </div>
</template>
