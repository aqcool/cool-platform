<template>
  <div class="space-y-6">
    <!-- Loading State -->
    <div v-if="loading" class="flex flex-col gap-6">
      <div v-for="item in 3" :key="item" class="space-y-4">
        <Skeleton class="h-6 w-32" />
        <Skeleton class="h-4 w-64" />
        <Skeleton class="h-24 w-full" />
      </div>
    </div>

    <!-- Form Content -->
    <form v-else ref="formEl" class="flex flex-col gap-8" @submit.prevent="formSubmit">
      <!-- Section 1: IP 访问控制 -->
      <section class="flex flex-col gap-4">
        <div>
          <h3 class="text-base font-medium">IP 访问控制</h3>
          <p class="text-sm text-muted-foreground">管理 IP 黑名单与白名单，控制网络访问权限。</p>
        </div>

        <div class="grid grid-cols-1 gap-8 lg:grid-cols-2">
          <FormField v-slot="{ componentField }" name="ip_blacklist_text">
            <div class="space-y-2">
              <FormLabel>IP 黑名单</FormLabel>
              <FormControl>
                <Textarea
                  v-bind="componentField"
                  class="min-h-[160px] font-mono text-sm"
                  placeholder="192.168.1.100&#10;10.0.0.0/24"
                />
              </FormControl>
              <FormDescription>被封禁的 IP 地址，每行一个 IP 或 CIDR 网段。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="ip_whitelist_text">
            <div class="space-y-2">
              <FormLabel>IP 白名单</FormLabel>
              <FormControl>
                <Textarea
                  v-bind="componentField"
                  class="min-h-[160px] font-mono text-sm"
                  placeholder="192.168.1.1&#10;10.0.0.0/16"
                />
              </FormControl>
              <FormDescription>免于安全检查的 IP 地址，每行一个 IP 或 CIDR 网段。</FormDescription>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>

      <Separator />

      <!-- Section 2: 登录安全策略 -->
      <section class="flex flex-col gap-4">
        <div>
          <h3 class="text-base font-medium">登录安全策略</h3>
          <p class="text-sm text-muted-foreground">控制登录尝试限制、账户锁定和会话超时。</p>
        </div>

        <div class="grid grid-cols-1 gap-8 lg:grid-cols-3">
          <FormField v-slot="{ componentField }" name="max_login_attempts">
            <div class="space-y-2">
              <FormLabel>最大登录尝试</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0">
                  <NumberFieldInput placeholder="5" />
                </NumberField>
              </FormControl>
              <FormDescription>连续登录失败超过此次数后锁定账户。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="lockout_duration">
            <div class="space-y-2">
              <FormLabel>锁定时长（分钟）</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0">
                  <NumberFieldInput placeholder="30" />
                </NumberField>
              </FormControl>
              <FormDescription>账户锁定持续时间。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="session_timeout">
            <div class="space-y-2">
              <FormLabel>会话超时（分钟）</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0">
                  <NumberFieldInput placeholder="120" />
                </NumberField>
              </FormControl>
              <FormDescription>会话空闲超时时间。</FormDescription>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>

      <Separator />

      <!-- Section 3: 密码策略 -->
      <section class="flex flex-col gap-4">
        <div>
          <h3 class="text-base font-medium">密码策略</h3>
          <p class="text-sm text-muted-foreground">配置密码复杂度、历史复用限制和定期更换提醒。</p>
        </div>

        <ItemGroup class="overflow-hidden rounded-xl border bg-card divide-y">
          <FormField v-slot="{ value }" name="password_require_special">
            <div>
              <Item class="rounded-none border-0">
                <ItemContent>
                  <ItemTitle>密码需含特殊字符</ItemTitle>
                  <ItemDescription>密码是否必须包含特殊字符（如 !@#$%^&*）。</ItemDescription>
                </ItemContent>
                <ItemActions>
                  <FormControl>
                    <Switch
                      :checked="value === true"
                      @update:checked="setFieldValue('password_require_special', $event)"
                    />
                  </FormControl>
                </ItemActions>
              </Item>
              <FormMessage class="px-4 pb-3" />
            </div>
          </FormField>
        </ItemGroup>

        <div class="grid grid-cols-1 gap-8 lg:grid-cols-2 xl:grid-cols-4">
          <FormField v-slot="{ componentField }" name="password_min_length">
            <div class="space-y-2">
              <FormLabel>密码最小长度</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="6" :max="128">
                  <NumberFieldInput placeholder="8" />
                </NumberField>
              </FormControl>
              <FormDescription>允许设置为 6–128 个字符。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="password_history_count">
            <div class="space-y-2">
              <FormLabel>密码历史数量</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0" :max="24">
                  <NumberFieldInput placeholder="5" />
                </NumberField>
              </FormControl>
              <FormDescription>禁止复用近期密码；0 表示关闭。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="password_max_age_days">
            <div class="space-y-2">
              <FormLabel>密码有效期（天）</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0" :max="3650">
                  <NumberFieldInput placeholder="90" />
                </NumberField>
              </FormControl>
              <FormDescription>超过后提醒更换；0 表示关闭。</FormDescription>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="password_reminder_days">
            <div class="space-y-2">
              <FormLabel>提前提醒（天）</FormLabel>
              <FormControl>
                <NumberField v-bind="componentField" :min="0" :max="365">
                  <NumberFieldInput placeholder="14" />
                </NumberField>
              </FormControl>
              <FormDescription>到期前开始展示账号安全提醒。</FormDescription>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import { z } from 'zod';

import { fetchGroupConfig, saveGroupConfig } from '@/composables/useCoreConfiguration';
import { SecurityConfigSchema } from '@/api/core/v1/configuration-schema';
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemTitle,
} from '@/components/ui/item';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Textarea } from '@/components/ui/textarea';
import { Switch } from '@/components/ui/switch';
import { Separator } from '@/components/ui/separator';
import { Skeleton } from '@/components/ui/skeleton';
import {
  FormField,
  FormLabel,
  FormControl,
  FormDescription,
  FormMessage,
} from '@/components/ui/form';
import { CONFIG_GROUP_SECURITY } from '@/constants/configuration';

const group = ref(CONFIG_GROUP_SECURITY);
const loading = ref(false);
const formEl = ref();
const initialFormValues = ref<Record<string, unknown> | null>(null);

const formSchema = toTypedSchema(
  z.object({
    ip_blacklist_text: z.string().default(''),
    ip_whitelist_text: z.string().default(''),
    max_login_attempts: z.union([z.number(), z.string()]).default(5),
    lockout_duration: z.union([z.number(), z.string()]).default(30),
    session_timeout: z.union([z.number(), z.string()]).default(120),
    password_min_length: z.union([z.number(), z.string()]).default(8),
    password_require_special: z.union([z.boolean(), z.number()]).default(false),
    password_history_count: z.union([z.number(), z.string()]).default(5),
    password_max_age_days: z.union([z.number(), z.string()]).default(90),
    password_reminder_days: z.union([z.number(), z.string()]).default(14),
  })
);

const { handleSubmit, setValues, setFieldValue, values, meta } = useForm({
  validationSchema: formSchema,
  initialValues: {
    ip_blacklist_text: '',
    ip_whitelist_text: '',
    max_login_attempts: 5,
    lockout_duration: 30,
    session_timeout: 120,
    password_min_length: 8,
    password_require_special: false,
    password_history_count: 5,
    password_max_age_days: 90,
    password_reminder_days: 14,
  },
});

function ipArrayToText(ips: string[] | undefined): string {
  if (!ips || !Array.isArray(ips) || ips.length === 0) return '';
  return ips.join('\n');
}

function textToIpArray(text: string): string[] {
  if (!text) return [];
  return text
    .split('\n')
    .map((line) => line.trim())
    .filter(Boolean);
}

function toNumber(value: unknown, fallback: number): number {
  const num = Number(value);
  return Number.isNaN(num) ? fallback : Math.trunc(num);
}

function toBool(value: unknown): boolean {
  if (typeof value === 'boolean') return value;
  if (typeof value === 'number') return value === 1;
  if (typeof value === 'string') return value.trim().toLowerCase() === 'true' || value === '1';
  return false;
}

const formSubmit = handleSubmit(async (formValues) => {
  try {
    await saveGroupConfig(group.value, {
      ip_blacklist: textToIpArray(formValues.ip_blacklist_text),
      ip_whitelist: textToIpArray(formValues.ip_whitelist_text),
      max_login_attempts: toNumber(formValues.max_login_attempts, 5),
      lockout_duration: toNumber(formValues.lockout_duration, 30),
      session_timeout: toNumber(formValues.session_timeout, 120),
      password_min_length: toNumber(formValues.password_min_length, 8),
      password_require_special: toBool(formValues.password_require_special),
      password_history_count: toNumber(formValues.password_history_count, 5),
      password_max_age_days: toNumber(formValues.password_max_age_days, 90),
      password_reminder_days: toNumber(formValues.password_reminder_days, 14),
    } as z.infer<typeof SecurityConfigSchema>);
    toast.success('更新成功');
    initialFormValues.value = { ...values };
  } catch {
    toast.error('更新失败');
  }
});

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(group.value);
    setValues({
      ip_blacklist_text: ipArrayToText(config.ip_blacklist),
      ip_whitelist_text: ipArrayToText(config.ip_whitelist),
      max_login_attempts: config.max_login_attempts ?? 5,
      lockout_duration: config.lockout_duration ?? 30,
      session_timeout: config.session_timeout ?? 120,
      password_min_length: config.password_min_length ?? 8,
      password_require_special: config.password_require_special ?? false,
      password_history_count: config.password_history_count ?? 5,
      password_max_age_days: config.password_max_age_days ?? 90,
      password_reminder_days: config.password_reminder_days ?? 14,
    });
    initialFormValues.value = { ...values };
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

onMounted(() => {
  load();
});
</script>
