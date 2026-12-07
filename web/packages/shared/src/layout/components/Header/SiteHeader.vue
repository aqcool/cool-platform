<script setup lang="ts">
import { computed, inject, onMounted, provide, ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { toast } from 'vue-sonner';
import {
  ArrowRight,
  ArrowUpRight,
  Check,
  ChevronDown,
} from 'lucide-vue-next';
import { KubaiIcon } from '../../../components/kubai-icons';
import { listTenants } from '@cool/api/polaris/v1/tenant';
import type { Tenant } from '@cool/api/types/polaris/v1/tenant';
import { Button } from '@cool/ui/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import Search from './Search.vue';
import ThemeSetting from '../../../components/ThemeSetting.vue';
import NavUser from '../../../components/NavUser.vue';
import { useGlobSetting } from '../../../composables/useGlobSetting';
import { APP_LAYOUT_CONFIG_KEY, type AppSwitcherItem } from '../../../settings/appConfig';
import { useI18nStore, availableLocales } from '../../../store/modules/i18n';
import { useUserStore } from '../../../store/modules/user';

const emit = defineEmits<{
  openMobileNav: [];
}>();

const { t } = useI18n();
const router = useRouter();
const i18nStore = useI18nStore();
const userStore = useUserStore();
const globSetting = useGlobSetting();
const layoutConfig = inject(APP_LAYOUT_CONFIG_KEY, {});
const { currentTenantId } = storeToRefs(userStore);

// 部分子页面通过 inject('reloadPage') 触发原地刷新，保留兼容提供者
provide('reloadPage', () => {
  window.location.reload();
});

const appSwitcherOpen = ref(false);
const tenantSwitcherOpen = ref(false);
const tenantKeyword = ref('');
const tenants = ref<Tenant[]>([]);
const loadingTenants = ref(false);
const switchingTenant = ref(false);

const locale = computed(() => i18nStore.getLocale());
const showLocaleSwitch = computed(() => Boolean(userStore.loginConfig?.i18n_switch));
const appSwitcherItems = computed(() => layoutConfig.appSwitcherItems || []);
const showTenantSelector = computed(() => userStore.isSuperAdmin);

const appDisplayName = computed(() => {
  if (layoutConfig.appName) return layoutConfig.appName;
  const title = userStore.loginConfig?.projectName || globSetting.title;
  return title === '加载中' ? 'Cool Platform' : title || 'Cool Platform';
});

const currentTenant = computed(() =>
  tenants.value.find((t) => Number(t.id) === currentTenantId.value)
);

const filteredTenants = computed(() => {
  const query = tenantKeyword.value.trim().toLowerCase();
  if (!query) return tenants.value;
  return tenants.value.filter(
    (t) =>
      (t.name || '').toLowerCase().includes(query) ||
      (t.slug || '').toLowerCase().includes(query)
  );
});

async function loadTenants() {
  if (loadingTenants.value) return;
  loadingTenants.value = true;
  try {
    const response = await listTenants({ page: 1, page_size: 100 });
    tenants.value = response.items || [];
  } catch {
  } finally {
    loadingTenants.value = false;
  }
}

async function selectTenant(tenantId: number) {
  if (switchingTenant.value || tenantId === currentTenantId.value) {
    tenantSwitcherOpen.value = false;
    return;
  }
  switchingTenant.value = true;
  try {
    await userStore.switchTenant(tenantId);
    tenantSwitcherOpen.value = false;
    window.location.reload();
  } catch (error: any) {
    toast.error(error?.message || t('layout.header.switchTenantFailed'));
  } finally {
    switchingTenant.value = false;
  }
}

function handleAppHomeClick() {
  if (layoutConfig.appHomeAction) {
    layoutConfig.appHomeAction();
    return;
  }
  void router.push(layoutConfig.homeUrl || '/');
}

function handleSwitchApp(item: AppSwitcherItem) {
  appSwitcherOpen.value = false;
  item.action();
}

function handleManageTenants() {
  tenantSwitcherOpen.value = false;
  layoutConfig.manageTenantsAction?.();
}

function localeSelect(key: unknown) {
  const next = String(key);
  if (!next || next === i18nStore.getLocale()) return;
  i18nStore.setLocale(next);
  toast.success(t('layout.header.languageSwitched'));
}

watch(tenantSwitcherOpen, (open) => {
  if (open) {
    tenantKeyword.value = '';
    if (tenants.value.length === 0) {
      void loadTenants();
    }
  }
});

watch(showTenantSelector, (val) => {
  if (val && tenants.value.length === 0) {
    void loadTenants();
  }
});

onMounted(() => {
  if (showTenantSelector.value) {
    void loadTenants();
  }
});
</script>

<template>
  <header class="relative z-30 flex h-14 shrink-0 items-center justify-between px-4 md:px-5">
    <!-- 左侧：九宫格应用切换 + 唯一品牌 Logo 与应用名 + 斜杠租户切换 -->
    <div class="flex min-w-0 items-center gap-1.5 sm:gap-2">
      <Button
        variant="ghost"
        size="icon"
        data-kubai-trigger
        class="h-8 w-8 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground md:hidden"
        :aria-label="t('layout.header.openNav')"
        @click="emit('openMobileNav')"
      >
        <KubaiIcon name="menu" :size="18" surface="canvas" />
      </Button>

      <Popover v-if="appSwitcherItems.length > 0" v-model:open="appSwitcherOpen">
        <PopoverTrigger as-child>
          <button
            type="button"
            class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
            :title="t('layout.header.switchAppTitle')"
            :aria-label="t('layout.header.switchApp')"
          >
            <svg class="h-[18px] w-[18px]" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
              <circle cx="5" cy="5" r="1.65" />
              <circle cx="12" cy="5" r="1.65" />
              <circle cx="19" cy="5" r="1.65" />
              <circle cx="5" cy="12" r="1.65" />
              <circle cx="12" cy="12" r="1.65" />
              <circle cx="19" cy="12" r="1.65" />
              <circle cx="5" cy="19" r="1.65" />
              <circle cx="12" cy="19" r="1.65" />
              <circle cx="19" cy="19" r="1.65" />
            </svg>
          </button>
        </PopoverTrigger>
        <PopoverContent
          align="start"
          :side-offset="8"
          class="w-[420px] max-w-[calc(100vw-2rem)] rounded-2xl border border-[var(--hairline)] bg-surface p-2.5 shadow-[var(--popover-shadow)]"
        >
          <div class="grid grid-cols-1 gap-1.5 sm:grid-cols-2">
            <button
              v-for="item in appSwitcherItems"
              :key="item.id"
              type="button"
              data-kubai-trigger
              class="flex items-center gap-3 rounded-xl p-2.5 text-left transition-colors hover:bg-surface-hover"
              @click="handleSwitchApp(item)"
            >
              <div
                class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl"
                :class="
                  item.current
                    ? 'bg-accent-soft text-pill-active-icon'
                    : 'bg-surface-hover text-foreground'
                "
              >
                <component
                  :is="item.icon"
                  :active="Boolean(item.current)"
                  :surface="item.current ? 'pill' : 'surface'"
                  class="h-[18px] w-[18px]"
                />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5">
                  <span class="truncate text-[13px] font-semibold text-foreground">{{ item.name }}</span>
                  <span
                    v-if="item.current"
                    class="shrink-0 rounded bg-accent-soft px-1.5 py-0.5 text-[10px] font-medium text-pill-active-icon"
                  >
                    {{ t('common.current') }}
                  </span>
                  <ArrowUpRight v-else-if="item.external" class="h-3 w-3 shrink-0 text-eyebrow" />
                </div>
                <p class="mt-0.5 truncate text-[11px] text-muted-foreground">{{ item.description }}</p>
              </div>
            </button>
          </div>
        </PopoverContent>
      </Popover>

      <!-- 唯一品牌 Logo + 当前应用名 -->
      <button
        type="button"
        class="flex min-w-0 items-center gap-2 rounded-lg px-1.5 py-1 transition-colors hover:bg-surface-hover"
        @click="handleAppHomeClick"
      >
        <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-brand text-brand-foreground">
          <svg class="h-3.5 w-3.5" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" aria-hidden="true">
            <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z" />
            <path d="M12 12l8-4.5" />
            <path d="M12 12v9" />
            <path d="M12 12L4 7.5" />
          </svg>
        </div>
        <span class="truncate text-[14px] font-semibold tracking-tight text-foreground">
          {{ appDisplayName }}
        </span>
      </button>

      <!-- 斜杠租户切换（仅超管可切换） -->
      <template v-if="showTenantSelector">
        <span class="select-none text-sm text-eyebrow">/</span>

        <Popover v-model:open="tenantSwitcherOpen">
          <PopoverTrigger as-child>
            <button
              type="button"
              class="flex h-8 max-w-[180px] items-center gap-1 rounded-lg px-2 text-[13px] font-medium text-foreground transition-colors hover:bg-surface-hover sm:max-w-[220px]"
            >
              <span class="truncate">{{ currentTenant?.name || t('layout.header.switchTenant') }}</span>
              <ChevronDown class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            </button>
          </PopoverTrigger>
          <PopoverContent
            align="start"
            :side-offset="8"
            class="w-64 rounded-2xl border border-[var(--hairline)] bg-surface p-2 shadow-[var(--popover-shadow)]"
          >
            <div class="mb-1.5 px-1">
              <div class="flex items-center gap-2 rounded-xl border border-[var(--hairline)] bg-transparent px-2.5 py-1.5">
                <KubaiIcon name="search" :size="15" surface="surface" trigger="none" class="text-eyebrow" />
                <input
                  v-model="tenantKeyword"
                  type="text"
                  :placeholder="t('layout.header.searchTenant')"
                  class="w-full bg-transparent text-xs text-foreground outline-none placeholder:text-muted-foreground"
                />
              </div>
            </div>

            <div class="max-h-56 space-y-0.5 overflow-y-auto">
              <div v-if="loadingTenants && tenants.length === 0" class="px-2.5 py-3 text-center text-xs text-muted-foreground">
                {{ t('layout.header.loadingTenants') }}
              </div>
              <div v-else-if="filteredTenants.length === 0" class="px-2.5 py-3 text-center text-xs text-muted-foreground">
                {{ t('layout.header.noTenantMatch') }}
              </div>
              <button
                v-for="tenant in filteredTenants"
                :key="tenant.id"
                type="button"
                :disabled="switchingTenant"
                class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs transition-colors"
                :class="
                  Number(tenant.id) === currentTenantId
                    ? 'bg-accent-soft font-semibold text-pill-active-icon'
                    : 'text-foreground hover:bg-surface-hover'
                "
                @click="selectTenant(Number(tenant.id))"
              >
                <div class="min-w-0">
                  <div class="truncate">{{ tenant.name }}</div>
                  <div class="truncate text-[11px] font-normal text-muted-foreground">{{ tenant.slug }}</div>
                </div>
                <Check v-if="Number(tenant.id) === currentTenantId" class="h-3.5 w-3.5 shrink-0" />
              </button>
            </div>

            <div v-if="layoutConfig.manageTenantsAction" class="mt-2 border-t border-[var(--hairline)] pt-1.5">
              <button
                type="button"
                class="flex w-full items-center justify-between rounded-xl px-2.5 py-1.5 text-xs text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
                @click="handleManageTenants"
              >
                <span>{{ t('layout.header.manageTenants') }}</span>
                <ArrowRight class="h-3 w-3" />
              </button>
            </div>
          </PopoverContent>
        </Popover>
      </template>
    </div>

    <!-- 右侧：搜索 + 站内消息 + 语言 + 3 配色 & 亮暗模式 + 头像 -->
    <div class="flex shrink-0 items-center gap-1 sm:gap-1.5">
      <Search variant="icon" />

      <slot name="header-actions" />

      <DropdownMenu v-if="showLocaleSwitch">
        <DropdownMenuTrigger as-child>
          <Button
            variant="ghost"
            size="icon"
            data-kubai-trigger
            :title="t('layout.header.switchLanguage')"
            :aria-label="t('layout.header.switchLanguage')"
            class="h-8 w-8 rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
          >
            <KubaiIcon name="globe" :size="18" surface="canvas" />
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" class="z-50 w-48">
          <DropdownMenuLabel>{{ t('layout.header.language') }}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuRadioGroup :model-value="locale" @update:model-value="localeSelect($event)">
            <DropdownMenuRadioItem
              v-for="item in availableLocales"
              :key="item.key"
              :value="item.key"
              class="gap-3"
            >
              <span
                class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-[10px] font-semibold text-white"
                :style="{ backgroundColor: item.color }"
              >
                {{ item.abbr }}
              </span>
              <span>{{ item.label }}</span>
            </DropdownMenuRadioItem>
          </DropdownMenuRadioGroup>
        </DropdownMenuContent>
      </DropdownMenu>

      <ThemeSetting />
      <NavUser variant="header" />
    </div>
  </header>
</template>
