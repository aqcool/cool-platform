<script lang="ts" setup>
import { computed, onMounted, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { KubaiMenuIcon, type KubaiMenuIconName } from '@cool/shared/components/kubai-icons';
import { getProfile } from '@cool/api/polaris/v1/account';
import type { Account } from '@cool/api/types/polaris/v1/account';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { useLogout } from '@cool/shared/composables/useLogout';
import { useUserStore } from '@cool/shared/store/modules/user';
import BasicSetting from './BasicSetting.vue';
import SafetySetting from './SafetySetting.vue';
import AuthorizedApps from './AuthorizedApps.vue';

type AccountTabKey = 'profile' | 'security' | 'apps';

const { t } = useI18n();
const accountTabs = computed<
  Array<{
    key: AccountTabKey;
    label: string;
    icon: KubaiMenuIconName;
  }>
>(() => [
  { key: 'profile', label: t('accountCenter.tabs.profile'), icon: 'user-round' },
  { key: 'security', label: t('accountCenter.tabs.security'), icon: 'shield-check' },
  { key: 'apps', label: t('accountCenter.tabs.apps'), icon: 'app-window' },
]);

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const { confirmLogout } = useLogout();

const profile = ref<Account | null>(null);
const loading = ref(true);
const avatarPreviewUrl = ref('');

const brandName = computed(() => {
  const title = userStore.loginConfig?.projectName;
  return title && title !== '加载中' ? title : 'Cool Platform';
});

const avatarFallback = computed(() => {
  const name = profile.value?.real_name || profile.value?.username || userStore.info?.username || 'A';
  return name.charAt(0).toUpperCase();
});

const displayName = computed(
  () =>
    profile.value?.real_name ||
    profile.value?.username ||
    userStore.info?.username ||
    t('accountCenter.brandLabel')
);

const displaySubtitle = computed(
  () => profile.value?.email || (profile.value?.username ? `@${profile.value.username}` : '')
);

const activeTab = computed<AccountTabKey>(() => {
  const value = String(route.params.tab || '');
  if (value === 'security' || value === 'apps') return value;
  return 'profile';
});

function setTab(key: AccountTabKey) {
  if (activeTab.value === key) return;
  void router.push(`/account/${key}`);
}

function goHome() {
  void router.push('/overview/index');
}

async function resolveAvatarUrl(avatar?: string) {
  if (!avatar) {
    avatarPreviewUrl.value = '';
    return;
  }
  if (/^https?:\/\//i.test(avatar) || avatar.startsWith('/') || avatar.startsWith('data:')) {
    avatarPreviewUrl.value = avatar;
    return;
  }
  avatarPreviewUrl.value = `/v1/assets/${avatar.replace(/^\/+/, '')}`;
}

async function loadProfile() {
  loading.value = true;
  try {
    const detail = await getProfile();
    profile.value = detail;
    await resolveAvatarUrl(detail.avatar);
  } catch {
    toast.error(t('accountCenter.loadFailed'));
  } finally {
    loading.value = false;
  }
}

onMounted(() => {
  void loadProfile();
});
</script>

<template>
  <div class="flex h-full flex-col overflow-hidden bg-canvas text-foreground transition-colors duration-200">
    <!-- 顶部极简导航栏 -->
    <header class="flex h-16 shrink-0 items-center justify-between px-6 lg:px-10">
      <div class="flex min-w-0 items-center gap-3">
        <button
          type="button"
          class="flex items-center gap-2.5 rounded-lg py-1 transition-opacity hover:opacity-80"
          @click="goHome"
        >
          <div class="flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-brand text-brand-foreground shadow-sm">
            <svg class="h-4 w-4" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
              <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z" />
              <path d="M12 12l8-4.5" />
              <path d="M12 12v9" />
              <path d="M12 12L4 7.5" />
            </svg>
          </div>
          <span class="truncate text-base font-semibold tracking-tight text-foreground">
            {{ brandName }}
          </span>
        </button>

        <span class="h-4 w-px bg-[var(--hairline)]" />

        <span class="text-sm font-medium text-foreground">{{ t('accountCenter.brandLabel') }}</span>
      </div>

      <div class="flex items-center">
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <button
              type="button"
              class="flex h-9 w-9 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon transition-shadow hover:ring-2 hover:ring-[var(--hairline)]"
              :title="displayName"
              :aria-label="t('accountCenter.accountMenuAria')"
            >
              <Avatar class="h-9 w-9 rounded-xl">
                <AvatarImage v-if="avatarPreviewUrl" :src="avatarPreviewUrl" :alt="displayName" class="object-cover" />
                <AvatarFallback class="rounded-xl bg-accent-soft text-sm font-semibold text-pill-active-icon">
                  {{ avatarFallback }}
                </AvatarFallback>
              </Avatar>
            </button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-56 rounded-2xl border border-[var(--hairline)] bg-surface p-1.5 shadow-[var(--popover-shadow)]">
            <DropdownMenuLabel class="px-2.5 py-2">
              <div class="truncate text-sm font-semibold text-foreground">{{ displayName }}</div>
              <div v-if="displaySubtitle" class="truncate text-xs font-normal text-muted-foreground">
                {{ displaySubtitle }}
              </div>
            </DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem data-kubai-trigger class="text-destructive focus:text-destructive" @click="confirmLogout">
              <KubaiMenuIcon name="log-out" :size="16" surface="surface" class="mr-2" />
              {{ t('layout.header.logout') }}
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>

    <!-- 居中两栏主容器（独立滚动区） -->
    <div class="min-h-0 flex-1 overflow-y-auto">
      <main class="mx-auto flex w-full max-w-5xl flex-col gap-6 px-6 pt-4 pb-12 md:flex-row md:items-start md:gap-14 md:pt-8">
        <!-- 左侧极简悬浮导航 -->
        <nav :aria-label="t('accountCenter.navAria')" class="flex shrink-0 gap-1 overflow-x-auto md:sticky md:top-8 md:w-44 md:flex-col md:gap-1.5">
        <button
          v-for="tab in accountTabs"
          :key="tab.key"
          type="button"
          data-kubai-trigger
          class="flex shrink-0 items-center gap-3 rounded-xl px-3 py-2 text-sm transition-colors"
          :class="
            activeTab === tab.key
              ? 'font-medium text-pill-active-icon'
              : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
          "
          @click="setTab(tab.key)"
        >
          <KubaiMenuIcon
            :name="tab.icon"
            :size="18"
            :active="activeTab === tab.key"
            surface="canvas"
            :class="activeTab === tab.key ? 'text-pill-active-icon' : 'text-muted-foreground'"
          />
          <span>{{ tab.label }}</span>
        </button>
      </nav>

      <!-- 右侧内容区 -->
      <div class="min-w-0 max-w-2xl flex-1">
        <div v-if="activeTab === 'profile'">
          <BasicSetting
            :profile="profile"
            :avatar-preview-url="avatarPreviewUrl"
            :loading="loading"
            @refresh="loadProfile"
          />
        </div>
        <div v-else-if="activeTab === 'security'">
          <SafetySetting :profile="profile" @refresh="loadProfile" />
        </div>
        <div v-else>
          <AuthorizedApps />
        </div>
      </div>
      </main>
    </div>
  </div>
</template>
