<template>
  <div class="tiptap-editor">
    <div v-if="editor" class="menu-bar">
      <ButtonGroup>
        <Button
          :variant="editor.isActive('bold') ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleBold().run()"
        >
          Bold
        </Button>
        <Button
          :variant="editor.isActive('italic') ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleItalic().run()"
        >
          Italic
        </Button>
        <Button
          :variant="editor.isActive('strike') ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleStrike().run()"
        >
          Strike
        </Button>
        <Button
          :variant="editor.isActive('heading', { level: 1 }) ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleHeading({ level: 1 }).run()"
        >
          H1
        </Button>
        <Button
          :variant="editor.isActive('heading', { level: 2 }) ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleHeading({ level: 2 }).run()"
        >
          H2
        </Button>
        <Button
          :variant="editor.isActive('bulletList') ? 'default' : 'outline'"
          size="sm"
          @click="editor.chain().focus().toggleBulletList().run()"
        >
          Bullet List
        </Button>
      </ButtonGroup>
    </div>
    <editor-content :editor="editor" class="editor-content" />
  </div>
</template>

<script setup lang="ts">
import { watch, onBeforeUnmount } from 'vue';
import { useEditor, EditorContent } from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import { Button } from '@/components/ui/button';
import { ButtonGroup } from '@/components/ui/button-group';

const props = defineProps({
  modelValue: {
    type: String,
    default: '',
  },
});

const emit = defineEmits(['update:modelValue']);

const editor = useEditor({
  content: props.modelValue,
  extensions: [StarterKit],
  onUpdate: () => {
    emit('update:modelValue', editor.value?.getHTML());
  },
});

watch(
  () => props.modelValue,
  (value) => {
    const isSame = editor.value?.getHTML() === value;
    if (isSame) {
      return;
    }
    editor.value?.commands.setContent(value, false);
  }
);

onBeforeUnmount(() => {
  editor.value?.destroy();
});
</script>

<style lang="less" scoped>
  .tiptap-editor {
    border: 1px solid #ccc;
    border-radius: 4px;
    display: flex;
    flex-direction: column;

    .menu-bar {
      padding: 8px;
      border-bottom: 1px solid #ccc;
      background-color: #f5f5f5;
    }

    .editor-content {
      flex: 1;
      padding: 16px;
      min-height: 200px;

      :deep(.ProseMirror) {
        outline: none;
        min-height: 150px;

        p {
          margin: 0.5em 0;
        }
      }
    }
  }
</style>
