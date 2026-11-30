/**
 * @file useOutline.ts
 * @description 该文件用于实现文档的大纲（目录）功能。
 * 它通过 `useOutline` 组合式函数提取编辑器中的标题节点生成大纲列表，维护当前激活的标题状态，
 * 并提供点击大纲项平滑滚动到对应标题位置的导航能力。
 */
import { ref } from 'vue';
import type { Editor } from '@tiptap/vue-3';

export interface Heading {
  level: number;
  text: string;
  id: string;
  pos: number;
}

export function useOutline() {
  const headings = ref<Heading[]>([]);
  const activeHeadingId = ref<string | null>(null);
  const activeHeadingTop = ref(0);
  const activeHeadingHeight = ref(0);

  function updateHeadings(editor: Editor) {
    if (!editor) return;
    const items: Heading[] = [];
    editor.state.doc.descendants((node, pos) => {
      if (node.type.name === 'heading') {
        const id = `heading-${pos}`;
        items.push({
          level: node.attrs.level,
          text: node.textContent,
          id: id,
          pos: pos,
        });
      }
    });
    headings.value = items;
  }

  function updateActiveIndicator(id: string) {
    const el = document.getElementById('outline-item-' + id);
    if (el) {
      activeHeadingTop.value = el.offsetTop;
      activeHeadingHeight.value = el.offsetHeight;
    }
  }

  function scrollToHeading(id: string) {
    // 由于 DOM 中没有真实的 ID，我们需要通过索引来找到对应的元素
    const index = headings.value.findIndex((h) => h.id === id);
    if (index === -1) return;

    const editorEl = document.querySelector('.ProseMirror');
    if (!editorEl) return;

    const headingEls = editorEl.querySelectorAll('h1, h2, h3');
    if (headingEls[index]) {
      headingEls[index].scrollIntoView({ behavior: 'smooth', block: 'center' });
      activeHeadingId.value = id;
      updateActiveIndicator(id);
    }
  }

  return {
    headings,
    activeHeadingId,
    activeHeadingTop,
    activeHeadingHeight,
    updateHeadings,
    scrollToHeading,
  };
}
