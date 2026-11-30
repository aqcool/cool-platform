<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑岗位' : '添加岗位' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[60vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <!-- 岗位名称 -->
          <div class="space-y-2">
            <Label for="name">
              岗位名称
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="name"
              v-model="formValue.name"
              placeholder="请输入岗位名称"
              :class="{ 'border-destructive': errors.name }"
            />
            <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
          </div>

          <!-- 岗位编码 -->
          <div class="space-y-2">
            <Label for="code">
              岗位编码
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="code"
              v-model="formValue.code"
              placeholder="请输入岗位编码"
              :class="{ 'border-destructive': errors.code }"
            />
            <p v-if="errors.code" class="text-xs text-destructive">{{ errors.code }}</p>
          </div>

          <!-- 排序和状态 -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="sort">排序</Label>
              <NumberField id="sort" v-model="formValue.sort" :min="0">
                <NumberFieldInput placeholder="排序值" />
              </NumberField>
            </div>
            <div class="space-y-2">
              <Label>状态</Label>
              <RadioGroup v-model="formValue.status" class="flex gap-4 h-9 items-center">
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="1" id="status-normal" />
                  <Label for="status-normal" class="cursor-pointer font-normal">正常</Label>
                </div>
                <div class="flex items-center space-x-2">
                  <RadioGroupItem :value="2" id="status-disabled" />
                  <Label for="status-disabled" class="cursor-pointer font-normal">禁用</Label>
                </div>
              </RadioGroup>
            </div>
          </div>

          <!-- 备注 -->
          <div class="space-y-2">
            <Label for="remark">备注</Label>
            <Textarea id="remark" v-model="formValue.remark" placeholder="请输入备注" :rows="3" />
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
import { createPost, updatePost } from '@/api/core/v1/post';
import { newPost, type Post } from './schema';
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
import { Textarea } from '@/components/ui/textarea';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const formValue = ref<Post>(newPost());
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; code?: string }>({});

const isFormValid = computed(
  () => !!formValue.value.name?.trim() && !!formValue.value.code?.trim()
);

function validateForm(): boolean {
  errors.value = {};
  let isValid = true;
  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入岗位名称';
    isValid = false;
  }
  if (!formValue.value.code?.trim()) {
    errors.value.code = '请输入岗位编码';
    isValid = false;
  }
  return isValid;
}

async function confirmForm(e?: Event) {
  e?.preventDefault();
  if (!validateForm()) {
    toast.error('请填写完整信息');
    return;
  }
  formBtnLoading.value = true;
  try {
    if (Number(formValue.value.id) > 0) {
      // 编辑
      await updatePost(formValue.value.id, { ...formValue.value, id: String(formValue.value.id) });
    } else {
      // 新增
      await createPost({ ...formValue.value, id: String(formValue.value.id) });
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

function openModal(state: Post | null) {
  showModal.value = true;
  errors.value = {};
  formValue.value = newPost(state || undefined);
}

defineExpose({ openModal });
</script>
