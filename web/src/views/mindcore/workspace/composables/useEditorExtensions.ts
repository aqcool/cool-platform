/**
 * @file useEditorExtensions.ts
 * @description 该文件用于统一管理和配置 Tiptap 编辑器所需的各类扩展插件。
 * 它导出了一个 `useEditorExtensions` 组合式函数，返回一个包含 StarterKit、TaskList、Table、CustomImage 等配置好的扩展数组，
 * 为编辑器提供富文本、列表、表格、图片等核心功能支持。
 */
import { VueNodeViewRenderer } from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import Placeholder from '@tiptap/extension-placeholder';
import TaskList from '@tiptap/extension-task-list';
import TaskItem from '@tiptap/extension-task-item';
import Image from '@tiptap/extension-image';
import Link from '@tiptap/extension-link';
import { Table } from '@tiptap/extension-table';
import { TableCell } from '@tiptap/extension-table-cell';
import { TableHeader } from '@tiptap/extension-table-header';
import { TableRow } from '@tiptap/extension-table-row';
import Underline from '@tiptap/extension-underline';
import Highlight from '@tiptap/extension-highlight';
import TextAlign from '@tiptap/extension-text-align';
import { TextStyle, Color } from '@tiptap/extension-text-style';
import BubbleMenuExtension from '@tiptap/extension-bubble-menu';
import FloatingMenuExtension from '@tiptap/extension-floating-menu';
import { NodeRange } from '@tiptap/extension-node-range';
import DropCursor from '@tiptap/extension-dropcursor';
import { Callout } from '../extensions/Callout';
import EditorImage from '../components/EditorImage.vue';

// 自定义图片扩展
const CustomImage = Image.extend({
  inline() {
    return true;
  },
  group() {
    return 'inline';
  },
  addAttributes() {
    return {
      ...this.parent?.(),
      width: {
        default: '100%',
        renderHTML: (attributes) => {
          return {
            width: attributes.width,
          };
        },
      },
    };
  },
  addNodeView() {
    return VueNodeViewRenderer(EditorImage);
  },
});

export function useEditorExtensions() {
  return [
    NodeRange,
    StarterKit.configure({
      heading: {
        levels: [1, 2, 3], // 支持 H1-H3
      },
      dropcursor: false,
    }),
    DropCursor.configure({
      //拖拽线的颜色和宽度
      color: '#2563EB',
      width: 2,
    }),
    Placeholder.configure({
      placeholder: '输入内容，或输入 / 选择命令...',
    }),
    TaskList,
    TaskItem.configure({
      nested: true,
    }),
    CustomImage,
    Link,
    Table.configure({
      resizable: true,
    }),
    TableRow,
    TableHeader,
    TableCell,
    Underline,
    Highlight,
    TextAlign.configure({
      types: ['heading', 'paragraph'],
    }),
    TextStyle,
    Color,
    Callout as any,
    BubbleMenuExtension,
    FloatingMenuExtension,
  ];
}
