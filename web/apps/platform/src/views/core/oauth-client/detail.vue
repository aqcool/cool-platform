<script lang="ts" setup>
import { computed, onMounted, onUnmounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import {
  AppWindow,
  ChevronRight,
  Copy,
  Globe,
  KeyRound,
  PlusCircle,
  Server,
  ShieldAlert,
  Smartphone,
  Trash2,
} from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import {
  deleteOAuthClient,
  getOAuthClient,
  regenerateOAuthClientSecret,
  updateOAuthClient,
  type OAuthClient,
} from '@cool/api/polaris/v1/oauth-client';
import { isFirstPartyOAuthClient } from '@cool/shared/auth/oidc';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { useUserStore } from '@cool/shared/store/modules/user';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Checkbox } from '@cool/ui/components/ui/checkbox';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import {
  NumberField,
  NumberFieldContent,
  NumberFieldDecrement,
  NumberFieldIncrement,
  NumberFieldInput,
} from '@cool/ui/components/ui/number-field';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';
import { Textarea } from '@cool/ui/components/ui/textarea';
import AppAuthorizationTab from './AppAuthorizationTab.vue';
import AppRbacTab from './AppRbacTab.vue';

function validateJsonObjectText(raw: string): { ok: true; normalized: string } | { ok: false } {
  const trimmed = raw.trim();
  if (!trimmed) return { ok: true, normalized: '' };
  try {
    const parsed: unknown = JSON.parse(trimmed);
    if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) {
      return { ok: true, normalized: JSON.stringify(parsed, null, 2) };
    }
  } catch {
    return { ok: false };
  }
  return { ok: false };
}

function formatJsonObjectText(raw: string | undefined): string {
  const trimmed = raw?.trim();
  if (!trimmed) return '';
  const checked = validateJsonObjectText(trimmed);
  return checked.ok ? checked.normalized : trimmed;
}

const GRANT_TYPE_OPTIONS = [
  { value: 'authorization_code', title: '授权码模式', code: 'authorization_code' },
  { value: 'refresh_token', title: '刷新令牌', code: 'refresh_token' },
  { value: 'client_credentials', title: '客户端凭证', code: 'client_credentials' },
];

const DEFAULT_SCOPE_OPTIONS = ['openid', 'profile', 'email', 'phone', 'offline_access'];
const DEFAULT_SCOPE_SET = new Set(DEFAULT_SCOPE_OPTIONS);

const DETAIL_TABS = [
  { key: 'settings', label: '应用配置' },
  { key: 'protocol', label: '协议配置' },
  { key: 'authorization', label: '访问授权' },
  { key: 'rbac', label: '角色与权限' },
] as const;

type DetailTabKey = (typeof DETAIL_TABS)[number]['key'];
const DETAIL_TAB_KEYS = new Set<string>(DETAIL_TABS.map((t) => t.key));

const route = useRoute();
const router = useRouter();
const { copy } = useClipboard();
const confirm = useConfirm();
const userStore = useUserStore();

const activeTab = computed<DetailTabKey>(() => {
  const queryTab = String(route.query.tab || '');
  return DETAIL_TAB_KEYS.has(queryTab) ? (queryTab as DetailTabKey) : 'settings';
});

const visitedTabs = ref<Set<DetailTabKey>>(new Set([activeTab.value]));

watch(
  activeTab,
  (tab) => {
    if (!visitedTabs.value.has(tab)) {
      visitedTabs.value.add(tab);
    }
  },
  { immediate: true }
);

function setTab(key: DetailTabKey) {
  if (key === activeTab.value) return;
  void router.replace({ query: { ...route.query, tab: key } });
}

const clientIdParam = computed(() => String(route.params.id || ''));
const loading = ref(true);
const saving = ref(false);
const pendingAutoSave = ref(false);
const saveState = ref<'idle' | 'saving' | 'saved'>('idle');
let savedTimer: ReturnType<typeof setTimeout> | null = null;
const client = ref<OAuthClient | null>(null);
const initialSnapshot = ref('');

const secretDialogOpen = ref(false);
const secretDialogTitle = ref('客户端凭据');
const revealedSecret = ref('');

const form = reactive({
  name: '',
  description: '',
  homepage_url: '',
  redirect_uris: [''] as string[],
  post_logout_redirect_uris: [''] as string[],
  backchannel_logout_uri: '',
  backchannel_logout_session_required: false,
  custom_data: '',
  grant_types: [] as string[],
  require_pkce: false,
  require_mfa: false,
  scopes: [] as string[],
  custom_scopes: '',
  token_lifetime: 43200,
  refresh_token_lifetime: 604800,
  id_token_lifetime: 3600,
  allowed_audiences: [''] as string[],
  status: 1,
});

const isBuiltin = computed(() => isFirstPartyOAuthClient(client.value));
const isReadOnly = computed(() => isBuiltin.value && !userStore.isSuperAdmin);

function isGrantTypeDisabled(value: string): boolean {
  if (isReadOnly.value) return true;
  if (value === 'client_credentials' && !client.value?.is_confidential) return true;
  if (isBuiltin.value && value === 'authorization_code') return true;
  return false;
}

const isM2M = computed(
  () =>
    form.grant_types.length > 0 &&
    form.grant_types.includes('client_credentials') &&
    !form.grant_types.includes('authorization_code')
);

const appKindMeta = computed(() => {
  if (!client.value) {
    return { label: '应用', icon: AppWindow };
  }
  if (isM2M.value) {
    return { label: '机器对机器', icon: Server };
  }
  if (client.value.is_confidential) {
    return { label: '传统网页应用', icon: Globe };
  }
  if (client.value.redirect_uris?.some((u) => !/^https?:\/\//i.test(u))) {
    return { label: '原生应用', icon: Smartphone };
  }
  return { label: '单页应用', icon: AppWindow };
});

const credentialEndpoints = computed(() => {
  const origin = typeof window !== 'undefined' ? window.location.origin : '';
  return [
    { label: 'App ID (client_id)', value: client.value?.client_id || '', copyLabel: 'App ID', primary: true },
    { label: 'OIDC Discovery 端点', value: `${origin}/.well-known/openid-configuration`, copyLabel: 'OIDC Discovery 端点', primary: false },
    { label: 'JWKS 公钥端点', value: `${origin}/.well-known/jwks.json`, copyLabel: 'JWKS 公钥端点', primary: false },
    { label: '授权端点 (Authorize)', value: `${origin}/oauth/authorize`, copyLabel: '授权端点', primary: false },
    { label: '令牌端点 (Token)', value: `${origin}/oauth/token`, copyLabel: '令牌端点', primary: false },
    { label: '用户信息端点 (UserInfo)', value: `${origin}/oauth/userinfo`, copyLabel: '用户信息端点', primary: false },
    { label: '登出端点 (End Session)', value: `${origin}/oauth/logout`, copyLabel: '登出端点', primary: false },
  ];
});

const showAllEndpoints = ref(false);
const visibleEndpoints = computed(() =>
  showAllEndpoints.value ? credentialEndpoints.value : credentialEndpoints.value.slice(0, 2)
);

function backToList() {
  const tab = client.value?.is_third_party ? 'third-party' : 'mine';
  void router.push({ path: '/core/applications', query: { tab } });
}

function hydrateForm(record: OAuthClient) {
  const scopes = record.scopes || [];
  const presetScopes = scopes.filter((s) => DEFAULT_SCOPE_SET.has(s));
  const extraScopes = scopes.filter((s) => !DEFAULT_SCOPE_SET.has(s));

  form.name = record.name || '';
  form.description = record.description || '';
  form.homepage_url = record.homepage_url || '';
  form.redirect_uris = record.redirect_uris?.length ? [...record.redirect_uris] : [''];
  form.post_logout_redirect_uris = record.post_logout_redirect_uris?.length
    ? [...record.post_logout_redirect_uris]
    : [''];
  form.backchannel_logout_uri = record.backchannel_logout_uri || '';
  form.backchannel_logout_session_required = Boolean(record.backchannel_logout_session_required);
  form.custom_data = formatJsonObjectText(record.custom_data);
  form.grant_types = [...(record.grant_types || [])];
  form.require_pkce = Boolean(record.require_pkce);
  form.require_mfa = Boolean(record.require_mfa);
  form.scopes = presetScopes;
  form.custom_scopes = extraScopes.join(', ');
  form.token_lifetime = record.token_lifetime || 43200;
  form.refresh_token_lifetime = record.refresh_token_lifetime || 604800;
  form.id_token_lifetime = record.id_token_lifetime || 3600;
  form.allowed_audiences = record.allowed_audiences?.length ? [...record.allowed_audiences] : [''];
  form.status = record.status || 1;
}

function snapshotForm() {
  return JSON.stringify({
    name: form.name,
    description: form.description,
    homepage_url: form.homepage_url,
    redirect_uris: form.redirect_uris.map((u) => u.trim()).filter(Boolean),
    post_logout_redirect_uris: form.post_logout_redirect_uris.map((u) => u.trim()).filter(Boolean),
    backchannel_logout_uri: form.backchannel_logout_uri.trim(),
    backchannel_logout_session_required: form.backchannel_logout_session_required,
    custom_data: form.custom_data.trim(),
    grant_types: [...form.grant_types],
    require_pkce: form.require_pkce,
    require_mfa: form.require_mfa,
    scopes: [...form.scopes],
    custom_scopes: form.custom_scopes,
    token_lifetime: Number(form.token_lifetime) || 0,
    refresh_token_lifetime: Number(form.refresh_token_lifetime) || 0,
    id_token_lifetime: Number(form.id_token_lifetime) || 0,
    allowed_audiences: form.allowed_audiences.map((a) => a.trim()).filter(Boolean),
    status: form.status,
  });
}

const hasChanges = computed(
  () => Boolean(initialSnapshot.value) && snapshotForm() !== initialSnapshot.value
);

function buildScopes(): string[] {
  const extra = form.custom_scopes
    .split(/[,\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);
  return Array.from(new Set([...form.scopes, ...extra]));
}

function toggleArrayItem(list: string[], value: string, checked: boolean) {
  if (checked) {
    if (!list.includes(value)) list.push(value);
    return;
  }
  const index = list.indexOf(value);
  if (index >= 0) list.splice(index, 1);
}

function addStringListItem(
  field: 'redirect_uris' | 'post_logout_redirect_uris' | 'allowed_audiences'
) {
  form[field].push('');
}

function removeStringListItem(
  field: 'redirect_uris' | 'post_logout_redirect_uris' | 'allowed_audiences',
  index: number
) {
  if (form[field].length <= 1) {
    const hadValue = Boolean(form[field][0]?.trim());
    form[field] = [''];
    if (hadValue) {
      void handleAutoSave();
    }
    return;
  }
  form[field].splice(index, 1);
  void handleAutoSave();
}

async function handleCopyText(value: string, label: string) {
  if (!value) return;
  await copy(value);
  toast.success(`${label}已复制到剪贴板`);
}

async function loadClient() {
  if (!clientIdParam.value) return;
  loading.value = true;
  try {
    const detail = await getOAuthClient(clientIdParam.value);
    client.value = detail;
    hydrateForm(detail);
    initialSnapshot.value = snapshotForm();
  } catch (error: any) {
    toast.error(error?.message || '获取应用详情失败');
  } finally {
    loading.value = false;
  }
}

function scheduleSavedReset() {
  if (savedTimer) {
    clearTimeout(savedTimer);
  }
  savedTimer = setTimeout(() => {
    saveState.value = 'idle';
    savedTimer = null;
  }, 2000);
}

function handleChildSaveState(state: 'idle' | 'saving' | 'saved') {
  if (savedTimer) {
    clearTimeout(savedTimer);
    savedTimer = null;
  }
  saveState.value = state;
  if (state === 'saved') {
    scheduleSavedReset();
  }
}

function handleClientUpdated(updated: OAuthClient) {
  client.value = updated;
}

function handleSecretRotated(secret: string) {
  secretDialogTitle.value = '密钥重置成功';
  revealedSecret.value = secret;
  secretDialogOpen.value = true;
}

async function handleRegenerateSecret() {
  if (!client.value || isBuiltin.value) return;
  const result = await confirm.show({
    title: '重置 App Secret',
    content: `确定要为「${client.value.name}」重新生成密钥吗？旧密钥将立即失效，已集成的服务端应用需同步更换新密钥。`,
    confirmText: '确认重置',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    const res = await regenerateOAuthClientSecret(client.value.id);
    if (res.client_secret) {
      handleSecretRotated(res.client_secret);
    } else {
      toast.success('App Secret 已重置');
    }
  } catch (error: any) {
    toast.error(error?.message || '重置密钥失败');
  }
}

async function handleDeleteApp() {
  if (!client.value || isBuiltin.value) return;
  const result = await confirm.show({
    title: '确认删除应用',
    content: `确定要删除应用「${client.value.name}」吗？删除后依赖该应用的所有单点登录与令牌颁发将立即失效且不可恢复。`,
    confirmText: '确认删除',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await deleteOAuthClient(client.value.id);
    toast.success('应用已删除');
    backToList();
  } catch (error: any) {
    toast.error(error?.message || '删除应用失败');
  }
}

async function handleAutoSave() {
  if (!client.value || isReadOnly.value || !hasChanges.value) return;

  const name = form.name.trim();
  if (!name) {
    form.name = client.value.name || '';
    toast.error('应用名称不能为空');
    return;
  }
  if (form.grant_types.length === 0) {
    form.grant_types = [...(client.value.grant_types || [])];
    toast.error('请至少保留一种授权模式');
    return;
  }

  const jsonCheck = validateJsonObjectText(form.custom_data);
  if (!jsonCheck.ok) {
    toast.error('自定义数据必须为合法的 JSON 对象（如 {"plan": "pro"}）');
    return;
  }

  if (saving.value) {
    pendingAutoSave.value = true;
    return;
  }

  const savedSnapshot = snapshotForm();
  const redirectUris = form.redirect_uris.map((u) => u.trim()).filter(Boolean);
  const postLogoutRedirectUris = form.post_logout_redirect_uris.map((u) => u.trim()).filter(Boolean);
  const allowedAudiences = form.allowed_audiences.map((a) => a.trim()).filter(Boolean);

  saving.value = true;
  saveState.value = 'saving';
  try {
    const res = await updateOAuthClient(client.value.id, {
      name,
      description: form.description.trim(),
      update_description: true,
      homepage_url: form.homepage_url.trim(),
      update_homepage_url: true,
      redirect_uris: redirectUris,
      update_redirect_uris: true,
      post_logout_redirect_uris: postLogoutRedirectUris,
      update_post_logout_redirect_uris: true,
      backchannel_logout_uri: form.backchannel_logout_uri.trim(),
      backchannel_logout_session_required: form.backchannel_logout_session_required,
      custom_data: jsonCheck.normalized ? JSON.stringify(JSON.parse(jsonCheck.normalized)) : '',
      grant_types: [...form.grant_types],
      require_pkce: form.require_pkce,
      require_mfa: form.require_mfa,
      scopes: buildScopes(),
      token_lifetime: Math.max(60, Number(form.token_lifetime) || 43200),
      refresh_token_lifetime: Math.max(300, Number(form.refresh_token_lifetime) || 604800),
      id_token_lifetime: Math.max(60, Number(form.id_token_lifetime) || 3600),
      allowed_audiences: allowedAudiences,
      update_allowed_audiences: true,
      status: form.status,
    });
    if (res.client) {
      client.value = res.client;
    }
    initialSnapshot.value = savedSnapshot;
    if (snapshotForm() === savedSnapshot && res.client) {
      hydrateForm(res.client);
      initialSnapshot.value = snapshotForm();
    }
    saveState.value = 'saved';
    scheduleSavedReset();
  } catch (error: any) {
    saveState.value = 'idle';
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
    if (pendingAutoSave.value) {
      pendingAutoSave.value = false;
      if (hasChanges.value) {
        void handleAutoSave();
      }
    }
  }
}

onUnmounted(() => {
  if (savedTimer) {
    clearTimeout(savedTimer);
    savedTimer = null;
  }
});

watch(clientIdParam, (id, prev) => {
  if (id && id !== prev) {
    showAllEndpoints.value = false;
    void loadClient();
  }
});

onMounted(async () => {
  await loadClient();
  const createdSecret = history.state?.createdSecret;
  if (typeof createdSecret === 'string' && createdSecret) {
    secretDialogTitle.value = '应用创建成功';
    revealedSecret.value = createdSecret;
    secretDialogOpen.value = true;
    history.replaceState({ ...history.state, createdSecret: undefined }, '');
  }
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <nav class="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
      <button type="button" class="transition-colors hover:text-foreground" @click="backToList">
        应用管理
      </button>
      <ChevronRight class="size-3.5" />
      <span class="text-foreground">应用详情</span>
    </nav>

    <div v-if="loading" class="space-y-4">
      <div class="flex items-center gap-4">
        <Skeleton class="size-14 rounded-2xl" />
        <div class="space-y-2">
          <Skeleton class="h-7 w-52" />
          <Skeleton class="h-4 w-72" />
        </div>
      </div>
      <Skeleton class="h-9 w-96" />
      <Skeleton class="h-64 w-full max-w-4xl rounded-xl" />
    </div>

    <template v-else-if="client">
      <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
        <div class="flex min-w-0 items-center gap-4">
          <div
            class="flex size-14 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-[var(--hairline)] bg-surface text-foreground/80"
          >
            <img
              v-if="client.logo_url"
              :src="client.logo_url"
              :alt="client.name"
              class="h-full w-full object-cover"
            />
            <component :is="appKindMeta.icon" v-else class="size-6" />
          </div>

          <div class="min-w-0 space-y-1.5">
            <div class="flex flex-wrap items-center gap-2.5">
              <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">
                {{ client.name }}
              </h1>
              <Badge v-if="client.status !== 1" variant="destructive" class="font-normal">
                已禁用
              </Badge>
              <Badge v-if="isBuiltin" variant="secondary" class="font-normal">
                内置应用
              </Badge>
              <Badge v-if="client.is_third_party" variant="secondary" class="font-normal">
                第三方应用
              </Badge>
            </div>

            <div class="flex flex-wrap items-center gap-x-2.5 gap-y-1 text-xs text-muted-foreground">
              <span>{{ appKindMeta.label }}</span>
              <span aria-hidden="true">·</span>
              <button
                type="button"
                class="inline-flex items-center gap-1 transition-colors hover:text-foreground"
                @click="handleCopyText(client.client_id, 'App ID')"
              >
                <span>App ID:</span>
                <span class="font-mono">{{ client.client_id }}</span>
                <Copy class="size-3" />
              </button>
            </div>
          </div>
        </div>

        <div v-if="saveState !== 'idle'" class="flex shrink-0 items-center gap-2.5">
          <span v-if="saveState === 'saving'" class="text-xs text-muted-foreground">
            保存中...
          </span>
          <span v-else-if="saveState === 'saved'" class="inline-flex items-center gap-1.5 text-xs text-muted-foreground">
            <span class="size-1.5 rounded-full bg-emerald-500" />
            已保存
          </span>
        </div>
      </header>

      <div class="shrink-0 border-b border-[var(--hairline)]">
        <div class="flex items-center gap-7 overflow-x-auto" role="tablist" aria-label="应用详情">
          <button
            v-for="tab in DETAIL_TABS"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="relative shrink-0 whitespace-nowrap pb-3 text-sm font-medium transition-colors"
            :class="
              activeTab === tab.key
                ? 'text-pill-active-icon'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="setTab(tab.key)"
          >
            {{ tab.label }}
            <span
              v-if="activeTab === tab.key"
              class="absolute bottom-0 left-0 right-0 h-0.5 rounded-full bg-pill-active-icon"
            />
          </button>
        </div>
      </div>

      <div class="min-h-0 flex-1 overflow-y-auto pr-1 pb-6">
        <div v-if="visitedTabs.has('settings')" v-show="activeTab === 'settings'" class="max-w-4xl space-y-5">
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h2 class="text-sm font-semibold text-foreground">基本信息</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="detail-app-name">应用名称</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="detail-app-name"
                  v-model="form.name"
                  :disabled="isReadOnly"
                  placeholder="请输入应用名称"
                  @blur="handleAutoSave"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="detail-app-desc">描述</Label>
                </div>
                <Input
                  id="detail-app-desc"
                  v-model="form.description"
                  :disabled="isReadOnly"
                  placeholder="请输入应用描述"
                  @blur="handleAutoSave"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="detail-app-homepage">应用主页 URL</Label>
                </div>
                <Input
                  id="detail-app-homepage"
                  v-model="form.homepage_url"
                  :disabled="isReadOnly"
                  placeholder="https://app.example.com"
                  class="font-mono text-xs"
                  @blur="handleAutoSave"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <div>
                  <Label>启用状态</Label>
                </div>
                <div class="flex items-center justify-between gap-4">
                  <span class="text-xs text-muted-foreground">禁用后无法登录或换取令牌</span>
                  <Switch
                    :model-value="form.status === 1"
                    :disabled="isBuiltin"
                    @update:model-value="
                      (checked) => {
                        form.status = checked ? 1 : 2;
                        void handleAutoSave();
                      }
                    "
                  />
                </div>
              </div>
            </div>
          </section>

          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h2 class="text-sm font-semibold text-foreground">回调与扩展</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label>重定向 URIs</Label>
                  <span v-if="!isM2M" class="text-xs text-destructive">*</span>
                </div>
                <div class="space-y-2">
                  <div
                    v-for="(_, index) in form.redirect_uris"
                    :key="index"
                    class="flex items-center gap-2"
                  >
                    <Input
                      v-model="form.redirect_uris[index]"
                      :disabled="isReadOnly"
                      placeholder="https://your.website.com/callback"
                      class="font-mono text-xs"
                      @blur="handleAutoSave"
                    />
                    <Button
                      v-if="!isReadOnly"
                      type="button"
                      variant="ghost"
                      size="icon"
                      class="h-9 w-9 shrink-0 text-muted-foreground hover:text-destructive"
                      title="移除"
                      @click="removeStringListItem('redirect_uris', index)"
                    >
                      <Trash2 class="h-4 w-4" />
                    </Button>
                  </div>
                  <button
                    v-if="!isReadOnly"
                    type="button"
                    class="inline-flex items-center gap-1.5 text-xs font-medium text-pill-active-icon transition-opacity hover:opacity-80"
                    @click="addStringListItem('redirect_uris')"
                  >
                    <PlusCircle class="h-3.5 w-3.5" />
                    新增
                  </button>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label>登出后重定向 URIs</Label>
                </div>
                <div class="space-y-2">
                  <div
                    v-for="(_, index) in form.post_logout_redirect_uris"
                    :key="index"
                    class="flex items-center gap-2"
                  >
                    <Input
                      v-model="form.post_logout_redirect_uris[index]"
                      :disabled="isReadOnly"
                      placeholder="https://your.website.com/home"
                      class="font-mono text-xs"
                      @blur="handleAutoSave"
                    />
                    <Button
                      v-if="!isReadOnly"
                      type="button"
                      variant="ghost"
                      size="icon"
                      class="h-9 w-9 shrink-0 text-muted-foreground hover:text-destructive"
                      title="移除"
                      @click="removeStringListItem('post_logout_redirect_uris', index)"
                    >
                      <Trash2 class="h-4 w-4" />
                    </Button>
                  </div>
                  <button
                    v-if="!isReadOnly"
                    type="button"
                    class="inline-flex items-center gap-1.5 text-xs font-medium text-pill-active-icon transition-opacity hover:opacity-80"
                    @click="addStringListItem('post_logout_redirect_uris')"
                  >
                    <PlusCircle class="h-3.5 w-3.5" />
                    新增
                  </button>
                </div>
              </div>

              <!-- Back-Channel Logout -->
              <div class="grid grid-cols-1 gap-2 md:grid-cols-[180px_1fr] md:items-start">
                <div class="md:pt-2">
                  <Label>Back-Channel 登出 URI</Label>
                </div>
                <div class="space-y-2.5">
                  <Input
                    v-model="form.backchannel_logout_uri"
                    :disabled="isReadOnly"
                    placeholder="https://your.app.com/v1/auth/backchannel-logout"
                    class="font-mono text-xs"
                    @blur="handleAutoSave"
                  />
                  <label class="flex items-center gap-2 text-xs text-muted-foreground">
                    <Switch
                      :model-value="form.backchannel_logout_session_required"
                      :disabled="isReadOnly"
                      @update:model-value="
                        (v) => {
                          form.backchannel_logout_session_required = Boolean(v);
                          handleAutoSave();
                        }
                      "
                    />
                    <span>登出令牌要求携带会话 ID（sid）</span>
                  </label>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="detail-custom-data">自定义数据 (JSON)</Label>
                </div>
                <div class="space-y-1.5">
                  <Textarea
                    id="detail-custom-data"
                    v-model="form.custom_data"
                    :disabled="isReadOnly"
                    placeholder='{"tier": "enterprise"}'
                    class="min-h-[88px] font-mono text-xs"
                    @blur="handleAutoSave"
                  />
                  <p class="text-xs text-muted-foreground">需为合法 JSON 对象</p>
                </div>
              </div>
            </div>
          </section>

          <section v-if="!isBuiltin" class="rounded-xl border border-destructive/30 bg-surface">
            <div class="flex items-center gap-2 border-b border-[var(--hairline)] px-6 py-4">
              <ShieldAlert class="size-4 text-destructive" />
              <h2 class="text-sm font-semibold text-foreground">凭据与危险操作</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                v-if="client.is_confidential"
                class="flex flex-wrap items-center justify-between gap-4 py-4"
              >
                <div class="space-y-0.5">
                  <div class="text-sm font-medium text-foreground">重置 App Secret</div>
                  <p class="text-xs text-muted-foreground">生成新密钥并使旧密钥立即失效</p>
                </div>
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="h-8 gap-1.5 text-xs"
                  @click="handleRegenerateSecret"
                >
                  <KeyRound class="size-3.5" />
                  重置密钥
                </Button>
              </div>

              <div class="flex flex-wrap items-center justify-between gap-4 py-4">
                <div class="space-y-0.5">
                  <div class="text-sm font-medium text-destructive">删除此应用</div>
                  <p class="text-xs text-muted-foreground">永久删除应用及配置，不可撤销</p>
                </div>
                <Button
                  type="button"
                  variant="destructive"
                  size="sm"
                  class="h-8 gap-1.5 text-xs"
                  @click="handleDeleteApp"
                >
                  <Trash2 class="size-3.5" />
                  删除应用
                </Button>
              </div>
            </div>
          </section>
        </div>

        <div v-if="visitedTabs.has('protocol')" v-show="activeTab === 'protocol'" class="max-w-4xl space-y-5">
          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="flex flex-wrap items-center justify-between gap-2 border-b border-[var(--hairline)] px-6 py-4">
              <h2 class="text-sm font-semibold text-foreground">应用凭据与 OIDC 端点</h2>
              <div class="flex items-center gap-2">
                <Badge variant="secondary" class="text-[11px] font-normal">
                  {{ client.is_confidential ? '机密客户端' : '公共客户端' }}
                </Badge>
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  class="h-7 px-2 text-xs text-muted-foreground hover:text-foreground"
                  @click="showAllEndpoints = !showAllEndpoints"
                >
                  {{ showAllEndpoints ? '收起其余端点' : '展开全部端点' }}
                </Button>
              </div>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                v-for="ep in visibleEndpoints"
                :key="ep.label"
                class="flex flex-col gap-1.5 py-3 sm:flex-row sm:items-center sm:gap-4"
              >
                <span class="w-44 shrink-0 text-xs text-muted-foreground">{{ ep.label }}</span>
                <code
                  class="min-w-0 flex-1 truncate rounded-md bg-muted/40 px-2.5 py-1.5 font-mono text-xs select-all"
                  :class="ep.primary ? 'font-medium text-foreground' : 'text-muted-foreground'"
                  :title="ep.value"
                >
                  {{ ep.value }}
                </code>
                <Button
                  type="button"
                  variant="ghost"
                  size="icon"
                  class="size-7 shrink-0 text-muted-foreground hover:text-foreground"
                  :title="`复制 ${ep.copyLabel}`"
                  @click="handleCopyText(ep.value, ep.copyLabel)"
                >
                  <Copy class="size-3.5" />
                </Button>
              </div>
            </div>
          </section>

          <section class="rounded-xl border border-[var(--hairline)] bg-surface">
            <div class="border-b border-[var(--hairline)] px-6 py-4">
              <h2 class="text-sm font-semibold text-foreground">授权与令牌</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)] px-6">
              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label>授权模式</Label>
                </div>
                <div class="grid grid-cols-1 gap-2 sm:grid-cols-2">
                  <label
                    v-for="opt in GRANT_TYPE_OPTIONS"
                    :key="opt.value"
                    :title="
                      opt.value === 'client_credentials' && !client.is_confidential
                        ? '仅机密客户端支持 client_credentials'
                        : isBuiltin && opt.value === 'authorization_code'
                          ? '内置应用必须保留授权码模式'
                          : undefined
                    "
                    class="flex items-center gap-2.5 rounded-lg border px-3.5 py-2.5 text-sm transition-colors select-none"
                    :class="[
                      isGrantTypeDisabled(opt.value) ? 'cursor-not-allowed opacity-60' : 'cursor-pointer',
                      form.grant_types.includes(opt.value)
                        ? 'border-foreground/30 bg-muted/50 text-foreground'
                        : isGrantTypeDisabled(opt.value)
                          ? 'border-[var(--hairline)] bg-background text-muted-foreground'
                          : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground',
                    ]"
                  >
                    <Checkbox
                      :model-value="form.grant_types.includes(opt.value)"
                      :disabled="isGrantTypeDisabled(opt.value)"
                      @update:model-value="
                        (checked) => {
                          if (isGrantTypeDisabled(opt.value)) return;
                          toggleArrayItem(form.grant_types, opt.value, Boolean(checked));
                          void handleAutoSave();
                        }
                      "
                    />
                    <div class="min-w-0">
                      <div class="flex items-center gap-1.5 text-xs font-medium text-foreground">
                        <span>{{ opt.title }}</span>
                        <span
                          v-if="opt.value === 'client_credentials' && !client.is_confidential"
                          class="text-[10px] font-normal text-muted-foreground"
                        >
                          仅机密客户端
                        </span>
                      </div>
                      <div class="truncate font-mono text-[11px] text-muted-foreground">{{ opt.code }}</div>
                    </div>
                  </label>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <div>
                  <Label>强制 PKCE (S256)</Label>
                </div>
                <div class="flex items-center justify-between gap-4">
                  <span class="text-xs text-muted-foreground">
                    {{
                      client.is_confidential
                        ? '开启后授权码交换阶段必须校验 S256 Code Challenge。'
                        : '公共客户端已由协议规范默认强制使用 S256 PKCE。'
                    }}
                  </span>
                  <Switch
                    :model-value="form.require_pkce || !client.is_confidential"
                    :disabled="isBuiltin || !client.is_confidential"
                    @update:model-value="
                      (checked) => {
                        form.require_pkce = Boolean(checked);
                        void handleAutoSave();
                      }
                    "
                  />
                </div>
              </div>

              <div
                v-if="!isReadOnly"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <div>
                  <Label>强制多因素认证 (MFA)</Label>
                </div>
                <div class="flex items-center justify-between gap-4">
                  <span class="text-xs text-muted-foreground">
                    开启后，仅允许已通过 TOTP 或通行密钥等多因素认证的用户会话访问此应用。
                  </span>
                  <Switch
                    :model-value="form.require_mfa"
                    @update:model-value="
                      (checked) => {
                        form.require_mfa = Boolean(checked);
                        void handleAutoSave();
                      }
                    "
                  />
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-1.5">
                  <Label>权限范围 (Scopes)</Label>
                </div>
                <div class="space-y-2.5">
                  <div class="flex flex-wrap gap-2">
                    <label
                      v-for="scope in DEFAULT_SCOPE_OPTIONS"
                      :key="scope"
                      class="flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm transition-colors select-none"
                      :class="[
                        isReadOnly ? 'cursor-not-allowed opacity-60' : 'cursor-pointer',
                        form.scopes.includes(scope)
                          ? 'border-foreground/30 bg-muted/50 text-foreground'
                          : isReadOnly
                            ? 'border-[var(--hairline)] bg-background text-muted-foreground'
                            : 'border-[var(--hairline)] bg-background text-muted-foreground hover:border-foreground/20 hover:text-foreground',
                      ]"
                    >
                      <Checkbox
                        :model-value="form.scopes.includes(scope)"
                        :disabled="isReadOnly"
                        @update:model-value="
                          (checked) => {
                            toggleArrayItem(form.scopes, scope, Boolean(checked));
                            void handleAutoSave();
                          }
                        "
                      />
                      <span class="font-mono text-xs">{{ scope }}</span>
                    </label>
                  </div>
                  <Input
                    v-model="form.custom_scopes"
                    :disabled="isReadOnly"
                    placeholder="自定义 Scope（逗号或空格分隔）"
                    @blur="handleAutoSave"
                  />
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label>令牌有效期</Label>
                </div>
                <div class="grid grid-cols-1 gap-4 sm:grid-cols-3">
                  <div class="space-y-1.5">
                    <Label for="detail-access-ttl" class="text-xs text-muted-foreground">
                      Access Token（秒）
                    </Label>
                    <NumberField
                      id="detail-access-ttl"
                      v-model="form.token_lifetime"
                      :disabled="isReadOnly"
                      :min="60"
                      :step="60"
                      :format-options="{ useGrouping: false }"
                      @update:model-value="() => void handleAutoSave()"
                    >
                      <NumberFieldContent>
                        <NumberFieldDecrement />
                        <NumberFieldInput class="font-mono text-xs tabular-nums" @blur="handleAutoSave" />
                        <NumberFieldIncrement />
                      </NumberFieldContent>
                    </NumberField>
                  </div>

                  <div class="space-y-1.5">
                    <Label for="detail-refresh-ttl" class="text-xs text-muted-foreground">
                      Refresh Token（秒）
                    </Label>
                    <NumberField
                      id="detail-refresh-ttl"
                      v-model="form.refresh_token_lifetime"
                      :disabled="isReadOnly"
                      :min="300"
                      :step="300"
                      :format-options="{ useGrouping: false }"
                      @update:model-value="() => void handleAutoSave()"
                    >
                      <NumberFieldContent>
                        <NumberFieldDecrement />
                        <NumberFieldInput class="font-mono text-xs tabular-nums" @blur="handleAutoSave" />
                        <NumberFieldIncrement />
                      </NumberFieldContent>
                    </NumberField>
                  </div>

                  <div class="space-y-1.5">
                    <Label for="detail-id-ttl" class="text-xs text-muted-foreground">
                      ID Token（秒）
                    </Label>
                    <NumberField
                      id="detail-id-ttl"
                      v-model="form.id_token_lifetime"
                      :disabled="isReadOnly"
                      :min="60"
                      :step="60"
                      :format-options="{ useGrouping: false }"
                      @update:model-value="() => void handleAutoSave()"
                    >
                      <NumberFieldContent>
                        <NumberFieldDecrement />
                        <NumberFieldInput class="font-mono text-xs tabular-nums" @blur="handleAutoSave" />
                        <NumberFieldIncrement />
                      </NumberFieldContent>
                    </NumberField>
                  </div>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[180px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label>允许的受众 (Audiences)</Label>
                </div>
                <div class="space-y-2">
                  <div
                    v-for="(_, index) in form.allowed_audiences"
                    :key="index"
                    class="flex items-center gap-2"
                  >
                    <Input
                      v-model="form.allowed_audiences[index]"
                      :disabled="isReadOnly"
                      placeholder="https://api.example.com"
                      class="font-mono text-xs"
                      @blur="handleAutoSave"
                    />
                    <Button
                      v-if="!isReadOnly"
                      type="button"
                      variant="ghost"
                      size="icon"
                      class="h-9 w-9 shrink-0 text-muted-foreground hover:text-destructive"
                      title="移除"
                      @click="removeStringListItem('allowed_audiences', index)"
                    >
                      <Trash2 class="h-4 w-4" />
                    </Button>
                  </div>
                  <button
                    v-if="!isReadOnly"
                    type="button"
                    class="inline-flex items-center gap-1.5 text-xs font-medium text-pill-active-icon transition-opacity hover:opacity-80"
                    @click="addStringListItem('allowed_audiences')"
                  >
                    <PlusCircle class="h-3.5 w-3.5" />
                    新增
                  </button>
                </div>
              </div>
            </div>
          </section>
        </div>

        <!-- Tab 3：访问授权 -->
        <div v-if="visitedTabs.has('authorization')" v-show="activeTab === 'authorization'">
          <AppAuthorizationTab
            :client="client"
            :is-builtin="isBuiltin"
            @updated="handleClientUpdated"
            @save-state="handleChildSaveState"
          />
        </div>

        <!-- Tab 4：角色与权限 -->
        <div v-if="visitedTabs.has('rbac')" v-show="activeTab === 'rbac'" class="flex h-full min-h-[520px] flex-col">
          <AppRbacTab :client="client" />
        </div>
      </div>
    </template>

    <!-- 密钥展示弹窗 -->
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
          <div v-if="client?.client_id" class="space-y-1.5">
            <Label>App ID</Label>
            <div class="flex gap-2">
              <Input :model-value="client.client_id" readonly class="font-mono text-xs" />
              <Button
                type="button"
                variant="outline"
                size="sm"
                @click="handleCopyText(client.client_id, 'App ID')"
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
