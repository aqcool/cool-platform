<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑部门' : '添加部门' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[65vh] overflow-y-auto">
        <form ref="formRef" class="space-y-4">
          <!-- 上级部门 -->
          <div class="space-y-2">
            <Label for="pid">上级部门</Label>
            <TreeSelect
              v-model="formValue.pid"
              :options="treeOptionData"
              key-field="id"
              label-field="name"
              children-field="children"
              placeholder="请选择上级部门"
              clearable
              default-expand-all
            />
          </div>

          <!-- 部门名称 -->
          <div class="space-y-2">
            <Label for="name">
              部门名称
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="name"
              v-model="formValue.name"
              placeholder="请输入部门名称"
              :class="{ 'border-destructive': errors.name }"
            />
            <p v-if="errors.name" class="text-xs text-destructive">{{ errors.name }}</p>
          </div>

          <!-- 部门编码 -->
          <div class="space-y-2">
            <Label for="code">
              部门编码
              <span class="text-destructive">*</span>
            </Label>
            <Input
              id="code"
              v-model="formValue.code"
              placeholder="请输入部门编码"
              :class="{ 'border-destructive': errors.code }"
            />
            <p v-if="errors.code" class="text-xs text-destructive">{{ errors.code }}</p>
          </div>

          <!-- 负责人和联系电话 -->
          <div class="grid grid-cols-2 gap-4">
            <div class="space-y-2">
              <Label for="leader">负责人</Label>
              <Input id="leader" v-model="formValue.leader" placeholder="请输入负责人" />
            </div>
            <div class="space-y-2">
              <Label for="phone">联系电话</Label>
              <Input id="phone" v-model="formValue.phone" placeholder="请输入联系电话" />
            </div>
          </div>

          <!-- 邮箱 -->
          <div class="space-y-2">
            <Label for="email">邮箱</Label>
            <Input id="email" v-model="formValue.email" type="email" placeholder="请输入邮箱" />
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
import { createDept, updateDept, getDept, getDeptTree } from '@/api/core/v1/dept';
import { State, newState, treeOption, loadTreeOption } from './model';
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
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import TreeSelect from '@/components/tree-select/index.vue';

const emit = defineEmits(['reloadTable']);

const showModal = ref(false);
const loading = ref(false);
const formValue = ref<State>(newState(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; code?: string }>({});

// 树形选项数据
const treeOptionData = computed(() => {
  // 添加顶级选项
  return [{ id: 0, name: '顶级部门', children: treeOption.value || [] }];
});

const isFormValid = computed(
  () => !!formValue.value.name?.trim() && !!formValue.value.code?.trim()
);

function validateForm(): boolean {
  errors.value = {};
  let isValid = true;
  if (!formValue.value.name?.trim()) {
    errors.value.name = '请输入部门名称';
    isValid = false;
  }
  if (!formValue.value.code?.trim()) {
    errors.value.code = '请输入部门编码';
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
      await updateDept(formValue.value.id, {
        ...formValue.value,
        id: String(formValue.value.id),
        pid: String(formValue.value.pid),
      });
    } else {
      // 新增
      await createDept({
        ...formValue.value,
        id: String(formValue.value.id),
        pid: String(formValue.value.pid),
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
  errors.value = {};
}

function openModal(state: State | null) {
  showModal.value = true;
  errors.value = {};
  loadTreeOption();

  if (!state || Number(state.id) < 1) {
    // 新增 - 计算最大排序值
    formValue.value = newState(state);
    loading.value = true;
    getDeptTree()
      .then((res) => {
        // 从树形数据中计算最大排序值
        const maxSort = findMaxSort(res);
        formValue.value.sort = maxSort + 1;
      })
      .finally(() => {
        loading.value = false;
      });
    return;
  }

  // 编辑
  loading.value = true;
  getDept(state.id)
    .then((res) => {
      formValue.value = {
        ...res,
        createdAt: res.created_at ?? '',
        updatedAt: res.updated_at ?? '',
      };
    })
    .finally(() => {
      loading.value = false;
    });
}

// 从部门树中查找最大排序值
function findMaxSort(tree: any): number {
  let max = 0;
  function traverse(nodes: any[]) {
    for (const node of nodes) {
      const dept = node.dept || node;
      if (dept.sort > max) {
        max = dept.sort;
      }
      if (node.children?.length) {
        traverse(node.children);
      }
    }
  }
  traverse([tree]);
  return max;
}

defineExpose({ openModal });
</script>
