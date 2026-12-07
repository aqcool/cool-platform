<template>
  <div class="max-w-4xl space-y-5">
    <!-- Loading State -->
    <div v-if="loading" class="space-y-5">
      <div
        v-for="item in 3"
        :key="item"
        class="space-y-4 rounded-xl border border-[var(--hairline)] bg-surface p-6"
      >
        <Skeleton class="h-4 w-32" />
        <Skeleton class="h-24 w-full" />
      </div>
    </div>

    <!-- Form Content -->
    <form v-else class="space-y-5" @submit.prevent="triggerAutoSave">
      <!-- Section 1: IP 访问控制 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="flex items-center justify-between gap-4 border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">IP 访问控制</h2>
          <span class="text-xs text-muted-foreground">每行一个 IP 或 CIDR 网段</span>
        </div>

        <div class="grid grid-cols-1 gap-5 p-6 md:grid-cols-2">
          <FormField v-slot="{ componentField }" name="ip_blacklist_text">
            <div class="space-y-2">
              <FormLabel>IP 黑名单</FormLabel>
              <FormControl>
                <Textarea
                  v-bind="componentField"
                  class="min-h-[140px] font-mono text-xs"
                  placeholder="192.168.1.100&#10;10.0.0.0/24"
                  @blur="triggerAutoSave"
                />
              </FormControl>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="ip_whitelist_text">
            <div class="space-y-2">
              <FormLabel>IP 白名单</FormLabel>
              <FormControl>
                <Textarea
                  v-bind="componentField"
                  class="min-h-[140px] font-mono text-xs"
                  placeholder="192.168.1.1&#10;10.0.0.0/16"
                  @blur="triggerAutoSave"
                />
              </FormControl>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>

      <!-- Section 2: 登录安全策略 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">登录安全策略</h2>
        </div>

        <div class="grid grid-cols-1 gap-5 p-6 sm:grid-cols-3">
          <FormField v-slot="{ componentField }" name="max_login_attempts">
            <div class="space-y-2">
              <FormLabel>最大登录尝试</FormLabel>
              <FormControl>
                <NumberField
                  v-bind="componentField"
                  :min="0"
                  @update:model-value="scheduleNumberSave"
                >
                  <NumberFieldInput placeholder="5" @blur="triggerAutoSave" />
                </NumberField>
              </FormControl>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="lockout_duration">
            <div class="space-y-2">
              <FormLabel>锁定时长（分钟）</FormLabel>
              <FormControl>
                <NumberField
                  v-bind="componentField"
                  :min="0"
                  @update:model-value="scheduleNumberSave"
                >
                  <NumberFieldInput placeholder="30" @blur="triggerAutoSave" />
                </NumberField>
              </FormControl>
              <FormMessage />
            </div>
          </FormField>

          <FormField v-slot="{ componentField }" name="session_timeout">
            <div class="space-y-2">
              <FormLabel>会话超时（分钟）</FormLabel>
              <FormControl>
                <NumberField
                  v-bind="componentField"
                  :min="0"
                  @update:model-value="scheduleNumberSave"
                >
                  <NumberFieldInput placeholder="120" @blur="triggerAutoSave" />
                </NumberField>
              </FormControl>
              <FormMessage />
            </div>
          </FormField>
        </div>
      </section>

      <!-- Section 3: 密码策略 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">密码策略</h2>
        </div>

        <div class="divide-y divide-[var(--hairline)]">
          <FormField v-slot="{ value }" name="password_require_special">
            <div class="px-6 py-4">
              <div class="flex items-center justify-between gap-4">
                <div class="text-sm font-medium text-foreground">密码需含特殊字符</div>
                <FormControl>
                  <Switch
                    :model-value="value === true"
                    @update:model-value="
                      (checked) => {
                        setFieldValue('password_require_special', Boolean(checked));
                        nextTick(() => void triggerAutoSave());
                      }
                    "
                  />
                </FormControl>
              </div>
              <FormMessage class="pt-1.5" />
            </div>
          </FormField>

          <div class="grid grid-cols-1 gap-5 p-6 sm:grid-cols-2 lg:grid-cols-4">
            <FormField v-slot="{ componentField }" name="password_min_length">
              <div class="space-y-2">
                <FormLabel>密码最小长度</FormLabel>
                <FormControl>
                  <NumberField
                    v-bind="componentField"
                    :min="6"
                    :max="128"
                    @update:model-value="scheduleNumberSave"
                  >
                    <NumberFieldInput placeholder="8" @blur="triggerAutoSave" />
                  </NumberField>
                </FormControl>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="password_history_count">
              <div class="space-y-2">
                <FormLabel>密码历史数量</FormLabel>
                <FormControl>
                  <NumberField
                    v-bind="componentField"
                    :min="0"
                    :max="24"
                    @update:model-value="scheduleNumberSave"
                  >
                    <NumberFieldInput placeholder="5" @blur="triggerAutoSave" />
                  </NumberField>
                </FormControl>
                <FormDescription>0 为不限</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="password_max_age_days">
              <div class="space-y-2">
                <FormLabel>密码有效期（天）</FormLabel>
                <FormControl>
                  <NumberField
                    v-bind="componentField"
                    :min="0"
                    :max="3650"
                    @update:model-value="scheduleNumberSave"
                  >
                    <NumberFieldInput placeholder="90" @blur="triggerAutoSave" />
                  </NumberField>
                </FormControl>
                <FormDescription>0 为永不过期</FormDescription>
                <FormMessage />
              </div>
            </FormField>

            <FormField v-slot="{ componentField }" name="password_reminder_days">
              <div class="space-y-2">
                <FormLabel>提前提醒（天）</FormLabel>
                <FormControl>
                  <NumberField
                    v-bind="componentField"
                    :min="0"
                    :max="365"
                    @update:model-value="scheduleNumberSave"
                  >
                    <NumberFieldInput placeholder="14" @blur="triggerAutoSave" />
                  </NumberField>
                </FormControl>
                <FormMessage />
              </div>
            </FormField>
          </div>

          <FormField v-slot="{ value }" name="password_expire_action">
            <div class="flex flex-col gap-3 px-6 py-4 sm:flex-row sm:items-center sm:justify-between">
              <div class="space-y-0.5">
                <FormLabel class="text-sm font-medium text-foreground">密码到期处理方式</FormLabel>
                <FormDescription class="text-xs">
                  配置当密码超过有效期且未更换时的登录策略（有效期为 0 时不生效）
                </FormDescription>
              </div>
              <FormControl>
                <Select
                  :model-value="String(value || 'enforce')"
                  @update:model-value="
                    (next) => {
                      setFieldValue('password_expire_action', next === 'remind' ? 'remind' : 'enforce');
                      nextTick(() => void triggerAutoSave());
                    }
                  "
                >
                  <SelectTrigger class="w-56">
                    <SelectValue placeholder="请选择处理方式" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="enforce">登录时强制修改密码</SelectItem>
                    <SelectItem value="remind">仅登录后提醒不阻断</SelectItem>
                  </SelectContent>
                </Select>
              </FormControl>
            </div>
          </FormField>
        </div>
      </section>
    </form>
  </div>
</template>

<script lang="ts" setup>
import { nextTick, onMounted, onUnmounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { useForm } from 'vee-validate';
import { toTypedSchema } from '@vee-validate/zod';
import { z } from 'zod';

import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { SecurityConfigSchema } from '@cool/api/polaris/v1/configuration-schema';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Switch } from '@cool/ui/components/ui/switch';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  FormControl,
  FormDescription,
  FormField,
  FormLabel,
  FormMessage,
} from '@cool/ui/components/ui/form';
import { CONFIG_GROUP_SECURITY } from '@cool/api/constants/configuration';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const group = ref(CONFIG_GROUP_SECURITY);
const loading = ref(false);
const saving = ref(false);
const pendingAutoSave = ref(false);
const initialSnapshot = ref('');
let numberTimer: ReturnType<typeof setTimeout> | null = null;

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
    password_expire_action: z.enum(['enforce', 'remind']).default('enforce'),
  })
);

const { setValues, setFieldValue, values, validate } = useForm({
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
    password_expire_action: 'enforce' as 'enforce' | 'remind',
  },
});

function snapshotValues() {
  return JSON.stringify(values);
}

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

function scheduleNumberSave() {
  if (loading.value || !initialSnapshot.value) return;
  if (numberTimer) clearTimeout(numberTimer);
  numberTimer = setTimeout(() => {
    numberTimer = null;
    void triggerAutoSave();
  }, 450);
}

async function triggerAutoSave() {
  if (numberTimer) {
    clearTimeout(numberTimer);
    numberTimer = null;
  }
  if (loading.value || !initialSnapshot.value) return;
  const currentSnapshot = snapshotValues();
  if (currentSnapshot === initialSnapshot.value) return;

  const validation = await validate();
  if (!validation.valid) {
    toast.error('请检查安全设置中的输入格式');
    return;
  }

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    await saveGroupConfig(
      group.value,
      {
        ip_blacklist: textToIpArray(values.ip_blacklist_text ?? ''),
        ip_whitelist: textToIpArray(values.ip_whitelist_text ?? ''),
        max_login_attempts: toNumber(values.max_login_attempts, 5),
        lockout_duration: toNumber(values.lockout_duration, 30),
        session_timeout: toNumber(values.session_timeout, 120),
        password_min_length: toNumber(values.password_min_length, 8),
        password_require_special: toBool(values.password_require_special),
        password_history_count: toNumber(values.password_history_count, 5),
        password_max_age_days: toNumber(values.password_max_age_days, 90),
        password_reminder_days: toNumber(values.password_reminder_days, 14),
        password_expire_action: values.password_expire_action === 'remind' ? 'remind' : 'enforce',
      } as z.infer<typeof SecurityConfigSchema>
    );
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
      password_expire_action: config.password_expire_action === 'remind' ? 'remind' : 'enforce',
    });
    await nextTick();
    initialSnapshot.value = snapshotValues();
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void load();
});

onUnmounted(() => {
  if (numberTimer) {
    clearTimeout(numberTimer);
    numberTimer = null;
  }
});
</script>
