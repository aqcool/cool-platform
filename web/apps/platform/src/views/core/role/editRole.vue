<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑角色' : '添加角色' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <div class="grid grid-cols-1 gap-4">
            <!-- 名称 & 编码 -->
            <div class="grid grid-cols-2 gap-4">
              <div class="space-y-2">
                <Label for="name">
                  角色名称
                  <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="name"
                  v-model="formValue.name"
                  placeholder="请输入角色名称"
                  :class="{ 'border-destructive': errors.name }"
                />
                <p v-if="errors.name" class="text-sm text-destructive">{{ errors.name }}</p>
              </div>
              <div class="space-y-2">
                <Label for="key">
                  角色编码
                  <span class="text-destructive">*</span>
                </Label>
                <Input
                  id="key"
                  v-model="formValue.key"
                  placeholder="请输入角色编码"
                  class="font-mono"
                  :class="{ 'border-destructive': errors.key }"
                />
                <p v-if="errors.key" class="text-sm text-destructive">{{ errors.key }}</p>
              </div>
            </div>

            <!-- 排序 & 状态 -->
            <div class="grid grid-cols-2 gap-4">
              <div class="space-y-2">
                <Label for="sort">排序</Label>
                <NumberField id="sort" v-model="formValue.sort" :min="0" :step="1" class="w-full">
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>
              <div class="space-y-2">
                <Label>状态</Label>
                <RadioGroup v-model="formValue.status" class="flex h-9 items-center gap-4">
                  <div class="flex items-center space-x-2">
                    <RadioGroupItem :value="1" id="status-normal" />
                    <Label for="status-normal" class="cursor-pointer">正常</Label>
                  </div>
                  <div class="flex items-center space-x-2">
                    <RadioGroupItem :value="0" id="status-disabled" />
                    <Label for="status-disabled" class="cursor-pointer">禁用</Label>
                  </div>
                </RadioGroup>
              </div>
            </div>

            <!-- 备注 -->
            <div class="space-y-2">
              <Label for="remark">备注</Label>
              <Textarea
                id="remark"
                v-model="formValue.remark"
                placeholder="请输入备注信息（可选）"
                class="resize-none h-20"
              />
            </div>

            <!-- 生效有效期 -->
            <Separator />
            <div class="space-y-3">
              <div>
                <Label class="text-base font-semibold">角色有效期</Label>
                <p class="mt-0.5 text-xs text-muted-foreground">留空表示长期有效</p>
              </div>
              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label for="valid-from">生效开始时间</Label>
                  <DateTimePicker
                    id="valid-from"
                    v-model="formValue.valid_from"
                    default-time="00:00"
                    placeholder="选择生效开始时间"
                  />
                </div>
                <div class="space-y-1.5">
                  <Label for="valid-until">生效结束时间</Label>
                  <DateTimePicker
                    id="valid-until"
                    v-model="formValue.valid_until"
                    default-time="23:59"
                    placeholder="选择生效结束时间"
                  />
                </div>
              </div>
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
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import { createRole, updateRole } from '@cool/api/polaris/v1/role';
import {
  fromDatetimeLocalValue,
  newState,
  State,
  toDatetimeLocalValue,
} from '@/views/core/role/model';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldInput,
  NumberFieldDecrement,
  NumberFieldIncrement,
} from '@cool/ui/components/ui/number-field';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Label } from '@cool/ui/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@cool/ui/components/ui/radio-group';
import { Separator } from '@cool/ui/components/ui/separator';
import DateTimePicker from './components/DateTimePicker.vue';

const props = withDefaults(
  defineProps<{
    appId?: string;
  }>(),
  {
    appId: '0',
  }
);

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; key?: string }>({});

const isFormValid = computed(() => {
  return !!formValue.value.name?.trim() && !!formValue.value.key?.trim();
});

// 验证表单
function validateForm(): boolean {
  errors.value = {};
  let isValid = true;

  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入角色名称';
    isValid = false;
  }

  if (!formValue.value.key?.trim()) {
    errors.value.key = '请输入角色编码';
    isValid = false;
  }

  const from = fromDatetimeLocalValue(formValue.value.valid_from);
  const until = fromDatetimeLocalValue(formValue.value.valid_until);
  if (from && until && from > until) {
    toast.error('角色生效开始时间不能晚于结束时间');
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
    const form = formValue.value;
    const payload = {
      ...form,
      id: String(form.id),
      app_id: String(form.app_id ?? props.appId ?? '0'),
      valid_from: fromDatetimeLocalValue(form.valid_from),
      valid_until: fromDatetimeLocalValue(form.valid_until),
    };
    if (Number(form.id) > 0) {
      await updateRole(form.id, payload);
    } else {
      await createRole(payload);
    }
    toast.success('操作成功');
    closeForm();
    emit('reloadTable');
  } finally {
    formBtnLoading.value = false;
  }
}

// 关闭表单
function closeForm() {
  showModal.value = false;
  errors.value = {};
}

// 打开模态框
function openModal(record: Recordable) {
  showModal.value = true;
  errors.value = {};
  const state = newState(record);
  state.app_id = String(record?.app_id ?? props.appId ?? '0');
  state.valid_from = toDatetimeLocalValue(record?.valid_from);
  state.valid_until = toDatetimeLocalValue(record?.valid_until);
  formValue.value = state;
}

defineExpose({
  openModal,
});
</script>
