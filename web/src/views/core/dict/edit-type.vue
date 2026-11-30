<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-150 max-h-[85vh]" :aria-describedby="undefined">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑字典类型' : '添加字典类型' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <form ref="formRef" class="space-y-5">
          <FieldGroup>
            <!-- 上级字典 -->
            <Field>
              <FieldLabel for="pid">上级字典</FieldLabel>
              <TreeSelect
                id="pid"
                v-model="pidValue"
                :options="treeOptionData"
                key-field="id"
                label-field="name"
                children-field="children"
                placeholder="请选择上级字典（默认顶级）"
                clearable
                default-expand-all
              />
            </Field>

            <!-- 类型名称 -->
            <Field :data-invalid="!!errors.name">
              <FieldLabel for="name">
                类型名称
                <span class="text-destructive">*</span>
              </FieldLabel>
              <Input
                id="name"
                v-model="formValue.name"
                placeholder="请输入类型名称"
                :aria-invalid="!!errors.name"
                @blur="validateField('name')"
              />
              <FieldError v-if="errors.name">{{ errors.name }}</FieldError>
            </Field>

            <!-- 类型编码 -->
            <Field :data-invalid="!!errors.type">
              <FieldLabel for="type">
                类型编码
                <span class="text-destructive">*</span>
              </FieldLabel>
              <Input
                id="type"
                v-model="formValue.type"
                placeholder="请输入类型编码"
                :aria-invalid="!!errors.type"
                @blur="validateField('type')"
              />
              <FieldError v-if="errors.type">{{ errors.type }}</FieldError>
            </Field>

            <!-- 排序和状态 -->
            <div class="grid grid-cols-2 gap-4">
              <Field>
                <FieldLabel for="sort">排序</FieldLabel>
                <NumberField v-model="formValue.sort" :min="0" :step="1">
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput id="sort" placeholder="排序值" />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </Field>
              <Field>
                <FieldLabel>状态</FieldLabel>
                <ToggleGroup v-model="formValue.status" type="single" class="flex gap-1 h-9">
                  <ToggleGroupItem
                    :value="1"
                    class="flex-1 data-[state=on]:bg-primary data-[state=on]:text-primary-foreground"
                  >
                    <Check class="h-3.5 w-3.5 mr-1.5" v-if="formValue.status === 1" />
                    正常
                  </ToggleGroupItem>
                  <ToggleGroupItem
                    :value="2"
                    class="flex-1 data-[state=on]:bg-destructive data-[state=on]:text-destructive-foreground"
                  >
                    <X class="h-3.5 w-3.5 mr-1.5" v-if="formValue.status === 2" />
                    禁用
                  </ToggleGroupItem>
                </ToggleGroup>
              </Field>
            </div>
          </FieldGroup>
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
import { createDictType, updateDictType } from '@/api/core/v1/dict';
import { DictType, newDictType } from './model';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Field, FieldGroup, FieldLabel, FieldError } from '@/components/ui/field';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@/components/ui/number-field';
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group';
import { Check, X } from 'lucide-vue-next';
import TreeSelect from '@/components/tree-select/index.vue';

interface Props {
  optionTreeData?: any[];
}

const props = withDefaults(defineProps<Props>(), {
  optionTreeData: () => [],
});

const emit = defineEmits(['loadData']);

const showModal = ref(false);
const formValue = ref<DictType>(newDictType(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; type?: string }>({});

// 树形选项数据
const treeOptionData = computed(() => {
  return [{ id: 0, name: '顶级字典', children: props.optionTreeData || [] }];
});

// 桥接 pid (number, 0=顶级) 与 TreeSelect 的 modelValue
// TreeSelect 用 null 表示「未选中」，但业务上 pid=0 = 选中了「顶级字典」
// 因此这里始终把 pid 直接传给 TreeSelect（0 对应顶级字典节点 id=0）
// 清除时 TreeSelect 会 emit null，此时重置 pid 为 0（即回到顶级）
const pidValue = computed({
  get() {
    return formValue.value.pid ?? 0;
  },
  set(val: number | string | null) {
    formValue.value.pid = val == null ? 0 : val;
  },
});

const isFormValid = computed(
  () => !!formValue.value.name?.trim() && !!formValue.value.type?.trim()
);

function validateField(field: 'name' | 'type'): void {
  if (field === 'name') {
    if (!formValue.value.name?.trim()) {
      errors.value.name = '请输入类型名称';
    } else {
      delete errors.value.name;
    }
  } else if (field === 'type') {
    if (!formValue.value.type?.trim()) {
      errors.value.type = '请输入类型编码';
    } else {
      delete errors.value.type;
    }
  }
}

function validateForm(): boolean {
  errors.value = {};
  let isValid = true;
  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入类型名称';
    isValid = false;
  }
  if (!formValue.value.type?.trim()) {
    errors.value.type = '请输入类型编码';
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
      const { id: _, key: __, label: ___, children: ____, ...updateData } = formValue.value;
      await updateDictType(formValue.value.id, updateData);
    } else {
      // 创建
      const { id: _, key: __, label: ___, children: ____, ...createData } = formValue.value;
      await createDictType(createData);
    }
    toast.success('操作成功');
    closeForm();
    emit('loadData');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  showModal.value = false;
  errors.value = {};
}

function openModal(state: DictType | null, parent?: DictType) {
  showModal.value = true;
  errors.value = {};
  formValue.value = newDictType(state);
  // 如果提供了父级，设置 pid 为父级的 id
  if (parent) {
    formValue.value.pid = parent.id;
  }
}

defineExpose({ openModal });
</script>
