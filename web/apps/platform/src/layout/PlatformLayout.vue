<script setup lang="ts">
import { computed, onMounted, provide, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { AlertTriangle, X } from 'lucide-vue-next';
import { getPasswordPolicyStatus } from '@cool/api/polaris/v1/account';
import type { PasswordPolicyStatus } from '@cool/api/types/polaris/v1/account';
import { Button } from '@cool/ui/components/ui/button';
import { createKubaiMenuIcon } from '@cool/shared/components/kubai-icons';
import BaseLayout from '@cool/shared/layout/BaseLayout.vue';
import { APP_LAYOUT_CONFIG_KEY, type AppLayoutConfig } from '@cool/shared/settings/appConfig';
import { useUserStore } from '@cool/shared/store/modules/user';
import { getLicenseUrl, getMindcoreUrl } from '@/auth/oidc';

const { t } = useI18n();
const router = useRouter();
const userStore = useUserStore();
const passwordPolicy = ref<PasswordPolicyStatus | null>(null);
const reminderDismissed = ref(false);
const impersonationInfo = ref<{
  token: string;
  targetUsername: string;
  targetName: string;
} | null>(null);

function loadImpersonationBanner() {
  try {
    const raw = sessionStorage.getItem('polaris_impersonation_backup');
    if (raw) {
      impersonationInfo.value = JSON.parse(raw);
    }
  } catch {
    impersonationInfo.value = null;
  }
}

function exitImpersonation() {
  if (!impersonationInfo.value?.token) return;
  userStore.setToken(impersonationInfo.value.token);
  sessionStorage.removeItem('polaris_impersonation_backup');
  impersonationInfo.value = null;
  window.location.href = '/core/user';
}

const accountIcon = createKubaiMenuIcon('user-round');

function todayStamp(): string {
  const now = new Date();
  const y = now.getFullYear();
  const m = String(now.getMonth() + 1).padStart(2, '0');
  const d = String(now.getDate()).padStart(2, '0');
  return `${y}-${m}-${d}`;
}

function dismissStorageKey(): string {
  return `cool_pwd_remind_dismissed_${userStore.info?.id || 'me'}`;
}

const showPasswordBanner = computed(() => {
  if (reminderDismissed.value || !passwordPolicy.value) return false;
  return Boolean(passwordPolicy.value.expired || passwordPolicy.value.expiring_soon);
});

function dismissPasswordBanner() {
  reminderDismissed.value = true;
  try {
    localStorage.setItem(dismissStorageKey(), todayStamp());
  } catch {
    // 忽略本地存储写入异常
  }
}

function openAccountSecurity() {
  window.open(router.resolve('/account/security').href, '_blank', 'noopener');
}

onMounted(async () => {
  loadImpersonationBanner();
  try {
    if (localStorage.getItem(dismissStorageKey()) === todayStamp()) {
      reminderDismissed.value = true;
      return;
    }
  } catch {
    // 忽略本地存储读取异常
  }
  try {
    passwordPolicy.value = await getPasswordPolicyStatus();
  } catch {
    // 策略接口异常不阻断控制台主布局渲染
  }
});

function openMindcore(path = '/') {
  window.open(getMindcoreUrl(path), '_blank', 'noopener');
}

function openLicense(path = '/') {
  window.open(getLicenseUrl(path), '_blank', 'noopener');
}

function openAccountCenter() {
  window.open(router.resolve('/account/profile').href, '_blank', 'noopener');
}

const layoutConfig: AppLayoutConfig = {
  homeUrl: '/overview/index',
  appName: 'Cool Platform',
  appHomeAction: () => {
    void router.push('/overview/index');
  },
  get appSwitcherTitle() {
    return t('layout.header.appSwitcherTitle');
  },
  get appSwitcherSubtitle() {
    return t('layout.header.appSwitcherSubtitle');
  },
  get appSwitcherItems() {
    return [
      {
        id: 'platform',
        name: 'Cool Platform',
        description: t('layout.header.platformDesc'),
        current: true,
        action: () => void router.push('/overview/index'),
      },
      {
        id: 'mindcore',
        name: 'MindCore',
        description: t('layout.header.mindcoreDesc'),
        external: true,
        action: () => openMindcore('/'),
      },
      {
        id: 'license',
        name: 'Cool License',
        description: '应用授权与离线证书签发管理',
        external: true,
        action: () => openLicense('/'),
      },
    ];
  },
  manageTenantsAction: () => {
    void router.push('/core/tenant');
  },
  accountSettingsAction: openAccountCenter,
  get accountMenuItems() {
    return [
      {
        label: t('layout.header.accountCenter'),
        icon: accountIcon,
        external: true,
        action: openAccountCenter,
      },
    ];
  },
  get userDropdownItems() {
    return [
      {
        label: t('layout.header.accountCenter'),
        icon: accountIcon,
        external: true,
        action: openAccountCenter,
      },
    ];
  },
};

provide(APP_LAYOUT_CONFIG_KEY, layoutConfig);
</script>

<template>
  <BaseLayout>
    <template #banner>
      <div
        v-if="impersonationInfo"
        class="mb-3 flex shrink-0 items-center justify-between gap-3 rounded-xl border border-amber-500/40 bg-amber-500/15 px-4 py-2.5 text-xs text-amber-800 dark:text-amber-200"
      >
        <div class="flex min-w-0 items-center gap-2">
          <AlertTriangle class="size-4 shrink-0" />
          <span class="truncate font-medium">
            当前正处于管理员模拟登录视角：{{ impersonationInfo.targetName }} (@{{ impersonationInfo.targetUsername }})，所有操作均受审计追踪
          </span>
        </div>
        <Button
          size="sm"
          variant="outline"
          class="h-7 shrink-0 border-amber-500/40 bg-surface px-2.5 text-xs text-foreground"
          @click="exitImpersonation"
        >
          退出模拟
        </Button>
      </div>

      <div
        v-if="showPasswordBanner"
        class="mb-3 flex shrink-0 items-center justify-between gap-3 rounded-xl border px-4 py-2.5 text-xs"
        :class="
          passwordPolicy?.expired
            ? 'border-destructive/30 bg-destructive/10 text-destructive'
            : 'border-amber-500/30 bg-amber-500/10 text-amber-700 dark:text-amber-300'
        "
      >
        <div class="flex min-w-0 items-center gap-2">
          <AlertTriangle class="size-4 shrink-0" />
          <span class="truncate font-medium">
            {{
              passwordPolicy?.expired
                ? t('layout.passwordBanner.expired')
                : t('layout.passwordBanner.expiringSoon', {
                    days: passwordPolicy?.days_remaining ?? 0,
                  })
            }}
          </span>
        </div>
        <div class="flex shrink-0 items-center gap-2">
          <Button size="sm" variant="outline" class="h-7 bg-surface px-2.5 text-xs" @click="openAccountSecurity">
            {{ t('layout.passwordBanner.changeNow') }}
          </Button>
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded-md px-2 py-1 text-[11px] opacity-80 transition-opacity hover:opacity-100"
            @click="dismissPasswordBanner"
          >
            <X class="size-3.5" />
            {{ t('layout.passwordBanner.dismissToday') }}
          </button>
        </div>
      </div>
    </template>
  </BaseLayout>
</template>
