<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent class="w-160! max-h-167.5! border border-border bg-background p-0 shadow-xl" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex flex-col overflow-hidden rounded-lg bg-background">
        <!-- Header -->
        <DialogHeader class="shrink-0 px-6 pb-0 pt-6 text-left">
          <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">
            {{ headerTitle }}
          </DialogTitle>
        </DialogHeader>

        <!-- Loading -->
        <div v-if="loading" class="flex min-h-100 items-center justify-center">
          <div class="flex items-center gap-3 text-sm text-muted-foreground">
            <Spinner class="h-4 w-4" />
            <span>请稍候...</span>
          </div>
        </div>

        <!-- Form -->
        <form v-else class="flex min-h-0 flex-1 flex-col overflow-hidden px-6 pb-6" @submit.prevent="confirmForm">
          <div class="flex-1 space-y-4 overflow-y-auto py-4 max-h-137.5!">
            <!-- Name -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">
                提示词名称
                <span class="text-red-500">*</span>
              </Label>
              <Input
                v-model="formValue.name"
                placeholder="请输入提示词名称"
                maxlength="20"
                class="h-9"
              />
              <div class="flex items-center justify-between">
                <p v-if="errors.name" class="text-xs text-red-500">{{ errors.name }}</p>
                <span class="ml-auto text-xs text-muted-foreground">{{ formValue.name.length }}/20</span>
              </div>
            </div>

            <!-- Description -->
            <div class="space-y-1.5">
              <Label class="text-sm font-medium">提示词描述</Label>
              <Input
                v-model="formValue.description"
                placeholder="请输入提示词简介"
                maxlength="50"
                class="h-9"
              />
              <div class="text-right text-xs text-muted-foreground">{{ formValue.description.length }}/50</div>
            </div>

            <!-- Prompt Content -->
            <div class="space-y-1.5">
              <div class="flex items-center justify-between">
                <Label class="text-sm font-medium">
                  提示词
                  <span class="text-red-500">*</span>
                </Label>
                <div class="flex gap-2">
                  <!-- Edit Block Button with Popover -->
                  <Popover :open="showVariablePopover" @update:open="showVariablePopover = $event">
                    <PopoverTrigger as-child>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 text-xs"
                      >
                        <Braces class="h-3.5 w-3.5" />
                        编辑块
                      </Button>
                    </PopoverTrigger>
                    <PopoverContent class="w-[320px] p-0" align="end" side="bottom" :side-offset="8">
                      <div class="flex flex-col gap-2 pt-3 pb-4 px-4">
                        <div class="space-y-1.5">
                          <div class="text-sm font-medium">空白引导</div>
                          <Input
                            v-model="slotPlaceholder"
                            placeholder="请输入编辑块内容为空时的提示文案"
                            class="h-8"
                          />
                        </div>
                        <div class="space-y-1.5">
                          <div class="text-sm font-medium">预设文本</div>
                          <Input
                            v-model="slotPresetText"
                            placeholder="请在此处输入提示词"
                            class="h-8"
                          />
                        </div>
                      </div>
                      <div class="flex justify-end gap-2 px-4 pb-3">
                        <Button variant="outline" size="sm" @click="showVariablePopover = false">取消</Button>
                        <Button size="sm" @click="insertSlot">插入</Button>
                      </div>
                    </PopoverContent>
                  </Popover>

                  <!-- Optimize Button with Popover -->
                  <Popover :open="showOptimizePopover" @update:open="showOptimizePopover = $event">
                    <PopoverTrigger as-child>
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        class="h-7 gap-1 text-xs"
                      >
                        <Sparkles class="h-3.5 w-3.5" />
                        优化
                      </Button>
                    </PopoverTrigger>
                    <PopoverContent class="w-[422px] p-4 rounded-xl" align="end" side="bottom" :side-offset="8">
                      <div class="flex items-center gap-2 mb-3">
                        <Button
                          size="sm"
                          class="rounded-full gap-1"
                          @click="autoOptimize"
                        >
                          <Sparkles class="h-4 w-4" />
                          自动优化
                        </Button>
                      </div>
                      <div class="flex items-start gap-1 p-3 rounded-3xl border bg-muted/30">
                        <Sparkles class="h-4 w-4 mt-1.5 text-primary opacity-50 shrink-0" />
                        <Textarea
                          v-model="optimizeInstruction"
                          placeholder="你希望如何编写或优化提示词？"
                          class="min-h-[24px] max-h-[104px] resize-none border-0 bg-transparent text-sm leading-5 p-1 focus-visible:ring-0"
                          rows="1"
                          @keydown.enter.prevent="handleOptimizeSend"
                        />
                        <Button
                          variant="ghost"
                          size="icon"
                          class="h-8 w-8 shrink-0 rounded-full"
                          :disabled="!optimizeInstruction.trim()"
                          @click="handleOptimizeSend"
                        >
                          <Send class="h-4 w-4" />
                        </Button>
                      </div>
                    </PopoverContent>
                  </Popover>
                </div>
              </div>
              <div class="rounded-lg border border-gray-200 bg-white relative">
                <!-- Placeholder -->
                <div
                  v-if="!editorContent"
                  class="absolute inset-0 p-3 pointer-events-none text-gray-400 font-mono text-sm"
                >
                  输入/自动编写提示词
                </div>
                <!-- Editor -->
                <div
                  ref="editorRef"
                  class="min-h-[300px] p-3 font-mono text-sm leading-relaxed outline-none resize-y overflow-y-auto whitespace-pre-wrap break-words"
                  contenteditable="true"
                  @input="handleEditorInput"
                  @keydown="handleEditorKeydown"
                ></div>
              </div>
              <p v-if="errors.prompt_text" class="text-xs text-red-500">{{ errors.prompt_text }}</p>
            </div>
          </div>

          <!-- Footer -->
          <DialogFooter class="mt-2 flex items-center gap-2 border-t border-gray-100 pt-4">
            <Button type="button" variant="outline" @click="closeForm">
              取消
            </Button>
            <Button
              type="button"
              variant="outline"
              class="gap-1.5"
              @click="handleDebug"
            >
              确认并对比调试
            </Button>
            <LoadingButton
              type="submit"
              :loading="formBtnLoading"
              class="bg-primary hover:bg-primary/90"
            >
              {{ formValue.id ? '保存' : '创建' }}
            </LoadingButton>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>

  <!-- Agent Select Dialog for Debug -->
  <AgentSelectDialog ref="agentSelectRef" @select="handleAgentSelected" />
</template>

<script setup lang="ts">
import { ref, reactive, computed, nextTick } from 'vue';
import { Dialog, DialogScrollContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Braces, Sparkles, Send } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { CreatePrompt, GetPrompt, UpdatePrompt } from '@/api/mindcore/v1/prompt';
import AgentSelectDialog from './AgentSelectDialog.vue';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const loading = ref(false);
const formBtnLoading = ref(false);
const modalMode = ref<'create' | 'edit'>('create');
const editorRef = ref<HTMLDivElement | null>(null);
const editorContent = ref('');
const agentSelectRef = ref();
const showVariablePopover = ref(false);
const slotPlaceholder = ref('');
const slotPresetText = ref('');
const showOptimizePopover = ref(false);
const optimizeInstruction = ref('');
let slotCounter = 0;

const SLOT_STYLE = 'display:inline-flex;align-items:center;padding:2px 8px;margin:0 2px;border-radius:6px;background:linear-gradient(135deg,#e8f4ff 0%,#f0e8ff 100%);border:1px solid #c8d8ff;color:#4a6cf7;font-size:13px;font-family:inherit;cursor:default;user-select:all;';
const SLOT_SIDE_STYLE = 'color:#8aa4ff;';

// Render raw text with {{slot}} markers into HTML with styled spans
function renderEditorContent(raw: string): string {
  if (!raw) return '';
  return raw.replace(/\{\{([^}]+)\}\}/g, (match, content) => {
    const parts = content.split(':');
    const displayText = parts[1] ? decodeURIComponent(parts[1]) : parts[0];
    return `<span class="prompt-slot" style="${SLOT_STYLE}" contenteditable="false" data-slot="${content}"><span style="${SLOT_SIDE_STYLE}">{{</span>${displayText}<span style="${SLOT_SIDE_STYLE}">}}</span></span>`;
  }).replace(/\n/g, '<br>');
}

// Extract raw text from a DOM node (editor or child)
function extractTextFromNode(node: HTMLElement): string {
  let text = '';
  node.childNodes.forEach(child => {
    if (child.nodeType === Node.TEXT_NODE) {
      text += child.textContent || '';
    } else if (child instanceof HTMLElement) {
      if (child.classList.contains('prompt-slot')) {
        text += `{{${child.dataset.slot}}}`;
      } else if (child.tagName === 'BR') {
        text += '\n';
      } else if (child.tagName === 'DIV') {
        if (text.length > 0 && !text.endsWith('\n')) text += '\n';
        text += extractTextFromNode(child);
      } else {
        text += extractTextFromNode(child);
      }
    }
  });
  return text;
}

function extractEditorContent(): string {
  return editorRef.value ? extractTextFromNode(editorRef.value) : '';
}

function handleEditorInput() {
  formValue.prompt_text = extractEditorContent();
  editorContent.value = formValue.prompt_text;
}

function handleEditorKeydown(e: KeyboardEvent) {
  // "/" key triggers optimize popover
  if (e.key === '/' && !showOptimizePopover.value) {
    e.preventDefault();
    showOptimizePopover.value = true;
  }
}

// Sync editor content with formValue.prompt_text
function syncEditorFromModel() {
  nextTick(() => {
    const editor = editorRef.value;
    if (editor) {
      editor.innerHTML = renderEditorContent(formValue.prompt_text);
      editorContent.value = formValue.prompt_text;
    } else {
      // editor 可能还没渲染（loading 状态），等下一次 tick 再试
      nextTick(() => {
        const editor2 = editorRef.value;
        if (editor2) {
          editor2.innerHTML = renderEditorContent(formValue.prompt_text);
          editorContent.value = formValue.prompt_text;
        }
      });
    }
  });
}

interface FormState {
  id?: string;
  name: string;
  description: string;
  prompt_text: string;
}

const formValue = reactive<FormState>({
  name: '',
  description: '',
  prompt_text: '',
});

const errors = reactive<Record<string, string>>({});

const headerTitle = computed(() => {
  if (modalMode.value === 'edit') return '编辑提示词';
  return '创建提示词';
});

function resetForm() {
  formValue.id = undefined;
  formValue.name = '';
  formValue.description = '';
  formValue.prompt_text = '';
  editorContent.value = '';
  slotPlaceholder.value = '';
  slotPresetText.value = '';
  optimizeInstruction.value = '';
  slotCounter = 0;
  Object.keys(errors).forEach(key => delete errors[key]);
}

function validateForm(): boolean {
  Object.keys(errors).forEach(key => delete errors[key]);

  if (!formValue.name.trim()) {
    errors.name = '请输入名称';
  }

  if (!formValue.prompt_text.trim()) {
    errors.prompt_text = '请输入提示词内容';
  }

  return Object.keys(errors).length === 0;
}

function handleDebug() {
  agentSelectRef.value?.openModal();
}

function handleAgentSelected(agent: any) {
  // TODO: Navigate to debug view with selected agent + current prompt
  toast.info(`对比调试: 已选择智能体「${agent.name}」，功能开发中`);
}

function autoOptimize() {
  // TODO: Call AI API to auto optimize the prompt
  toast.info('自动优化功能开发中，敬请期待');
  showOptimizePopover.value = false;
}

function handleOptimizeSend() {
  if (!optimizeInstruction.value.trim()) {
    return;
  }

  // TODO: Call AI API with the instruction to optimize the prompt
  toast.info('AI 优化功能开发中，敬请期待');
  showOptimizePopover.value = false;
  optimizeInstruction.value = '';
}

function insertSlot() {
  const slotId = `slot_${Date.now()}_${slotCounter}`;
  const placeholder = slotPlaceholder.value.trim() || '请输入内容';
  const preset = slotPresetText.value.trim();

  const slotContent = `${slotId}:${encodeURIComponent(placeholder)}${preset ? `:${encodeURIComponent(preset)}` : ''}`;
  const displayText = placeholder;

  const editor = editorRef.value;
  if (!editor) {
    formValue.prompt_text += `{{${slotContent}}}`;
    showVariablePopover.value = false;
    slotPlaceholder.value = '';
    slotPresetText.value = '';
    return;
  }

  // Create slot element
  const slotEl = document.createElement('span');
  slotEl.className = 'prompt-slot';
  slotEl.style.cssText = SLOT_STYLE;
  slotEl.contentEditable = 'false';
  slotEl.dataset.slot = slotContent;
  slotEl.innerHTML = `<span style="${SLOT_SIDE_STYLE}">{{</span>${displayText}<span style="${SLOT_SIDE_STYLE}">}}</span>`;

  // Get current selection
  const selection = window.getSelection();
  if (selection && selection.rangeCount > 0) {
    const range = selection.getRangeAt(0);
    if (editor.contains(range.startContainer)) {
      range.deleteContents();
      range.insertNode(slotEl);
      // Move cursor after the slot
      range.setStartAfter(slotEl);
      range.collapse(true);
      selection.removeAllRanges();
      selection.addRange(range);
    } else {
      editor.appendChild(slotEl);
    }
  } else {
    editor.appendChild(slotEl);
  }

  // Sync to model
  formValue.prompt_text = extractEditorContent();
  editorContent.value = formValue.prompt_text;

  showVariablePopover.value = false;
  slotPlaceholder.value = '';
  slotPresetText.value = '';
  toast.success('编辑块已插入');
}

async function confirmForm() {
  if (!validateForm()) {
    return;
  }

  formBtnLoading.value = true;

  try {
    if (formValue.id) {
      await UpdatePrompt(formValue.id, {
        name: formValue.name,
        description: formValue.description,
        prompt_text: formValue.prompt_text,
      });
      toast.success('保存成功');
    } else {
      await CreatePrompt({
        name: formValue.name,
        description: formValue.description,
        prompt_text: formValue.prompt_text,
      });
      toast.success('创建成功');
    }

    closeForm();
    emit('reloadTable');
  } catch (error: any) {
    toast.error(error?.message || '操作失败');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  resetForm();
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeForm();
  }
}

async function openModal(state?: { id?: string; refId?: string; ref_id?: string } | null) {
  showModal.value = true;
  resetForm();

  const promptId = state?.id || state?.refId || state?.ref_id;
  if (promptId) {
    modalMode.value = 'edit';
    loading.value = true;
    try {
      const res = await GetPrompt(promptId);
      formValue.id = res.id;
      formValue.name = res.name;
      formValue.description = res.description || '';
      formValue.prompt_text = res.prompt_text;
    } catch (error: any) {
      toast.error(`加载失败: ${error.message || '未知错误'}`);
      closeForm();
      return;
    } finally {
      loading.value = false;
    }
    // loading 结束后再同步 editor
    syncEditorFromModel();
  } else {
    modalMode.value = 'create';
    syncEditorFromModel();
  }
}

defineExpose({
  openModal,
});
</script>
