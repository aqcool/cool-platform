<template>
  <Dialog :open="open" @update:open="(val) => !val && close()">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>重置用户密码</DialogTitle>
        <DialogDescription v-if="targetAccount">
          为「{{ targetAccount.real_name || targetAccount.username }}」设置新登录密码，操作后会强制下线其现有登录会话。
        </DialogDescription>
      </DialogHeader>

      <div class="space-y-4 py-2">
        <div class="space-y-2">
          <Label for="reset-new-password">新密码</Label>
          <Input
            id="reset-new-password"
            v-model="newPassword"
            type="password"
            autocomplete="new-password"
            placeholder="请输入不少于 8 位的新密码"
          />
        </div>

        <div class="space-y-2">
          <Label for="reset-confirm-password">确认新密码</Label>
          <Input
            id="reset-confirm-password"
            v-model="confirmPassword"
            type="password"
            autocomplete="new-password"
            placeholder="请再次输入新密码"
            @keyup.enter="handleSubmit"
          />
        </div>

        <label class="flex cursor-pointer items-center gap-2 text-sm text-foreground select-none">
          <Checkbox v-model="mustChangePassword" />
          <span>要求成员下次登录时强制修改密码</span>
        </label>
      </div>

      <DialogFooter>
        <Button variant="outline" :disabled="submitting" @click="close">取消</Button>
        <Button :disabled="!canSubmit || submitting" @click="handleSubmit">
          {{ submitting ? '提交中...' : '确认重置' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue';
import { toast } from 'vue-sonner';
import type { ApiIdInput } from '@cool/api/common-types';
import { resetAccountPassword } from '@cool/api/polaris/v1/account';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';

interface TargetUser {
  id: ApiIdInput;
  username?: string;
  real_name?: string;
}

const emit = defineEmits<{ (e: 'done'): void }>();

const open = ref(false);
const submitting = ref(false);
const targetAccount = ref<TargetUser | null>(null);
const newPassword = ref('');
const confirmPassword = ref('');
const mustChangePassword = ref(true);

const canSubmit = computed(
  () => newPassword.value.length >= 8 && confirmPassword.value === newPassword.value
);

function openDialog(account: TargetUser) {
  targetAccount.value = account;
  newPassword.value = '';
  confirmPassword.value = '';
  mustChangePassword.value = true;
  open.value = true;
}

function close() {
  if (submitting.value) return;
  open.value = false;
}

async function handleSubmit() {
  if (!targetAccount.value) return;
  if (newPassword.value.length < 8) {
    toast.error('新密码至少需要 8 位');
    return;
  }
  if (newPassword.value !== confirmPassword.value) {
    toast.error('两次输入的新密码不一致');
    return;
  }
  submitting.value = true;
  try {
    await resetAccountPassword({
      account_id: targetAccount.value.id,
      new_password: newPassword.value,
      must_change_password: mustChangePassword.value,
    });
    toast.success('密码重置成功');
    open.value = false;
    emit('done');
  } catch (error: any) {
    toast.error(error?.message || '重置密码失败');
  } finally {
    submitting.value = false;
  }
}

defineExpose({ openDialog });
</script>
