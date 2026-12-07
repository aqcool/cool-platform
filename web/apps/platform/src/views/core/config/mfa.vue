<template>
  <div class="max-w-4xl">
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

    <div v-else class="space-y-5">
      <!-- Section 1: 验证因素 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">验证因素</h2>
        </div>

        <div class="divide-y divide-[var(--hairline)]">
          <div
            v-for="factor in primaryFactors"
            :key="factor.key"
            class="flex items-center justify-between gap-4 px-6 py-4"
          >
            <div class="flex min-w-0 items-center gap-3">
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
              >
                <component :is="factor.icon" class="h-4 w-4" />
              </div>
              <div class="min-w-0">
                <div class="text-sm font-medium text-foreground">{{ factor.title }}</div>
                <p v-if="factor.description" class="mt-0.5 text-xs text-muted-foreground">
                  {{ factor.description }}
                </p>
              </div>
            </div>
            <Switch
              :model-value="hasMethod(factor.key)"
              @update:model-value="(checked) => toggleMethod(factor.key, Boolean(checked))"
            />
          </div>

          <div class="flex items-center justify-between gap-4 px-6 py-4">
            <div class="flex min-w-0 items-center gap-3">
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg border border-[var(--hairline)] bg-muted/30 text-foreground"
              >
                <FileKey2 class="h-4 w-4" />
              </div>
              <div class="min-w-0">
                <div class="text-sm font-medium text-foreground">备份代码</div>
                <p class="mt-0.5 text-xs text-muted-foreground">一次性备用恢复码</p>
              </div>
            </div>
            <Switch
              :model-value="hasMethod('backup_code')"
              @update:model-value="(checked) => toggleMethod('backup_code', Boolean(checked))"
            />
          </div>
        </div>
      </section>

      <!-- Section 2: 触发策略 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div class="border-b border-[var(--hairline)] px-6 py-4">
          <h2 class="text-sm font-semibold text-foreground">触发策略</h2>
        </div>

        <div class="space-y-5 p-6">
          <div class="space-y-2">
            <Label>验证方式</Label>
            <Select
              :model-value="String(form.mfa_enable)"
              @update:model-value="
                (val) => {
                  if (!val) return;
                  form.mfa_enable = Number(val);
                  void triggerAutoSave();
                }
              "
            >
              <SelectTrigger class="w-full max-w-xl">
                <SelectValue placeholder="选择 MFA 策略" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="2">用户可选</SelectItem>
                <SelectItem value="1">自适应触发</SelectItem>
              </SelectContent>
            </Select>
          </div>

          <template v-if="form.mfa_enable === 1">
            <div class="divide-y divide-[var(--hairline)] rounded-lg border border-[var(--hairline)]">
              <div class="flex items-center justify-between gap-4 px-4 py-3.5">
                <div class="text-sm font-medium text-foreground">新设备触发</div>
                <Switch
                  :model-value="form.mfa_trigger_new_device === 1"
                  @update:model-value="
                    (checked) => {
                      form.mfa_trigger_new_device = checked ? 1 : 0;
                      void triggerAutoSave();
                    }
                  "
                />
              </div>

              <div class="flex items-center justify-between gap-4 px-4 py-3.5">
                <div class="text-sm font-medium text-foreground">新 IP 触发</div>
                <Switch
                  :model-value="form.mfa_trigger_new_ip === 1"
                  @update:model-value="
                    (checked) => {
                      form.mfa_trigger_new_ip = checked ? 1 : 0;
                      void triggerAutoSave();
                    }
                  "
                />
              </div>

              <div class="flex items-center justify-between gap-4 px-4 py-3.5">
                <div class="text-sm font-medium text-foreground">黑名单触发</div>
                <Switch
                  :model-value="form.mfa_trigger_blacklist === 1"
                  @update:model-value="
                    (checked) => {
                      form.mfa_trigger_blacklist = checked ? 1 : 0;
                      void triggerAutoSave();
                    }
                  "
                />
              </div>
            </div>

            <div class="max-w-xs space-y-1.5">
              <Label for="mfa-risk-threshold">风险评分阈值（0-100）</Label>
              <NumberField
                id="mfa-risk-threshold"
                v-model="form.mfa_risk_threshold"
                :min="0"
                :max="100"
                :format-options="{ useGrouping: false }"
                @update:model-value="() => void triggerAutoSave()"
              >
                <NumberFieldContent>
                  <NumberFieldDecrement />
                  <NumberFieldInput @blur="triggerAutoSave" />
                  <NumberFieldIncrement />
                </NumberFieldContent>
              </NumberField>
            </div>
          </template>
        </div>
      </section>

      <!-- Section 3: 可信设备 -->
      <section class="rounded-xl border border-[var(--hairline)] bg-surface">
        <div
          class="flex items-center justify-between gap-4 px-6 py-4"
          :class="trustedDeviceEnabled ? 'border-b border-[var(--hairline)]' : ''"
        >
          <h2 class="text-sm font-semibold text-foreground">可信设备</h2>
          <Switch :model-value="trustedDeviceEnabled" @update:model-value="toggleTrustedDevice" />
        </div>

        <div v-if="trustedDeviceEnabled" class="px-6 py-5">
          <div class="max-w-xs space-y-2">
            <Label for="mfa-trust-days">信任时长（天）</Label>
            <NumberField
              id="mfa-trust-days"
              v-model="form.mfa_trust_days"
              :min="1"
              :max="365"
              :format-options="{ useGrouping: false }"
              @update:model-value="() => void triggerAutoSave()"
            >
              <NumberFieldContent>
                <NumberFieldDecrement />
                <NumberFieldInput @blur="triggerAutoSave" />
                <NumberFieldIncrement />
              </NumberFieldContent>
            </NumberField>
          </div>
        </div>
      </section>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, onMounted, reactive, ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  FileKey2,
  KeyRound,
  ScanQrCode,
} from 'lucide-vue-next';
import { CONFIG_GROUP_LOGIN } from '@cool/api/constants/configuration';
import type { LoginConfig } from '@cool/api/polaris/v1/configuration-schema';
import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const primaryFactors = [
  {
    key: 'webauthn',
    title: 'Passkeys',
    description: '生物识别或硬件密钥',
    icon: KeyRound,
  },
  {
    key: 'totp',
    title: '身份验证器应用',
    description: 'TOTP 动态口令',
    icon: ScanQrCode,
  },
] as const;

interface MfaFormState {
  mfa_enable: number;
  mfa_trigger_new_device: number;
  mfa_trigger_new_ip: number;
  mfa_trigger_blacklist: number;
  mfa_risk_threshold: number;
  mfa_methods: string[];
  mfa_sensitive_actions: string[];
  mfa_trust_days: number;
}

const loading = ref(false);
const saving = ref(false);
const pendingAutoSave = ref(false);
const fullLoginConfig = ref<LoginConfig | null>(null);
const lastPositiveTrustDays = ref(30);
const initialSnapshot = ref('');

const form = reactive<MfaFormState>({
  mfa_enable: 2,
  mfa_trigger_new_device: 1,
  mfa_trigger_new_ip: 0,
  mfa_trigger_blacklist: 1,
  mfa_risk_threshold: 50,
  mfa_methods: ['totp'],
  mfa_sensitive_actions: ['transfer', 'delete_account'],
  mfa_trust_days: 30,
});

const trustedDeviceEnabled = computed(() => Number(form.mfa_trust_days) > 0);

function hasMethod(key: string) {
  return form.mfa_methods.includes(key);
}

function toggleMethod(key: string, enabled: boolean) {
  if (enabled) {
    if (!form.mfa_methods.includes(key)) {
      form.mfa_methods = [...form.mfa_methods, key];
      void triggerAutoSave();
    }
    return;
  }
  form.mfa_methods = form.mfa_methods.filter((item) => item !== key);
  void triggerAutoSave();
}

function toggleTrustedDevice(enabled: boolean) {
  if (enabled) {
    form.mfa_trust_days = lastPositiveTrustDays.value > 0 ? lastPositiveTrustDays.value : 30;
    void triggerAutoSave();
    return;
  }
  if (Number(form.mfa_trust_days) > 0) {
    lastPositiveTrustDays.value = Number(form.mfa_trust_days);
  }
  form.mfa_trust_days = 0;
  void triggerAutoSave();
}

function applyState(state: MfaFormState) {
  form.mfa_enable = state.mfa_enable;
  form.mfa_trigger_new_device = state.mfa_trigger_new_device;
  form.mfa_trigger_new_ip = state.mfa_trigger_new_ip;
  form.mfa_trigger_blacklist = state.mfa_trigger_blacklist;
  form.mfa_risk_threshold = state.mfa_risk_threshold;
  form.mfa_methods = [...state.mfa_methods];
  form.mfa_sensitive_actions = [...state.mfa_sensitive_actions];
  form.mfa_trust_days = state.mfa_trust_days;
  if (state.mfa_trust_days > 0) {
    lastPositiveTrustDays.value = state.mfa_trust_days;
  }
}

function snapshotState(): string {
  return JSON.stringify({
    mfa_enable: form.mfa_enable,
    mfa_trigger_new_device: form.mfa_trigger_new_device,
    mfa_trigger_new_ip: form.mfa_trigger_new_ip,
    mfa_trigger_blacklist: form.mfa_trigger_blacklist,
    mfa_risk_threshold: Number(form.mfa_risk_threshold) || 0,
    mfa_methods: [...form.mfa_methods],
    mfa_sensitive_actions: [...form.mfa_sensitive_actions],
    mfa_trust_days: Number(form.mfa_trust_days) || 0,
  });
}

async function load() {
  loading.value = true;
  try {
    const config = await fetchGroupConfig(CONFIG_GROUP_LOGIN);
    fullLoginConfig.value = config;
    applyState({
      mfa_enable: config.mfa_enable ?? 2,
      mfa_trigger_new_device: config.mfa_trigger_new_device ?? 1,
      mfa_trigger_new_ip: config.mfa_trigger_new_ip ?? 0,
      mfa_trigger_blacklist: config.mfa_trigger_blacklist ?? 1,
      mfa_risk_threshold: config.mfa_risk_threshold ?? 50,
      mfa_methods: Array.isArray(config.mfa_methods) ? config.mfa_methods : ['totp'],
      mfa_sensitive_actions: Array.isArray(config.mfa_sensitive_actions)
        ? config.mfa_sensitive_actions
        : ['transfer', 'delete_account'],
      mfa_trust_days: config.mfa_trust_days ?? 30,
    });
    initialSnapshot.value = snapshotState();
  } finally {
    loading.value = false;
  }
}

async function triggerAutoSave() {
  if (loading.value || !initialSnapshot.value) return;
  const currentSnapshot = snapshotState();
  if (currentSnapshot === initialSnapshot.value) return;

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  saving.value = true;
  emit('save-state', 'saving');
  try {
    const base = fullLoginConfig.value ?? (await fetchGroupConfig(CONFIG_GROUP_LOGIN));
    const trustDays = trustedDeviceEnabled.value
      ? Math.min(365, Math.max(1, Math.trunc(Number(form.mfa_trust_days) || 30)))
      : 0;
    const riskThreshold = Math.min(100, Math.max(0, Math.trunc(Number(form.mfa_risk_threshold) || 0)));
    form.mfa_trust_days = trustDays;
    form.mfa_risk_threshold = riskThreshold;

    const merged: LoginConfig = {
      ...base,
      mfa_enable: form.mfa_enable,
      mfa_trigger_new_device: form.mfa_trigger_new_device,
      mfa_trigger_new_ip: form.mfa_trigger_new_ip,
      mfa_trigger_blacklist: form.mfa_trigger_blacklist,
      mfa_risk_threshold: riskThreshold,
      mfa_methods: [...form.mfa_methods],
      mfa_sensitive_actions: [...form.mfa_sensitive_actions],
      mfa_trust_days: trustDays,
    };

    await saveGroupConfig(CONFIG_GROUP_LOGIN, merged);
    fullLoginConfig.value = merged;
    initialSnapshot.value = snapshotState();
    emit('save-state', 'saved');
  } catch {
    emit('save-state', 'idle');
    toast.error('保存失败');
  } finally {
    saving.value = false;
    if (pendingAutoSave.value) {
      pendingAutoSave.value = false;
      if (snapshotState() !== initialSnapshot.value) {
        void triggerAutoSave();
      }
    }
  }
}

onMounted(() => {
  void load();
});
</script>
