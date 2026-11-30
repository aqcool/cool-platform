<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-150 max-h-[85vh]">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑数据' : '添加数据' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <!-- 字典类型 -->
          <div class="space-y-2">
            <Label for="typeId">字典类型</Label>
            <TreeSelect
              v-model="selectedTypeId"
              :options="typeList"
              key-field="id"
              label-field="name"
              children-field="children"
              placeholder="请选择字典类型"
              default-expand-all
            />
          </div>

          <!-- 标签名称 -->
          <div class="space-y-2">
            <Label for="label">
              标签名称
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="label"
              v-model="formValue.label"
              placeholder="请输入标签名称"
              :aria-invalid="!!errors.label"
              :class="{ 'border-destructive': errors.label }"
              @blur="validateField('label')"
            />
            <p v-if="errors.label" class="text-xs text-destructive" role="alert">{{ errors.label }}</p>
          </div>

          <!-- 字典键值 -->
          <div class="space-y-2">
            <Label for="value">
              字典键值
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="value"
              v-model="formValue.value"
              placeholder="请输入键值"
              :aria-invalid="!!errors.value"
              :class="{ 'border-destructive': errors.value }"
              @blur="validateField('value')"
            />
            <p v-if="errors.value" class="text-xs text-destructive" role="alert">{{ errors.value }}</p>
          </div>

          <!-- 键值类型 -->
          <div class="space-y-2">
            <Label>键值类型</Label>
            <RadioGroup v-model="formValue.value_type" class="flex gap-4 h-9 items-center">
              <div class="flex items-center space-x-2">
                <RadioGroupItem value="string" id="valueType-string" />
                <Label for="valueType-string" class="cursor-pointer font-normal">字符串</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem value="int" id="valueType-int" />
                <Label for="valueType-int" class="cursor-pointer font-normal">整数</Label>
              </div>
              <div class="flex items-center space-x-2">
                <RadioGroupItem value="bool" id="valueType-bool" />
                <Label for="valueType-bool" class="cursor-pointer font-normal">布尔值</Label>
              </div>
            </RadioGroup>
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
                  <Label for="status-disabled" class="cursor-pointer font-normal">隐藏</Label>
                </div>
              </RadioGroup>
            </div>
          </div>

          <!-- 备注 -->
          <div class="space-y-2">
            <Label for="remark">备注</Label>
            <Textarea id="remark" v-model="formValue.remark" placeholder="请输入备注" :rows="2" />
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
import { createDictData, updateDictData } from '@/api/core/v1/dict';
import { listDictTypes } from '@/api/core/v1/dict';
import { DictData, newDictData } from './model';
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
import TreeSelect from '@/components/tree-select/index.vue';

interface Props {
  typeId?: string | number;
}

const props = withDefaults(defineProps<Props>(), { typeId: 0 });
const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const formValue = ref<DictData>(newDictData(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ label?: string; value?: string }>({});
const typeList = ref<any[]>([]);

// 桥接 formValue.type（字符串如 "gender"）与 TreeSelect 的 key-field id（数字）
// TreeSelect emit 的是选中节点的 id，需要反查对应的 type 字符串
const selectedTypeId = computed({
  get() {
    if (!formValue.value.type) return null;
    const found = typeList.value.find((t: any) => t.type === formValue.value.type);
    return found?.id ?? null;
  },
  set(id: string | number | null) {
    const found = id != null ? typeList.value.find((t: any) => String(t.id) === String(id)) : null;
    formValue.value.type = found?.type ?? '';
  },
});

const isFormValid = computed(
  () => !!formValue.value.label?.trim() && !!formValue.value.value?.trim()
);

function validateField(field: 'label' | 'value'): void {
  if (field === 'label') {
    if (!formValue.value.label?.trim()) {
      errors.value.label = '请输入标签名称';
    } else {
      delete errors.value.label;
    }
  } else if (field === 'value') {
    if (!formValue.value.value?.trim()) {
      errors.value.value = '请输入键值';
    } else {
      delete errors.value.value;
    }
  }
}

function validateForm(): boolean {
  errors.value = {};
  let isValid = true;
  if (!formValue.value.label?.trim()) {
    errors.value.label = '请输入标签名称';
    isValid = false;
  }
  if (!formValue.value.value?.trim()) {
    errors.value.value = '请输入键值';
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
      // 更新
      await updateDictData(formValue.value.id, formValue.value);
    } else {
      // 创建
      await createDictData(formValue.value);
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

async function loadTypeList() {
  const res = await listDictTypes({ page_size: 1000 });
  typeList.value = res?.items || [];
}

async function openModal(state: DictData | null) {
  showModal.value = true;
  errors.value = {};
  await loadTypeList(); // 先加载完类型列表再设置表单值，保证 selectedTypeId 能正确反查

  if (state) {
    formValue.value = newDictData(state);
  } else {
    formValue.value = newDictData(null);
    // 新建时自动填入当前页面选中的字典类型
    if (Number(props.typeId) > 0) {
      const found = typeList.value.find((t: any) => t.id === props.typeId);
      if (found) formValue.value.type = found.type;
    }
  }
}

defineExpose({ openModal });
</script>
