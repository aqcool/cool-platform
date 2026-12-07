<script lang="ts" setup>
import {
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  EllipsisVertical,
  KeyRound,
  Plus,
  ShieldAlert,
  Trash2,
} from 'lucide-vue-next';

import { computed, ref } from 'vue';
import { useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import { usePagination } from 'alova/client';
import {
  deleteOAuthClient,
  listOAuthClients,
  regenerateOAuthClientSecret,
  type CreateOAuthClientResponse,
  type OAuthClient,
} from '@cool/api/polaris/v1/oauth-client';
import {
  isFirstPartyOAuthClient,
  WEB_CONSOLE_CLIENT_ID,
  WEB_MINDCORE_CLIENT_ID,
} from '@cool/shared/auth/oidc';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';
import EditOAuthClient, { type ThirdPartyTypeKey } from './edit.vue';

type AppIconKey = 'mindcore' | 'console' | 'spa' | 'web' | 'm2m' | 'native';
type IconTone = 'indigo' | 'blue' | 'emerald' | 'amber' | 'slate';

const ICON_TONE_CLASSES: Record<IconTone, string> = {
  indigo:
    'border border-indigo-500/20 bg-gradient-to-br from-indigo-500/15 to-indigo-600/5 text-indigo-600 shadow-[inset_0_1px_0_rgba(255,255,255,0.75)] dark:border-indigo-400/25 dark:from-indigo-400/20 dark:to-indigo-600/10 dark:text-indigo-300 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]',
  blue:
    'border border-blue-500/20 bg-gradient-to-br from-blue-500/15 to-blue-600/5 text-blue-600 shadow-[inset_0_1px_0_rgba(255,255,255,0.75)] dark:border-blue-400/25 dark:from-blue-400/20 dark:to-blue-600/10 dark:text-blue-300 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]',
  emerald:
    'border border-emerald-500/20 bg-gradient-to-br from-emerald-500/15 to-emerald-600/5 text-emerald-600 shadow-[inset_0_1px_0_rgba(255,255,255,0.75)] dark:border-emerald-400/25 dark:from-emerald-400/20 dark:to-emerald-600/10 dark:text-emerald-300 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]',
  amber:
    'border border-amber-500/20 bg-gradient-to-br from-amber-500/15 to-amber-600/5 text-amber-600 shadow-[inset_0_1px_0_rgba(255,255,255,0.75)] dark:border-amber-400/25 dark:from-amber-400/20 dark:to-amber-600/10 dark:text-amber-300 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]',
  slate:
    'border border-zinc-900/10 bg-gradient-to-br from-zinc-900/10 to-zinc-900/[0.02] text-zinc-900 shadow-[inset_0_1px_0_rgba(255,255,255,0.85)] dark:border-white/15 dark:from-white/12 dark:to-white/5 dark:text-zinc-100 dark:shadow-[inset_0_1px_0_rgba(255,255,255,0.08)]',
};

const THIRD_PARTY_GUIDE_CARDS: Array<{
  appType: ThirdPartyTypeKey;
  title: string;
  description: string;
  iconKey: AppIconKey;
  tone: IconTone;
}> = [
  {
    appType: 'traditional',
    title: '传统网页应用',
    description: '具备后端服务、需保管 Client Secret 的站点。',
    iconKey: 'web',
    tone: 'blue',
  },
  {
    appType: 'spa',
    title: '单页应用',
    description: '纯前端浏览器应用，使用 PKCE 授权码流程。',
    iconKey: 'spa',
    tone: 'indigo',
  },
  {
    appType: 'native',
    title: '原生应用',
    description: 'iOS、Android 或桌面客户端，通过系统浏览器回调。',
    iconKey: 'native',
    tone: 'amber',
  },
];

function isBuiltin(record: OAuthClient) {
  return isFirstPartyOAuthClient(record);
}

function resolveAppMeta(record: OAuthClient): {
  label: string;
  iconKey: AppIconKey;
  tone: IconTone;
} {
  const grants = record.grant_types || [];
  let label = '单页应用';
  let iconKey: AppIconKey = 'spa';
  let tone: IconTone = 'indigo';

  if (grants.includes('client_credentials') && !grants.includes('authorization_code')) {
    label = '机器对机器';
    iconKey = 'm2m';
    tone = 'emerald';
  } else if (record.is_confidential) {
    label = '传统网页应用';
    iconKey = 'web';
    tone = 'blue';
  } else if (record.redirect_uris?.some((u) => !/^https?:\/\//i.test(u))) {
    label = '原生应用';
    iconKey = 'native';
    tone = 'amber';
  }

  if (record.client_id === WEB_MINDCORE_CLIENT_ID) {
    iconKey = 'mindcore';
    tone = 'indigo';
  } else if (record.client_id === WEB_CONSOLE_CLIENT_ID) {
    iconKey = 'console';
    tone = 'slate';
  }

  return { label, iconKey, tone };
}

const props = withDefaults(
  defineProps<{
    isThirdParty?: boolean;
    keyword?: string;
  }>(),
  {
    isThirdParty: false,
    keyword: '',
  }
);

const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();
const { copy } = useClipboard();
const editRef = ref<InstanceType<typeof EditOAuthClient> | null>(null);

const secretDialogOpen = ref(false);
const secretDialogTitle = ref('应用凭据');
const revealedClientId = ref('');
const revealedSecret = ref('');

const {
  loading,
  data: rawList,
  page,
  pageSize,
  pageCount,
  total,
  reload,
  refresh,
} = usePagination(
  (currentPage, currentPageSize) =>
    listOAuthClients({
      tenant_id: userStore.currentTenantId || userStore.info?.tenantId || 0,
      is_third_party: props.isThirdParty,
      page: currentPage,
      page_size: currentPageSize,
    }),
  {
    data: (res) => res.items || [],
    total: (res) => Number(res.total || 0),
    initialData: { items: [], total: 0 },
    initialPage: 1,
    initialPageSize: 12,
    watchingStates: [() => props.isThirdParty],
    preloadPreviousPage: false,
    preloadNextPage: false,
  }
);

const hasKeyword = computed(() => props.keyword.trim().length > 0);

const filteredList = computed(() => {
  const q = props.keyword.trim().toLowerCase();
  if (!q) return rawList.value;
  return rawList.value.filter(
    (item) =>
      item.name?.toLowerCase().includes(q) ||
      item.client_id?.toLowerCase().includes(q) ||
      item.description?.toLowerCase().includes(q)
  );
});

const totalPages = computed(() => Math.max(1, pageCount.value || 1));

const showThirdPartyGuide = computed(
  () => props.isThirdParty && !loading.value && rawList.value.length === 0
);

async function handleCopyText(value: string, label: string) {
  if (!value) return;
  await copy(value);
  toast.success(`${label}已复制到剪贴板`);
}

function openSecretDialog(title: string, clientId: string, secret: string) {
  secretDialogTitle.value = title;
  revealedClientId.value = clientId;
  revealedSecret.value = secret;
  secretDialogOpen.value = true;
}

function handleAdd() {
  editRef.value?.openModal(props.isThirdParty);
}

function handleAddThirdParty(appType: ThirdPartyTypeKey) {
  editRef.value?.openModal(true, appType);
}

function handleOpenDetail(record: OAuthClient) {
  void router.push({ path: `/core/applications/${record.id}` });
}

function handleCreated(payload: CreateOAuthClientResponse) {
  if (payload.client?.id) {
    void router.push({
      path: `/core/applications/${payload.client.id}`,
      state: payload.client_secret ? { createdSecret: payload.client_secret } : undefined,
    });
    return;
  }
  reload();
  if (payload.client_secret) {
    openSecretDialog(
      '应用创建成功',
      payload.client?.client_id || '',
      payload.client_secret
    );
  }
}

async function handleRegenerateSecret(record: OAuthClient) {
  const result = await confirm.show({
    title: '重置应用密钥',
    content: `确定要为「${record.name}」重新生成密钥吗？旧密钥将立即失效，使用旧密钥的应用需要同步更新。`,
    confirmText: '确认重置',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    const res = await regenerateOAuthClientSecret(record.id);
    if (res.client_secret) {
      openSecretDialog('密钥重置成功', record.client_id, res.client_secret);
    } else {
      toast.success('密钥已重置');
    }
  } catch (error: any) {
    toast.error(error?.message || '重置密钥失败');
  }
}

async function handleDelete(record: OAuthClient) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除应用「${record.name}」吗？删除后依赖该应用的单点登录将不可用。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await deleteOAuthClient(record.id);
    toast.success('删除成功');
    refresh();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

function handlePageSizeChange(value: unknown) {
  pageSize.value = Number(value);
  page.value = 1;
}

function goToPage(targetPage: number) {
  const nextPage = Math.min(Math.max(targetPage, 1), totalPages.value);
  if (nextPage === page.value) return;
  page.value = nextPage;
}

defineExpose({
  openCreateModal: handleAdd,
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden">
    <!-- 主体可滚动区 -->
    <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-4">
      <div
        v-if="loading && filteredList.length === 0"
        class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3"
      >
        <Skeleton v-for="i in 6" :key="i" class="h-[136px] rounded-2xl" />
      </div>

      <!-- 第三方应用空态引导：直接展示 3 张双色悬浮卡片 -->
      <div v-else-if="showThirdPartyGuide" class="space-y-3">
        <div class="text-xs text-muted-foreground">
          尚无第三方应用，选择应用形态即可创建接入配置：
        </div>
        <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
          <button
            v-for="card in THIRD_PARTY_GUIDE_CARDS"
            :key="card.appType"
            type="button"
            class="group flex flex-col justify-between rounded-2xl border border-[var(--hairline)] bg-surface p-5 text-left shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:border-foreground/15 hover:shadow-md dark:hover:border-white/20"
            @click="handleAddThirdParty(card.appType)"
          >
            <div class="flex w-full items-start justify-between gap-3">
              <div
                class="flex h-11 w-11 shrink-0 items-center justify-center rounded-[13px] transition-transform duration-200 group-hover:scale-[1.03]"
                :class="ICON_TONE_CLASSES[card.tone]"
              >
                <!-- web -->
                <svg
                  v-if="card.iconKey === 'web'"
                  class="h-[22px] w-[22px]"
                  viewBox="0 0 24 24"
                  fill="none"
                >
                  <circle
                    cx="12"
                    cy="12"
                    r="8.5"
                    fill="currentColor"
                    fill-opacity="0.16"
                    stroke="currentColor"
                    stroke-width="1.6"
                  />
                  <ellipse
                    cx="12"
                    cy="12"
                    rx="3.8"
                    ry="8.5"
                    fill="currentColor"
                    fill-opacity="0.14"
                    stroke="currentColor"
                    stroke-width="1.5"
                  />
                  <path
                    d="M4 12h16"
                    stroke="currentColor"
                    stroke-width="1.5"
                    stroke-linecap="round"
                  />
                </svg>
                <!-- native -->
                <svg
                  v-else-if="card.iconKey === 'native'"
                  class="h-[22px] w-[22px]"
                  viewBox="0 0 24 24"
                  fill="none"
                >
                  <rect
                    x="6.5"
                    y="3"
                    width="11"
                    height="18"
                    rx="3"
                    fill="currentColor"
                    fill-opacity="0.16"
                    stroke="currentColor"
                    stroke-width="1.6"
                  />
                  <rect
                    x="9"
                    y="6.5"
                    width="6"
                    height="8"
                    rx="1.4"
                    fill="currentColor"
                    fill-opacity="0.3"
                  />
                  <path
                    d="M10.5 17.8h3"
                    stroke="currentColor"
                    stroke-width="1.7"
                    stroke-linecap="round"
                  />
                </svg>
                <!-- spa -->
                <svg v-else class="h-[22px] w-[22px]" viewBox="0 0 24 24" fill="none">
                  <rect
                    x="3.2"
                    y="4.5"
                    width="17.6"
                    height="15"
                    rx="3"
                    fill="currentColor"
                    fill-opacity="0.14"
                    stroke="currentColor"
                    stroke-width="1.6"
                  />
                  <path d="M3.2 9.2h17.6" stroke="currentColor" stroke-width="1.5" />
                  <rect
                    x="6.5"
                    y="12"
                    width="11"
                    height="4.5"
                    rx="1.2"
                    fill="currentColor"
                    fill-opacity="0.32"
                  />
                  <circle cx="6.2" cy="6.9" r="0.85" fill="currentColor" />
                  <circle cx="8.8" cy="6.9" r="0.85" fill="currentColor" />
                </svg>
              </div>
              <span
                class="inline-flex h-6 w-6 items-center justify-center text-muted-foreground opacity-0 -translate-x-1 transition-all duration-150 group-hover:translate-x-0 group-hover:opacity-80"
              >
                <ChevronRight class="h-4 w-4" />
              </span>
            </div>

            <div class="mt-5">
              <div class="text-[15px] font-semibold tracking-[-0.01em] text-foreground">
                {{ card.title }}
              </div>
              <p class="mt-1 text-xs leading-relaxed text-muted-foreground">
                {{ card.description }}
              </p>
            </div>
          </button>
        </div>
      </div>

      <!-- 搜索无结果或常规空态 -->
      <div
        v-else-if="filteredList.length === 0"
        class="rounded-2xl border border-[var(--hairline)] bg-surface py-14 text-center shadow-[var(--card-shadow)]"
      >
        <div class="text-sm font-medium text-foreground">
          {{ hasKeyword ? '没有匹配的应用' : '暂无应用' }}
        </div>
        <p class="mt-1 text-xs text-muted-foreground">
          {{ hasKeyword ? '换个关键词试试' : '点击右上角创建第一个应用' }}
        </p>
        <Button
          v-if="!hasKeyword"
          variant="outline"
          size="sm"
          class="mt-4 h-8 rounded-xl text-xs"
          @click="handleAdd"
        >
          <Plus class="mr-1.5 h-3.5 w-3.5" />
          {{ isThirdParty ? '创建第三方应用' : '创建应用' }}
        </Button>
      </div>

      <!-- 3 列悬浮卡片网格 -->
      <div v-else class="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3">
        <div
          v-for="record in filteredList"
          :key="record.id"
          class="group relative flex cursor-pointer flex-col justify-between rounded-2xl border border-[var(--hairline)] bg-surface p-5 shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:border-foreground/15 hover:shadow-md dark:hover:border-white/20"
          @click="handleOpenDetail(record)"
        >
          <div class="flex items-start justify-between gap-3">
            <!-- 44×44 双色几何图标或自定义 Logo -->
            <div
              class="flex h-11 w-11 shrink-0 items-center justify-center overflow-hidden rounded-[13px] transition-transform duration-200 group-hover:scale-[1.03]"
              :class="record.logo_url ? 'border border-[var(--hairline)] bg-surface' : ICON_TONE_CLASSES[resolveAppMeta(record).tone]"
            >
              <img
                v-if="record.logo_url"
                :src="record.logo_url"
                :alt="record.name"
                class="h-full w-full object-cover"
              />
              <!-- mindcore -->
              <svg
                v-else-if="resolveAppMeta(record).iconKey === 'mindcore'"
                class="h-[22px] w-[22px]"
                viewBox="0 0 24 24"
                fill="none"
              >
                <rect
                  x="4"
                  y="4"
                  width="16"
                  height="16"
                  rx="5"
                  fill="currentColor"
                  fill-opacity="0.16"
                />
                <path
                  d="M12 5.2L13.85 10.15L18.8 12L13.85 13.85L12 18.8L10.15 13.85L5.2 12L10.15 10.15L12 5.2Z"
                  fill="currentColor"
                  fill-opacity="0.28"
                  stroke="currentColor"
                  stroke-width="1.6"
                  stroke-linejoin="round"
                />
                <circle cx="12" cy="12" r="1.4" fill="currentColor" />
              </svg>
              <!-- console -->
              <svg
                v-else-if="resolveAppMeta(record).iconKey === 'console'"
                class="h-[22px] w-[22px]"
                viewBox="0 0 24 24"
                fill="none"
              >
                <rect
                  x="3.5"
                  y="3.5"
                  width="7.2"
                  height="7.2"
                  rx="2.1"
                  fill="currentColor"
                  fill-opacity="0.85"
                />
                <rect
                  x="13.3"
                  y="3.5"
                  width="7.2"
                  height="7.2"
                  rx="2.1"
                  fill="currentColor"
                  fill-opacity="0.2"
                  stroke="currentColor"
                  stroke-width="1.5"
                />
                <rect
                  x="3.5"
                  y="13.3"
                  width="7.2"
                  height="7.2"
                  rx="2.1"
                  fill="currentColor"
                  fill-opacity="0.2"
                  stroke="currentColor"
                  stroke-width="1.5"
                />
                <rect
                  x="13.3"
                  y="13.3"
                  width="7.2"
                  height="7.2"
                  rx="2.1"
                  fill="currentColor"
                  fill-opacity="0.35"
                  stroke="currentColor"
                  stroke-width="1.5"
                />
              </svg>
              <!-- web -->
              <svg
                v-else-if="resolveAppMeta(record).iconKey === 'web'"
                class="h-[22px] w-[22px]"
                viewBox="0 0 24 24"
                fill="none"
              >
                <circle
                  cx="12"
                  cy="12"
                  r="8.5"
                  fill="currentColor"
                  fill-opacity="0.16"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <ellipse
                  cx="12"
                  cy="12"
                  rx="3.8"
                  ry="8.5"
                  fill="currentColor"
                  fill-opacity="0.14"
                  stroke="currentColor"
                  stroke-width="1.5"
                />
                <path
                  d="M4 12h16"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linecap="round"
                />
              </svg>
              <!-- m2m -->
              <svg
                v-else-if="resolveAppMeta(record).iconKey === 'm2m'"
                class="h-[22px] w-[22px]"
                viewBox="0 0 24 24"
                fill="none"
              >
                <rect
                  x="3.5"
                  y="4.5"
                  width="17"
                  height="6"
                  rx="2"
                  fill="currentColor"
                  fill-opacity="0.22"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <rect
                  x="3.5"
                  y="13.5"
                  width="17"
                  height="6"
                  rx="2"
                  fill="currentColor"
                  fill-opacity="0.14"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <circle cx="7" cy="7.5" r="1" fill="currentColor" />
                <circle cx="7" cy="16.5" r="1" fill="currentColor" />
                <path
                  d="M13 7.5h4.5M13 16.5h4.5"
                  stroke="currentColor"
                  stroke-width="1.5"
                  stroke-linecap="round"
                />
              </svg>
              <!-- native -->
              <svg
                v-else-if="resolveAppMeta(record).iconKey === 'native'"
                class="h-[22px] w-[22px]"
                viewBox="0 0 24 24"
                fill="none"
              >
                <rect
                  x="6.5"
                  y="3"
                  width="11"
                  height="18"
                  rx="3"
                  fill="currentColor"
                  fill-opacity="0.16"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <rect
                  x="9"
                  y="6.5"
                  width="6"
                  height="8"
                  rx="1.4"
                  fill="currentColor"
                  fill-opacity="0.3"
                />
                <path
                  d="M10.5 17.8h3"
                  stroke="currentColor"
                  stroke-width="1.7"
                  stroke-linecap="round"
                />
              </svg>
              <!-- spa -->
              <svg v-else class="h-[22px] w-[22px]" viewBox="0 0 24 24" fill="none">
                <rect
                  x="3.2"
                  y="4.5"
                  width="17.6"
                  height="15"
                  rx="3"
                  fill="currentColor"
                  fill-opacity="0.14"
                  stroke="currentColor"
                  stroke-width="1.6"
                />
                <path d="M3.2 9.2h17.6" stroke="currentColor" stroke-width="1.5" />
                <rect
                  x="6.5"
                  y="12"
                  width="11"
                  height="4.5"
                  rx="1.2"
                  fill="currentColor"
                  fill-opacity="0.32"
                />
                <circle cx="6.2" cy="6.9" r="0.85" fill="currentColor" />
                <circle cx="8.8" cy="6.9" r="0.85" fill="currentColor" />
              </svg>
            </div>

            <!-- 状态圆点 + 仅非内置应用操作菜单 -->
            <div class="flex items-center gap-2" @click.stop>
              <span
                class="inline-flex items-center gap-1.5 text-[11px]"
                :class="record.status === 1 ? 'text-muted-foreground' : 'text-muted-foreground/70'"
              >
                <span
                  class="h-1.5 w-1.5 rounded-full"
                  :class="
                    record.status === 1
                      ? 'bg-emerald-500 ring-4 ring-emerald-500/15'
                      : 'bg-zinc-400/70'
                  "
                />
                {{ record.status === 1 ? '启用' : '禁用' }}
              </span>

              <DropdownMenu v-if="!isBuiltin(record)">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="h-7 w-7 shrink-0 rounded-lg text-muted-foreground hover:text-foreground"
                    @click.stop
                  >
                    <EllipsisVertical class="h-4 w-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end" class="w-32">
                  <DropdownMenuItem
                    v-if="record.is_confidential"
                    @click="handleRegenerateSecret(record)"
                  >
                    <KeyRound class="mr-2 h-4 w-4" />
                    重置密钥
                  </DropdownMenuItem>
                  <DropdownMenuSeparator v-if="record.is_confidential" />
                  <DropdownMenuItem
                    class="text-destructive focus:text-destructive"
                    @click="handleDelete(record)"
                  >
                    <Trash2 class="mr-2 h-4 w-4" />
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          <div class="mt-5 flex items-end justify-between gap-2">
            <div class="min-w-0">
              <div class="flex items-center gap-2">
                <span class="truncate text-[15px] font-semibold tracking-[-0.01em] text-foreground">
                  {{ record.name }}
                </span>
                <span
                  v-if="isBuiltin(record)"
                  class="shrink-0 rounded border border-[var(--hairline)] px-1.5 py-[1px] text-[10px] font-medium text-muted-foreground"
                >
                  内置
                </span>
              </div>
              <div class="mt-1 text-xs text-muted-foreground">
                {{ resolveAppMeta(record).label }}
              </div>
            </div>

            <span
              class="inline-flex h-5 w-5 shrink-0 items-center justify-center text-muted-foreground opacity-0 -translate-x-1 transition-all duration-150 group-hover:translate-x-0 group-hover:opacity-80"
            >
              <ChevronRight class="h-4 w-4" />
            </span>
          </div>
        </div>
      </div>
    </div>

    <!-- 吸底标准分页组件 -->
    <div
      v-if="!showThirdPartyGuide"
      class="flex shrink-0 flex-wrap items-center justify-between gap-4 border-t border-[var(--hairline)] pt-3.5"
    >
      <div class="text-sm tabular-nums text-muted-foreground">共 {{ total }} 个应用</div>
      <div class="flex flex-wrap items-center gap-6 lg:gap-8">
        <div class="flex items-center gap-2">
          <p class="text-sm font-medium">每页数量</p>
          <Select :model-value="String(pageSize)" @update:model-value="handlePageSizeChange">
            <SelectTrigger class="h-8 w-[70px]">
              <SelectValue :placeholder="String(pageSize)" />
            </SelectTrigger>
            <SelectContent side="top">
              <SelectItem v-for="size in [12, 24, 36]" :key="size" :value="String(size)">
                {{ size }}
              </SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="flex w-[100px] items-center justify-center text-sm font-medium tabular-nums">
          第 {{ page }} / {{ totalPages }} 页
        </div>
        <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="icon"
            class="hidden h-8 w-8 lg:flex"
            :disabled="page <= 1"
            @click="goToPage(1)"
          >
            <ChevronsLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="h-8 w-8"
            :disabled="page <= 1"
            @click="goToPage(page - 1)"
          >
            <ChevronLeft />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="h-8 w-8"
            :disabled="page >= totalPages"
            @click="goToPage(page + 1)"
          >
            <ChevronRight />
          </Button>
          <Button
            variant="outline"
            size="icon"
            class="hidden h-8 w-8 lg:flex"
            :disabled="page >= totalPages"
            @click="goToPage(totalPages)"
          >
            <ChevronsRight />
          </Button>
        </div>
      </div>
    </div>

    <!-- 创建应用弹窗 -->
    <EditOAuthClient ref="editRef" @created="handleCreated" />

    <!-- 一次性密钥展示弹窗 -->
    <Dialog v-model:open="secretDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2">
            <ShieldAlert class="h-5 w-5 text-amber-600 dark:text-amber-400" />
            {{ secretDialogTitle }}
          </DialogTitle>
          <DialogDescription>
            App Secret 仅在此处完整显示一次，关闭弹窗后无法再次查看，请立即妥善保存。
          </DialogDescription>
        </DialogHeader>

        <div class="space-y-4 py-2">
          <div v-if="revealedClientId" class="space-y-1.5">
            <Label>App ID</Label>
            <div class="flex gap-2">
              <Input :model-value="revealedClientId" readonly class="font-mono text-xs" />
              <Button
                type="button"
                variant="outline"
                size="sm"
                @click="handleCopyText(revealedClientId, 'App ID')"
              >
                复制
              </Button>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label>App Secret</Label>
            <div class="flex gap-2">
              <Input :model-value="revealedSecret" readonly class="font-mono text-xs" />
              <Button
                type="button"
                variant="outline"
                size="sm"
                @click="handleCopyText(revealedSecret, 'App Secret')"
              >
                复制
              </Button>
            </div>
          </div>
        </div>

        <DialogFooter>
          <Button type="button" @click="secretDialogOpen = false">我已妥善保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
