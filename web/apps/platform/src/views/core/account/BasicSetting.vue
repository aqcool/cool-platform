<script lang="ts" setup>
import { ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { User } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { updateProfile } from '@cool/api/polaris/v1/account';
import type { Account } from '@cool/api/types/polaris/v1/account';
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

const { t } = useI18n();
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
    toast.error(error?.message || t('common.updateFailed'));
    return false;
  } finally {
    saving.value = false;
  }
}

async function handleSaveName() {
  const trimmed = nameInput.value.trim();
  if (!trimmed) {
    toast.error(t('accountCenter.basic.nameRequired'));
    return;
  }
  if (trimmed.length > 50) {
    toast.error(t('accountCenter.basic.nameMaxLen'));
    return;
  }
  const ok = await saveProfilePatch({ real_name: trimmed }, t('accountCenter.basic.nameUpdated'));
  if (ok) nameDialogOpen.value = false;
}

async function handleAvatarUpdate(newAvatar: string) {
  if (!newAvatar) return;
  await saveProfilePatch({ avatar: newAvatar }, t('accountCenter.basic.avatarUpdated'));
}

async function handleSaveRemark() {
  const trimmed = remarkInput.value.trim();
  if (trimmed.length > 200) {
    toast.error(t('accountCenter.basic.bioMaxLen'));
    return;
  }
  const ok = await saveProfilePatch({ remark: trimmed }, t('accountCenter.basic.bioUpdated'));
  if (ok) remarkDialogOpen.value = false;
}
</script>

<template>
  <div class="space-y-6">
    <div>
      <h1 class="text-xl font-semibold tracking-tight text-foreground">{{ t('accountCenter.basic.title') }}</h1>
      <p class="mt-1 text-sm text-muted-foreground">{{ t('accountCenter.basic.subtitle') }}</p>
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
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">{{ t('accountCenter.basic.name') }}</div>
          <div
            class="min-w-0 flex-1 truncate text-sm"
            :class="profile?.real_name ? 'text-foreground' : 'text-muted-foreground'"
          >
            {{ profile?.real_name || t('common.notSet') }}
          </div>
        </div>
        <button
          type="button"
          class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
          @click="openNameDialog"
        >
          {{ profile?.real_name ? t('common.change') : t('common.add') }}
        </button>
      </div>

      <!-- 头像 -->
      <div class="flex items-center justify-between gap-4 px-5 py-4">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">{{ t('accountCenter.basic.avatar') }}</div>
          <div class="flex items-center">
            <Avatar class="h-9 w-9 rounded-xl">
              <AvatarImage
                v-if="avatarPreviewUrl"
                :src="avatarPreviewUrl"
                :alt="t('accountCenter.basic.avatarAlt')"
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
              {{ uploading ? t('common.uploading') : t('common.upload') }}
            </button>
          </template>
        </ImageUploader>
      </div>

      <!-- 个人简介 -->
      <div class="flex items-center justify-between gap-4 px-5 py-4">
        <div class="flex min-w-0 flex-1 items-center gap-4">
          <div class="w-28 shrink-0 text-sm font-medium text-foreground">{{ t('accountCenter.basic.bio') }}</div>
          <div
            class="min-w-0 flex-1 truncate text-sm"
            :class="profile?.remark ? 'text-foreground' : 'text-muted-foreground'"
          >
            {{ profile?.remark || t('common.notSet') }}
          </div>
        </div>
        <button
          type="button"
          class="shrink-0 text-sm font-medium text-pill-active-icon transition-opacity hover:opacity-80"
          @click="openRemarkDialog"
        >
          {{ profile?.remark ? t('common.change') : t('common.add') }}
        </button>
      </div>
    </div>

    <!-- 修改姓名弹窗 -->
    <Dialog v-model:open="nameDialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {{ profile?.real_name ? t('accountCenter.basic.editNameTitle') : t('accountCenter.basic.addNameTitle') }}
          </DialogTitle>
          <DialogDescription>{{ t('accountCenter.basic.nameDialogDesc') }}</DialogDescription>
        </DialogHeader>
        <form class="space-y-4 pt-2" @submit.prevent="handleSaveName">
          <div class="space-y-1.5">
            <Label for="account-real-name">{{ t('accountCenter.basic.name') }}</Label>
            <Input
              id="account-real-name"
              v-model="nameInput"
              maxlength="50"
              :placeholder="t('accountCenter.basic.namePlaceholder')"
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="nameDialogOpen = false">{{ t('common.cancel') }}</Button>
            <Button type="submit" :disabled="saving || !nameInput.trim()">
              {{ saving ? t('common.saving') : t('common.save') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 修改简介弹窗 -->
    <Dialog v-model:open="remarkDialogOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>
            {{ profile?.remark ? t('accountCenter.basic.editBioTitle') : t('accountCenter.basic.addBioTitle') }}
          </DialogTitle>
          <DialogDescription>{{ t('accountCenter.basic.bioDialogDesc') }}</DialogDescription>
        </DialogHeader>
        <form class="space-y-4 pt-2" @submit.prevent="handleSaveRemark">
          <div class="space-y-1.5">
            <Label for="account-remark">{{ t('accountCenter.basic.bio') }}</Label>
            <Textarea
              id="account-remark"
              v-model="remarkInput"
              maxlength="200"
              rows="4"
              :placeholder="t('accountCenter.basic.bioPlaceholder')"
              class="resize-none"
            />
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" @click="remarkDialogOpen = false">{{ t('common.cancel') }}</Button>
            <Button type="submit" :disabled="saving">
              {{ saving ? t('common.saving') : t('common.save') }}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>
