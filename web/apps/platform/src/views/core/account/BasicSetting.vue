<script lang="ts" setup>
import { ref } from 'vue';
import { User } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { updateProfile } from '@cool/api/core/v1/account';
import type { Account } from '@cool/api/types/core/v1/account';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import { Button } from '@cool/ui/components/ui/button';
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
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Textarea } from '@cool/ui/components/ui/textarea';
import ImageUploader from '@/components/ImageUploader.vue';

const props = defineProps<{
  profile: Account | null;
  avatarPreviewUrl?: string;
  loading?: boolean;
}>();

const emit = defineEmits<{
  (e: 'refresh'): void;
}>();

const saving = ref(false);

const nameDialogOpen = ref(false);
const nameInput = ref('');

const remarkDialogOpen = ref(false);
const remarkInput = ref('');

function openNameDialog() {
  nameInput.value = props.profile?.real_name || '';
  nameDialogOpen.value = true;
}

function openRemarkDialog() {
  remarkInput.value = props.profile?.remark || '';
  remarkDialogOpen.value = true;
}

async function saveProfilePatch(
  patch: { real_name?: string; avatar?: string; remark?: string },
  successMessage: string
) {
  if (!props.profile?.id) return false;
  saving.value = true;
  try {
    await updateProfile(patch);
    toast.success(successMessage);
    emit('refresh');
    return true;
  } catch (error: any) {
    toast.error(error?.message || '更新失败，请重试');
    return false;
  } finally {
    saving.value = false;
  }
}

async function handleSaveName() {
  const trimmed = nameInput.value.trim();
  if (!trimmed) {
    toast.error('请输入姓名');
    return;
  }
  if (trimmed.length > 50) {
    toast.error('姓名最多 50 字');
    return;
  }
  const ok = await saveProfilePatch({ real_name: trimmed }, '姓名已更新');
  if (ok) nameDialogOpen.value = false;
}

async function handleAvatarUpdate(newAvatar: string) {
  if (!newAvatar) return;
  await saveProfilePatch({ avatar: newAvatar }, '头像已更新');
}

async function handleSaveRemark() {
  const trimmed = remarkInput.value.trim();
  if (trimmed.length > 200) {
    toast.error('个人简介最多 200 字');
    return;
  }
  const ok = await saveProfilePatch({ remark: trimmed }, '个人简介已更新');
  if (ok) remarkDialogOpen.value = false;
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-foreground">个人信息</h1>
      <p class="mt-1 text-sm text-muted-foreground">在这里更改你的个人信息。</p>
    </div>

    <div
      v-if="loading && !profile"
      class="rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)] space-y-4"
    >
      <Skeleton class="h-10 w-full rounded-lg" />
      <Skeleton class="h-10 w-full rounded-lg" />
    </div>

    <div
      v-else
      class="divide-y divide-[var(--hairline)] overflow-hidden rounded-2xl bg-surface shadow-[var(--card-shadow)]"
    >
      <!-- 姓名 -->
      <div class="flex items-center justify-between gap-4 px-5 py-4">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">姓名</div>
          <div
            class="min-w-0 flex-1 truncate text-sm"
            :class="profile?.real_name ? 'text-foreground' : 'text-muted-foreground'"
          >
            {{ profile?.real_name || '未设置' }}
          </div>
        </div>
        <button
          type="button"
          class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
          @click="openNameDialog"
        >
          {{ profile?.real_name ? '更改' : '添加' }}
        </button>
      </div>

      <!-- 头像 -->
      <div class="flex items-center justify-between gap-4 px-5 py-4">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">头像</div>
          <div class="flex items-center">
            <Avatar class="h-9 w-9 rounded-xl">
              <AvatarImage
                v-if="avatarPreviewUrl"
                :src="avatarPreviewUrl"
                alt="用户头像"
                class="object-cover"
              />
              <AvatarFallback class="rounded-xl bg-accent-soft text-pill-active-icon">
                <User class="h-4 w-4" />
              </AvatarFallback>
            </Avatar>
          </div>
        </div>
        <ImageUploader
          :model-value="profile?.avatar ?? ''"
          category="avatar"
          :max-size-mb="2"
          @update:model-value="handleAvatarUpdate"
        >
          <template #default="{ uploading }">
            <button
              type="button"
              :disabled="uploading"
              class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80 disabled:opacity-50"
            >
              {{ uploading ? '上传中...' : '上传' }}
            </button>
          </template>
        </ImageUploader>
      </div>

      <!-- 个人简介 -->
      <div class="flex items-center justify-between gap-4 px-5 py-4">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">个人简介</div>
          <div
            class="min-w-0 flex-1 truncate text-sm"
            :class="profile?.remark ? 'text-foreground' : 'text-muted-foreground'"
          >
            {{ profile?.remark || '未设置' }}
          </div>
        </div>
        <button
          type="button"
          class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
          @click="openRemarkDialog"
        >
          {{ profile?.remark ? '更改' : '添加' }}
        </button>
      </div>
    </div>

    <!-- 修改姓名弹窗 -->
    <Dialog v-model:open="nameDialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ profile?.real_name ? '更改姓名' : '添加姓名' }}</DialogTitle>
          <DialogDescription>设置用于平台展示与成员识别的姓名。</DialogDescription>
        </DialogHeader>
        <form class="space-y-4 pt-2" @submit.prevent="handleSaveName">
          <div class="space-y-1.5">
            <Label for="account-real-name">姓名</Label>
            <Input
              id="account-real-name"
              v-model="nameInput"
              maxlength="50"
              placeholder="请输入您的姓名"
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="nameDialogOpen = false">取消</Button>
            <Button type="submit" :disabled="saving || !nameInput.trim()">
              {{ saving ? '保存中...' : '保存' }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 修改简介弹窗 -->
    <Dialog v-model:open="remarkDialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ profile?.remark ? '更改个人简介' : '添加个人简介' }}</DialogTitle>
          <DialogDescription>最多 200 字，展示在您的个人资料中。</DialogDescription>
        </DialogHeader>
        <form class="space-y-4 pt-2" @submit.prevent="handleSaveRemark">
          <div class="space-y-1.5">
            <Label for="account-remark">个人简介</Label>
            <Textarea
              id="account-remark"
              v-model="remarkInput"
              maxlength="200"
              rows="4"
              placeholder="介绍一下自己吧..."
              class="resize-none"
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="remarkDialogOpen = false">取消</Button>
            <Button type="submit" :disabled="saving">
              {{ saving ? '保存中...' : '保存' }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>
