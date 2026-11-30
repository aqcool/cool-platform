<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ formValue.id > 0 ? '编辑APIKey' : '添加APIKey' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <form v-else ref="formRef" class="space-y-4">
          <div class="grid grid-cols-1 gap-4">
            <!-- 名称 -->
            <div class="space-y-2">
              <Label for="name">
                名称
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="name"
                v-model="formValue.name"
                placeholder="请输入名称"
                :class="{ 'border-destructive': errors.name }"
              />
              <p v-if="errors.name" class="text-sm text-destructive">{{ errors.name }}</p>
            </div>

            <div v-if="createdSecret" class="space-y-2 rounded-md border border-orange-200 bg-orange-50 p-3">
              <Label for="secret">Secret（仅展示一次）</Label>
              <div class="flex gap-2">
                <Input id="secret" :model-value="createdSecret" readonly class="font-mono" />
                <Button type="button" variant="outline" @click="copySecret">复制</Button>
              </div>
              <p class="text-sm text-orange-700">请立即保存，关闭后将无法再次查看。</p>
            </div>

            <!-- 值（仅编辑时显示） -->
            <div v-if="formValue.id > 0" class="space-y-2">
              <Label for="value">APIKey</Label>
              <Input id="value" v-model="formValue.value" placeholder="系统自动生成" disabled />
            </div>

            <!-- 状态（仅编辑时显示） -->
            <div v-if="formValue.id > 0" class="space-y-2">
              <Label>状态</Label>
              <RadioGroup v-model="formValue.status" class="flex h-9 items-center gap-4">
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="1" id="status-normal" />
                  <Label for="status-normal" class="cursor-pointer">正常</Label>
                </div>
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="2" id="status-disabled" />
                  <Label for="status-disabled" class="cursor-pointer">禁用</Label>
                </div>
              </RadioGroup>
            </div>
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeForm" :disabled="formBtnLoading"> 取消 </Button>
        <Button
          @click="confirmForm"
          :loading="formBtnLoading"
          :disabled="!isFormValid || formBtnLoading"
        >
          确定
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { State, newState } from './model';
import { toast } from 'vue-sonner';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Spinner } from '@/components/ui/spinner';
import { createAPIKey, getAPIKey, updateAPIKey } from '@/api/core/v1/apikey';
import { useClipboard } from '@vueuse/core';

const emit = defineEmits(['reloadTable']);
const settingStore = useProjectSettingStore();
const { copy } = useClipboard();

const loading = ref(false);
const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; status?: string }>({});
const createdSecret = ref('');

const isFormValid = computed(() => {
  return !!formValue.value.name?.trim();
});

// 验证表单
function validateForm(): boolean {
  errors.value = {};
  let isValid = true;

  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入名称';
    isValid = false;
  }

  if (formValue.value.id > 0 && !formValue.value.status) {
    errors.value.status = '请选择状态';
    isValid = false;
  }

  return isValid;
}

// 提交表单
async function confirmForm(e?: Event) {
  e?.preventDefault();

  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }

  formBtnLoading.value = true;
  try {
    if (formValue.value.id > 0) {
      await updateAPIKey(formValue.value.id, {
        name: formValue.value.name,
        status: formValue.value.status,
      });
    } else {
      const response = await createAPIKey({
        name: formValue.value.name,
        scopes: ['*'],
        rate_limit: 0,
        allowed_ips: [],
        allowed_origins: [],
        status: formValue.value.status,
      });
      createdSecret.value = response.secret || '';
      formValue.value = newState({
        id: response.api_key?.id || 0,
        name: response.api_key?.name || formValue.value.name,
        value: response.api_key?.key || '',
        status: response.api_key?.status || 1,
      });
    }
    toast.success('操作成功');
    if (!createdSecret.value) {
      closeForm();
    }
    emit('reloadTable');
  } finally {
    formBtnLoading.value = false;
  }
}

// 关闭表单
function closeForm() {
  showModal.value = false;
  loading.value = false;
  errors.value = {};
  createdSecret.value = '';
}

// 打开模态框
function openModal(state: State) {
  showModal.value = true;
  errors.value = {};
  createdSecret.value = '';

  // 新增
  if (!state || state.id < 1) {
    formValue.value = newState(state);
    return;
  }

  // 编辑
  loading.value = true;
  getAPIKey(state.id)
    .then((res) => {
      formValue.value = newState({
        id: res.id,
        name: res.name,
        value: res.key,
        status: res.status,
        createdAt: res.created_at || '',
        updatedAt: res.updated_at || '',
      });
    })
    .finally(() => {
      loading.value = false;
    });
}

async function copySecret() {
  if (!createdSecret.value) return;
  await copy(createdSecret.value);
  toast.success('Secret 已复制');
}

defineExpose({
  openModal,
});
</script>
