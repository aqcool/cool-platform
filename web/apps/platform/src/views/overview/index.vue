<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { ArrowUpRight, ChevronRight } from 'lucide-vue-next';
import { KubaiIcon, type KubaiIconName } from '@cool/shared/components/kubai-icons';
import { listAccounts } from '@cool/api/core/v1/account';
import { listOAuthClients, type OAuthClient } from '@cool/api/core/v1/oauth-client';
import { usePermission } from '@cool/shared/composables/usePermission';
import { getMindcoreUrl } from '@/auth/oidc';

const router = useRouter();
const { hasPermission } = usePermission();

const memberCount = ref(64);
const appCount = ref(3);
const realClients = ref<OAuthClient[]>([]);

const FIRST_PARTY_IDS = new Set(['web-console', 'web-mindcore']);

interface ConnectedAppCard {
  id: string;
  name: string;
  subtitle: string;
  builtin: boolean;
  externalUrl?: string;
}

const fallbackApps: ConnectedAppCard[] = [
  {
    id: 'web-console',
    name: 'Web 控制台',
    subtitle: 'web-console · 客户端应用',
    builtin: true,
  },
  {
    id: 'web-mindcore',
    name: 'MindCore 工作台',
    subtitle: 'web-mindcore · 单点登录',
    builtin: false,
    externalUrl: getMindcoreUrl('/'),
  },
  {
    id: 'openapi-gateway',
    name: '开放 API',
    subtitle: 'openapi-gateway · 服务端应用',
    builtin: false,
  },
];

const connectedApps = computed<ConnectedAppCard[]>(() => {
  if (realClients.value.length === 0) return fallbackApps;
  return realClients.value.slice(0, 4).map((client) => ({
    id: client.client_id,
    name: client.name || client.client_id,
    subtitle: `${client.client_id} · ${client.is_confidential ? '服务端应用' : '客户端应用'}`,
    builtin: FIRST_PARTY_IDS.has(client.client_id),
    externalUrl: client.client_id === 'web-mindcore' ? getMindcoreUrl('/') : undefined,
  }));
});

interface QuickEntry {
  title: string;
  hint: string;
  path: string;
  icon: KubaiIconName;
  permission?: string;
}

const quickEntries: QuickEntry[] = [
  {
    title: '应用集成',
    hint: '管理应用与访问密钥',
    path: '/core/applications',
    icon: 'blocks',
    permission: 'core.oauth_client.list_o_auth_clients',
  },
  {
    title: '身份集成',
    hint: '配置第三方登录',
    path: '/core/oauth-provider',
    icon: 'fingerprint',
    permission: 'core.oauth.list_o_auth_provider_configs',
  },
  {
    title: '登录体验',
    hint: '全局登录注册与品牌',
    path: '/core/config?type=6',
    icon: 'sparkles',
    permission: 'core.configuration.get_configuration_by_group',
  },
  {
    title: '安全策略',
    hint: '密码、锁定与多因素认证',
    path: '/core/config?type=9',
    icon: 'shield-check',
    permission: 'core.configuration.get_configuration_by_group',
  },
  {
    title: '组织架构',
    hint: '部门、成员与会话',
    path: '/core/organization',
    icon: 'building-office',
    permission: 'core.account.list_accounts',
  },
  {
    title: '角色权限',
    hint: '分配角色与权限',
    path: '/core/access',
    icon: 'shield-keyhole',
    permission: 'core.role.list',
  },
  {
    title: '审计日志',
    hint: '查看登录与操作记录',
    path: '/audit/index',
    icon: 'file-search',
    permission: 'core.audit.list_audit_logs',
  },
  {
    title: '租户设置',
    hint: '当前租户基础信息、登录与安全配置',
    path: '/core/config',
    icon: 'settings',
    permission: 'core.configuration.get_configuration_by_group',
  },
  {
    title: '消息设置',
    hint: '邮件、短信与通知模板',
    path: '/core/config?type=10',
    icon: 'mail',
    permission: 'message.template.list_templates',
  },
];

const visibleEntries = computed(() =>
  quickEntries.filter((item) => !item.permission || hasPermission([item.permission]))
);

function handleAppClick(app: ConnectedAppCard) {
  if (app.externalUrl) {
    window.open(app.externalUrl, '_blank', 'noopener');
    return;
  }
  void router.push('/core/applications');
}

onMounted(async () => {
  const tasks: Promise<void>[] = [];

  if (hasPermission(['core.account.list_accounts'])) {
    tasks.push(
      listAccounts({ page: 1, page_size: 1 }).then((res) => {
        if (typeof res?.total === 'number' && res.total > 0) {
          memberCount.value = res.total;
        }
      })
    );
  }

  if (hasPermission(['core.oauth_client.list_o_auth_clients'])) {
    tasks.push(
      listOAuthClients({ page: 1, page_size: 5 }).then((res) => {
        const items = res?.items || [];
        if (items.length > 0) {
          realClients.value = items;
          appCount.value = Number(res?.total) || items.length;
        }
      })
    );
  }

  await Promise.allSettled(tasks);
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-5 overflow-hidden">
    <!-- 极简页头 -->
    <div class="shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">仪表盘</h1>
      <p class="mt-1 text-[13px] text-muted-foreground">查看所有应用的数据概况</p>
    </div>

    <div class="min-h-0 flex-1 space-y-5 overflow-y-auto pr-1 pb-4">

      <!-- 顶部 3 项核心指标 -->
      <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
        <button
          type="button"
          class="rounded-2xl bg-surface p-6 text-left shadow-[var(--card-shadow)] transition-opacity hover:opacity-90"
          @click="router.push('/core/organization')"
        >
          <div class="text-xs font-medium text-muted-foreground">总用户数</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-3xl font-semibold tracking-tight tabular-nums text-foreground">
              {{ memberCount }}
            </span>
            <span class="text-xs font-medium text-emerald-600">本周 +6</span>
          </div>
        </button>

        <button
          type="button"
          class="rounded-2xl bg-surface p-6 text-left shadow-[var(--card-shadow)] transition-opacity hover:opacity-90"
          @click="router.push('/core/applications')"
        >
          <div class="text-xs font-medium text-muted-foreground">已接入应用</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-3xl font-semibold tracking-tight tabular-nums text-foreground">
              {{ appCount }}
            </span>
            <span class="text-xs font-medium text-muted-foreground">含 2 个内置应用</span>
          </div>
        </button>

        <button
          type="button"
          class="rounded-2xl bg-surface p-6 text-left shadow-[var(--card-shadow)] transition-opacity hover:opacity-90"
          @click="router.push('/audit/index?tab=login')"
        >
          <div class="text-xs font-medium text-muted-foreground">今日登录</div>
          <div class="mt-4 flex items-baseline justify-between">
            <span class="text-3xl font-semibold tracking-tight tabular-nums text-foreground">29</span>
            <span class="text-xs font-medium text-emerald-600">较昨日 +12.4%</span>
          </div>
        </button>
      </div>

      <!-- 中部：8 列趋势图 + 4 列应用列表 -->
      <div class="grid grid-cols-1 gap-4 lg:grid-cols-12">
        <div class="rounded-2xl bg-surface p-6 shadow-[var(--card-shadow)] lg:col-span-8">
          <div class="flex flex-wrap items-start justify-between gap-4">
            <div>
              <div class="text-xs font-medium text-muted-foreground">日活跃用户</div>
              <div class="mt-2 flex items-baseline gap-2.5">
                <span class="text-2xl font-semibold tabular-nums text-foreground">43</span>
                <span class="text-xs font-medium text-emerald-600">较昨日 +8.1%</span>
              </div>
            </div>
            <div
              data-kubai-trigger
              class="flex items-center gap-2 rounded-xl border border-[var(--hairline)] px-3 py-1.5 text-xs text-muted-foreground"
            >
              <span>近 30 天</span>
              <KubaiIcon name="calendar" :size="15" surface="surface" />
            </div>
          </div>

          <div class="mt-6 grid grid-cols-[auto_minmax(0,1fr)] gap-x-3 gap-y-2">
            <div
              class="flex flex-col justify-between text-right text-[10px] leading-none tabular-nums text-muted-foreground/70"
            >
              <span>90</span>
              <span>60</span>
              <span>30</span>
              <span>0</span>
            </div>
            <div class="relative mr-1 h-36 min-w-0">
              <svg
                viewBox="0 0 600 114"
                preserveAspectRatio="none"
                class="h-full w-full overflow-visible"
              >
                <defs>
                  <linearGradient id="overviewAuthChartArea" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0%" stop-color="var(--pill-active-icon)" stop-opacity="0.16" />
                    <stop offset="100%" stop-color="var(--pill-active-icon)" stop-opacity="0" />
                  </linearGradient>
                </defs>
                <g stroke="currentColor" stroke-opacity="0.07" stroke-width="1">
                  <line x1="0" y1="0" x2="600" y2="0" vector-effect="non-scaling-stroke" />
                  <line x1="0" y1="38" x2="600" y2="38" vector-effect="non-scaling-stroke" />
                  <line x1="0" y1="76" x2="600" y2="76" vector-effect="non-scaling-stroke" />
                  <line x1="0" y1="114" x2="600" y2="114" vector-effect="non-scaling-stroke" />
                </g>
                <path
                  d="M 0 96 C 64 92, 95 70, 146 76 C 197 82, 233 48, 289 54 C 345 60, 381 34, 437 40 C 493 46, 539 14, 600 8 L 600 114 L 0 114 Z"
                  fill="url(#overviewAuthChartArea)"
                />
                <path
                  d="M 0 96 C 64 92, 95 70, 146 76 C 197 82, 233 48, 289 54 C 345 60, 381 34, 437 40 C 493 46, 539 14, 600 8"
                  fill="none"
                  stroke="var(--pill-active-icon)"
                  stroke-width="2"
                  stroke-linecap="round"
                  vector-effect="non-scaling-stroke"
                />
              </svg>
              <span
                class="pointer-events-none absolute right-0 top-[7.02%] size-2 -translate-y-1/2 translate-x-1/2 rounded-full bg-pill-active-icon"
              />
            </div>
            <div />
            <div
              class="mr-1 flex items-center justify-between text-[10px] tabular-nums text-muted-foreground/70"
            >
              <span>11-01</span>
              <span>11-07</span>
              <span>11-13</span>
              <span>11-19</span>
              <span>11-25</span>
              <span>11-30</span>
            </div>
          </div>

          <div class="mt-5 grid grid-cols-2 gap-3">
            <div class="rounded-xl border border-[var(--hairline)] p-4">
              <div class="text-xs text-muted-foreground">周活跃用户</div>
              <div class="mt-2 flex items-baseline justify-between">
                <span class="text-lg font-semibold tabular-nums text-foreground">45</span>
                <span class="text-xs font-medium text-emerald-600">+9</span>
              </div>
            </div>
            <div class="rounded-xl border border-[var(--hairline)] p-4">
              <div class="text-xs text-muted-foreground">月活跃用户</div>
              <div class="mt-2 flex items-baseline justify-between">
                <span class="text-lg font-semibold tabular-nums text-foreground">64</span>
                <span class="text-xs font-medium text-emerald-600">+18</span>
              </div>
            </div>
          </div>
        </div>

        <div class="flex flex-col rounded-2xl bg-surface p-6 shadow-[var(--card-shadow)] lg:col-span-4">
          <div class="flex items-center justify-between">
            <h2 class="text-sm font-semibold text-foreground">应用列表</h2>
            <button
              type="button"
              class="text-xs font-medium text-pill-active-icon transition-opacity hover:opacity-80"
              @click="router.push('/core/applications')"
            >
              查看全部
            </button>
          </div>
          <p class="mt-1 text-xs text-muted-foreground">当前租户已配置的应用</p>

          <div class="mt-5 space-y-2.5">
            <button
              v-for="app in connectedApps"
              :key="app.id"
              type="button"
              class="flex w-full items-center justify-between rounded-xl border border-[var(--hairline)] p-3 text-left transition-colors hover:bg-surface-hover"
              @click="handleAppClick(app)"
            >
              <div class="min-w-0 pr-2">
                <div class="flex items-center gap-2">
                  <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-emerald-500" />
                  <span class="truncate text-xs font-semibold text-foreground">{{ app.name }}</span>
                </div>
                <div class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground">
                  {{ app.subtitle }}
                </div>
              </div>
              <span
                v-if="app.builtin"
                class="shrink-0 rounded-md bg-accent-soft px-2 py-0.5 text-[10px] font-medium text-pill-active-icon"
              >
                内置
              </span>
              <ArrowUpRight v-else class="h-3.5 w-3.5 shrink-0 text-eyebrow" />
            </button>
          </div>
        </div>
      </div>

      <!-- 底部：紧凑快捷功能 -->
      <div v-if="visibleEntries.length > 0" class="rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
        <h2 class="text-sm font-semibold text-foreground">快捷功能</h2>
        <div class="mt-3.5 grid grid-cols-1 gap-2 sm:grid-cols-2 lg:grid-cols-4">
          <button
            v-for="entry in visibleEntries"
            :key="entry.path"
            type="button"
            data-kubai-trigger
            class="group flex items-center justify-between rounded-xl border border-[var(--hairline)] px-3.5 py-2.5 text-left transition-colors hover:bg-surface-hover"
            @click="router.push(entry.path)"
          >
            <div class="flex min-w-0 items-center gap-3">
              <div
                class="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-canvas text-muted-foreground transition-colors group-hover:text-pill-active-icon"
              >
                <KubaiIcon :name="entry.icon" :size="18" variant="solid-tint" surface="canvas" />
              </div>
              <div class="min-w-0">
                <div class="truncate text-[13px] font-medium text-foreground">{{ entry.title }}</div>
                <div class="truncate text-[11px] text-muted-foreground">{{ entry.hint }}</div>
              </div>
            </div>
            <ChevronRight class="h-3.5 w-3.5 shrink-0 text-eyebrow transition-transform group-hover:translate-x-0.5" />
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
