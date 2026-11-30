<template>
  <div class="space-y-6">
    <div v-if="loading" class="flex flex-col gap-6">
      <Skeleton class="h-6 w-36" />
      <Skeleton class="mt-2 h-4 w-72" />
      <Skeleton class="h-20 w-full" />
      <Skeleton class="h-20 w-full" />
      <Skeleton class="h-48 w-full" />
    </div>

    <template v-else>
      <form ref="formEl" class="space-y-8" @submit.prevent="formSubmit">
            <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
              <FormField name="max_size">
                <div class="space-y-2">
                  <FormLabel>文件大小限制</FormLabel>
                  <FormDescription>上传文件允许的最大体积，单位 MB。</FormDescription>
                  <NumberField v-model="formValue.max_size" :min="1" :max="2048" class="w-full">
                    <NumberFieldContent>
                      <NumberFieldDecrement />
                      <NumberFieldInput />
                      <NumberFieldIncrement />
                    </NumberFieldContent>
                  </NumberField>
                </div>
              </FormField>

              <FormField name="file_type">
                <div class="space-y-2">
                  <FormLabel>文件类型限制</FormLabel>
                  <FormDescription>使用逗号分隔扩展名，例如 `pdf,docx,png`。</FormDescription>
                  <Input v-model="formValue.file_type" placeholder="请输入允许上传的文件类型" />
                </div>
              </FormField>
            </div>

            <h3 class="text-base font-medium">S3 存储配置</h3>
            <p class="text-sm text-muted-foreground">配置 S3 兼容的对象存储服务参数。</p>
            <Separator class="my-4" />

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
              <FormField name="access_key">
                <div class="space-y-2">
                  <FormLabel>AccessKey ID</FormLabel>
                  <Input v-model="formValue.access_key" type="password" />
                </div>
              </FormField>

              <FormField name="secret_key">
                <div class="space-y-2">
                  <FormLabel>AccessKey Secret</FormLabel>
                  <Input v-model="formValue.secret_key" type="password" />
                </div>
              </FormField>

              <FormField name="endpoint">
                <div class="space-y-2">
                  <FormLabel>Endpoint</FormLabel>
                  <Input v-model="formValue.endpoint" placeholder="请输入 Endpoint" />
                </div>
              </FormField>

              <FormField name="use_ssl">
                <div class="space-y-2">
                  <FormLabel>SSL</FormLabel>
                  <div class="flex items-center gap-3">
                    <Switch
                      :checked="formValue.use_ssl === 1"
                      @update:checked="formValue.use_ssl = $event ? 1 : 2"
                    />
                    <span class="text-sm text-muted-foreground">
                      {{ formValue.use_ssl === 1 ? '已启用 SSL' : '已禁用 SSL' }}
                    </span>
                  </div>
                </div>
              </FormField>

              <FormField name="path">
                <div class="space-y-2">
                  <FormLabel>存储路径</FormLabel>
                  <Input v-model="formValue.path" placeholder="请输入对象存储路径" />
                </div>
              </FormField>

              <FormField name="bucket">
                <div class="space-y-2">
                  <FormLabel>存储桶名称</FormLabel>
                  <Input v-model="formValue.bucket" placeholder="请输入 Bucket 名称" />
                </div>
              </FormField>

              <FormField name="domain">
                <div class="space-y-2 col-span-1 lg:col-span-2">
                  <FormLabel>访问域名</FormLabel>
                  <Input v-model="formValue.domain" placeholder="请输入文件访问域名" />
                </div>
              </FormField>

              <FormField name="region">
                <div class="space-y-2">
                  <FormLabel>区域</FormLabel>
                  <FormDescription>对象存储区域，如 us-east-1。</FormDescription>
                  <Input v-model="formValue.region" placeholder="us-east-1" />
                </div>
              </FormField>

              <FormField name="is_custom">
                <div class="space-y-2">
                  <FormLabel>自定义配置</FormLabel>
                  <div class="flex items-center gap-3">
                    <Switch v-model:checked="formValue.is_custom" />
                    <span class="text-sm text-muted-foreground">
                      {{ formValue.is_custom ? '使用自定义配置' : '使用全局默认' }}
                    </span>
                  </div>
                </div>
              </FormField>

              <FormField name="upload_expire">
                <div class="space-y-2">
                  <FormLabel>上传过期时间（秒）</FormLabel>
                  <FormDescription>上传预签名 URL 过期时间。</FormDescription>
                  <NumberField v-model="formValue.upload_expire" :min="60" :max="86400" class="w-full">
                    <NumberFieldContent>
                      <NumberFieldDecrement />
                      <NumberFieldInput />
                      <NumberFieldIncrement />
                    </NumberFieldContent>
                  </NumberField>
                </div>
              </FormField>

              <FormField name="download_expire">
                <div class="space-y-2">
                  <FormLabel>下载过期时间（秒）</FormLabel>
                  <FormDescription>下载预签名 URL 过期时间。</FormDescription>
                  <NumberField v-model="formValue.download_expire" :min="60" :max="86400" class="w-full">
                    <NumberFieldContent>
                      <NumberFieldDecrement />
                      <NumberFieldInput />
                      <NumberFieldIncrement />
                    </NumberFieldContent>
                  </NumberField>
                </div>
              </FormField>
            </div>
          </form>
    </template>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';

import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { StorageConfigSchema } from '@/api/core/v1/configuration-schema';
import { Input } from '@/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldInput,
  NumberFieldDecrement,
  NumberFieldIncrement,
} from '@/components/ui/number-field';
import { Skeleton } from '@/components/ui/skeleton';
import { Switch } from '@/components/ui/switch';
import { Separator } from '@/components/ui/separator';
import { FormField, FormLabel, FormDescription } from '@/components/ui/form';
import { CONFIG_GROUP_STORAGE } from '@/constants/configuration';

const group = ref(CONFIG_GROUP_STORAGE);
const loading = ref(false);
const formEl = ref();

const formValue = ref({
  max_size: 10,
  file_type: '',
  access_key: '',
  secret_key: '',
  endpoint: '',
  use_ssl: 2,
  path: '',
  bucket: '',
  domain: '',
  region: '',
  upload_expire: 3600,
  download_expire: 3600,
  is_custom: false,
});

async function formSubmit() {
  try {
    await saveGroupConfig(group.value, StorageConfigSchema.parse(formValue.value));
    toast.success('更新成功');
    await load();
  } catch {
    toast.error('更新失败');
  }
}

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    if (config.max_size !== undefined) formValue.value.max_size = config.max_size;
    if (config.file_type !== undefined) formValue.value.file_type = config.file_type;
    if (config.access_key !== undefined) formValue.value.access_key = config.access_key;
    if (config.secret_key !== undefined) formValue.value.secret_key = config.secret_key;
    if (config.endpoint !== undefined) formValue.value.endpoint = config.endpoint;
    if (config.use_ssl !== undefined) formValue.value.use_ssl = config.use_ssl;
    if (config.path !== undefined) formValue.value.path = config.path;
    if (config.bucket !== undefined) formValue.value.bucket = config.bucket;
    if (config.domain !== undefined) formValue.value.domain = config.domain;
    if (config.region !== undefined) formValue.value.region = config.region;
    if (config.upload_expire !== undefined) formValue.value.upload_expire = config.upload_expire;
    if (config.download_expire !== undefined) formValue.value.download_expire = config.download_expire;
    if (config.is_custom !== undefined) formValue.value.is_custom = config.is_custom;
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await load();
});

function getDirtyState() {
  return false;
}

defineExpose({
  save: formSubmit,
  getDirtyState,
  isValid: { value: { valid: true } },
});
</script>
