<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="loading" class="flex flex-col gap-6">
      <Skeleton class="h-6 w-32" />
      <Skeleton class="h-4 w-64" />
      <div class="space-y-2">
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-10 w-full" />
      </div>
      <div class="space-y-2">
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-24 w-full" />
      </div>
      <div class="space-y-2">
        <Skeleton class="h-4 w-24" />
        <Skeleton class="h-10 w-full" />
      </div>
    </div>

    <!-- Form Content -->
    <form
      v-else
      ref="formEl"
      class="space-y-8"
      @submit.prevent="formSubmit"
    >
            <FormField v-slot="{ componentField }" name="basicName">
              <div class="space-y-2">
                <FormLabel>网站名称</FormLabel>
                <FormControl>
                  <Input v-bind="componentField" placeholder="请输入网站名称" />
                </FormControl>
                <FormDescription>网站名称将显示在浏览器标签页和登录页面。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="basicDomain">
              <div class="space-y-2">
                <FormLabel>网站域名</FormLabel>
                <FormControl>
                  <Input
                    v-bind="componentField"
                    placeholder="请输入网站域名，如 https://example.com"
                  />
                </FormControl>
                <FormDescription>完整的网站访问地址，用于生成链接和邮件通知。</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <div class="grid grid-cols-1 lg:grid-cols-2 gap-8">
              <FormField v-slot="{ componentField }" name="basicCopyright">
                <div class="space-y-2">
                  <FormLabel>版权所有</FormLabel>
                  <FormControl>
                    <Input v-bind="componentField" placeholder="请输入版权信息" />
                  </FormControl>
                  <FormDescription>显示在页面底部的版权信息。</FormDescription>
                  <FormMessage />
                </div>
              </FormField>

              <FormField v-slot="{ componentField }" name="basicIcpCode">
                <div class="space-y-2">
                  <FormLabel>备案编号</FormLabel>
                  <FormControl>
                    <Input v-bind="componentField" placeholder="请输入 ICP 备案编号" />
                  </FormControl>
                  <FormDescription>网站 ICP 备案号，留空则不显示。</FormDescription>
                  <FormMessage />
                </div>
              </FormField>
            </div>

            <FormField v-slot="{ componentField }" name="basicLogo">
              <div class="space-y-3">
                <FormLabel>品牌素材</FormLabel>
                <FormControl>
                  <div class="block">
                    <FileChooser
                      v-model:value="componentField.modelValue"
                      mode="asset"
                      file-type="image"
                      :show-preview="false"
                      @update:value="componentField['onUpdate:modelValue']"
                    >
                      <div
                        class="group relative flex items-center justify-center overflow-hidden rounded-xl   bg-muted/30 transition-all duration-300 hover:border-primary/50 hover:bg-muted/50 cursor-pointer w-32 h-32"
                      >
                        <!-- Logo 已上传时显示预览 -->
                        <template v-if="componentField.modelValue">
                          <img
                            :src="buildAccessUrl(componentField.modelValue, { previewPrefix })"
                            :alt="'网站 Logo'"
                            class="absolute inset-0 h-full w-full object-contain p-3"
                            @error="errorImg"
                          />
                          <!-- 悬浮遮罩 -->
                          <div class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition-opacity duration-200 group-hover:opacity-100">
                            <div class="flex flex-col items-center gap-1.5 text-white">
                              <ImagePlus class="h-6 w-6" />
                              <span class="text-xs font-medium">更换 Logo</span>
                            </div>
                          </div>
                        </template>
                        <!-- Logo 未上传时显示占位 -->
                        <template v-else>
                          <div class="flex flex-col items-center gap-2 text-muted-foreground transition-colors group-hover:text-primary">
                            <div class="rounded-full bg-muted p-3 transition-colors group-hover:bg-primary/10">
                              <ImagePlus class="h-6 w-6" />
                            </div>
                            <div class="flex flex-col items-center gap-0.5 text-center">
                              <span class="text-xs font-medium">上传/选择 Logo</span>
                            </div>
                          </div>
                        </template>
                      </div>
                    </FileChooser>
                  </div>
                </FormControl>
                <FormDescription>选择或上传站点 Logo，建议使用 128x128 以上正方形图片。</FormDescription>
                <FormMessage />
              </div>
            </FormField>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, watch } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import { ImagePlus } from 'lucide-vue-next';

import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { BasicConfigSchema } from '@/api/core/v1/configuration-schema';
import FileChooser from '@/components/FileChooser/index.vue';
import { CONFIG_GROUP_BASIC } from '@/constants/configuration';
import { useAccessUrl, usePreviewPrefix } from '@/composables/useAccessUrl';
import { errorImg } from '@/utils/hotgo';

import { Input } from '@/components/ui/input';
import { Skeleton } from '@/components/ui/skeleton';
import { FormField, FormLabel, FormControl, FormDescription, FormMessage } from '@/components/ui/form';
import { Separator } from '@/components/ui/separator';

const { buildAccessUrl } = useAccessUrl();
const { previewPrefix } = usePreviewPrefix();

const group = ref(CONFIG_GROUP_BASIC);
const loading = ref(false);
const formEl = ref();
const initialFormValues = ref<any>(null);

const formSchema = toTypedSchema(
  BasicConfigSchema.extend({
    basicName: z.string().min(1, '请输入网站名称'),
  })
);

const { handleSubmit, setValues, values, meta } = useForm({
  validationSchema: formSchema,
  initialValues: {
    basicName: '',
    basicLogo: '',
    basicDomain: '',
    basicCopyright: '',
    basicIcpCode: '',
  },
});

const formSubmit = handleSubmit(async (formValues) => {
  try {
    await saveGroupConfig(group.value, formValues);
    toast.success('更新成功');
    initialFormValues.value = { ...values };
  } catch {
    toast.error('更新失败');
  }
});

onMounted(() => {
  load();
});

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    setValues(config);
    initialFormValues.value = { ...config };
  } finally {
    loading.value = false;
  }
}

function getDirtyState() {
  if (!initialFormValues.value) return false;
  return JSON.stringify(values) !== JSON.stringify(initialFormValues.value);
}

defineExpose({
  save: formSubmit,
  getDirtyState,
  isValid: meta,
  formEl,
});
</script>
