<template>
  <div class="tiptap-container" :id="id">
    <div v-if="editor" class="tiptap-toolbar">
      <div class="flex flex-wrap gap-1">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('bold') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleBold().run()"
            >
              <Bold class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>加粗</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('italic') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleItalic().run()"
            >
              <Italic class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>斜体</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('strike') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleStrike().run()"
            >
              <Strikethrough class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>删除线</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('underline') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleUnderline().run()"
            >
              <UnderlineIcon class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>下划线</TooltipContent>
        </Tooltip>

        <div class="w-px h-6 bg-gray-200 mx-1"></div>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('heading', { level: 1 }) ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleHeading({ level: 1 }).run()"
            >
              H1
            </Button>
          </TooltipTrigger>
          <TooltipContent>标题 1</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('heading', { level: 2 }) ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleHeading({ level: 2 }).run()"
            >
              H2
            </Button>
          </TooltipTrigger>
          <TooltipContent>标题 2</TooltipContent>
        </Tooltip>

        <div class="w-px h-6 bg-gray-200 mx-1"></div>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('bulletList') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleBulletList().run()"
            >
              <List class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>无序列表</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive('orderedList') ? 'default' : 'ghost'"
              @click="editor.chain().focus().toggleOrderedList().run()"
            >
              <ListOrdered class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>有序列表</TooltipContent>
        </Tooltip>

        <div class="w-px h-6 bg-gray-200 mx-1"></div>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive({ textAlign: 'left' }) ? 'default' : 'ghost'"
              @click="editor.chain().focus().setTextAlign('left').run()"
            >
              <AlignLeft class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>左对齐</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive({ textAlign: 'center' }) ? 'default' : 'ghost'"
              @click="editor.chain().focus().setTextAlign('center').run()"
            >
              <AlignCenter class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>居中对齐</TooltipContent>
        </Tooltip>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              size="sm"
              :variant="editor.isActive({ textAlign: 'right' }) ? 'default' : 'ghost'"
              @click="editor.chain().focus().setTextAlign('right').run()"
            >
              <AlignRight class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>右对齐</TooltipContent>
        </Tooltip>

        <div class="w-px h-6 bg-gray-200 mx-1"></div>

        <Tooltip>
          <TooltipTrigger as-child>
            <Button size="sm" variant="ghost" @click="addImage">
              <ImageIcon class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>插入图片</TooltipContent>
        </Tooltip>
      </div>

      <input
        type="file"
        ref="fileInputRef"
        style="display: none"
        :accept="acceptTypes"
        @change="handleFileChange"
      />
    </div>

    <editor-content :editor="editor" class="tiptap-content" />
  </div>
</template>

<script lang="ts" setup>
import { ref, watch, onMounted, onBeforeUnmount, computed } from 'vue';
import { useEditor, EditorContent } from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import Image from '@tiptap/extension-image';
import Link from '@tiptap/extension-link';
import Underline from '@tiptap/extension-underline';
import TextAlign from '@tiptap/extension-text-align';
import Placeholder from '@tiptap/extension-placeholder';

import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { toast } from 'vue-sonner';

import {
  Bold,
  Italic,
  Strikethrough,
  Underline as UnderlineIcon,
  List,
  ListOrdered,
  AlignLeft,
  AlignCenter,
  AlignRight,
  Image as ImageIcon,
} from 'lucide-vue-next';

import { getRandomString } from '@/utils/charset';
import { useStorageUpload } from '@/composables/useStorageUpload';
import { useAccessUrl, usePreviewPrefix } from '@/composables/useAccessUrl';
import componentSetting from '@/settings/componentSetting';
import { isNullOrUnDef } from '@/utils/is';

export interface Props {
  value: string;
  id?: string;
}

const props = withDefaults(defineProps<Props>(), {
  value: '',
  id: 'tiptapEditorId-' + getRandomString(16, true),
});

const emit = defineEmits(['update:value']);
const fileInputRef = ref<HTMLInputElement | null>(null);
const { buildAccessUrl, buildStorageUri } = useAccessUrl();
const { previewPrefix } = usePreviewPrefix();

const acceptTypes = computed(() => {
  return componentSetting.upload.imageType.join(',');
});

const editor = useEditor({
  content: props.value,
  extensions: [
    StarterKit,
    Image.configure({
      allowBase64: true,
    }),
    Link.configure({
      openOnClick: false,
      autolink: true,
    }),
    Underline,
    TextAlign.configure({
      types: ['heading', 'paragraph'],
    }),
    Placeholder.configure({
      placeholder: '请输入内容...',
    }),
  ],
  onUpdate: ({ editor: currentEditor }) => {
    emit('update:value', currentEditor.getHTML());
  },
});

watch(
  () => props.value,
  (newValue) => {
    if (editor.value && editor.value.getHTML() !== newValue) {
      editor.value.commands.setContent(newValue);
    }
  }
);

function addImage() {
  fileInputRef.value?.click();
}

function checkFileType(map: string[], fileType: string) {
  if (isNullOrUnDef(map)) {
    return true;
  }
  return map.includes(fileType);
}

async function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  if (!file) return;

  if (!checkFileType(componentSetting.upload.imageType, file.type)) {
    toast.error(`只能上传图片类型为${componentSetting.upload.imageType.join(',')}`);
    target.value = ''; // Reset
    return;
  }

  try {
    // 使用 Storage 服务上传
    const { uploadFile } = useStorageUpload({
      onSuccess: (_taskId, result) => {
        const storageUri = buildStorageUri(result);
        if (!storageUri) {
          toast.error('上传图片缺少存储信息');
          return;
        }
        editor.value?.chain().focus().setImage({
          src: buildAccessUrl(storageUri, { previewPrefix: previewPrefix.value }),
        }).run();
      },
      onError: (_taskId, error) => {
        toast.error(error.message || '上传失败');
      },
    });

    await uploadFile(file);
  } catch (err) {
    console.error('Upload Error:', err);
    toast.error('上传失败');
  } finally {
    target.value = ''; // Reset input
  }
}

onMounted(() => {
  // 兼容表单分组 n-form-item-blank
  let dom = document.getElementById(props.id);
  if (dom && dom.parentNode) {
    const parent = dom.parentNode as Element;
    if (parent.className && parent.className.includes('n-form-item-blank')) {
      parent.setAttribute('style', 'display: block;');
    }
  }
});

onBeforeUnmount(() => {
  editor.value?.destroy();
});
</script>

<style lang="less" scoped>
  .tiptap-container {
    border: 1px solid #d9d9d9;
    border-radius: 4px;
    display: flex;
    flex-direction: column;
    width: 100%;
    transition: all 0.3s;

    &:hover {
      border-color: var(--td-brand-color);
    }
  }

  .tiptap-toolbar {
    padding: 8px;
    border-bottom: 1px solid #eee;
    background-color: #fafafa;
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  .tiptap-content {
    flex: 1;
    min-height: 200px;
    padding: 12px;
    cursor: text;

    :deep(.ProseMirror) {
      outline: none;
      min-height: 200px;

      p {
        margin: 0.5em 0;
      }

      ul,
      ol {
        padding-left: 1.5em;
      }

      blockquote {
        border-left: 3px solid #ddd;
        padding-left: 1em;
        margin-left: 0;
        color: #666;
      }

      img {
        max-width: 100%;
        height: auto;
      }
    }

    :deep(.ProseMirror p.is-editor-empty:first-child::before) {
      color: #adb5bd;
      content: attr(data-placeholder);
      float: left;
      height: 0;
      pointer-events: none;
    }
  }

  .dark .tiptap-toolbar {
    background-color: #2c2c32;
    border-bottom-color: #333;
  }

  .dark .tiptap-container {
    border-color: #333;

    &:hover {
      border-color: var(--td-brand-color);
    }
  }
</style>
