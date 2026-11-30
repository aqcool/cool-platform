<script setup lang="ts">
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  History,
  Lightbulb,
  Sparkles,
  Upload,
} from 'lucide-vue-next';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { CreatePrompt } from '@/api/mindcore/v1/prompt';
import PersonaPromptEditor from './PersonaPromptEditor.vue';
import PersonaTemplatePicker from './PersonaTemplatePicker.vue';
import { cozeAgentTheme as t } from '../cozeAgentTheme';

const props = defineProps<{
  modelValue: string;
  agentName?: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const templateOpen = ref(false);
const importOpen = ref(false);
const importName = ref('');
const importSaving = ref(false);

/** 本地撤销栈（Coze prompt history 简化版） */
const historyStack = ref<string[]>([]);
const snapshotBeforeEdit = ref('');

function onEditorFocus() {
  snapshotBeforeEdit.value = props.modelValue;
}

function onEditorBlur() {
  pushHistory();
}

function pushHistory() {
  const snap = snapshotBeforeEdit.value;
  const last = historyStack.value[historyStack.value.length - 1];
  if (snap === last) return;
  historyStack.value = [...historyStack.value.slice(-19), snap];
  snapshotBeforeEdit.value = props.modelValue;
}

function restoreHistory() {
  if (!historyStack.value.length) {
    toast.info('暂无可恢复的历史版本');
    return;
  }
  const prev = historyStack.value.pop();
  if (prev != null) {
    emit('update:modelValue', prev);
    toast.success('已恢复上一版本');
  }
}

function openImportDialog() {
  if (!props.modelValue.trim()) {
    toast.error('请先编写人设内容');
    return;
  }
  importName.value = props.agentName ? `${props.agentName} 人设` : '智能体人设';
  importOpen.value = true;
}

async function submitToLibrary() {
  const name = importName.value.trim();
  if (!name) {
    toast.error('请输入提示词名称');
    return;
  }
  importSaving.value = true;
  try {
    await CreatePrompt({
      name,
      prompt_text: props.modelValue,
      description: '从智能体 IDE 提交',
    });
    toast.success('已提交到提示词库');
    importOpen.value = false;
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '提交失败');
  } finally {
    importSaving.value = false;
  }
}

function onOptimize() {
  toast.info('AI 优化人设功能陆续开放');
}

function onTemplateSelect(text: string) {
  snapshotBeforeEdit.value = props.modelValue;
  pushHistory();
  emit('update:modelValue', text);
  toast.success('已插入提示词');
}

const iconBtn =
  'inline-flex size-7 items-center justify-center rounded-md text-[#86909c] transition-colors hover:bg-[rgba(46,46,56,0.04)] hover:text-[#4e5969] disabled:opacity-40';
</script>

<template>
  <div class="system-area flex h-full min-h-0 flex-col overflow-hidden">
    <div
      class="bot-system-block bot-system-block-no-border coz-bg-plus flex min-h-0 flex-1 flex-col overflow-hidden bg-white"
    >
      <!-- Coze ToolContentBlock header -->
      <div
        class="prompt-content-header flex h-11 shrink-0 items-center justify-between pl-5 pr-3"
      >
        <span class="text-sm font-semibold leading-none" :style="{ color: t.textPrimary }">
          人设与回复逻辑
        </span>
        <div class="flex items-center gap-1">
          <button
            type="button"
            :class="iconBtn"
            title="恢复上一版本"
            @click="restoreHistory"
          >
            <History class="size-4" stroke-width="1.75" />
          </button>
          <button
            type="button"
            :class="iconBtn"
            title="提交到提示词库"
            @click="openImportDialog"
          >
            <Upload class="size-4" stroke-width="1.75" />
          </button>
          <button
            type="button"
            :class="iconBtn"
            title="提示词库"
            @click="templateOpen = true"
          >
            <Lightbulb class="size-4" stroke-width="1.75" />
          </button>
          <button
            type="button"
            class="inline-flex size-7 items-center justify-center rounded-md text-[#7c3aed] transition-colors hover:bg-[#f5f3ff]"
            title="AI 优化"
            @click="onOptimize"
          >
            <Sparkles class="size-4" stroke-width="1.75" />
          </button>
        </div>
      </div>

      <div class="child-block min-h-0 flex-1 overflow-hidden">
        <PersonaPromptEditor
          :model-value="modelValue"
          @update:model-value="emit('update:modelValue', $event)"
          @focus="onEditorFocus"
          @blur="onEditorBlur"
        />
      </div>
    </div>

    <PersonaTemplatePicker
      v-model:open="templateOpen"
      @select="onTemplateSelect"
    />

    <Dialog v-model:open="importOpen">
      <DialogContent class="max-w-md">
        <DialogHeader>
          <DialogTitle>提交到提示词库</DialogTitle>
        </DialogHeader>
        <div class="space-y-3 py-2">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">提示词名称</Label>
            <Input v-model="importName" maxlength="20" class="h-9" />
          </div>
        </div>
        <DialogFooter>
          <button
            type="button"
            class="h-8 rounded-md border px-4 text-sm"
            :style="{ borderColor: t.iconBorder }"
            @click="importOpen = false"
          >
            取消
          </button>
          <button
            type="button"
            class="h-8 rounded-md bg-[#5a5cf5] px-4 text-sm text-white disabled:opacity-50"
            :disabled="importSaving"
            @click="submitToLibrary"
          >
            {{ importSaving ? '提交中…' : '确定' }}
          </button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
