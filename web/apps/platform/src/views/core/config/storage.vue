<template>
  <div class="max-w-4xl space-y-5">
    <div v-if="loading" class="space-y-5">
      <div
        v-for="idx in 2"
        :key="idx"
        class="rounded-xl border border-[var(--hairline)] bg-surface p-6 space-y-4"
      >
        <Skeleton class="h-4 w-28" />
        <div class="grid gap-4 sm:grid-cols-2">
          <Skeleton class="h-10 w-full" />
          <Skeleton class="h-10 w-full" />
        </div>
      </div>
    </div>

    <template v-else>
      <form class="space-y-5" @submit.prevent="triggerAutoSave">
        <!-- S3 对象存储 -->
        <section class="rounded-xl border border-[var(--hairline)] bg-surface">
          <div class="border-b border-[var(--hairline)] px-6 py-4">
            <h2 class="text-sm font-semibold text-foreground">S3 对象存储</h2>
            <p class="mt-0.5 text-xs text-muted-foreground">
              用于持久化保存租户头像、站点 Logo 与登录页品牌图片；未配置 S3 时自动回退本地存储
            </p>
          </div>

          <div class="grid grid-cols-1 gap-5 p-6 sm:grid-cols-2">
            <FormField name="endpoint">
              <div class="space-y-2">
                <FormLabel>Endpoint</FormLabel>
                <Input
                  v-model="formValue.endpoint"
                  placeholder="https://s3.amazonaws.com"
                  @blur="triggerAutoSave"
                />
              </div>
            </FormField>

            <FormField name="region">
              <div class="space-y-2">
                <FormLabel>Region</FormLabel>
                <Input v-model="formValue.region" placeholder="us-east-1" @blur="triggerAutoSave" />
              </div>
            </FormField>

            <FormField name="bucket">
              <div class="space-y-2">
                <FormLabel>存储桶名称</FormLabel>
                <Input
                  v-model="formValue.bucket"
                  placeholder="请输入 Bucket 名称"
                  @blur="triggerAutoSave"
                />
              </div>
            </FormField>

            <FormField name="access_key">
              <div class="space-y-2">
                <FormLabel>AccessKey ID</FormLabel>
                <Input
                  v-model="formValue.access_key"
                  type="password"
                  placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                  @blur="triggerAutoSave"
                />
              </div>
            </FormField>

            <FormField name="secret_key">
              <div class="space-y-2">
                <FormLabel>AccessKey Secret</FormLabel>
                <Input
                  v-model="formValue.secret_key"
                  type="password"
                  placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                  @blur="triggerAutoSave"
                />
              </div>
            </FormField>

            <FormField name="use_ssl">
              <div class="flex items-center justify-between gap-4 rounded-lg border border-[var(--hairline)] px-4 py-3 sm:col-span-2">
                <span class="text-sm font-medium text-foreground">使用 HTTPS（SSL）连接</span>
                <Switch
                  :model-value="formValue.use_ssl === 1"
                  @update:model-value="
                    (checked) => {
                      formValue.use_ssl = checked ? 1 : 2;
                      void triggerAutoSave();
                    }
                  "
                />
              </div>
            </FormField>
          </div>
        </section>
      </form>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';

import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { StorageConfigSchema } from '@cool/api/polaris/v1/configuration-schema';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';
import { FormField, FormLabel } from '@cool/ui/components/ui/form';
import { CONFIG_GROUP_STORAGE } from '@cool/api/constants/configuration';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const group = ref(CONFIG_GROUP_STORAGE);
const loading = ref(false);
const saving = ref(false);
const pendingAutoSave = ref(false);
const initialSnapshot = ref('');

const formValue = ref({
  access_key: '',
  secret_key: '',
  endpoint: '',
  use_ssl: 2,
  bucket: '',
  region: '',
});

function snapshotValues() {
  return JSON.stringify(formValue.value);
}

async function triggerAutoSave() {
  if (loading.value || !initialSnapshot.value) return;
  const currentSnapshot = snapshotValues();
  if (currentSnapshot === initialSnapshot.value) return;

  const parsed = StorageConfigSchema.safeParse(formValue.value);
  if (!parsed.success) {
    toast.error('请检查存储配置参数格式');
    return;
  }

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    await saveGroupConfig(group.value, parsed.data);
    initialSnapshot.value = currentSnapshot;
    emit('save-state', 'saved');
  } catch {
    emit('save-state', 'idle');
    toast.error('保存失败');
  } finally {
    saving.value = false;
    if (pendingAutoSave.value) {
      pendingAutoSave.value = false;
      if (snapshotValues() !== initialSnapshot.value) {
        void triggerAutoSave();
      }
    }
  }
}

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    if (config.access_key !== undefined) formValue.value.access_key = config.access_key;
    if (config.secret_key !== undefined) formValue.value.secret_key = config.secret_key;
    if (config.endpoint !== undefined) formValue.value.endpoint = config.endpoint;
    if (config.use_ssl !== undefined) formValue.value.use_ssl = config.use_ssl;
    if (config.bucket !== undefined) formValue.value.bucket = config.bucket;
    if (config.region !== undefined) formValue.value.region = config.region;
    initialSnapshot.value = snapshotValues();
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await load();
});
</script>
