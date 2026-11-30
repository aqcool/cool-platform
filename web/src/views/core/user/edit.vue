<template>
  <Dialog :open="showModal" @update:open="(val) => !val && closeForm()">
    <DialogContent class="sm:max-w-150 max-h-[85vh]">
      <DialogHeader>
        <DialogTitle>
          {{ Number(formValue.id) > 0 ? '编辑用户' : '添加用户' }}
        </DialogTitle>
      </DialogHeader>

      <div class="py-4 px-1 max-h-[60vh] overflow-y-auto">
        <div v-if="loading" class="flex items-center justify-center py-8">
          <Spinner />
          <span class="ml-2 text-muted-foreground">请稍候...</span>
        </div>

        <form v-else ref="formRef" class="space-y-4">
          <div class="grid grid-cols-2 gap-4">
            <!-- 用户名 -->
            <div class="space-y-2">
              <Label for="username">
                用户名
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="username"
                v-model="formValue.username"
                placeholder="请输入登录用户名"
                :class="{ 'border-destructive': errors.username }"
                :disabled="Number(formValue.id) > 0"
              />
              <p v-if="errors.username" class="text-sm text-destructive">{{ errors.username }}</p>
            </div>

            <!-- 密码 -->
            <div class="space-y-2">
              <Label for="password">
                密码
                <span v-if="Number(formValue.id) === 0" class="text-destructive">*</span>
              </Label>
              <Input
                id="password"
                v-model="formValue.password"
                type="password"
                :placeholder="Number(formValue.id) > 0 ? '不填则不修改' : '请输入密码'"
                :class="{ 'border-destructive': errors.password }"
              />
              <p v-if="errors.password" class="text-sm text-destructive">{{ errors.password }}</p>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <!-- 所属部门 -->
            <div class="space-y-2">
              <Label for="dept_id">所属部门</Label>
              <TreeSelect
                id="dept_id"
                v-model="formValue.dept_id"
                :options="deptTreeOptions"
                key-field="id"
                label-field="name"
                children-field="children"
                clearable
                placeholder="请选择所属部门"
                class="w-full"
              />
            </div>

            <!-- 绑定角色 -->
            <div class="space-y-2">
              <Label for="role_ids">绑定角色</Label>
              <TreeSelect
                id="role_ids"
                v-model="formValue.role_ids"
                :options="roleTreeOptions"
                key-field="id"
                label-field="name"
                children-field="children"
                multiple
                clearable
                placeholder="请选择绑定角色"
                class="w-full"
              />
            </div>
          </div>

          <div class="border-t pt-4 mt-4">
            <p class="text-sm text-muted-foreground mb-4">填写更多信息（可选）</p>

            <div class="grid grid-cols-2 gap-4">
              <!-- 姓名 -->
              <div class="space-y-2">
                <Label for="real_name">姓名</Label>
                <Input id="real_name" v-model="formValue.real_name" placeholder="请输入姓名" />
              </div>

              <!-- 绑定岗位 -->
              <div class="space-y-2">
                <Label for="post_ids">绑定岗位</Label>
                <div
                  id="post_ids"
                  class="grid min-h-10 grid-cols-1 gap-2 rounded-md border border-input p-2 sm:grid-cols-2"
                >
                  <Label
                    v-for="item in postOptions"
                    :key="item.value"
                    :for="`post-${item.value}`"
                    class="flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
                  >
                    <Checkbox
                      :id="`post-${item.value}`"
                      :checked="isPostSelected(item.value)"
                      @update:checked="setPost(item.value, Boolean($event))"
                    />
                    <span class="truncate">{{ item.label }}</span>
                  </Label>
                  <span v-if="postOptions.length === 0" class="px-2 py-1.5 text-sm text-muted-foreground">
                    暂无岗位
                  </span>
                </div>
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 mt-4">
              <!-- 手机号 -->
              <div class="space-y-2">
                <Label for="mobile">手机号</Label>
                <Input id="mobile" v-model="formValue.mobile" placeholder="请输入手机号" />
              </div>

              <!-- 邮箱 -->
              <div class="space-y-2">
                <Label for="email">邮箱</Label>
                <Input id="email" v-model="formValue.email" placeholder="请输入邮箱" />
              </div>
            </div>

            <div class="grid grid-cols-2 gap-4 mt-4">
              <!-- 性别 -->
              <div class="space-y-2">
                <Label>性别</Label>
                <Select v-model="formValue.sex">
                  <SelectTrigger>
                    <SelectValue placeholder="请选择性别" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem
                      v-for="item in sexOptions"
                      :key="item.value"
                      :value="item.value"
                    >
                      {{ item.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>

              <!-- 状态 -->
              <div class="space-y-2">
                <Label>状态</Label>
                <Select v-model="formValue.status" :disabled="formValue.is_super">
                  <SelectTrigger>
                    <SelectValue placeholder="请选择状态" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem
                      v-for="item in statusOptions"
                      :key="item.value"
                      :value="item.value"
                    >
                      {{ item.label }}
                    </SelectItem>
                  </SelectContent>
                </Select>
              </div>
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
import { createAccount, getAccount, updateAccount } from '@/api/core/v1/account';
import { newState, defaultState, deptTreeOptions, loadOptions, roleTreeOptions, postOptions, sexOptions, statusOptions } from './model';
import type { ApiIdInput } from '@/types/api';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Spinner } from '@/components/ui/spinner';
import { TreeSelect } from '@/components/tree-select';

const emit = defineEmits(['reloadTable']);
const loading = ref(false);
const showModal = ref(false);
const formValue = ref<any>({ ...defaultState });
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ username?: string; password?: string }>({});

const isFormValid = computed(() => {
  if (!formValue.value.username?.trim()) return false;
  if (Number(formValue.value.id) === 0 && !formValue.value.password?.trim()) return false;
  return true;
});

function normalizeId(value: unknown): ApiIdInput | undefined {
  if (value === null || value === undefined || value === '') return undefined;
  return value as ApiIdInput;
}

function normalizeIds(value: unknown): ApiIdInput[] {
  if (!Array.isArray(value)) return [];
  return value
    .map(normalizeId)
    .filter((id): id is ApiIdInput => id !== undefined);
}

function setPost(value: ApiIdInput, enabled: boolean) {
  const current = normalizeIds(formValue.value.post_ids);
  formValue.value.post_ids = enabled
    ? [...new Set([...current, value])]
    : current.filter((item) => String(item) !== String(value));
}

function isPostSelected(value: ApiIdInput) {
  return normalizeIds(formValue.value.post_ids).some((item) => String(item) === String(value));
}

// 验证表单
function validateForm(): boolean {
  errors.value = {};
  let isValid = true;

  if (!formValue.value.username?.trim()) {
    errors.value.username = '请输入用户名';
    isValid = false;
  }

  if (Number(formValue.value.id) === 0 && !formValue.value.password?.trim()) {
    errors.value.password = '请输入密码';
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
    const data = formValue.value;
    const { password, ...accountData } = data;
    const payload = {
      ...accountData,
      dept_id: normalizeId(accountData.dept_id) ?? 0,
      role_ids: normalizeIds(accountData.role_ids),
      post_ids: normalizeIds(accountData.post_ids),
    };

    if (Number(data.id) > 0) {
      await updateAccount(data.id, {
        ...payload,
      });
    } else {
      await createAccount({
        ...payload,
        password,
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

// 打开模态框
async function openModal(state: any) {
  showModal.value = true;
  errors.value = {};
  loading.value = true;

  try {
    await loadOptions();

    if (!state || Number(state.id) < 1) {
      formValue.value = newState(null);
      return;
    }

    // 编辑模式
    const account = await getAccount(state.id);
    const nextState = newState({
      ...state,
      ...account,
      role_ids: account.role_ids ?? [],
      post_ids: account.post_ids ?? [],
    });
    formValue.value = nextState;
  } finally {
    loading.value = false;
  }
}

defineExpose({
  openModal,
});
</script>
