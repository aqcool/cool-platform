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
          <div v-if="Number(formValue.id) === 0" class="space-y-2 rounded-lg border border-[var(--hairline)] bg-muted/30 p-3">
            <Label class="text-xs text-muted-foreground">成员入职方式</Label>
            <div class="grid grid-cols-2 gap-2">
              <button
                type="button"
                class="rounded-md border px-3 py-1.5 text-xs font-medium transition-colors"
                :class="
                  !formValue.send_invite
                    ? 'border-primary bg-primary/10 text-primary'
                    : 'border-[var(--hairline)] bg-background text-muted-foreground hover:text-foreground'
                "
                @click="setInviteMode(false)"
              >
                直接设置初始密码
              </button>
              <button
                type="button"
                class="rounded-md border px-3 py-1.5 text-xs font-medium transition-colors"
                :class="
                  formValue.send_invite
                    ? 'border-primary bg-primary/10 text-primary'
                    : 'border-[var(--hairline)] bg-background text-muted-foreground hover:text-foreground'
                "
                @click="setInviteMode(true)"
              >
                发送邮箱激活链接
              </button>
            </div>
            <p class="text-[11px] text-muted-foreground">
              {{
                formValue.send_invite
                  ? '创建后将向成员邮箱发送 24 小时有效的激活链接，成员自行设置密码后生效。'
                  : '创建时立即生效，可选要求成员首次登录时强制修改密码。'
              }}
            </p>
          </div>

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

            <!-- 邮箱（发送邀请时必填放在第一行） -->
            <div v-if="Number(formValue.id) === 0 && formValue.send_invite" class="space-y-2">
              <Label for="email">
                邮箱
                <span class="text-destructive">*</span>
              </Label>
              <Input
                id="email"
                v-model="formValue.email"
                placeholder="请输入接收激活邮件的邮箱"
                :class="{ 'border-destructive': errors.email }"
              />
              <p v-if="errors.email" class="text-sm text-destructive">{{ errors.email }}</p>
            </div>

            <!-- 密码（直接设密模式或编辑模式） -->
            <div v-else class="space-y-2">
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
              <label
                v-if="Number(formValue.id) === 0"
                class="flex cursor-pointer items-center gap-2 pt-1 text-xs text-muted-foreground select-none"
              >
                <Checkbox v-model="formValue.must_change_password" />
                <span>首次登录强制修改密码</span>
              </label>
            </div>
          </div>

          <div class="grid grid-cols-2 gap-4">
            <!-- 主属组织/用户组 -->
            <div class="space-y-2">
              <Label for="primary_group_id">主属组织 / 用户组</Label>
              <TreeSelect
                id="primary_group_id"
                :model-value="formValue.primary_group_id"
                :options="groupTreeOptions"
                key-field="id"
                label-field="name"
                children-field="children"
                clearable
                placeholder="可选，设为主归属组织"
                class="w-full"
                @update:model-value="setPrimaryGroup"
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

              <!-- 所属用户组 -->
              <div class="space-y-2">
                <Label for="group_ids">所属用户组</Label>
                <div
                  id="group_ids"
                  class="grid min-h-10 grid-cols-1 gap-2 rounded-md border border-input p-2 sm:grid-cols-2"
                >
                  <Label
                    v-for="item in groupOptions"
                    :key="item.value"
                    :for="`group-${item.value}`"
                    class="flex min-w-0 items-center gap-2 rounded-md px-2 py-1.5 text-left text-sm hover:bg-muted"
                  >
                    <Checkbox
                      :id="`group-${item.value}`"
                      :model-value="isGroupSelected(item.value)"
                      @update:model-value="setGroup(item.value, $event === true)"
                    />
                    <span class="truncate">{{ item.label }}</span>
                  </Label>
                  <span v-if="groupOptions.length === 0" class="px-2 py-1.5 text-sm text-muted-foreground">
                    暂无用户组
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
              <div v-if="!(Number(formValue.id) === 0 && formValue.send_invite)" class="space-y-2">
                <Label for="email">邮箱</Label>
                <Input id="email" v-model="formValue.email" placeholder="请输入邮箱" />
              </div>
            </div>

            <div v-if="!(Number(formValue.id) === 0 && formValue.send_invite)" class="grid grid-cols-2 gap-4 mt-4">
              <!-- 状态 -->
              <div class="space-y-2">
                <Label>状态</Label>
                <Select v-model="formValue.status" :disabled="formValue.is_super || formValue.status === 3">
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
import { createAccount, getAccount, updateAccount } from '@cool/api/polaris/v1/account';
import { newState, defaultState, groupTreeOptions, loadOptions, roleTreeOptions, groupOptions, statusOptions } from './model';
import type { ApiIdInput } from '@cool/api/common-types';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import { Input } from '@cool/ui/components/ui/input';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { TreeSelect } from '@cool/ui/components/tree-select';

const emit = defineEmits(['reloadTable']);
const loading = ref(false);
const showModal = ref(false);
const formValue = ref<any>({ ...defaultState });
const formRef = ref<HTMLFormElement>();
const formBtnLoading = ref(false);
const errors = ref<{ username?: string; password?: string; email?: string }>({});

const isFormValid = computed(() => {
  if (!formValue.value.username?.trim()) return false;
  if (Number(formValue.value.id) === 0) {
    if (formValue.value.send_invite) {
      return /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formValue.value.email?.trim() || '');
    }
    return Boolean(formValue.value.password?.trim());
  }
  return true;
});

function setInviteMode(invite: boolean) {
  formValue.value.send_invite = invite;
  errors.value.password = undefined;
  errors.value.email = undefined;
  if (invite) {
    formValue.value.password = '';
    formValue.value.must_change_password = false;
  }
}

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

function setPrimaryGroup(value: unknown) {
  const next = normalizeId(value) ?? null;
  formValue.value.primary_group_id = next && String(next) !== '0' ? String(next) : null;
  if (formValue.value.primary_group_id) {
    setGroup(formValue.value.primary_group_id, true);
  }
}

function setGroup(value: ApiIdInput, enabled: boolean) {
  const current = normalizeIds(formValue.value.group_ids);
  formValue.value.group_ids = enabled
    ? [...new Set([...current, value])]
    : current.filter((item) => String(item) !== String(value));
  if (!enabled && formValue.value.primary_group_id && String(formValue.value.primary_group_id) === String(value)) {
    formValue.value.primary_group_id = null;
  }
}

function isGroupSelected(value: ApiIdInput) {
  return normalizeIds(formValue.value.group_ids).some((item) => String(item) === String(value));
}

// 验证表单
function validateForm(): boolean {
  errors.value = {};
  let isValid = true;

  if (!formValue.value.username?.trim()) {
    errors.value.username = '请输入用户名';
    isValid = false;
  }

  if (Number(formValue.value.id) === 0) {
    if (formValue.value.send_invite) {
      if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(formValue.value.email?.trim() || '')) {
        errors.value.email = '请输入有效的邮箱地址';
        isValid = false;
      }
    } else if (!formValue.value.password?.trim()) {
      errors.value.password = '请输入密码';
      isValid = false;
    }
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
      primary_group_id: normalizeId(accountData.primary_group_id) ?? '0',
      role_ids: normalizeIds(accountData.role_ids),
      group_ids: normalizeIds(accountData.group_ids),
    };

    if (Number(data.id) > 0) {
      await updateAccount(data.id, {
        ...payload,
      });
    } else {
      await createAccount({
        ...payload,
        password: data.send_invite ? undefined : password,
        send_invite: Boolean(data.send_invite),
        must_change_password: !data.send_invite && Boolean(data.must_change_password),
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
      primary_group_id:
        account.primary_group_id && String(account.primary_group_id) !== '0'
          ? String(account.primary_group_id)
          : null,
      role_ids: account.role_ids ?? [],
      group_ids: account.group_ids ?? [],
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
