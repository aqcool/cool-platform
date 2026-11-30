<template>
  <div class="h-screen w-full bg-white dark:bg-gray-900 flex flex-col">
    <!-- 顶部栏 -->
    <EditorHeader :title="currentDoc?.title || '未命名文档'" @back="router.back()" />
    <!-- 主内容区域 -->
    <div class="flex-1 overflow-hidden relative flex flex-row">
      <!-- 左侧与中间区域容器 -->
      <div class="flex-1 h-full relative flex flex-col overflow-hidden">
        <!-- 侧边大纲栏 (左侧，绝对定位) -->
        <div class="absolute inset-0 pointer-events-none flex justify-center z-10">
          <div class="w-full max-w-[864px] h-full relative">
            <!-- 正常模式：AI 对话框关闭时显示完整大纲 -->
            <div
              v-show="!showAIChat && !isFullPolishing"
              class="absolute right-[100%] top-12 bottom-0 pointer-events-auto mr-0 transition-opacity duration-300"
            >
              <EditorOutline
                :headings="headings"
                :active-heading-id="activeHeadingId"
                :active-heading-top="activeHeadingTop"
                :active-heading-height="activeHeadingHeight"
                @scroll-to-heading="scrollToHeading"
              />
            </div>
          </div>
        </div>

        <!-- 折叠模式：AI 对话框打开时显示图标，固定在左侧 -->
        <div
          v-show="showAIChat && !isFullPolishing"
          class="absolute left-0 top-12 pointer-events-auto z-20 transition-opacity duration-300"
        >
          <Popover>
            <PopoverTrigger as-child>
              <div
                class="w-8 h-8 flex items-center justify-center bg-blue-50 dark:bg-gray-800 rounded-r-full rounded-l-none border border-l-0 border-blue-600 dark:border-blue-500 cursor-pointer hover:bg-blue-100 dark:hover:bg-gray-700 transition-all text-blue-600 group"
              >
                <PanelLeftOpen class="w-[18px] h-[18px]" />
              </div>
            </PopoverTrigger>
            <PopoverContent
              class="p-0 w-72 bg-white dark:bg-gray-900 rounded-lg shadow-xl border border-gray-100 dark:border-gray-800 overflow-hidden"
              align="start"
              :side="'right'"
            >
              <EditorOutline
                class="!block !w-72 !py-4 !pr-4 !h-auto !max-h-[60vh]"
                :headings="headings"
                :active-heading-id="activeHeadingId"
                :active-heading-top="activeHeadingTop"
                :active-heading-height="activeHeadingHeight"
                @scroll-to-heading="scrollToHeading"
              />
            </PopoverContent>
          </Popover>
        </div>

        <!-- 编辑器容器 (中间) -->
        <div class="w-full h-full overflow-y-auto relative" id="editor-scroll-container">
          <div class="max-w-[864px] mx-auto py-12 px-8 min-h-[calc(100vh-200px)] relative">
            <!-- 文档标题和元数据 -->
            <div class="mb-4 group pl-8">
              <Textarea
                v-model="documentTitle"
                autosize
                class="w-full text-2xl font-bold text-gray-800 dark:text-white !bg-transparent border-none shadow-none focus-visible:ring-0 resize-none"
                placeholder="请输入标题"
                @input="updateTitle"
              />
            </div>

            <!-- Tiptap 编辑器 -->
            <template v-if="!isFullPolishing">
              <editor-content :editor="editor" class="editor-content" />
              <!-- Tiptap 拖拽手柄 -->
              <EditorDragHandle
                v-if="editor"
                :editor="editor"
                :is-editor-ready="isEditorReady"
                @menu-open="handleDragMenuOpen"
                @menu-close="handleDragMenuClose"
                @drag-start="handleDragStart"
                @drag-end="handleDragEnd"
              />
            </template>
            <!-- 全文润色视图 -->
            <FullPolishView
              v-else
              :original-content="editor?.getHTML() || ''"
              @accept="handleAcceptPolish"
              @reject="handleRejectPolish"
              @cancel="handleCancelPolish"
            />
          </div>
        </div>

        <!-- 写作大师扫描覆盖层 -->
        <div v-if="isScanning" class="absolute inset-0 z-50 pointer-events-none overflow-hidden">
          <!-- 未扫描区域遮罩 -->
          <div v-if="!isScanAnimationDone" class="unscanned-mask"></div>

          <!-- 扫描线 -->
          <div v-if="!isScanAnimationDone" class="scan-line" @animationend="handleScanEnd"></div>

          <!-- 悬浮框 -->
          <div
            class="absolute top-8 left-1/2 -translate-x-1/2 bg-white dark:bg-gray-800 shadow-lg border border-blue-100 dark:border-blue-900 rounded-lg px-4 py-3 flex items-center gap-3 pointer-events-auto transition-all duration-300"
          >
            <Loader2 class="w-4 h-4 animate-spin text-blue-600" />
            <span class="text-sm font-medium text-gray-700 dark:text-gray-200">
              写作大师正在阅读你的文章
            </span>
            <div class="w-[1px] h-3 bg-gray-200 dark:bg-gray-700 mx-1"></div>
            <Button variant="link" size="sm" class="text-blue-600 h-auto p-0" @click="stopScanning">
              终止阅读
            </Button>
          </div>
        </div>

        <!-- 底部浮动工具栏 -->
        <EditorFloatingToolbar
          v-if="editor && !isFullPolishing"
          :editor="editor"
          mode="absolute"
          @ai-chat="handleAIChat"
          @full-polish="handleFullPolish"
          @writing-master="handleWritingMaster"
        />
      </div>

      <!-- 右侧 AI 侧边栏 -->
      <div
        class="h-full bg-white dark:bg-gray-800 z-20 transition-all duration-300 ease-in-out overflow-hidden"
        :class="[
          showAIChat
            ? 'w-[400px] opacity-100 border-l border-gray-200 dark:border-gray-700'
            : 'w-0 opacity-0 border-none',
        ]"
      >
        <div class="w-[400px] h-full">
          <AIChatSidebar @close="showAIChat = false" />
        </div>
      </div>
    </div>

    <!-- 气泡菜单 (悬浮工具栏) -->
    <EditorBubbleMenu
      v-if="editor"
      :editor="editor"
      :should-show="shouldShowBubbleMenu"
      :style="{ display: forceHideBubbleMenu ? 'none !important' : null }"
      :append-to="bubbleMenuAppendTo"
      :menu-options="bubbleMenuOptions"
      @ask-ai="handleAskAI"
      @polish="handlePolish"
      @action-performed="forceHideBubbleMenu = true"
    />

    <!-- 表格操作栏 -->
    <EditorTableMenu
      v-if="editor"
      :editor="editor"
      :visible="tableMenuVisible"
      :position="tableMenuPosition"
    />

    <!--  颜色下拉选项 -->
    <EditorCalloutMenu
      v-if="editor"
      :editor="editor"
      @action-performed="forceHideBubbleMenu = true"
    />

    <!-- 斜杠菜单 -->
    <EditorSlashMenu
      v-if="editor"
      :editor="editor"
      :visible="slashMenuVisible"
      :position="slashMenuPosition"
      @exec-command="handleSlashCommand"
    />

    <!-- AI  -->
    <AIInlineEdit
      :visible="aiBoxVisible"
      :position="aiBoxPosition"
      :selection-rect="aiBoxSelectionRect"
      :context-text="aiContextText"
      :initial-input="aiInitialInput"
      :auto-run="aiAutoRun"
      @close="closeAIBox"
      @accept="handleAIAccept"
      @insert="handleAIInsert"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted, onBeforeUnmount, watch, nextTick } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { documents } from './mock';
import AIInlineEdit from './components/AIInlineEdit.vue';
// Tiptap 编辑器
import { useEditor, EditorContent } from '@tiptap/vue-3';

// 组件
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import {
  Loader2,
  PanelLeftOpen,
} from 'lucide-vue-next';
import EditorHeader from './components/EditorHeader.vue';
import EditorOutline from './components/EditorOutline.vue';
import EditorDragHandle from './components/EditorDragHandle.vue';
import EditorBubbleMenu from './components/EditorBubbleMenu.vue';
import EditorTableMenu from './components/EditorTableMenu.vue';
import EditorCalloutMenu from './components/EditorCalloutMenu.vue';
import EditorSlashMenu from './components/EditorSlashMenu.vue';
import EditorFloatingToolbar from './components/EditorFloatingToolbar.vue';
import AIChatSidebar from './components/AIChatSidebar.vue';
import FullPolishView from './components/FullPolishView.vue';
import './DocumentDetail.css';

// 组合式函数
import { useEditorExtensions } from './composables/useEditorExtensions';
import { useOutline } from './composables/useOutline';
import { useMenuState } from './composables/useMenuState';

const route = useRoute();
const router = useRouter();
const showAIChat = ref(false);
const isFullPolishing = ref(false);
const isScanning = ref(false);
const isScanAnimationDone = ref(false);
const isEditorReady = ref(false);

// 逻辑复用
const {
  headings,
  activeHeadingId,
  activeHeadingTop,
  activeHeadingHeight,
  updateHeadings,
  scrollToHeading,
} = useOutline();

/**
 * 菜单状态管理
 * useMenuState 提供了各个菜单（气泡菜单、斜杠菜单、拖拽菜单等）的可见性和位置状态
 * 统一管理可以方便处理菜单间的互斥逻辑
 */
const {
  forceHideBubbleMenu, // 强制隐藏气泡菜单（例如在拖拽或显示其他菜单时）
  dragMenuVisible, // 拖拽手柄菜单可见性
  isDragging, // 是否正在拖拽块
  slashMenuVisible, // 斜杠菜单可见性
  tableMenuVisible, // 表格菜单可见性
  aiBoxVisible, // AI 对话框可见性
  aiBoxPosition, // AI 对话框位置
  slashMenuPosition, // 斜杠菜单位置
  tableMenuPosition, // 表格菜单位置
  aiBoxSelectionRect, // AI 对话框选区矩形（用于定位）
} = useMenuState();

const editorExtensions = useEditorExtensions();

// 根据路由 ID 获取当前文档数据
const currentDoc = computed(() => {
  const id = Number(route.query.id);
  return documents.find((item) => item.id === id);
});

const documentTitle = ref('');

// AI 询问框相关状态
const aiContextText = ref('');
const aiInitialInput = ref('');
const aiAutoRun = ref(false);

/**
 * 处理拖拽开始事件
 * 当用户开始拖拽块时，隐藏所有干扰菜单，并设置拖拽状态
 */
function handleDragStart() {
  isDragging.value = true;
  if (!forceHideBubbleMenu.value) forceHideBubbleMenu.value = false;
  slashMenuVisible.value = false;
  aiBoxVisible.value = false;
  tableMenuVisible.value = false;
}

/**
 * 处理拖拽结束事件
 */
function handleDragEnd() {
  isDragging.value = false;
}

//触边时，菜单不超出编辑器边界
/**
 * 气泡菜单配置
 * 核心逻辑：
 * 1. placement: 'top' - 默认显示在选区上方
 * 2. strategy: 'fixed' - 避免滚动时位置偏移
 * 3. boundary: editor.value?.view.dom - 限制菜单在编辑器区域内，避免溢出
 */
const bubbleMenuOptions = computed(() => {
  return {
    placement: 'top',
    strategy: 'fixed',
    shift: {
      padding: 10,
      // 关键修改：将边界设置为编辑器自身的 DOM 节点
      boundary: editor.value?.view.dom,
    },
    flip: false,
  };
});

/**
 * 处理拖拽菜单打开
 * 互斥逻辑：打开拖拽菜单时，关闭其他所有菜单
 */
function handleDragMenuOpen() {
  if (dragMenuVisible.value) dragMenuVisible.value = true;
  if (!forceHideBubbleMenu.value) forceHideBubbleMenu.value = false;
  if (slashMenuVisible.value) slashMenuVisible.value = false;
  if (aiBoxVisible.value) aiBoxVisible.value = false;
  if (tableMenuVisible.value) tableMenuVisible.value = false;
}

function handleDragMenuClose() {
  if (dragMenuVisible.value) dragMenuVisible.value = false;
}

/**
 * 判断是否显示气泡菜单
 * 包含复杂的互斥逻辑：
 * 1. 强制隐藏标志 (forceHideBubbleMenu)
 * 2. 选区为空时不显示
 * 3. 表格单元格选中时不显示（显示表格菜单）
 * 4. 图片选中时不显示（可能显示图片工具栏）
 * 5. 其他菜单（斜杠、拖拽、AI）显示时不显示
 */
const shouldShowBubbleMenu = ({ editor }: any) => {
  if (forceHideBubbleMenu.value) return false;
  if (editor.state.selection.empty) return false;
  // 如果是表格单元格选择，隐藏气泡菜单，显示表格菜单
  if (editor.state.selection.$anchorCell) return false;
  // 如果选中了图片，隐藏气泡菜单
  if (editor.isActive('image')) return false;
  // 冲突检测：如果其他菜单显示，则隐藏气泡菜单
  if (slashMenuVisible.value) return false;
  if (dragMenuVisible.value) return false;
  if (isDragging.value) return false;
  if (aiBoxVisible.value) return false;
  return true;
};

const bubbleMenuAppendTo = () => document.body;

/**
 * 更新表格菜单位置与可见性
 * 逻辑：
 * 1. 检查当前是否在表格内
 * 2. 处理与其他菜单的互斥
 * 3. 向上查找 table 节点，计算其 DOM 位置
 * 4. 将菜单定位到表格右上角
 */
const updateTableMenu = () => {
  if (!editor.value || !editor.value.isActive('table')) {
    tableMenuVisible.value = false;
    return;
  }

  const { selection } = editor.value.state;
  const isCellSelection = !!(selection as any).$anchorCell;

  // 冲突处理：如果有选区（BubbleMenu 显示）或其他菜单显示，隐藏表格菜单
  // 但如果是单元格选择 (CellSelection)，则允许显示表格菜单
  if (
    (!isCellSelection && !selection.empty) ||
    slashMenuVisible.value ||
    dragMenuVisible.value ||
    isDragging.value ||
    aiBoxVisible.value
  ) {
    tableMenuVisible.value = false;
    return;
  }

  const { $anchor } = selection;

  // 向上查找 table 节点
  let depth = $anchor.depth;
  let tableNodePos = -1;

  while (depth > 0) {
    const node = $anchor.node(depth);
    if (node.type.name === 'table') {
      tableNodePos = $anchor.before(depth);
      break;
    }
    depth--;
  }

  if (tableNodePos !== -1) {
    // 找到对应的 DOM 节点
    const dom = editor.value.view.nodeDOM(tableNodePos);
    if (dom instanceof HTMLElement) {
      const rect = dom.getBoundingClientRect();
      // 定位在表格右上角，向上偏移一点
      tableMenuPosition.value = {
        top: rect.top - 45, // 菜单高度约 40px，留点空隙
        left: rect.right, // 对齐右边缘 (配合 translateX(-100%))
      };
      tableMenuVisible.value = true;
    }
  }
};

// 监听滚动事件，更新表格菜单位置
const handleScroll = () => {
  if (tableMenuVisible.value) {
    updateTableMenu();
  }
  updateSlashMenuPosition();
};

onMounted(() => {
  const scrollContainer = document.getElementById('editor-scroll-container');
  if (scrollContainer) {
    scrollContainer.addEventListener('scroll', handleScroll);
  }
});

onBeforeUnmount(() => {
  const scrollContainer = document.getElementById('editor-scroll-container');
  if (scrollContainer) {
    scrollContainer.removeEventListener('scroll', handleScroll);
  }
});

/**
 * 初始化 Tiptap 编辑器
 * 1. 配置扩展 (editorExtensions)
 * 2. 设置编辑器属性 (Tailwind CSS 类名)
 * 3. 监听更新事件 (onUpdate)：更新大纲、菜单状态
 * 4. 监听选区更新 (onSelectionUpdate)：处理菜单显示/隐藏
 */
const editor = useEditor({
  content: '',
  extensions: editorExtensions,
  editorProps: {
    attributes: {
      class: 'prose dark:prose-invert max-w-none focus:outline-none min-h-[300px]',
    },
  },
  onUpdate: ({ editor }) => {
    // 内容更新时重新生成大纲
    updateHeadings(editor);
    updateSlashMenu();
    updateTableMenu();
  },
  onCreate: () => {
    // 确保编辑器 DOM 已挂载，可以安全渲染 DragHandle
    nextTick(() => {
      isEditorReady.value = true;
    });
  },
  onSelectionUpdate: () => {
    if (isDragging.value) return;
    forceHideBubbleMenu.value = false;
    updateSlashMenu();
    updateTableMenu();
  },
});

// 监听文档数据变化以加载内容
/**
 * 监听文档数据变化
 * 当路由参数变化或编辑器初始化完成后，加载文档内容
 * 1. 设置文档标题
 * 2. 设置编辑器内容（避免不必要的重置导致光标跳动）
 * 3. 更新大纲
 */
watch(
  [currentDoc, editor],
  ([newDoc, newEditor]) => {
    if (newDoc) {
      documentTitle.value = newDoc.title;
      if (newEditor && newDoc.content) {
        // 检查内容是否不同，避免光标跳动
        if (newEditor.getHTML() !== newDoc.content) {
          newEditor.commands.setContent(newDoc.content);
        }
      } else if (newEditor && newDoc.preview) {
        // 如果没有详细内容，回退到预览内容（包裹在 p 标签中）
        newEditor.commands.setContent(`<p>${newDoc.preview}</p>`);
      }
      if (newEditor) {
        updateHeadings(newEditor);
      }
    }
  },
  { immediate: true }
);

function updateTitle() {
  // 在实际应用中，此处应将标题保存到 Store 或后端
}

function addImage() {
  const url = window.prompt('请输入图片 URL');
  if (url) {
    editor.value?.chain().focus().setImage({ src: url }).run();
  }
}

function addTable() {
  editor.value?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run();
}

/**
 * 触发 AI 对话框
 * @param value 触发来源：'bubble' (气泡菜单) 或 'slash' (斜杠菜单)
 * 核心逻辑：
 * 1. 隐藏其他菜单，避免遮挡
 * 2. 获取当前选区文本作为上下文 (aiContextText)
 * 3. 精确计算对话框显示位置：
 *    - 优先使用 getClientRects 获取选区最后一行位置
 *    - 降级使用 getBoundingClientRect
 *    - 光标状态下使用 coordsAtPos
 * 4. 设置 aiBoxPosition 和 aiBoxSelectionRect
 */
function triggerAIBox(value: 'bubble' | 'slash') {
  if (value === 'bubble') {
    forceHideBubbleMenu.value = true;
  } else if (value === 'slash') {
    slashMenuVisible.value = false;
  }

  if (!editor.value) return;

  const { from, to, empty } = editor.value.state.selection;

  // 获取选中文本
  if (!empty) {
    const text = editor.value.state.doc.textBetween(from, to, ' ');
    aiContextText.value = text;
  } else {
    aiContextText.value = '';
  }

  // 计算位置 (显示在选区下方)
  const coords = editor.value.view.coordsAtPos(to); // 使用 to 位置，即选区结束位置
  const domSelection = window.getSelection();
  let rect: any = { bottom: 0, left: 0, height: 0, top: 0, right: 0, width: 0 };

  if (!empty && domSelection && domSelection.rangeCount > 0) {
    const range = domSelection.getRangeAt(0);
    const rects = range.getClientRects();
    // 获取最后一个矩形（通常是最后一行的选区）
    if (rects.length > 0) {
      const lastRect = rects[rects.length - 1];
      rect = {
        top: lastRect.top,
        bottom: lastRect.bottom,
        left: lastRect.left,
        right: lastRect.right,
        height: lastRect.height,
        width: lastRect.width,
      };
    } else {
      const boundRect = range.getBoundingClientRect();
      rect = {
        top: boundRect.top,
        bottom: boundRect.bottom,
        left: boundRect.left,
        right: boundRect.right,
        height: boundRect.height,
        width: boundRect.width,
      };
    }
  } else {
    // 对于光标位置（empty 为 true），直接使用 coordsAtPos 更准确
    // 特别是在斜杠命令删除 '/' 后，window.getSelection 可能定位不准
    rect = {
      bottom: coords.bottom,
      left: coords.left,
      top: coords.top,
      right: coords.right,
      height: coords.bottom - coords.top,
      width: 0,
    };
  }

  aiBoxSelectionRect.value = rect;

  aiBoxPosition.value = {
    top: rect.bottom + 10,
    left: Math.max(20, rect.left), // 简单的左对齐
  };

  // 使用 setTimeout 延迟显示，避免被 onClickOutside 立即捕获关闭
  setTimeout(() => {
    aiBoxVisible.value = true;
    if (editor.value) {
      editor.value.view.dispatch(editor.value.state.tr);
    }
  }, 50);

  tableMenuVisible.value = false;
}

function handleAskAI(value: 'bubble' | 'slash') {
  aiInitialInput.value = '';
  aiAutoRun.value = false;
  triggerAIBox(value);
}

function handleAIChat() {
  showAIChat.value = true;
}
function handleAIAccept(text: string) {
  if (!editor.value) return;
  // 替换选区
  editor.value.chain().focus().deleteSelection().insertContent(text).run();
  aiBoxVisible.value = false;
}

function handleAIInsert(text: string) {
  if (!editor.value) return;
  // 在选区后插入 (取消选中，移动到选区后，插入)
  const { to } = editor.value.state.selection;
  editor.value.chain().focus().setTextSelection(to).insertContent(text).run();
  aiBoxVisible.value = false;
}

function closeAIBox() {
  aiBoxVisible.value = false;
}

function handlePolish(value = 'bubble') {
  aiInitialInput.value = '润色写作';
  aiAutoRun.value = true;
  triggerAIBox(value as 'bubble' | 'slash');
}

/**
 * 开启全文润色模式
 * 切换到 FullPolishView 组件视图
 */
function handleFullPolish() {
  isFullPolishing.value = true;
  // 如果需要隐藏大纲，虽然 v-show 已经处理了
}

function handleAcceptPolish(content: string) {
  if (editor.value) {
    editor.value.commands.setContent(content);
  }
  isFullPolishing.value = false;
}

function handleRejectPolish() {
  isFullPolishing.value = false;
}

function handleCancelPolish() {
  isFullPolishing.value = false;
}

/**
 * 处理“写作大师”功能
 * 模拟扫描动画和处理过程
 */
function handleWritingMaster() {
  isScanning.value = true;
  isScanAnimationDone.value = false;

  // 模拟接口请求耗时，比扫描动画（3s）长
  setTimeout(() => {
    if (isScanning.value) {
      isScanning.value = false;
      (window as any).$message?.success('写作大师阅读完成');
    }
  }, 6000);
}

function stopScanning() {
  isScanning.value = false;
}

function handleScanEnd() {
  isScanAnimationDone.value = true;
}

/**
 * 判断是否显示自定义浮动菜单 (Slash Menu)
 * 触发条件：
 * 1. 允许的块类型：paragraph, heading, codeBlock
 * 2. 选区必须为空（光标状态）
 * 3. 光标前的文本以 '/' 结尾
 */
function shouldShowFloatingMenu({ state }: any) {
  const { selection } = state;
  const { $from } = selection;

  // 只在段落、标题和代码块中显示
  const allowedTypes = ['paragraph', 'heading', 'codeBlock'];
  if (!allowedTypes.includes($from.parent.type.name)) {
    return false;
  }

  // 必须是光标状态，不能是选区
  if (!selection.empty) return false;

  // 获取光标前的文本
  const textBefore = $from.parent.textContent.slice(0, $from.parentOffset);

  // 如果以 / 结尾，显示
  if (textBefore.endsWith('/')) return true;

  return false;
}

/**
 * 更新 Slash Menu 位置
 * 确保菜单显示在光标下方，且不超出屏幕边界
 */
function updateSlashMenuPosition() {
  if (!editor.value || !slashMenuVisible.value) return;
  const state = editor.value.state;
  const pos = state.selection.$from.pos;
  const coords = editor.value.view.coordsAtPos(pos);
  const menuWidth = 256;
  const padding = 8;
  let left = Math.max(padding, Math.min(coords.left, window.innerWidth - padding - menuWidth));
  let top = coords.bottom + padding;
  // 使用默认高度进行计算，因为元素可能尚未完全渲染
  const height = 300;
  if (top + height > window.innerHeight - padding) {
    top = Math.max(padding, coords.top - padding - height);
  }
  slashMenuPosition.value = { top, left };
}

function updateSlashMenu() {
  if (!editor.value) return;
  const state = editor.value.state;
  const show = shouldShowFloatingMenu({ state });
  slashMenuVisible.value = show;
  if (show) {
    nextTick(() => updateSlashMenuPosition());
  }
}

function handleSlashCommand(type: string) {
  if (type === 'ask-ai') {
    handleAskAI('slash');
  } else if (type === 'table') {
    addTable();
  } else if (type === 'image') {
    addImage();
  }
  // 'done' 或其他命令由组件处理
  slashMenuVisible.value = false;
}

onBeforeUnmount(() => {
  editor.value?.destroy();
});
</script>
