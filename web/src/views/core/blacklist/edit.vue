<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ formValue.id > 0 ? '编辑策略' : '添加策略' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[60vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <!-- IP策略 -->
          <div class="space-y-2">
            <Label for="ip">
              IP策略
              <span class="text-destructive">*</span>
            </Label>
            <Textarea
              id="ip"
              :value="formValue.ip"
              @input="formValue.ip = ($event.target as HTMLTextAreaElement).value"
              placeholder="请输入IP地址，多个IP用逗号分隔"
              :rows="3"
              :class="{ 'border-destructive': errors.ip }"
            />
            <p v-if="errors.ip" class="text-xs text-destructive">{{ errors.ip }}</p>
            <p class="rounded-md bg-muted/50 px-3 py-2 text-xs leading-5 text-muted-foreground">
              支持单个IP、多个IP（逗号分隔）、IP段（如 192.168.0.0/24）、IP范围（如
              192.168.1.1-192.168.1.100）
            </p>
          </div>

          <!-- 状态 -->
          <div class="space-y-2">
            <Label>状态</Label>
            <RadioGroup v-model="formValue.status" class="flex gap-4 h-9 items-center">
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="1" id="status-enabled" />
                <Label for="status-enabled" class="cursor-pointer font-normal">启用</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem :value="2" id="status-disabled" />
                <Label for="status-disabled" class="cursor-pointer font-normal">禁用</Label>
              </div>
            </RadioGroup>
          </div>

          <!-- 备注 -->
          <div class="space-y-2">
            <Label for="remark">备注</Label>
            <Textarea
              id="remark"
              :value="formValue.remark"
              @input="formValue.remark = ($event.target as HTMLTextAreaElement).value"
              placeholder="请输入备注"
              :rows="2"
            />
          </div>
        </form>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeForm" :disabled="formBtnLoading">取消</Button>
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
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { createBlacklist, updateBlacklist } from '@/api/core/v1/blacklist';
import { State, newState } from './model';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Textarea } from '@/components/ui/textarea';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ ip?: string }>({});

const isFormValid = computed(() => !!formValue.value.ip?.trim());

function validateForm(): boolean {
  errors.value = {};
  if (!formValue.value.ip?.trim()) {
    errors.value.ip = '请输入IP策略';
    return false;
  }
  return true;
}

async function confirmForm(e?: Event) {
  e?.preventDefault();
  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }
  formBtnLoading.value = true;
  try {
    const data = {
      ip: formValue.value.ip,
      remark: formValue.value.remark,
      status: formValue.value.status,
    };

    if (formValue.value.id > 0) {
      // 编辑模式
      await updateBlacklist({
        id: formValue.value.id,
        ...data,
      });
    } else {
      // 新增模式
      await createBlacklist(data);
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
  errors.value = {};
}

function openModal(state: State | null) {
  showModal.value = true;
  errors.value = {};
  formValue.value = newState(state);
}

defineExpose({ openModal });
</script>
