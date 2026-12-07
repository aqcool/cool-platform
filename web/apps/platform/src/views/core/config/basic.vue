<template>
  <div class="max-w-4xl">
    <!-- Loading State -->
    <div
      v-if="loading"
      class="rounded-xl border border-[var(--hairline)] bg-surface"
    >
      <div class="border-b border-[var(--hairline)] px-6 py-4">
        <Skeleton class="h-4 w-24" />
      </div>
      <div class="divide-y divide-[var(--hairline)]">
        <div
          v-for="idx in 4"
          :key="idx"
          class="grid gap-3 px-6 py-5 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
        >
          <Skeleton class="h-4 w-20" />
          <Skeleton class="h-9 w-full max-w-md" />
        </div>
      </div>
    </div>

    <!-- Form Content -->
    <form v-else class="space-y-5" @submit.prevent="triggerAutoSave">
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">站点信息</h2>
        </div>

        <div class="divide-y divide-[var(--hairline)]">
          <FormField v-slot="{ componentField }" name="basicLogo">
            <div class="grid gap-3 px-6 py-5 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6">
              <div class="pt-1">
                <FormLabel class="text-sm font-medium text-foreground">站点 Logo</FormLabel>
              </div>
              <div class="space-y-2">
                <FormControl>
                  <div class="flex items-end gap-3">
                    <ImageUploader
                      :model-value="componentField.modelValue || ''"
                      category="logo"
                      :max-size-mb="5"
                      @update:model-value="
                        (val) => {
                          componentField['onUpdate:modelValue'](val);
                          nextTick(() => void triggerAutoSave());
                        }
                      "
                    >
                      <template #default="{ uploading }">
                        <div
                          class="group relative flex h-20 w-20 cursor-pointer items-center justify-center overflow-hidden rounded-xl border border-dashed border-[var(--hairline)] bg-muted/20 transition-colors hover:border-foreground/30 hover:bg-muted/40"
                        >
                          <template v-if="componentField.modelValue">
                            <img
                              :src="logoUrl"
                              alt="网站 Logo"
                              class="absolute inset-0 h-full w-full object-contain p-2"
                              @error="errorImg"
                            />
                            <div
                              class="absolute inset-0 flex items-center justify-center bg-black/50 opacity-0 transition-opacity group-hover:opacity-100"
                            >
                              <ImagePlus class="h-4 w-4 text-white" />
                            </div>
                          </template>
                          <template v-else>
                            <div
                              class="flex flex-col items-center gap-1 text-muted-foreground transition-colors group-hover:text-foreground"
                            >
                              <ImagePlus class="h-4 w-4" />
                              <span class="text-[11px]">{{ uploading ? '上传中' : '上传' }}</span>
                            </div>
                          </template>
                        </div>
                      </template>
                    </ImageUploader>
                    <Button
                      v-if="componentField.modelValue"
                      type="button"
                      variant="outline"
                      size="sm"
                      class="h-8 text-xs text-muted-foreground hover:text-destructive"
                      @click="
                        () => {
                          componentField['onUpdate:modelValue']('');
                          nextTick(() => void triggerAutoSave());
                        }
                      "
                    >
                      移除 Logo
                    </Button>
                  </div>
                </FormControl>
                <FormMessage />
              </div>
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="basicName">
            <div class="grid gap-2 px-6 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6">
              <FormLabel class="text-sm font-medium text-foreground">网站名称</FormLabel>
              <div class="space-y-1.5">
                <FormControl>
                  <Input
                    v-bind="componentField"
                    class="max-w-md"
                    placeholder="请输入网站名称"
                    @blur="triggerAutoSave"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="basicDomain">
            <div class="grid gap-2 px-6 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6">
              <FormLabel class="text-sm font-medium text-foreground">网站域名</FormLabel>
              <div class="space-y-1.5">
                <FormControl>
                  <Input
                    v-bind="componentField"
                    class="max-w-md"
                    placeholder="https://example.com"
                    @blur="triggerAutoSave"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="basicCopyright">
            <div class="grid gap-2 px-6 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6">
              <FormLabel class="text-sm font-medium text-foreground">版权所有</FormLabel>
              <div class="space-y-1.5">
                <FormControl>
                  <Input
                    v-bind="componentField"
                    class="max-w-md"
                    placeholder="© 2026 Cool Platform"
                    @blur="triggerAutoSave"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="basicIcpCode">
            <div class="grid gap-2 px-6 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6">
              <FormLabel class="text-sm font-medium text-foreground">备案编号</FormLabel>
              <div class="space-y-1.5">
                <FormControl>
                  <Input
                    v-bind="componentField"
                    class="max-w-md"
                    placeholder="选填"
                    @blur="triggerAutoSave"
                  />
                </FormControl>
                <FormMessage />
              </div>
            </div>
          </FormField>
        </div>
      </section>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { nextTick, onMounted, ref, watch } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import * as z from 'zod';
import { ImagePlus } from 'lucide-vue-next';

import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { BasicConfigSchema } from '@cool/api/polaris/v1/configuration-schema';
import ImageUploader from '@/components/ImageUploader.vue';
import { CONFIG_GROUP_BASIC } from '@cool/api/constants/configuration';
import { errorImg } from '@/utils/hotgo';

import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { FormControl, FormField, FormLabel, FormMessage } from '@cool/ui/components/ui/form';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const group = ref(CONFIG_GROUP_BASIC);
const loading = ref(false);
const saving = ref(false);
const pendingAutoSave = ref(false);
const initialSnapshot = ref('');

const formSchema = toTypedSchema(
  BasicConfigSchema.extend({
    basicName: z.string().min(1, '请输入网站名称'),
  })
);

const { setValues, values, validate } = useForm({
  validationSchema: formSchema,
  initialValues: {
    basicName: '',
    basicLogo: '',
    basicDomain: '',
    basicCopyright: '',
    basicIcpCode: '',
  },
});

function snapshotValues() {
  return JSON.stringify(values);
}

// 解析 Logo URL
const logoUrl = ref('');
watch(
  () => values.basicLogo,
  (val) => {
    logoUrl.value = val || '';
  },
  { immediate: true }
);

async function triggerAutoSave() {
  if (loading.value || !initialSnapshot.value) return;
  const currentSnapshot = snapshotValues();
  if (currentSnapshot === initialSnapshot.value) return;

  const validation = await validate();
  if (!validation.valid) {
    toast.error('请完善基本设置中的必填信息');
    return;
  }

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    const payload = BasicConfigSchema.parse(values);
    await saveGroupConfig(group.value, payload);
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

onMounted(() => {
  void load();
});

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    setValues(config);
    await nextTick();
    initialSnapshot.value = snapshotValues();
  } finally {
    loading.value = false;
  }
}
</script>
