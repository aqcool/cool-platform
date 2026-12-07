<script setup lang="ts">
import { computed, watch } from 'vue';
import { mergeAttributes, Node } from '@tiptap/core';
import type { JSONContent } from '@tiptap/core';
import Placeholder from '@tiptap/extension-placeholder';
import StarterKit from '@tiptap/starter-kit';
import { EditorContent, useEditor } from '@tiptap/vue-3';
import type { WorkflowTemplateSegment, WorkflowVariableReference } from './types';
import { cloneTemplateSegments, renderTemplateSegments } from './template-segments';

const props = withDefaults(
  defineProps<{
    modelValue: string;
    segments: WorkflowTemplateSegment[];
    multiline?: boolean;
    placeholder?: string;
  }>(),
  {
    multiline: true,
    placeholder: '输入内容，按 / 引用上游变量',
  }
);

const emit = defineEmits<{
  'update:modelValue': [value: string];
  'update:segments': [segments: WorkflowTemplateSegment[]];
  'request-picker': [];
}>();

const WorkflowVariableToken = Node.create({
  name: 'workflowVariable',
  group: 'inline',
  inline: true,
  atom: true,
  selectable: true,

  addAttributes() {
    return {
      sourceNodeId: { default: '' },
      sourcePortId: { default: '' },
      displayName: { default: '' },
      dataType: { default: 'any' },
    };
  },

  parseHTML() {
    return [{ tag: 'span[data-workflow-variable]' }];
  },

  renderHTML({ HTMLAttributes }) {
    const label = String(HTMLAttributes.displayName || '变量');
    return [
      'span',
      mergeAttributes(HTMLAttributes, {
        'data-workflow-variable': 'true',
        class: 'workflow-variable-token',
        contenteditable: 'false',
      }),
      label,
    ];
  },
});

function normalizedSegments(): WorkflowTemplateSegment[] {
  if (props.segments.length) return cloneTemplateSegments(props.segments);
  return props.modelValue ? [{ kind: 'text', text: props.modelValue }] : [];
}

function inlineContent(segments: WorkflowTemplateSegment[]): JSONContent[] {
  const content: JSONContent[] = [];
  for (const segment of segments) {
    if (segment.kind === 'reference') {
      content.push({
        type: 'workflowVariable',
        attrs: {
          sourceNodeId: segment.reference.source_node_id,
          sourcePortId: segment.reference.source_port_id,
          displayName: segment.reference.display_name,
          dataType: segment.reference.data_type,
        },
      });
    } else if (segment.text) {
      content.push({ type: 'text', text: segment.text });
    }
  }
  return content;
}

function documentFromSegments(segments: WorkflowTemplateSegment[]): JSONContent {
  const paragraphs: JSONContent[] = [];
  let current: WorkflowTemplateSegment[] = [];

  const flush = () => {
    const content = inlineContent(current);
    paragraphs.push({ type: 'paragraph', ...(content.length ? { content } : {}) });
    current = [];
  };

  for (const segment of segments) {
    if (segment.kind === 'reference') {
      current.push(segment);
      continue;
    }
    const lines = segment.text.split('\n');
    lines.forEach((line, index) => {
      if (line) current.push({ kind: 'text', text: line });
      if (index < lines.length - 1) flush();
    });
  }
  flush();
  return { type: 'doc', content: paragraphs };
}

function appendText(segments: WorkflowTemplateSegment[], text: string) {
  if (!text) return;
  const last = segments.at(-1);
  if (last?.kind === 'text') last.text += text;
  else segments.push({ kind: 'text', text });
}

function segmentsFromDocument(document: JSONContent): WorkflowTemplateSegment[] {
  const segments: WorkflowTemplateSegment[] = [];
  const blocks = document.content || [];

  blocks.forEach((block, blockIndex) => {
    if (blockIndex > 0) appendText(segments, '\n');
    const content = block.content || [];
    for (const item of content) {
      if (item.type === 'text') {
        appendText(segments, item.text || '');
        continue;
      }
      if (item.type !== 'workflowVariable') continue;
      const attrs = item.attrs || {};
      const reference: WorkflowVariableReference = {
        source_node_id: String(attrs.sourceNodeId || ''),
        source_port_id: String(attrs.sourcePortId || ''),
        display_name: String(attrs.displayName || ''),
        data_type: String(attrs.dataType || 'any'),
      };
      if (reference.source_node_id && reference.source_port_id && reference.display_name) {
        segments.push({ kind: 'reference', reference });
      }
    }
  });

  return segments;
}

const editor = useEditor({
  extensions: [
    StarterKit.configure({
      blockquote: false,
      bulletList: false,
      code: false,
      codeBlock: false,
      heading: false,
      horizontalRule: false,
      orderedList: false,
    }),
    WorkflowVariableToken,
    Placeholder.configure({ placeholder: props.placeholder }),
  ],
  content: documentFromSegments(normalizedSegments()),
  editorProps: {
    attributes: {
      class: 'workflow-template-prosemirror',
      role: 'textbox',
      'aria-label': props.placeholder,
    },
    handleKeyDown(_view, event) {
      if (event.key === '/' && !event.isComposing) {
        event.preventDefault();
        emit('request-picker');
        return true;
      }
      if (!props.multiline && event.key === 'Enter') {
        event.preventDefault();
        return true;
      }
      return false;
    },
  },
  onUpdate({ editor: currentEditor }) {
    const segments = segmentsFromDocument(currentEditor.getJSON());
    // Write the display value first. The structured segments are committed
    // second so a synchronous field update can never overwrite the stable
    // node/port references with the current props snapshot.
    emit('update:modelValue', renderTemplateSegments(segments));
    emit('update:segments', segments);
  },
});

const serializedExternalValue = computed(() => JSON.stringify(normalizedSegments()));

watch(serializedExternalValue, () => {
  if (!editor.value) return;
  const current = segmentsFromDocument(editor.value.getJSON());
  if (JSON.stringify(current) === serializedExternalValue.value) return;
  editor.value.commands.setContent(documentFromSegments(normalizedSegments()), {
    emitUpdate: false,
  });
});

watch(
  () => props.placeholder,
  () => {
    editor.value?.setOptions({
      editorProps: {
        attributes: {
          class: 'workflow-template-prosemirror',
          role: 'textbox',
          'aria-label': props.placeholder,
        },
      },
    });
  }
);

function insertReference(reference: WorkflowVariableReference) {
  editor.value
    ?.chain()
    .focus()
    .insertContent({
      type: 'workflowVariable',
      attrs: {
        sourceNodeId: reference.source_node_id,
        sourcePortId: reference.source_port_id,
        displayName: reference.display_name,
        dataType: reference.data_type,
      },
    })
    .run();
}

defineExpose({ insertReference });
</script>

<template>
  <EditorContent
    :editor="editor"
    class="workflow-template-editor nodrag nowheel"
    :class="multiline ? 'min-h-[64px]' : 'min-h-8'"
    @click.stop
    @pointerdown.stop
    @wheel.stop
  />
</template>

<style>
.workflow-template-editor {
  width: 100%;
  overflow: hidden;
  border: 1px solid var(--input);
  border-radius: calc(var(--radius) - 2px);
  background: var(--background);
  box-shadow: 0 1px 2px 0 rgb(0 0 0 / 0.03);
  font-size: 0.75rem;
  line-height: 1.25rem;
  transition:
    border-color 0.15s ease,
    box-shadow 0.15s ease;
}

.workflow-template-editor:focus-within {
  border-color: var(--ring);
  box-shadow: 0 0 0 2px color-mix(in oklab, var(--ring) 18%, transparent);
}

.workflow-template-prosemirror {
  min-height: inherit;
  padding: 0.375rem 0.625rem;
  outline: none;
  white-space: pre-wrap;
  overflow-wrap: anywhere;
}

.workflow-template-prosemirror p {
  margin: 0;
}

.workflow-template-prosemirror p.is-editor-empty:first-child::before {
  height: 0;
  float: left;
  color: var(--muted-foreground);
  content: attr(data-placeholder);
  pointer-events: none;
}

.workflow-variable-token {
  display: inline-flex;
  align-items: center;
  max-width: 12rem;
  margin: 0 0.125rem;
  padding: 0 0.375rem;
  border: 1px solid color-mix(in oklab, var(--primary) 28%, transparent);
  border-radius: 0.375rem;
  background: color-mix(in oklab, var(--primary) 8%, transparent);
  color: var(--primary);
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.6875rem;
  font-weight: 500;
  line-height: 1.125rem;
  vertical-align: baseline;
  white-space: nowrap;
}

.workflow-variable-token::before {
  margin-right: 0.25rem;
  color: color-mix(in oklab, var(--primary) 72%, transparent);
  content: '↗';
  font-family: ui-sans-serif, system-ui, sans-serif;
}

.workflow-variable-token.ProseMirror-selectednode {
  border-color: var(--primary);
  box-shadow: 0 0 0 2px color-mix(in oklab, var(--primary) 14%, transparent);
}
</style>
