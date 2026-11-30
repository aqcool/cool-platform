<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogScrollContent class="!w-[560px] border border-border bg-background p-0 shadow-xl" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex flex-col overflow-hidden rounded-lg bg-background">
        <DialogHeader class="shrink-0 px-5 py-4 pr-12 text-left">
          <DialogTitle class="text-xl font-semibold tracking-tight text-foreground">
            {{ formValue.id ? '编辑记忆变量' : '创建记忆变量' }}
          </DialogTitle>
        </DialogHeader>

        <div v-if="loading" class="flex min-h-[240px] items-center justify-center">
          <div class="flex items-center gap-3 text-sm text-muted-foreground">
            <Spinner class="h-4 w-4" />
            <span>请稍候...</span>
          </div>
        </div>

        <form v-else class="flex flex-col overflow-hidden px-5 pb-5" @submit.prevent="confirmForm">
          <div class="space-y-4 overflow-y-auto py-4">
            <div class="space-y-2">
              <Label>名称</Label>
              <Input v-model="formValue.variableName" placeholder="请输入记忆变量名称" />
              <p v-if="errors.variableName" class="text-sm text-red-500">{{ errors.variableName }}</p>
            </div>

            <div class="space-y-2">
              <Label>类型</Label>
              <Select v-model="formValue.variableType">
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="string">string</SelectItem>
                  <SelectItem value="number">number</SelectItem>
                  <SelectItem value="boolean">boolean</SelectItem>
                  <SelectItem value="object">object</SelectItem>
                  <SelectItem value="array">array</SelectItem>
                </SelectContent>
              </Select>
            </div>

            <div class="space-y-2">
              <Label>内容 JSON</Label>
              <Textarea v-model="formValue.contentJson" placeholder="{&quot;key&quot;:&quot;value&quot;}" class="min-h-[150px] font-mono text-sm" />
              <p v-if="errors.contentJson" class="text-sm text-red-500">{{ errors.contentJson }}</p>
            </div>
          </div>

          <DialogFooter class="mt-4">
            <Button type="button" variant="outline" @click="closeForm">取消</Button>
            <LoadingButton type="submit" :loading="formBtnLoading">
              {{ formValue.id ? '确认保存' : '确认创建' }}
            </LoadingButton>
          </DialogFooter>
        </form>
      </div>
    </DialogScrollContent>
  </Dialog>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Dialog, DialogFooter, DialogHeader, DialogScrollContent, DialogTitle } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { Textarea } from '@/components/ui/textarea';
import { GetMemoryVariable, CreateMemoryVariable, UpdateMemoryVariable } from '@/api/mindcore/v1/memory';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const loading = ref(false);
const formBtnLoading = ref(false);

interface FormState {
  id?: string;
  variableName: string;
  variableType: string;
  contentJson: string;
}

const formValue = reactive<FormState>({
  variableName: '',
  variableType: 'object',
  contentJson: '{}',
});

const errors = reactive<Record<string, string>>({});

function resetForm() {
  formValue.id = undefined;
  formValue.variableName = '';
  formValue.variableType = 'object';
  formValue.contentJson = '{}';
  Object.keys(errors).forEach(key => delete errors[key]);
}

function validateForm(): boolean {
  Object.keys(errors).forEach(key => delete errors[key]);

  if (!formValue.variableName.trim()) {
    errors.variableName = '请输入名称';
  }

  try {
    JSON.parse(formValue.contentJson || '{}');
  } catch {
    errors.contentJson = '请输入有效 JSON';
  }

  return Object.keys(errors).length === 0;
}

async function confirmForm() {
  if (!validateForm()) {
    return;
  }

  formBtnLoading.value = true;

  try {
    if (formValue.id) {
      await UpdateMemoryVariable(formValue.id, {
        variable_name: formValue.variableName,
        variable_type: formValue.variableType,
        content_json: formValue.contentJson,
      });
    } else {
      await CreateMemoryVariable({
        folder_id: 0,
        agent_id: 0,
        variable_name: formValue.variableName,
        variable_type: formValue.variableType,
        content_json: formValue.contentJson,
      });
    }

    toast.success('操作成功');
    closeForm();
    emit('reloadTable');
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

  const memoryId = state?.refId || state?.ref_id || state?.id;
  if (!memoryId) {
    return;
  }

  loading.value = true;
  try {
    const res = await GetMemoryVariable(memoryId);
    formValue.id = res.id;
    formValue.variableName = res.variable_name || (res as any).variableName || '';
    formValue.variableType = res.variable_type || (res as any).variableType || 'object';
    formValue.contentJson = res.content_json || (res as any).contentJson || '{}';
  } finally {
    loading.value = false;
  }
}

defineExpose({
  openModal,
});
</script>
