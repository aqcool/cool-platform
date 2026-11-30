<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-120">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑角色' : '添加角色' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[70vh] overflow-y-auto">
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <form v-else ref="formRef" class="space-y-4">
          <div class="grid grid-cols-1 gap-4">
            <!-- 上级角色 -->
            <div class="space-y-2">
              <Label for="pid">上级角色</Label>
              <TreeSelect
                id="pid"
                v-model="formValue.pid"
                :options="editRoleOption"
                key-field="id"
                label-field="name"
                children-field="children"
                clearable
                default-expand-all
                placeholder="请选择上级角色（默认为顶级角色）"
                class="w-full"
              />
            </div>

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

            <!-- 访问策略 -->
            <Separator />
            <div class="space-y-2">
              <Label class="text-base font-semibold">访问策略</Label>
              <div class="text-sm text-muted-foreground mb-2">
                设置角色生效的时间范围、IP 白名单/黑名单、地域白名单/黑名单
              </div>
              <AccessPolicyEditor v-model="formValue.accessPolicy" />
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
import { createRole, updateRole, listRoles } from '@/api/core/v1/role';
import { newState, State } from '@/views/core/role/model';
import AccessPolicyEditor from '@/views/core/role/components/AccessPolicyEditor.vue';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldInput,
  NumberFieldDecrement,
  NumberFieldIncrement,
} from '@/components/ui/number-field';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group';
import { Spinner } from '@/components/ui/spinner';
import { Separator } from '@/components/ui/separator';
import { TreeSelect } from '@/components/tree-select';

const emit = defineEmits(['reloadTable']);

const loading = ref(false);
const showModal = ref(false);
const formValue = ref<State>(newState(null));
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ name?: string; key?: string }>({});
const rawRoleOption = ref<{ id: string | number; name: string; children?: any[] }[]>([]);

const editRoleOption = computed(() => rawRoleOption.value);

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
    if (Number(formValue.value.id) > 0) {
      // 编辑
      await updateRole(formValue.value.id, {
        ...formValue.value,
        id: String(formValue.value.id),
        pid: String(formValue.value.pid),
        custom_dept: formValue.value.custom_dept
          ? { dept_ids: formValue.value.custom_dept.dept_ids.map(String) }
          : undefined,
      });
    } else {
      // 新增
      await createRole({
        ...formValue.value,
        id: String(formValue.value.id),
        pid: String(formValue.value.pid),
        custom_dept: formValue.value.custom_dept
          ? { dept_ids: formValue.value.custom_dept.dept_ids.map(String) }
          : undefined,
      });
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
  loading.value = false;
  errors.value = {};
}

// 加载角色列表
function loadDataList() {
  loading.value = true;
  listRoles({ page: 1, page_size: 1000 })
    .then((res) => {
      const list = (res?.items || []).map((item) =>
        Object.assign({}, item, {
          createdAt: item.created_at,
          updatedAt: item.updated_at,
        })
      );
      rawRoleOption.value = convertListToTree(list);
    })
    .finally(() => {
      loading.value = false;
    });
}

// 列表转树形结构
function convertListToTree(list: any[]): any[] {
  const map: Record<string, number> = {};
  const roots: any[] = [];
  const nodes: any[] = [];

  list.forEach((item, index) => {
    const node = Object.assign({}, item, { children: [] });
    nodes.push(node);
    map[String(item.id)] = index;
  });

  list.forEach((item, index) => {
    const node = nodes[index];
    const pid = item.pid || 0;
    if (Number(pid) === 0) {
      roots.push(node);
    } else if (map[String(pid)] !== undefined) {
      nodes[map[String(pid)]].children.push(node);
    }
  });

  return roots;
}

// 打开模态框
function openModal(record: Recordable) {
  showModal.value = true;
  errors.value = {};
  loadDataList();
  formValue.value = newState(record);
}

defineExpose({
  openModal,
});
</script>
