<template>
  <div class="relative space-y-6">
    <!-- Loading State -->
    <div v-if="show" class="flex flex-col gap-6">
      <Skeleton class="h-6 w-48" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-24 w-full" />
      <Skeleton class="h-24 w-full" />
    </div>

    <!-- Form Content -->
    <form v-else ref="formEl" class="space-y-8" @submit.prevent="formSubmit">
            <FormField v-slot="{ componentField }" name="onlyoffice_endpoint">
              <div class="space-y-2">
                <FormLabel>OnlyOffice 预览服务地址</FormLabel>
                <FormControl>
                  <Input v-bind="componentField" placeholder="请输入 OnlyOffice 预览服务地址" />
                </FormControl>
                <FormDescription>OnlyOffice Document Server 的访问地址</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="onlyoffice_jwt_secret">
              <div class="space-y-2">
                <FormLabel>OnlyOffice JWT 密钥</FormLabel>
                <FormControl>
                  <Input v-bind="componentField" type="password" placeholder="请输入 OnlyOffice JWT 密钥" />
                </FormControl>
                <FormDescription>OnlyOffice JWT 验证密钥，如果未开启则留空</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="preview_prefix">
              <div class="space-y-2">
                <FormLabel>预览文件路径前缀</FormLabel>
                <FormControl>
                  <Input v-bind="componentField" placeholder="请输入预览文件路径前缀" />
                </FormControl>
                <FormDescription>用于预览的文件访问路径前缀</FormDescription>
                <FormMessage />
              </div>
            </FormField>
          </form>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { PreviewConfigSchema } from '@/api/core/v1/configuration-schema';
import { Skeleton } from '@/components/ui/skeleton';
import { Input } from '@/components/ui/input';
import { FormField, FormLabel, FormControl, FormDescription, FormMessage } from '@/components/ui/form';
import { CONFIG_GROUP_PREVIEW } from '@/constants/configuration';

const group = ref(CONFIG_GROUP_PREVIEW);
const show = ref(false);
const formEl = ref();

const formSchema = toTypedSchema(
  PreviewConfigSchema.extend({
    onlyoffice_endpoint: z.string().min(1, '请输入 OnlyOffice 预览服务地址'),
  })
);

const { handleSubmit, setValues, values, meta } = useForm({
  validationSchema: formSchema,
  initialValues: {
    onlyoffice_endpoint: '',
    onlyoffice_jwt_secret: '',
    preview_prefix: '',
  },
});

const formSubmit = handleSubmit(async (formValues) => {
  show.value = true;
  try {
    await saveGroupConfig(group.value, formValues);
    toast.success('更新成功');
    await load();
  } catch {
    toast.error('更新失败');
  } finally {
    show.value = false;
  }
});

onMounted(() => {
  load();
});

async function load() {
  show.value = true;
  try {
    setValues(await fetchGroupConfig(group.value));
  } finally {
    show.value = false;
  }
}

function getDirtyState() {
  return false; // Preview config doesn't track dirty state
}

defineExpose({
  save: formSubmit,
  reload: load,
  getDirtyState,
  isValid: meta,
});
</script>