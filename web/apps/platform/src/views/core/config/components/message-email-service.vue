<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { Eye, EyeOff, Send } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { CONFIG_GROUP_EMAIL } from '@cool/api/constants/configuration';
import {
  DEFAULT_EMAIL_TEMPLATES,
  EmailConfigSchema,
  type EmailConfig,
} from '@cool/api/polaris/v1/configuration-schema';
import { testEmailConfig } from '@cool/api/polaris/v1/configuration';
import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { usePermission } from '@cool/shared/composables/usePermission';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Label } from '@cool/ui/components/ui/label';
import { RadioGroup, RadioGroupItem } from '@cool/ui/components/ui/radio-group';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import MessageEmailTemplates from './message-email-templates.vue';

type EmailPresetKey =
  | 'custom_smtp'
  | 'aliyun_ent'
  | 'tencent_ent'
  | 'netease_ent';

const SMTP_PRESETS: Record<
  'aliyun_ent' | 'tencent_ent' | 'netease_ent',
  { host: string; port: number; useTls: boolean }
> = {
  aliyun_ent: { host: 'smtp.qiye.aliyun.com', port: 465, useTls: true },
  tencent_ent: { host: 'smtp.exmail.qq.com', port: 465, useTls: true },
  netease_ent: { host: 'smtp.qiye.163.com', port: 994, useTls: true },
};

const EMAIL_PRESET_OPTIONS: Array<{ key: EmailPresetKey; label: string }> = [
  { key: 'custom_smtp', label: '自定义 SMTP' },
  { key: 'aliyun_ent', label: '阿里云企业邮' },
  { key: 'tencent_ent', label: '腾讯企业邮' },
  { key: 'netease_ent', label: '网易企业邮' },
];

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const { hasPermission } = usePermission();
const canManageEmailConfig = computed(() =>
  hasPermission(['core.configuration.get_configuration_by_group'])
);
const canManageTemplates = computed(() => canManageEmailConfig.value);

const loading = ref(false);
const saving = ref(false);
const showSecret = ref(false);
const initialSnapshot = ref('');
const selectedPreset = ref<EmailPresetKey>('custom_smtp');

const form = ref<EmailConfig>({
  provider: 'smtp',
  from_address: '',
  from_name: '',
  smtp_host: '',
  smtp_port: 465,
  smtp_username: '',
  smtp_password: '',
  smtp_use_tls: true,
  templates: DEFAULT_EMAIL_TEMPLATES,
});

function detectPreset(config: EmailConfig): EmailPresetKey {
  const host = config.smtp_host.trim().toLowerCase();
  if (host === SMTP_PRESETS.aliyun_ent.host) return 'aliyun_ent';
  if (host === SMTP_PRESETS.tencent_ent.host) return 'tencent_ent';
  if (host === SMTP_PRESETS.netease_ent.host) return 'netease_ent';
  return 'custom_smtp';
}

const isDirty = computed(
  () => initialSnapshot.value !== '' && JSON.stringify(form.value) !== initialSnapshot.value
);

function selectPreset(key: EmailPresetKey) {
  selectedPreset.value = key;
  form.value.provider = 'smtp';
  if (key !== 'custom_smtp') {
    const preset = SMTP_PRESETS[key];
    form.value.smtp_host = preset.host;
    form.value.smtp_port = preset.port;
    form.value.smtp_use_tls = preset.useTls;
  }
}

async function loadConfig() {
  loading.value = true;
  try {
    const data = await fetchGroupConfig(CONFIG_GROUP_EMAIL);
    form.value = { ...form.value, ...data, provider: 'smtp' };
    selectedPreset.value = detectPreset(form.value);
    initialSnapshot.value = JSON.stringify(form.value);
  } finally {
    loading.value = false;
  }
}

function handleReset() {
  if (!initialSnapshot.value) return;
  form.value = JSON.parse(initialSnapshot.value) as EmailConfig;
  selectedPreset.value = detectPreset(form.value);
}

async function saveConfig() {
  const latest = await fetchGroupConfig(CONFIG_GROUP_EMAIL).catch(() => form.value);
  const payload = {
    ...form.value,
    provider: 'smtp',
    templates: latest.templates || form.value.templates,
  };
  const parsed = EmailConfigSchema.safeParse(payload);
  if (!parsed.success) {
    toast.error('请检查邮件服务配置参数');
    return;
  }
  saving.value = true;
  emit('save-state', 'saving');
  try {
    await saveGroupConfig(CONFIG_GROUP_EMAIL, parsed.data);
    form.value = { ...form.value, templates: parsed.data.templates };
    initialSnapshot.value = JSON.stringify(form.value);
    emit('save-state', 'saved');
    toast.success('邮件服务配置已保存');
  } catch (error: any) {
    emit('save-state', 'idle');
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
  }
}

// ===== 测试邮件 =====
const testDialogOpen = ref(false);
const testEmailTo = ref('');
const testSending = ref(false);

async function handleSendTestEmail() {
  const to = testEmailTo.value.trim();
  if (!to) {
    toast.error('请输入接收测试邮件的邮箱地址');
    return;
  }
  testSending.value = true;
  try {
    await testEmailConfig({
      to,
      subject: 'Cool Platform 邮件服务测试',
    });
    toast.success('测试邮件发送成功');
    testDialogOpen.value = false;
  } catch (error: any) {
    toast.error(error?.message || '测试邮件发送失败');
  } finally {
    testSending.value = false;
  }
}

onMounted(() => {
  if (canManageEmailConfig.value) {
    void loadConfig();
  }
});
</script>

<template>
  <div class="h-full overflow-y-auto pb-8 pr-1">
    <div class="max-w-4xl space-y-5">
      <template v-if="canManageEmailConfig">
        <div
          v-if="loading"
          class="space-y-4 rounded-xl border border-[var(--hairline)] bg-surface p-6"
        >
          <Skeleton class="h-4 w-28" />
          <div class="grid gap-4 sm:grid-cols-2">
            <Skeleton class="h-10 w-full" />
            <Skeleton class="h-10 w-full" />
          </div>
        </div>

        <section v-else class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">邮件提供商</h2>
        </div>

        <div class="space-y-5 p-6">
          <div
            class="inline-flex flex-wrap items-center gap-0.5 rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
          >
            <button
              v-for="option in EMAIL_PRESET_OPTIONS"
              :key="option.key"
              type="button"
              class="h-7 rounded-md px-3 text-xs font-medium transition-colors"
              :class="
                selectedPreset === option.key
                  ? 'bg-foreground text-background'
                  : 'text-muted-foreground hover:text-foreground'
              "
              @click="selectPreset(option.key)"
            >
              {{ option.label }}
            </button>
          </div>

            <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
              <div class="space-y-2">
                <Label for="smtp-host">SMTP 地址</Label>
                <Input id="smtp-host" v-model="form.smtp_host" placeholder="例如：smtp.example.com" />
              </div>

              <div class="space-y-2">
                <Label for="smtp-port">端口号</Label>
                <NumberField
                  id="smtp-port"
                  v-model="form.smtp_port"
                  :min="1"
                  :max="65535"
                  :format-options="{ useGrouping: false }"
                >
                  <NumberFieldContent>
                    <NumberFieldDecrement />
                    <NumberFieldInput placeholder="465" />
                    <NumberFieldIncrement />
                  </NumberFieldContent>
                </NumberField>
              </div>

              <div class="space-y-2 sm:col-span-2">
                <Label>安全验证</Label>
                <RadioGroup
                  :model-value="form.smtp_use_tls ? 'ssl' : 'none'"
                  class="flex items-center gap-6 pt-1"
                  @update:model-value="(val) => (form.smtp_use_tls = val === 'ssl')"
                >
                  <div class="flex items-center gap-2">
                    <RadioGroupItem id="smtp-tls-none" value="none" />
                    <Label for="smtp-tls-none" class="cursor-pointer font-normal">None</Label>
                  </div>
                  <div class="flex items-center gap-2">
                    <RadioGroupItem id="smtp-tls-ssl" value="ssl" />
                    <Label for="smtp-tls-ssl" class="cursor-pointer font-normal">SSL / TLS</Label>
                  </div>
                </RadioGroup>
              </div>

              <div class="space-y-2">
                <Label for="smtp-user">用户名称</Label>
                <Input id="smtp-user" v-model="form.smtp_username" placeholder="请输入用户名" />
              </div>

              <div class="space-y-2">
                <Label for="smtp-pass">密码 / 授权码</Label>
                <div class="relative">
                  <Input
                    id="smtp-pass"
                    v-model="form.smtp_password"
                    :type="showSecret ? 'text' : 'password'"
                    placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                    class="pr-9"
                  />
                  <button
                    type="button"
                    class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                    aria-label="切换密码显示"
                    @click="showSecret = !showSecret"
                  >
                    <EyeOff v-if="showSecret" class="size-4" />
                    <Eye v-else class="size-4" />
                  </button>
                </div>
              </div>

              <div class="space-y-2">
                <Label for="email-from-addr">发件邮箱</Label>
                <Input
                  id="email-from-addr"
                  v-model="form.from_address"
                  placeholder="noreply@example.com"
                />
              </div>

              <div class="space-y-2">
                <Label for="email-from-name">发件人名称</Label>
                <Input id="email-from-name" v-model="form.from_name" placeholder="Cool Platform" />
              </div>
            </div>
          </div>

          <div class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--hairline)] px-6 py-3.5">
            <Button
              variant="outline"
              size="sm"
              class="h-8 text-xs"
              @click="testDialogOpen = true"
            >
              <Send class="mr-1.5 size-3.5" />
              发送测试邮件
            </Button>

            <div class="flex items-center gap-2">
              <Button
                variant="outline"
                size="sm"
                class="h-8 text-xs"
                :disabled="!isDirty || saving"
                @click="handleReset"
              >
                重置
              </Button>
              <Button
                size="sm"
                class="h-8 text-xs"
                :disabled="!isDirty || saving"
                @click="saveConfig()"
              >
                {{ saving ? '保存中...' : '保存' }}
              </Button>
            </div>
          </div>
        </section>
      </template>

      <MessageEmailTemplates
        v-if="canManageTemplates"
        @save-state="(state) => emit('save-state', state)"
      />
    </div>

    <Dialog :open="testDialogOpen" @update:open="(val) => !val && (testDialogOpen = false)">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>发送测试邮件</DialogTitle>
        </DialogHeader>
        <div class="space-y-2 py-2">
          <Label for="test-email-to">收件邮箱地址</Label>
          <Input
            id="test-email-to"
            v-model="testEmailTo"
            type="email"
            placeholder="name@example.com"
          />
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" :disabled="testSending" @click="testDialogOpen = false">
            取消
          </Button>
          <Button size="sm" :disabled="testSending" @click="handleSendTestEmail">
            {{ testSending ? '发送中...' : '发送' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
