<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useClipboard } from '@vueuse/core';
import { Copy, Eye, EyeOff } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { CONFIG_GROUP_SMS } from '@cool/api/constants/configuration';
import { SmsConfigSchema, type SmsConfig } from '@cool/api/polaris/v1/configuration-schema';
import { testSmsConfig } from '@cool/api/polaris/v1/configuration';
import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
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
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@cool/ui/components/ui/table';

interface SmsSceneItem {
  code: string;
  label: string;
  content: string;
}

const DEFAULT_SMS_SCENES: SmsSceneItem[] = [
  {
    code: 'verify_code_sms',
    label: '登录验证',
    content: '您的动态码为：{{.code}}，验证码 {{.expire_minutes}} 分钟内有效，请勿泄露！',
  },
  {
    code: 'bind_phone_sms',
    label: '绑定手机号',
    content: '您正在绑定手机号，验证码为：{{.code}}，{{.expire_minutes}} 分钟内有效，请勿泄露！',
  },
  {
    code: 'bind_phone_success_sms',
    label: '绑定手机号成功',
    content: '尊敬的用户：您好！您的账号 {{.username}} 已成功绑定当前手机号。',
  },
  {
    code: 'change_phone_sms',
    label: '修改手机号',
    content: '您正在修改绑定手机号，验证码为：{{.code}}，{{.expire_minutes}} 分钟内有效，请勿泄露！',
  },
  {
    code: 'forgot_password_sms',
    label: '忘记密码',
    content: '您正在找回密码，验证码为：{{.code}}，{{.expire_minutes}} 分钟内有效，请勿泄露！',
  },
  {
    code: 'change_password_sms',
    label: '修改密码',
    content: '您正在修改密码，验证码为：{{.code}}，{{.expire_minutes}} 分钟内有效，请勿泄露！',
  },
  {
    code: 'password_reset_success_sms',
    label: '重置密码成功',
    content: '您的账号 {{.username}} 密码已重置成功，如非本人操作请及时联系管理员。',
  },
  {
    code: 'welcome_sms',
    label: '欢迎短信',
    content: '尊敬的 {{.username}}，欢迎使用 {{.client_name}}，您的账号已开通并可正常登录。',
  },
  {
    code: 'password_expire_sms',
    label: '密码过期提醒',
    content: '您的密码将于 {{.expire_days}} 天后过期，请尽快登录修改密码。',
  },
  {
    code: 'mfa_verify_sms',
    label: '多因素认证验证',
    content: '您正在进行安全二次验证，验证码为：{{.code}}，{{.expire_minutes}} 分钟内有效，请勿转告他人。',
  },
];

const SMS_PROVIDER_OPTIONS: Array<{ key: SmsConfig['provider']; label: string }> = [
  { key: 'aliyun', label: '阿里云' },
  { key: 'tencent', label: '腾讯云' },
  { key: 'huawei', label: '华为云' },
];

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const { copy } = useClipboard();

const loading = ref(false);
const saving = ref(false);
const showSecret = ref(false);
const initialSnapshot = ref('');

const form = ref<SmsConfig>({
  provider: 'aliyun',
  aliyun_access_key_id: '',
  aliyun_access_key_secret: '',
  aliyun_region: 'cn-hangzhou',
  aliyun_sign_name: '',
  tencent_secret_id: '',
  tencent_secret_key: '',
  tencent_region: 'ap-guangzhou',
  tencent_app_id: '',
  tencent_sign_name: '',
  huawei_app_key: '',
  huawei_app_secret: '',
  huawei_region: 'cn-north-4',
  huawei_sender: '',
  code_length: 6,
  expire_minutes: 5,
  max_send_per_hour: 3,
  max_verify_per_day: 10,
  scene_codes: {},
});

const isDirty = computed(
  () => initialSnapshot.value !== '' && JSON.stringify(form.value) !== initialSnapshot.value
);

const scenes = computed<SmsSceneItem[]>(() => DEFAULT_SMS_SCENES);

function getSceneCode(sceneCode: string): string {
  return form.value.scene_codes[sceneCode] ?? '';
}

function setSceneCode(sceneCode: string, value: string | number) {
  form.value.scene_codes = {
    ...form.value.scene_codes,
    [sceneCode]: String(value),
  };
}

async function copySceneContent(content: string) {
  if (!content) return;
  await copy(content);
  toast.success('模板内容已复制');
}

async function loadData() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(CONFIG_GROUP_SMS);
    form.value = {
      ...form.value,
      ...config,
      scene_codes: { ...config.scene_codes },
    };
    initialSnapshot.value = JSON.stringify(form.value);
  } finally {
    loading.value = false;
  }
}

function handleReset() {
  if (!initialSnapshot.value) return;
  const restored = JSON.parse(initialSnapshot.value) as SmsConfig;
  form.value = {
    ...restored,
    scene_codes: { ...restored.scene_codes },
  };
}

async function saveConfig() {
  const parsed = SmsConfigSchema.safeParse(form.value);
  if (!parsed.success) {
    toast.error('请检查短信服务配置参数');
    return;
  }
  saving.value = true;
  emit('save-state', 'saving');
  try {
    await saveGroupConfig(CONFIG_GROUP_SMS, parsed.data);
    initialSnapshot.value = JSON.stringify(form.value);
    emit('save-state', 'saved');
    toast.success('短信服务配置已保存');
  } catch (error: any) {
    emit('save-state', 'idle');
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
  }
}

// ===== 短信场景测试弹窗 =====
const testDialogOpen = ref(false);
const testTargetScene = ref<SmsSceneItem | null>(null);
const testPhone = ref('');
const testSending = ref(false);

function openTestDialog(scene: SmsSceneItem) {
  testTargetScene.value = scene;
  testDialogOpen.value = true;
}

async function handleSendTestSms() {
  const phone = testPhone.value.trim();
  const scene = testTargetScene.value;
  if (!phone || !scene) {
    toast.error('请输入接收测试短信的手机号');
    return;
  }

  testSending.value = true;
  try {
    const mappedTemplateId = getSceneCode(scene.code).trim();
    const sampleParams = {
      code: '482910',
      expire_minutes: String(form.value.expire_minutes || 5),
      username: '张明',
      client_name: 'Cool Platform',
      expire_days: '7',
    };
    const rendered = scene.content
      .replace(/\{\{\s*\.code\s*\}\}/g, sampleParams.code)
      .replace(/\{\{\s*\.expire_minutes\s*\}\}/g, sampleParams.expire_minutes)
      .replace(/\{\{\s*\.username\s*\}\}/g, sampleParams.username)
      .replace(/\{\{\s*\.client_name\s*\}\}/g, sampleParams.client_name)
      .replace(/\{\{\s*\.expire_days\s*\}\}/g, sampleParams.expire_days);

    await testSmsConfig({
      phone,
      template_code: mappedTemplateId || undefined,
      template_params: mappedTemplateId ? sampleParams : undefined,
      content: rendered,
    });
    toast.success('测试短信发送成功');
    testDialogOpen.value = false;
  } catch (error: any) {
    toast.error(error?.message || '测试短信发送失败');
  } finally {
    testSending.value = false;
  }
}

onMounted(() => {
  void loadData();
});
</script>

<template>
  <div class="h-full overflow-y-auto pb-8 pr-1">
    <div class="max-w-4xl space-y-5">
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

      <template v-else>
        <!-- Card 1: 短信提供商配置 -->
        <section class="rounded-xl border border-[var(--hairline)] bg-surface">
          <div class="border-b border-[var(--hairline)] px-6 py-4">
            <h2 class="text-sm font-semibold text-foreground">短信服务</h2>
          </div>

          <div class="space-y-5 p-6">
            <div
              class="inline-flex flex-wrap items-center gap-0.5 rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
            >
              <button
                v-for="option in SMS_PROVIDER_OPTIONS"
                :key="option.key"
                type="button"
                class="h-7 rounded-md px-3 text-xs font-medium transition-colors"
                :class="
                  form.provider === option.key
                    ? 'bg-foreground text-background'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="form.provider = option.key"
              >
                {{ option.label }}
              </button>
            </div>

            <div class="grid grid-cols-1 gap-5 sm:grid-cols-2">
              <template v-if="form.provider === 'aliyun'">
                <div class="space-y-2">
                  <Label for="sms-ali-ak">AccessKey ID</Label>
                  <Input
                    id="sms-ali-ak"
                    v-model="form.aliyun_access_key_id"
                    placeholder="请输入阿里云 AccessKey ID"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-ali-sk">AccessKey Secret</Label>
                  <div class="relative">
                    <Input
                      id="sms-ali-sk"
                      v-model="form.aliyun_access_key_secret"
                      :type="showSecret ? 'text' : 'password'"
                      placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                      class="pr-9"
                    />
                    <button
                      type="button"
                      class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                      aria-label="切换密钥显示"
                      @click="showSecret = !showSecret"
                    >
                      <EyeOff v-if="showSecret" class="size-4" />
                      <Eye v-else class="size-4" />
                    </button>
                  </div>
                </div>
                <div class="space-y-2">
                  <Label for="sms-ali-sign">短信签名</Label>
                  <Input
                    id="sms-ali-sign"
                    v-model="form.aliyun_sign_name"
                    placeholder="请输入阿里云短信签名"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-ali-region">服务地域</Label>
                  <Input
                    id="sms-ali-region"
                    v-model="form.aliyun_region"
                    placeholder="cn-hangzhou"
                  />
                </div>
              </template>

              <template v-else-if="form.provider === 'tencent'">
                <div class="space-y-2">
                  <Label for="sms-tx-id">SecretId</Label>
                  <Input
                    id="sms-tx-id"
                    v-model="form.tencent_secret_id"
                    placeholder="请输入腾讯云 SecretId"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-tx-key">SecretKey</Label>
                  <div class="relative">
                    <Input
                      id="sms-tx-key"
                      v-model="form.tencent_secret_key"
                      :type="showSecret ? 'text' : 'password'"
                      placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                      class="pr-9"
                    />
                    <button
                      type="button"
                      class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                      aria-label="切换密钥显示"
                      @click="showSecret = !showSecret"
                    >
                      <EyeOff v-if="showSecret" class="size-4" />
                      <Eye v-else class="size-4" />
                    </button>
                  </div>
                </div>
                <div class="space-y-2">
                  <Label for="sms-tx-appid">应用 ID (SdkAppId)</Label>
                  <Input
                    id="sms-tx-appid"
                    v-model="form.tencent_app_id"
                    placeholder="1400000000"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-tx-sign">短信签名</Label>
                  <Input
                    id="sms-tx-sign"
                    v-model="form.tencent_sign_name"
                    placeholder="请输入腾讯云短信签名"
                  />
                </div>
                <div class="space-y-2 sm:col-span-2">
                  <Label for="sms-tx-region">服务地域</Label>
                  <Input
                    id="sms-tx-region"
                    v-model="form.tencent_region"
                    placeholder="ap-guangzhou"
                    class="sm:max-w-xs"
                  />
                </div>
              </template>

              <template v-else-if="form.provider === 'huawei'">
                <div class="space-y-2">
                  <Label for="sms-hw-key">AppKey</Label>
                  <Input
                    id="sms-hw-key"
                    v-model="form.huawei_app_key"
                    placeholder="请输入华为云 AppKey"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-hw-secret">AppSecret</Label>
                  <div class="relative">
                    <Input
                      id="sms-hw-secret"
                      v-model="form.huawei_app_secret"
                      :type="showSecret ? 'text' : 'password'"
                      placeholder="已配置时显示 ********，保持不变即保留原密钥；输入新值可覆盖"
                      class="pr-9"
                    />
                    <button
                      type="button"
                      class="absolute right-2.5 top-1/2 -translate-y-1/2 text-muted-foreground hover:text-foreground"
                      aria-label="切换密钥显示"
                      @click="showSecret = !showSecret"
                    >
                      <EyeOff v-if="showSecret" class="size-4" />
                      <Eye v-else class="size-4" />
                    </button>
                  </div>
                </div>
                <div class="space-y-2">
                  <Label for="sms-hw-sender">签名通道号</Label>
                  <Input
                    id="sms-hw-sender"
                    v-model="form.huawei_sender"
                    placeholder="请输入国内短信通道号"
                  />
                </div>
                <div class="space-y-2">
                  <Label for="sms-hw-region">服务地域</Label>
                  <Input
                    id="sms-hw-region"
                    v-model="form.huawei_region"
                    placeholder="cn-north-4"
                  />
                </div>
              </template>
            </div>
          </div>
        </section>

        <!-- Card 2: 发送场景与模板 ID/CODE 映射 -->
        <section class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
          <div class="border-b border-[var(--hairline)] px-6 py-4">
            <h2 class="text-sm font-semibold text-foreground">发送场景</h2>
          </div>

          <Table>
            <TableHeader>
              <TableRow class="h-10 border-b border-[var(--hairline)] hover:bg-transparent">
                <TableHead class="w-36 pl-6 text-xs font-medium text-muted-foreground">模板类型</TableHead>
                <TableHead class="text-xs font-medium text-muted-foreground">模板内容</TableHead>
                <TableHead class="w-56 min-w-52 text-xs font-medium text-muted-foreground">模板 ID / CODE</TableHead>
                <TableHead class="w-20 pr-6 text-right text-xs font-medium text-muted-foreground">操作</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              <TableRow
                v-for="scene in scenes"
                :key="scene.code"
                class="border-b border-[var(--hairline)] last:border-b-0 hover:bg-surface-hover"
              >
                <TableCell class="pl-6 text-xs font-medium text-foreground">
                  {{ scene.label }}
                </TableCell>
                <TableCell>
                  <div class="flex items-center gap-2 text-xs text-muted-foreground">
                    <span class="line-clamp-2">{{ scene.content }}</span>
                    <button
                      type="button"
                      class="shrink-0 text-muted-foreground hover:text-foreground"
                      title="复制模板内容"
                      aria-label="复制模板内容"
                      @click="copySceneContent(scene.content)"
                    >
                      <Copy class="size-3.5" />
                    </button>
                  </div>
                </TableCell>
                <TableCell>
                  <Input
                    :model-value="getSceneCode(scene.code)"
                    placeholder="请输入模板 ID"
                    class="h-8 min-w-44 font-mono text-xs placeholder:font-sans"
                    @update:model-value="(val) => setSceneCode(scene.code, val)"
                  />
                </TableCell>
                <TableCell class="pr-6 text-right">
                  <Button
                    variant="ghost"
                    size="sm"
                    class="h-7 px-2 text-xs text-pill-active-icon hover:text-pill-active-icon"
                    @click="openTestDialog(scene)"
                  >
                    测试
                  </Button>
                </TableCell>
              </TableRow>
            </TableBody>
          </Table>
        </section>

        <!-- Card 3: 验证码策略 & 统一底部提交栏 -->
        <section class="rounded-xl border border-[var(--hairline)] bg-surface">
          <div class="border-b border-[var(--hairline)] px-6 py-4">
            <h2 class="text-sm font-semibold text-foreground">验证码策略</h2>
          </div>

          <div class="grid grid-cols-2 gap-5 p-6 sm:grid-cols-4">
            <div class="space-y-2">
              <Label for="sms-code-len">验证码长度（位）</Label>
              <NumberField
                id="sms-code-len"
                v-model="form.code_length"
                :min="4"
                :max="8"
                :format-options="{ useGrouping: false }"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
            <div class="space-y-2">
              <Label for="sms-expire-min">有效期（分钟）</Label>
              <NumberField
                id="sms-expire-min"
                v-model="form.expire_minutes"
                :min="1"
                :max="60"
                :format-options="{ useGrouping: false }"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
            <div class="space-y-2">
              <Label for="sms-max-hour">每小时发送上限</Label>
              <NumberField
                id="sms-max-hour"
                v-model="form.max_send_per_hour"
                :min="1"
                :max="100"
                :format-options="{ useGrouping: false }"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
            <div class="space-y-2">
              <Label for="sms-max-day">每日验证上限</Label>
              <NumberField
                id="sms-max-day"
                v-model="form.max_verify_per_day"
                :min="1"
                :max="100"
                :format-options="{ useGrouping: false }"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
          </div>

          <div class="flex items-center justify-end gap-2 border-t border-[var(--hairline)] px-6 py-3.5">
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
        </section>
      </template>
    </div>

    <Dialog :open="testDialogOpen" @update:open="(val) => !val && (testDialogOpen = false)">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>测试发送「{{ testTargetScene?.label }}」</DialogTitle>
        </DialogHeader>
        <div class="space-y-2 py-2">
          <Label for="test-sms-phone">接收手机号</Label>
          <Input
            id="test-sms-phone"
            v-model="testPhone"
            placeholder="请输入手机号"
          />
        </div>
        <DialogFooter>
          <Button variant="outline" size="sm" :disabled="testSending" @click="testDialogOpen = false">
            取消
          </Button>
          <Button size="sm" :disabled="testSending" @click="handleSendTestSms">
            {{ testSending ? '发送中...' : '发送' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
