<script setup lang="ts">
import type { PromptInputMessage } from '@/components/ai-elements/prompt-input';
import type { AttachmentData } from '@/components/ai-elements/attachments/types';
import { computed, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import {
  PromptInput,
  PromptInputActionMenu,
  PromptInputActionMenuContent,
  PromptInputActionMenuTrigger,
  PromptInputBody,
  PromptInputButton,
  PromptInputFooter,
  PromptInputProvider,
  PromptInputSubmit,
  PromptInputTextarea,
  PromptInputTools,
} from '@/components/ai-elements/prompt-input';
import {
  Attachments,
  Attachment,
  AttachmentPreview,
  AttachmentRemove,
} from '@/components/ai-elements/attachments';
import { ArrowUp, BookOpen, BrainCircuit, Globe, Link, Square } from 'lucide-vue-next';
import { useChatStore } from '@/store/modules/chat';

// =====================
// Props & Emits
// =====================
interface Props {
  isStreaming?: boolean;
  hasReferences?: boolean;
  referencesCount?: number;
  disabled?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  isStreaming: false,
  hasReferences: false,
  referencesCount: 0,
  disabled: false,
});

const emit = defineEmits<{
  submit: [payload: { text: string; attachments: AttachmentData[] }];
  stop: [];
  knowledgeBaseClick: [];
  referenceClick: [];
}>();

// =====================
// Store
// =====================
const chatStore = useChatStore();

// =====================
// Local State
// =====================
const localAttachments = ref<AttachmentData[]>([]);
const activeR1 = ref<boolean>(chatStore.config.enableThinking);
const activeSearch = ref<boolean>(chatStore.config.enableSearch);

// Sync with store
watch(
  () => chatStore.config.enableThinking,
  (val) => {
    activeR1.value = val;
  },
  { immediate: true }
);

watch(
  () => chatStore.config.enableSearch,
  (val) => {
    activeSearch.value = val;
  },
  { immediate: true }
);

watch(activeR1, (val) => {
  chatStore.updateConfig({ enableThinking: val });
});

watch(activeSearch, (val) => {
  chatStore.updateConfig({ enableSearch: val });
});

// =====================
// Computed
// =====================
const submitStatus = computed(() => {
  if (props.isStreaming) return 'streaming';
  return 'ready';
});

const selectedKnowledgeBases = computed(() => chatStore.config.knowledgeBases);

// =====================
// Handlers
// =====================
function handleSubmit(message: PromptInputMessage) {
  const hasText = !!message.text?.trim();
  const hasAttachments = localAttachments.value.length > 0;

  if (!hasText && !hasAttachments) {
    toast('请输入消息或添加附件');
    return;
  }

  emit('submit', {
    text: message.text || '',
    attachments: localAttachments.value,
  });

  // Clear local attachments after submission
  localAttachments.value = [];
}

function handleStop() {
  emit('stop');
}

function removeAttachment(id: string) {
  const idx = localAttachments.value.findIndex((a) => a.id === id);
  if (idx > -1) {
    const att = localAttachments.value[idx];
    if (att.url?.startsWith('blob:')) {
      URL.revokeObjectURL(att.url);
    }
    localAttachments.value.splice(idx, 1);
  }
}

function toggleR1() {
  activeR1.value = !activeR1.value;
}

function toggleSearch() {
  activeSearch.value = !activeSearch.value;
}

function openKnowledgeBase() {
  emit('knowledgeBaseClick');
}

function openReferences() {
  emit('referenceClick');
}
</script>

<template>
  <div class="w-full">
    <PromptInputProvider @submit="handleSubmit">
      <PromptInput
        multiple
        global-drop
        accept="image/*,audio/*,video/*,.pdf,.doc,.docx,.txt,.md"
        class="w-full [&_[data-slot=input-group]]:rounded-[24px]"
        @submit="handleSubmit"
      >
        <!-- 附件预览区域 -->
        <PromptInputBody v-if="localAttachments.length > 0" class="px-3 pt-3">
          <Attachments variant="grid" class="mb-2">
            <Attachment
              v-for="attachment in localAttachments"
              :key="attachment.id"
              :data="attachment"
              @remove="removeAttachment(attachment.id)"
            >
              <AttachmentPreview />
              <AttachmentRemove />
            </Attachment>
          </Attachments>
        </PromptInputBody>

        <!-- 输入框 -->
        <PromptInputBody>
          <PromptInputTextarea
            :placeholder="
              isStreaming ? 'AI 正在生成回复...' : '有问题，尽管问～ Enter 发送，Shift+Enter 换行'
            "
            :disabled="disabled || isStreaming"
            class="min-h-[60px] resize-none border-0 bg-transparent px-4 py-3 text-sm focus-visible:ring-0"
          />
        </PromptInputBody>

        <!-- 底部工具栏 -->
        <PromptInputFooter class="px-3 pb-3 pt-1">
          <PromptInputTools class="gap-1.5">
            <!-- 附件菜单 -->
            <PromptInputActionMenu>
              <PromptInputActionMenuTrigger
                class="h-8 w-8 rounded-full hover:bg-primary/10 hover:text-primary"
              />
              <PromptInputActionMenuContent>
                <button
                  type="button"
                  class="w-full px-2 py-1.5 text-left text-sm text-muted-foreground cursor-not-allowed"
                  @click.prevent="toast.warning('暂不支持附件问答')"
                >
                  添加附件（暂不支持）
                </button>
              </PromptInputActionMenuContent>
            </PromptInputActionMenu>

            <!-- 深度思考 -->
            <PromptInputButton
              :variant="activeR1 ? 'default' : 'ghost'"
              size="sm"
              :class="[
                'h-8 gap-1.5 rounded-full px-3 text-xs font-medium transition-all duration-200',
                activeR1
                  ? 'bg-primary/10 text-primary hover:bg-primary/20'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground',
              ]"
              @click="toggleR1"
            >
              <BrainCircuit class="size-3.5" />
              <span>深度思考</span>
            </PromptInputButton>

            <!-- 联网搜索 -->
            <PromptInputButton
              :variant="activeSearch ? 'default' : 'ghost'"
              size="sm"
              :class="[
                'h-8 gap-1.5 rounded-full px-3 text-xs font-medium transition-all duration-200',
                activeSearch
                  ? 'bg-primary/10 text-primary hover:bg-primary/20'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground',
              ]"
              @click="toggleSearch"
            >
              <Globe class="size-3.5" />
              <span>联网搜索</span>
            </PromptInputButton>

            <!-- 知识库 -->
            <PromptInputButton
              :variant="selectedKnowledgeBases.length > 0 ? 'default' : 'ghost'"
              size="sm"
              :class="[
                'h-8 gap-1.5 rounded-full px-3 text-xs font-medium transition-all duration-200',
                selectedKnowledgeBases.length > 0
                  ? 'bg-primary/10 text-primary hover:bg-primary/20'
                  : 'text-muted-foreground hover:bg-muted hover:text-foreground',
              ]"
              @click="openKnowledgeBase"
            >
              <BookOpen class="size-3.5" />
              <span v-if="selectedKnowledgeBases.length > 0">
                知识库 ({{ selectedKnowledgeBases.length }})
              </span>
              <span v-else>知识库</span>
            </PromptInputButton>

            <!-- 引用 -->
            <PromptInputButton
              v-if="hasReferences"
              variant="default"
              size="sm"
              class="h-8 gap-1.5 rounded-full bg-primary/10 px-3 text-xs font-medium text-primary transition-all duration-200 hover:bg-primary/20"
              @click="openReferences"
            >
              <Link class="size-3.5" />
              <span>引用 ({{ referencesCount }})</span>
            </PromptInputButton>
          </PromptInputTools>

          <!-- 发送/停止按钮 -->
          <div class="flex items-center gap-2">
            <PromptInputButton
              v-if="isStreaming"
              variant="destructive"
              size="sm"
              class="h-8 w-8 rounded-full p-0 transition-all duration-200 hover:scale-105"
              @click="handleStop"
            >
              <Square class="size-4" />
            </PromptInputButton>
            <PromptInputSubmit
              v-else
              :status="submitStatus"
              variant="default"
              size="sm"
              class="h-8 w-8 rounded-full p-0 transition-all duration-200 hover:scale-105 bg-primary/10 text-primary hover:bg-primary/20"
            >
              <ArrowUp class="size-4" />
            </PromptInputSubmit>
          </div>
        </PromptInputFooter>
      </PromptInput>
    </PromptInputProvider>
  </div>
</template>
