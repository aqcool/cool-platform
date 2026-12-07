<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { storeToRefs } from "pinia";
import { toast } from "vue-sonner";
import {
  ArrowRight,
  ArrowUpRight,
  Check,
  ChevronDown,
  X,
} from "lucide-vue-next";
import {
  createKubaiMenuIcon,
  KubaiMenuIcon,
  type KubaiMenuIconName,
} from "@cool/shared/components/kubai-icons";
import { listTenants } from "@cool/api/polaris/v1/tenant";
import type { Tenant } from "@cool/api/types/polaris/v1/tenant";
import { Avatar, AvatarFallback, AvatarImage } from "@cool/ui/components/ui/avatar";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cool/ui/components/ui/alert-dialog";
import { Popover, PopoverContent, PopoverTrigger } from "@cool/ui/components/ui/popover";
import { Sheet, SheetContent, SheetHeader, SheetTitle } from "@cool/ui/components/ui/sheet";
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from "@cool/ui/components/ui/tooltip";
import ThemeSetting from "@cool/shared/components/ThemeSetting.vue";
import { useLogout } from "@cool/shared/composables/useLogout";
import { usePermission } from "@cool/shared/composables/usePermission";
import { useLoadingBar } from "@cool/ui/composables/useLoadingBar";
import { APP_LAYOUT_CONFIG_KEY, type AppSwitcherItem } from "@cool/shared/settings/appConfig";
import {
  CONTENT_FIXED_MAX_WIDTH_CLASS,
  normalizeContentWidth,
} from "@cool/shared/settings/projectSetting";
import { useAsyncRouteStore } from "@cool/shared/store/modules/asyncRoute";
import { useProjectSettingStore } from "@cool/shared/store/modules/projectSetting";
import { useUserStore } from "@cool/shared/store/modules/user";
import { getPlatformUrl } from "@/auth/oidc";
import { useMindcoreSessions, type RecentSessionItem } from "@/composables/useMindcoreSessions";
import MindcoreSearchDialog from "./MindcoreSearchDialog.vue";

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const asyncRouteStore = useAsyncRouteStore();
const settingStore = useProjectSettingStore();
const { confirmLogout } = useLogout();
const { hasPermission } = usePermission();
const {
  recentSessions,
  loading: sessionsLoading,
  activeSessionId,
  loadSessions,
  removeSession,
  resolveDefaultAgentId,
} = useMindcoreSessions();

const { currentTenantId } = storeToRefs(userStore);

const sidebarCollapsed = ref(false);
const mobileNavOpen = ref(false);
const searchOpen = ref(false);
const appSwitcherOpen = ref(false);
const tenantSwitcherOpen = ref(false);
const userMenuOpen = ref(false);
const tenantKeyword = ref("");
const tenants = ref<Tenant[]>([]);
const loadingTenants = ref(false);
const switchingTenant = ref(false);
const deleteDialogOpen = ref(false);
const pendingDelete = ref<RecentSessionItem | null>(null);

const keepAliveComponents = computed(() => asyncRouteStore.keepAliveComponents);
const isFramelessCanvas = computed(() => Boolean(route.meta?.framelessCanvas));
const isFullBleedCanvas = computed(
  () =>
    Boolean(route.meta?.fullBleed) ||
    route.name === "WorkspaceHome" ||
    route.name === "WorkspaceAgentChat"
);
// 全屏画布（对话舞台、工作流编辑器）与三栏智能体 IDE 保持全宽，其余业务管理页跟随全局内容宽度模式
const isFixedWidth = computed(
  () =>
    normalizeContentWidth(settingStore.contentWidth) === "fixed" &&
    !isFullBleedCanvas.value &&
    route.name !== "AgentEdit"
);
const pageTitle = computed(() => String(route.meta?.title || ""));
const hidePageHeader = computed(() => Boolean(route.meta?.hidePageHeader));
const viewKey = computed(() =>
  route.name === "WorkspaceAgentChat" ? "WorkspaceAgentChat" : route.fullPath
);

const showTenantSelector = computed(() => userStore.isSuperAdmin);
const currentTenant = computed(() =>
  tenants.value.find((t) => Number(t.id) === currentTenantId.value)
);
const currentTenantLabel = computed(
  () => currentTenant.value?.slug || currentTenant.value?.name || "master"
);
const filteredTenants = computed(() => {
  const query = tenantKeyword.value.trim().toLowerCase();
  if (!query) return tenants.value;
  return tenants.value.filter(
    (t) =>
      (t.name || "").toLowerCase().includes(query) ||
      (t.slug || "").toLowerCase().includes(query)
  );
});

const currentUser = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || "用户",
  subtitle: userStore.info?.email || userStore.info?.username || "",
  avatar: userStore.info?.avatar || "",
}));
const avatarFallback = computed(() => currentUser.value.name.charAt(0).toUpperCase() || "U");

/** 仅在对话舞台展示最近会话，切换至应用中心、智能中枢菜单或个人空间时自动隐藏 */
const showRecentSessions = computed(
  () => route.name === "WorkspaceHome" || route.name === "WorkspaceAgentChat"
);

const currentActiveSessionId = computed(
  () => String(route.query.session_id || activeSessionId.value || "")
);

const studioNavItems: Array<{
  key: string;
  label: string;
  to: string;
  icon: KubaiMenuIconName;
  permissions: string[];
  active: () => boolean;
}> = [
  {
    key: "develop",
    label: "项目管理",
    to: "/mindcore/develop",
    icon: "workflow",
    permissions: ["mindcore.agent.list_agents"],
    active: () =>
      route.path.startsWith("/mindcore/develop") || route.path.startsWith("/mindcore/agents/"),
  },
  {
    key: "knowledge",
    label: "知识管理",
    to: "/mindcore/knowledge",
    icon: "book-open",
    permissions: ["mindcore.knowledge.list_knowledges"],
    active: () =>
      route.path.startsWith("/mindcore/knowledge") ||
      route.path.startsWith("/mindcore/library/knowledge"),
  },
  {
    key: "tools",
    label: "能力管理",
    to: "/mindcore/library",
    icon: "cpu",
    permissions: [
      "mindcore.workflow.list_workflows",
      "mindcore.database.list_databases",
      "mindcore.plugin.list_plugins",
      "mindcore.prompt_template.list_prompt_templates",
      "mindcore.skill.list_skills",
    ],
    active: () =>
      route.path.startsWith("/mindcore/library") &&
      !route.path.startsWith("/mindcore/library/knowledge"),
  },
  {
    key: "evaluation",
    label: "评测中心",
    to: "/mindcore/evaluation",
    icon: "clipboard-check",
    permissions: ["mindcore.evaluation.list_evaluation_sets"],
    active: () => route.path.startsWith("/mindcore/evaluation"),
  },
  {
    key: "integrations",
    label: "集成管理",
    to: "/mindcore/integrations",
    icon: "plug",
    permissions: ["mindcore.integration.list_integrations"],
    active: () => route.path.startsWith("/mindcore/integrations"),
  },
];

const visibleStudioItems = computed(() =>
  studioNavItems.filter((item) => hasPermission(item.permissions))
);

function openPlatform(path = "/") {
  window.open(getPlatformUrl(path), "_blank", "noopener");
}

const appSwitcherItems: AppSwitcherItem[] = [
  {
    id: "platform",
    name: "Cool Platform",
    description: "身份认证与平台控制台",
    icon: createKubaiMenuIcon("layers"),
    external: true,
    action: () => openPlatform("/overview/index"),
  },
  {
    id: "mindcore",
    name: "MindCore",
    description: "智能应用与智能中枢",
    icon: createKubaiMenuIcon("brain"),
    current: true,
    action: () => void goNewChat(),
  },
];

provide("reloadPage", () => {
  window.location.reload();
});

provide(APP_LAYOUT_CONFIG_KEY, {
  homeUrl: "/workspace",
  appName: "MindCore",
  appHomeAction: () => {
    void goNewChat();
  },
  appSwitcherTitle: "Cool Platform 生态",
  appSwitcherSubtitle: "OIDC 单点直达",
  appSwitcherItems,
  manageTenantsAction: () => openPlatform("/core/tenant"),
  accountSettingsAction: () => openPlatform("/account/profile"),
  accountMenuItems: [
    {
      label: "个人空间",
      icon: createKubaiMenuIcon("folder-open"),
      action: () => navigateTo("/workspace/space"),
    },
    {
      label: "账户中心",
      icon: createKubaiMenuIcon("user-round"),
      action: () => openPlatform("/account/profile"),
      external: true,
    },
  ],
});

function setKeepAlive(currentRoute: any) {
  if (!currentRoute?.meta?.keepAlive) return;
  const matched = router.currentRoute.value.matched;
  const comp = matched.at(-1)?.components?.default as { name?: string; __name?: string } | undefined;
  const currentName = comp?.name || comp?.__name;
  if (!currentName || currentRoute.name === undefined) return;
  if (!keepAliveComponents.value.includes(currentName)) {
    asyncRouteStore.keepAliveComponents.push(currentName);
  }
}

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
    toast.error(error?.message || "切换租户失败");
  } finally {
    switchingTenant.value = false;
  }
}

function handleSwitchApp(item: AppSwitcherItem) {
  appSwitcherOpen.value = false;
  item.action();
}

function handleManageTenants() {
  tenantSwitcherOpen.value = false;
  openPlatform("/core/tenant");
}

function navigateTo(path: string) {
  mobileNavOpen.value = false;
  userMenuOpen.value = false;
  void router.push(path);
}

function goNewChat() {
  mobileNavOpen.value = false;
  void router.push({ path: "/workspace", query: { new: String(Date.now()) } });
}

async function openRecentSession(item: RecentSessionItem) {
  mobileNavOpen.value = false;
  const targetAgent = item.agentId || (await resolveDefaultAgentId());
  if (!targetAgent) {
    void router.push({ name: "WorkspaceApps" });
    return;
  }
  void router.push({
    name: "WorkspaceAgentChat",
    params: { agentId: String(targetAgent) },
    query: { session_id: item.id },
  });
}

function requestDeleteSession(item: RecentSessionItem) {
  pendingDelete.value = item;
  deleteDialogOpen.value = true;
}

async function confirmDeleteSession() {
  const target = pendingDelete.value;
  pendingDelete.value = null;
  if (!target) return;
  const wasActive = target.id === currentActiveSessionId.value;
  try {
    const ok = await removeSession(target.id);
    if (!ok) return;
    toast.success("已删除会话");
    if (wasActive) {
      const next = recentSessions.value[0];
      if (next) await openRecentSession(next);
      else goNewChat();
    }
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "删除会话失败");
  }
}

function handleGlobalKeydown(event: KeyboardEvent) {
  if ((event.metaKey || event.ctrlKey) && event.key.toLowerCase() === "k") {
    event.preventDefault();
    appSwitcherOpen.value = false;
    tenantSwitcherOpen.value = false;
    userMenuOpen.value = false;
    searchOpen.value = !searchOpen.value;
  }
}

watch(tenantSwitcherOpen, (open) => {
  if (open) {
    tenantKeyword.value = "";
    if (tenants.value.length === 0) void loadTenants();
  }
});

watch(showTenantSelector, (val) => {
  if (val && tenants.value.length === 0) void loadTenants();
});

onMounted(() => {
  if (showTenantSelector.value) void loadTenants();
  void loadSessions().catch(() => undefined);
  window.addEventListener("keydown", handleGlobalKeydown);
  (window as any)["$loading"] = useLoadingBar();
  (window as any)["$loading"]?.finish();
});

onUnmounted(() => {
  window.removeEventListener("keydown", handleGlobalKeydown);
});
</script>

<template>
  <div class="flex h-svh overflow-hidden bg-canvas text-foreground transition-colors duration-200">
    <!-- 桌面端融背景全高可折叠左侧栏 -->
    <aside
      class="hidden shrink-0 flex-col min-h-0 relative z-30 bg-transparent transition-[width] duration-200 ease-out md:flex"
      :class="sidebarCollapsed ? 'w-[60px] px-2 pb-2.5 pt-2' : 'w-[248px] px-2.5 pb-2.5 pt-2'"
    >
      <!-- 1. 顶部品牌 + IAM 风格行内租户 + 侧栏折叠 -->
      <div class="flex shrink-0 flex-col gap-1.5">
        <div
          class="flex min-h-[30px] items-center gap-1.5"
          :class="sidebarCollapsed ? 'justify-center' : 'justify-between'"
        >
          <div
            class="flex min-w-0 items-center gap-px"
            :class="sidebarCollapsed ? 'justify-center' : 'flex-1'"
          >
            <!-- 九宫格应用切换 -->
            <Popover v-if="!sidebarCollapsed" v-model:open="appSwitcherOpen">
              <PopoverTrigger as-child>
                <button
                  type="button"
                  class="flex size-7 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
                  title="切换应用（Cool Platform 生态）"
                  aria-label="切换应用"
                >
                  <svg class="size-[15px]" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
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
                class="w-[264px] rounded-2xl border border-[var(--hairline)] bg-popover p-2 shadow-[var(--popover-shadow)]"
              >
                <div class="px-2 py-1 text-[11px] font-medium text-eyebrow">Cool Platform 生态</div>
                <div class="mt-0.5 space-y-0.5">
                  <button
                    v-for="item in appSwitcherItems"
                    :key="item.id"
                    type="button"
                    class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left transition-colors"
                    :class="item.current ? 'bg-accent-soft text-pill-active-icon' : 'hover:bg-surface-hover'"
                    @click="handleSwitchApp(item)"
                  >
                    <div class="min-w-0">
                      <div class="truncate text-[13px] font-semibold text-foreground">{{ item.name }}</div>
                      <div class="truncate text-[11px] text-muted-foreground">{{ item.description }}</div>
                    </div>
                    <span
                      v-if="item.current"
                      class="shrink-0 rounded-md bg-accent-soft px-1.5 py-0.5 text-[10px] font-medium text-pill-active-icon"
                    >
                      当前
                    </span>
                    <ArrowUpRight v-else class="size-3.5 shrink-0 text-eyebrow" />
                  </button>
                </div>
              </PopoverContent>
            </Popover>

            <!-- MindCore 品牌 -->
            <button
              type="button"
              class="flex shrink-0 items-center gap-1.5 rounded-lg font-semibold tracking-tight transition-colors hover:bg-surface-hover"
              :class="sidebarCollapsed ? 'h-[30px] w-[34px] justify-center p-0' : 'h-7 px-1 text-[13.5px]'"
              title="新建对话首页"
              @click="goNewChat"
            >
              <span
                class="flex shrink-0 items-center justify-center bg-brand text-brand-foreground shadow-xs"
                :class="sidebarCollapsed ? 'size-6 rounded-[7px]' : 'size-5 rounded-[6px]'"
              >
                <svg
                  :class="sidebarCollapsed ? 'size-3' : 'size-[11px]'"
                  viewBox="0 0 24 24"
                  fill="none"
                  stroke="currentColor"
                  stroke-width="2.2"
                  stroke-linecap="round"
                  stroke-linejoin="round"
                  aria-hidden="true"
                >
                  <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z" />
                  <path d="M12 12l8-4.5" />
                  <path d="M12 12v9" />
                  <path d="M12 12L4 7.5" />
                </svg>
              </span>
              <span v-if="!sidebarCollapsed">MindCore</span>
            </button>

            <!-- IAM 风格行内租户切换 -->
            <template v-if="showTenantSelector && !sidebarCollapsed">
              <span class="mx-px select-none text-xs text-muted-foreground/65">/</span>
              <Popover v-model:open="tenantSwitcherOpen">
                <PopoverTrigger as-child>
                  <button
                    type="button"
                    class="flex h-7 min-w-0 items-center gap-1 rounded-lg px-1 text-xs font-medium text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
                    title="切换租户"
                  >
                    <span class="max-w-[78px] truncate">{{ currentTenantLabel }}</span>
                    <ChevronDown class="size-3 shrink-0" />
                  </button>
                </PopoverTrigger>
                <PopoverContent
                  align="start"
                  :side-offset="8"
                  class="w-60 rounded-2xl border border-[var(--hairline)] bg-popover p-2 shadow-[var(--popover-shadow)]"
                >
                  <div class="mb-1.5 px-1">
                    <div class="flex items-center gap-2 rounded-xl border border-[var(--hairline)] px-2.5 py-1.5">
                      <KubaiMenuIcon name="search" :size="15" surface="surface" trigger="none" class="text-eyebrow" />
                      <input
                        v-model="tenantKeyword"
                        type="text"
                        placeholder="搜索租户..."
                        class="w-full bg-transparent text-xs text-foreground outline-none placeholder:text-muted-foreground"
                      />
                    </div>
                  </div>
                  <div class="max-h-56 space-y-0.5 overflow-y-auto">
                    <div
                      v-if="loadingTenants && tenants.length === 0"
                      class="px-2.5 py-3 text-center text-xs text-muted-foreground"
                    >
                      正在加载租户...
                    </div>
                    <div
                      v-else-if="filteredTenants.length === 0"
                      class="px-2.5 py-3 text-center text-xs text-muted-foreground"
                    >
                      未找到匹配的租户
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
                        <div class="truncate text-[11px] font-normal text-muted-foreground">
                          {{ tenant.slug }}
                        </div>
                      </div>
                      <Check v-if="Number(tenant.id) === currentTenantId" class="size-3.5 shrink-0" />
                    </button>
                  </div>
                  <div class="mt-2 pt-1.5">
                    <button
                      type="button"
                      class="flex w-full items-center justify-between rounded-xl px-2.5 py-1.5 text-xs text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
                      @click="handleManageTenants"
                    >
                      <span>管理租户</span>
                      <ArrowRight class="size-3" />
                    </button>
                  </div>
                </PopoverContent>
              </Popover>
            </template>
          </div>

          <button
            v-if="!sidebarCollapsed"
            type="button"
            data-kubai-trigger
            class="-mr-2 flex size-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
            title="收起侧栏"
            aria-label="收起侧栏"
            @click="sidebarCollapsed = true"
          >
            <KubaiMenuIcon name="sidebar" :size="18" surface="canvas" />
          </button>
        </div>
      </div>

      <!-- 2. 搜索对话 + 新建对话（融背景无框） -->
      <div v-if="!sidebarCollapsed" class="mt-3 flex shrink-0 flex-col gap-1">
        <button
          type="button"
          data-kubai-trigger
          class="group flex h-10 w-full items-center justify-between gap-3 rounded-lg px-3 text-[14px] leading-none text-foreground/80 transition-colors duration-150 hover:bg-surface-hover hover:text-foreground"
          title="搜索对话与资源 (⌘K)"
          @click="searchOpen = true"
        >
          <span class="flex min-w-0 items-center gap-3">
            <KubaiMenuIcon
              name="search"
              :size="18"
              surface="canvas"
              class="text-muted-foreground group-hover:text-foreground"
            />
            <span class="truncate">搜索对话</span>
          </span>
          <span class="shrink-0 font-mono text-[11px] leading-none text-muted-foreground opacity-60">
            ⌘K
          </span>
        </button>

        <button
          type="button"
          data-kubai-trigger
          class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none font-medium text-foreground transition-colors duration-150 hover:bg-surface-hover active:scale-[0.99]"
          title="新建对话"
          @click="goNewChat"
        >
          <KubaiMenuIcon
            name="square-pen"
            :size="18"
            variant="solid-tint"
            surface="canvas"
            :stroke-width="1.9"
            class="text-pill-active-icon"
          />
          <span class="truncate">新建对话</span>
        </button>
      </div>

      <!-- 3. 应用中心（与上方动作区保留清晰间距） -->
      <div
        class="flex shrink-0 flex-col gap-1"
        :class="sidebarCollapsed ? 'mt-3.5 items-center' : 'mt-4'"
      >
        <TooltipProvider>
          <Tooltip v-if="sidebarCollapsed">
            <TooltipTrigger as-child>
              <button
                type="button"
                data-kubai-trigger
                class="flex size-10 items-center justify-center rounded-lg transition-colors duration-150"
                :class="
                  route.path.startsWith('/workspace/apps')
                    ? 'bg-pill-active text-pill-active-icon'
                    : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                "
                aria-label="应用中心"
                @click="navigateTo('/workspace/apps')"
              >
                <KubaiMenuIcon
                  name="layout-grid"
                  :size="18"
                  :active="route.path.startsWith('/workspace/apps')"
                />
              </button>
            </TooltipTrigger>
            <TooltipContent side="right">应用中心</TooltipContent>
          </Tooltip>
          <button
            v-else
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
            :class="
              route.path.startsWith('/workspace/apps')
                ? 'bg-pill-active font-medium text-pill-active-foreground'
                : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
            "
            @click="navigateTo('/workspace/apps')"
          >
            <KubaiMenuIcon
              name="layout-grid"
              :size="18"
              :active="route.path.startsWith('/workspace/apps')"
              :class="
                route.path.startsWith('/workspace/apps')
                  ? 'text-pill-active-icon'
                  : 'text-muted-foreground group-hover:text-foreground'
              "
            />
            <span class="truncate">应用中心</span>
          </button>
        </TooltipProvider>
      </div>

      <!-- 4. 智能中枢（4 字主导航） -->
      <div
        v-if="visibleStudioItems.length > 0"
        class="flex shrink-0 flex-col gap-1"
        :class="sidebarCollapsed ? 'mt-1 items-center' : 'mt-4'"
      >
        <div
          v-if="!sidebarCollapsed"
          class="mb-1 px-3 text-[12px] font-medium text-eyebrow"
        >
          智能中枢
        </div>
        <TooltipProvider>
          <template v-for="item in visibleStudioItems" :key="item.key">
            <Tooltip v-if="sidebarCollapsed">
              <TooltipTrigger as-child>
                <button
                  type="button"
                  data-kubai-trigger
                  class="flex size-10 items-center justify-center rounded-lg transition-colors duration-150"
                  :class="
                    item.active()
                      ? 'bg-pill-active text-pill-active-icon'
                      : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                  "
                  :aria-label="item.label"
                  @click="navigateTo(item.to)"
                >
                  <KubaiMenuIcon :name="item.icon" :size="18" :active="item.active()" />
                </button>
              </TooltipTrigger>
              <TooltipContent side="right">{{ item.label }}</TooltipContent>
            </Tooltip>
            <button
              v-else
              type="button"
              data-kubai-trigger
              class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
              :class="
                item.active()
                  ? 'bg-pill-active font-medium text-pill-active-foreground'
                  : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
              "
              @click="navigateTo(item.to)"
            >
              <KubaiMenuIcon
                :name="item.icon"
                :size="18"
                :active="item.active()"
                :class="
                  item.active()
                    ? 'text-pill-active-icon'
                    : 'text-muted-foreground group-hover:text-foreground'
                "
              />
              <span class="truncate">{{ item.label }}</span>
            </button>
          </template>
        </TooltipProvider>
      </div>

      <!-- 5. 最近会话（仅在对话视图显示，切换菜单自动收起） -->
      <div
        v-if="!sidebarCollapsed && showRecentSessions"
        class="mt-4 flex min-h-0 flex-1 flex-col overflow-hidden"
      >
        <div class="mb-1 px-3 text-[12px] font-medium text-eyebrow">
          最近会话
        </div>
        <div class="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto pb-3 pr-0.5">
          <div v-if="sessionsLoading && recentSessions.length === 0" class="px-2.5 py-2 text-xs text-muted-foreground">
            正在加载...
          </div>
          <div v-else-if="recentSessions.length === 0" class="px-2.5 py-2 text-xs text-muted-foreground">
            暂无会话记录
          </div>
          <div
            v-for="item in recentSessions"
            v-else
            :key="item.id"
            class="group flex h-[33px] shrink-0 items-center justify-between gap-1 rounded-[9px] pl-2.5 pr-1.5 transition-colors"
            :class="
              item.id === currentActiveSessionId
                ? 'bg-accent-soft font-semibold text-pill-active-icon'
                : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
            "
          >
            <button
              type="button"
              class="min-w-0 flex-1 truncate text-left text-[12.5px]"
              :title="item.title"
              @click="openRecentSession(item)"
            >
              {{ item.title }}
            </button>
            <button
              type="button"
              class="flex size-5 shrink-0 items-center justify-center rounded-md opacity-0 transition-opacity hover:bg-surface hover:text-foreground group-hover:opacity-100 focus-visible:opacity-100"
              title="删除会话"
              aria-label="删除会话"
              @click.stop="requestDeleteSession(item)"
            >
              <X class="size-3" />
            </button>
          </div>
        </div>
      </div>

      <!-- 6. 底部锚定用户头像菜单 + 主题配色切换 -->
      <div
        class="mt-auto flex shrink-0 pt-2"
        :class="sidebarCollapsed ? 'flex-col items-center gap-2' : 'items-center justify-between gap-1.5'"
      >
        <Popover v-model:open="userMenuOpen">
          <PopoverTrigger as-child>
            <button
              type="button"
              class="flex items-center gap-2 rounded-xl text-left transition-colors hover:bg-surface-hover"
              :class="sidebarCollapsed ? 'size-[38px] justify-center p-0' : 'h-10 min-w-0 flex-1 px-1.5'"
              :title="currentUser.name"
              aria-label="当前账户"
            >
              <Avatar class="size-[30px] shrink-0 rounded-full ring-2 ring-canvas">
                <AvatarImage v-if="currentUser.avatar" :src="currentUser.avatar" :alt="currentUser.name" />
                <AvatarFallback class="rounded-full bg-brand text-xs font-semibold text-brand-foreground">
                  {{ avatarFallback }}
                </AvatarFallback>
              </Avatar>
              <div v-if="!sidebarCollapsed" class="min-w-0 flex-1 leading-tight">
                <div class="truncate text-[12.5px] font-semibold text-foreground">{{ currentUser.name }}</div>
                <div v-if="currentUser.subtitle" class="truncate text-[11px] text-muted-foreground">
                  {{ currentUser.subtitle }}
                </div>
              </div>
            </button>
          </PopoverTrigger>
          <PopoverContent
            side="top"
            align="start"
            :side-offset="10"
            class="w-56 rounded-2xl border border-[var(--hairline)] bg-popover p-2 shadow-[var(--popover-shadow)]"
          >
            <div class="px-2 py-1.5 leading-tight">
              <div class="truncate text-[13px] font-semibold text-foreground">{{ currentUser.name }}</div>
              <div v-if="currentUser.subtitle" class="mt-0.5 truncate text-[11px] text-muted-foreground">
                {{ currentUser.subtitle }}
              </div>
            </div>
            <div class="my-1.5 border-t border-[var(--hairline)]" />
            <div class="space-y-0.5">
              <button
                type="button"
                data-kubai-trigger
                class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-left text-xs transition-colors"
                :class="
                  route.path.startsWith('/workspace/space')
                    ? 'bg-accent-soft font-semibold text-pill-active-icon'
                    : 'text-foreground hover:bg-surface-hover'
                "
                @click="navigateTo('/workspace/space')"
              >
                <KubaiMenuIcon
                  name="folder-open"
                  :size="16"
                  :active="route.path.startsWith('/workspace/space')"
                  :surface="route.path.startsWith('/workspace/space') ? 'pill' : 'surface'"
                  :class="route.path.startsWith('/workspace/space') ? '' : 'text-muted-foreground'"
                />
                <span>个人空间</span>
              </button>
              <button
                type="button"
                data-kubai-trigger
                class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs text-foreground transition-colors hover:bg-surface-hover"
                @click="userMenuOpen = false; openPlatform('/account/profile')"
              >
                <span class="flex items-center gap-2">
                  <KubaiMenuIcon
                    name="user-round"
                    :size="16"
                    surface="surface"
                    class="text-muted-foreground"
                  />
                  <span>账户中心</span>
                </span>
                <ArrowUpRight class="size-3 text-eyebrow" />
              </button>
            </div>
            <div class="my-1.5 border-t border-[var(--hairline)]" />
            <button
              type="button"
              data-kubai-trigger
              class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-left text-xs text-destructive transition-colors hover:bg-destructive/10"
              @click="userMenuOpen = false; confirmLogout()"
            >
              <KubaiMenuIcon name="log-out" :size="16" surface="surface" />
              <span>退出登录</span>
            </button>
          </PopoverContent>
        </Popover>

        <ThemeSetting />
      </div>
    </aside>

    <!-- 右侧全高主工作区 -->
    <div class="flex min-w-0 min-h-0 flex-1 flex-col overflow-hidden bg-canvas">
      <!-- 移动端顶栏 -->
      <header class="flex h-12 shrink-0 items-center justify-between px-3 md:hidden">
        <div class="flex items-center gap-2">
          <button
            type="button"
            data-kubai-trigger
            class="flex size-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-surface-hover hover:text-foreground"
            aria-label="打开菜单"
            @click="mobileNavOpen = true"
          >
            <KubaiMenuIcon name="menu" :size="18" surface="canvas" />
          </button>
          <button
            type="button"
            class="flex items-center gap-1.5 text-sm font-semibold"
            @click="goNewChat"
          >
            <span class="flex size-5 items-center justify-center rounded-[6px] bg-brand text-brand-foreground">
              <svg class="size-[11px]" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2">
                <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z" />
                <path d="M12 12l8-4.5" />
                <path d="M12 12v9" />
                <path d="M12 12L4 7.5" />
              </svg>
            </span>
            <span>MindCore</span>
          </button>
        </div>

        <div class="flex items-center gap-1">
          <button
            type="button"
            data-kubai-trigger
            class="flex h-8 items-center gap-1.5 rounded-lg px-2 text-xs font-medium text-foreground hover:bg-surface-hover"
            @click="goNewChat"
          >
            <KubaiMenuIcon
              name="square-pen"
              :size="16"
              variant="solid-tint"
              surface="canvas"
              :stroke-width="1.9"
              class="text-pill-active-icon"
            />
            <span>新建对话</span>
          </button>
          <ThemeSetting />
        </div>
      </header>

      <!-- 侧栏折叠后呈现在右侧画布左上的融合控制栏 -->
      <div
        v-if="sidebarCollapsed"
        class="hidden shrink-0 items-center gap-1 pb-1 pl-1 pr-2 pt-2 md:flex"
      >
        <button
          type="button"
          data-kubai-trigger
          class="flex size-8 items-center justify-center rounded-lg text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
          title="展开侧栏"
          aria-label="展开侧栏"
          @click="sidebarCollapsed = false"
        >
          <KubaiMenuIcon name="sidebar" :size="18" surface="canvas" />
        </button>
        <button
          type="button"
          data-kubai-trigger
          class="flex h-8 items-center gap-2 rounded-lg px-2.5 text-[14px] font-medium text-muted-foreground transition-colors hover:bg-surface-hover hover:text-foreground"
          title="新建对话"
          @click="goNewChat"
        >
          <KubaiMenuIcon
            name="square-pen"
            :size="18"
            variant="solid-tint"
            surface="canvas"
            :stroke-width="1.9"
            class="text-pill-active-icon"
          />
          <span>新建对话</span>
        </button>
      </div>

      <!-- 主路由渲染区：对话舞台与全屏画布编辑器贴边全铺，业务管理页由壳层统一输出 IAM 风格外边距 -->
      <main
        :class="[
          'flex min-h-0 flex-1 flex-col overflow-hidden',
          !isFullBleedCanvas &&
            (sidebarCollapsed
              ? 'px-4 pb-4 pt-1 md:px-6 md:pb-6'
              : 'px-4 pb-4 pt-4 md:px-6 md:pb-6 md:pt-5'),
        ]"
      >
        <div
          :class="[
            'flex min-h-0 w-full flex-1 flex-col',
            isFixedWidth && CONTENT_FIXED_MAX_WIDTH_CLASS,
          ]"
        >
          <div
            v-if="!isFramelessCanvas && !hidePageHeader && pageTitle"
            class="mb-4 shrink-0"
          >
            <h1 class="text-2xl font-semibold tracking-tight text-foreground">{{ pageTitle }}</h1>
          </div>

          <div
            :class="
              isFramelessCanvas
                ? 'flex min-h-0 flex-1 flex-col overflow-hidden'
                : 'flex min-h-0 flex-1 flex-col overflow-hidden rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]'
            "
          >
            <RouterView>
              <template #default="{ Component, route: childRoute }">
                {{ setKeepAlive(childRoute) }}
                <keep-alive v-if="keepAliveComponents.length" :include="keepAliveComponents">
                  <component :is="Component" :key="viewKey" class="h-full min-h-0" />
                </keep-alive>
                <component :is="Component" v-else :key="viewKey" class="h-full min-h-0" />
              </template>
            </RouterView>
          </div>
        </div>
      </main>
    </div>

    <!-- 移动端左侧导航抽屉 -->
    <Sheet v-model:open="mobileNavOpen">
      <SheetContent side="left" class="flex w-[264px] flex-col bg-canvas p-3">
        <SheetHeader class="px-2 py-1 text-left">
          <SheetTitle class="text-sm font-semibold">MindCore</SheetTitle>
        </SheetHeader>

        <div class="mt-2 flex flex-col gap-1">
          <button
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none text-foreground/80 transition-colors duration-150 hover:bg-surface-hover hover:text-foreground"
            @click="mobileNavOpen = false; searchOpen = true"
          >
            <KubaiMenuIcon
              name="search"
              :size="18"
              surface="canvas"
              class="text-muted-foreground group-hover:text-foreground"
            />
            <span>搜索对话</span>
          </button>
          <button
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none font-medium text-foreground transition-colors duration-150 hover:bg-surface-hover"
            @click="goNewChat"
          >
            <KubaiMenuIcon
              name="square-pen"
              :size="18"
              variant="solid-tint"
              surface="canvas"
              :stroke-width="1.9"
              class="text-pill-active-icon"
            />
            <span>新建对话</span>
          </button>
        </div>

        <div class="mt-4 flex flex-col gap-1">
          <button
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
            :class="
              route.path.startsWith('/workspace/apps')
                ? 'bg-pill-active font-medium text-pill-active-foreground'
                : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
            "
            @click="navigateTo('/workspace/apps')"
          >
            <KubaiMenuIcon
              name="layout-grid"
              :size="18"
              :active="route.path.startsWith('/workspace/apps')"
              :class="
                route.path.startsWith('/workspace/apps')
                  ? 'text-pill-active-icon'
                  : 'text-muted-foreground group-hover:text-foreground'
              "
            />
            <span>应用中心</span>
          </button>
          <button
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
            :class="
              route.path.startsWith('/workspace/space')
                ? 'bg-pill-active font-medium text-pill-active-foreground'
                : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
            "
            @click="navigateTo('/workspace/space')"
          >
            <KubaiMenuIcon
              name="folder-open"
              :size="18"
              :active="route.path.startsWith('/workspace/space')"
              :class="
                route.path.startsWith('/workspace/space')
                  ? 'text-pill-active-icon'
                  : 'text-muted-foreground group-hover:text-foreground'
              "
            />
            <span>个人空间</span>
          </button>
        </div>

        <div v-if="visibleStudioItems.length" class="mt-4 flex flex-col gap-1">
          <div class="mb-1 px-3 text-[12px] font-medium text-eyebrow">智能中枢</div>
          <button
            v-for="item in visibleStudioItems"
            :key="item.key"
            type="button"
            data-kubai-trigger
            class="group flex h-10 w-full items-center gap-3 rounded-lg px-3 text-[14px] leading-none transition-colors duration-150"
            :class="
              item.active()
                ? 'bg-pill-active font-medium text-pill-active-foreground'
                : 'text-foreground/80 hover:bg-surface-hover hover:text-foreground'
            "
            @click="navigateTo(item.to)"
          >
            <KubaiMenuIcon
              :name="item.icon"
              :size="18"
              :active="item.active()"
              :class="
                item.active()
                  ? 'text-pill-active-icon'
                  : 'text-muted-foreground group-hover:text-foreground'
              "
            />
            <span>{{ item.label }}</span>
          </button>
        </div>

        <div v-if="showRecentSessions" class="mt-4 flex min-h-0 flex-1 flex-col overflow-hidden">
          <div class="mb-1 px-3 text-[12px] font-medium text-eyebrow">最近会话</div>
          <div class="flex min-h-0 flex-1 flex-col gap-0.5 overflow-y-auto">
            <button
              v-for="item in recentSessions"
              :key="item.id"
              type="button"
              class="flex h-[33px] w-full items-center truncate rounded-[9px] px-2.5 text-left text-[12.5px]"
              :class="
                item.id === currentActiveSessionId
                  ? 'bg-accent-soft font-semibold text-pill-active-icon'
                  : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
              "
              @click="openRecentSession(item)"
            >
              {{ item.title }}
            </button>
          </div>
        </div>

        <div class="mt-auto flex flex-col gap-1 pt-3">
          <button
            type="button"
            data-kubai-trigger
            class="flex h-9 items-center gap-2.5 rounded-lg px-3 text-xs text-foreground hover:bg-surface-hover"
            @click="mobileNavOpen = false; openPlatform('/account/profile')"
          >
            <KubaiMenuIcon
              name="user-round"
              :size="16"
              surface="canvas"
              class="text-muted-foreground"
            />
            <span>账户中心</span>
          </button>
          <button
            type="button"
            data-kubai-trigger
            class="flex h-9 items-center gap-2.5 rounded-lg px-3 text-xs text-destructive hover:bg-destructive/10"
            @click="mobileNavOpen = false; confirmLogout()"
          >
            <KubaiMenuIcon name="log-out" :size="16" surface="canvas" />
            <span>退出登录</span>
          </button>
        </div>
      </SheetContent>
    </Sheet>

    <!-- 全局搜索弹窗 (⌘K) -->
    <MindcoreSearchDialog v-model:open="searchOpen" />

    <!-- 删除最近会话确认 -->
    <AlertDialog v-model:open="deleteDialogOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>删除会话？</AlertDialogTitle>
          <AlertDialogDescription>
            “{{ pendingDelete?.title || "该会话" }}”的消息记录将被删除。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel>取消</AlertDialogCancel>
          <AlertDialogAction
            class="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            @click="confirmDeleteSession"
          >
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>
