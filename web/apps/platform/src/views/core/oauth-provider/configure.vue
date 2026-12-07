<script lang="ts" setup>
import { ArrowLeft, Check, Copy } from 'lucide-vue-next';
import { computed, onBeforeUnmount, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { useClipboard } from '@vueuse/core';
import { createOAuthProvider } from '@cool/api/polaris/v1/oauth-provider';
import { Button } from '@cool/ui/components/ui/button';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Switch } from '@cool/ui/components/ui/switch';
import { Textarea } from '@cool/ui/components/ui/textarea';
import {
  buildProviderExtraConfig,
  categoryLabels,
  createEmptyStructuredExtra,
  getProviderLoginModeMeta,
  getProviderLoginModes,
  isCustomEndpointProvider,
  isValidHttpUrl,
  providerTypeByValue,
  resolveProviderCategory,
  type ProviderLoginModeMeta,
} from './catalog';

const route = useRoute();
const router = useRouter();
const { copy } = useClipboard();

const submitting = ref(false);
const copiedCallback = ref(false);
let copiedTimer: ReturnType<typeof setTimeout> | null = null;

onBeforeUnmount(() => {
  if (copiedTimer) {
    clearTimeout(copiedTimer);
    copiedTimer = null;
  }
});

const providerTypeParam = computed(() => String(route.params.providerType || ''));
const providerMeta = computed(() => providerTypeByValue.get(providerTypeParam.value) ?? null);
const category = computed(() =>
  resolveProviderCategory(route.query.category || providerMeta.value?.category)
);
const isWeChat = computed(() => providerMeta.value?.value === 'wechat');
const isWeCom = computed(() => providerMeta.value?.value === 'wecom');
const isGitLab = computed(() => providerMeta.value?.value === 'gitlab');
const isMicrosoft = computed(() => providerMeta.value?.value === 'microsoft');
const isCustom = computed(() => isCustomEndpointProvider(providerMeta.value?.value || ''));
const loginModes = computed(() => getProviderLoginModes(providerMeta.value?.value || ''));
const supportedModeSummary = computed(() =>
  loginModes.value
    .filter((mode) => mode.supported)
    .map((mode) => mode.name)
    .join('、')
);
const callbackUrl = computed(() => `${window.location.origin}/auth/callback`);

const form = reactive({
  name: '',
  display_name: '',
  client_id: '',
  client_secret: '',
  extra_config: '',
  status: 1,
  ...createEmptyStructuredExtra(),
});

const isWeChatMiniProgram = computed(
  () => isWeChat.value && form.login_mode === 'miniprogram'
);
const isWeChatMpOAuth = computed(() => isWeChat.value && form.login_mode === 'mp_oauth');

const clientIdLabel = computed(() => {
  if (isWeCom.value) return 'CorpID';
  if (isWeChatMiniProgram.value) return '小程序 AppID';
  if (isWeChatMpOAuth.value) return '公众号 AppID';
  return 'Client ID / AppID';
});

const clientSecretLabel = computed(() => {
  if (isWeChatMiniProgram.value) return '小程序 AppSecret';
  if (isWeChatMpOAuth.value) return '公众号 AppSecret';
  return 'Client Secret';
});

watch(
  providerMeta,
  (meta) => {
    form.client_id = '';
    form.client_secret = '';
    form.extra_config = '';
    form.status = 1;
    Object.assign(form, createEmptyStructuredExtra());

    const modes = getProviderLoginModes(meta?.value || '');
    if (modes.length > 0) {
      const initialMode = modes[0];
      form.login_mode = initialMode.value;
      form.name = initialMode.defaultName;
      form.display_name = initialMode.defaultDisplayName;
      return;
    }

    form.name = meta?.value || '';
    form.display_name = meta?.name || '';
    if (meta?.value === 'oidc') {
      form.scope = 'openid profile email';
    }
  },
  { immediate: true }
);

function handleSelectLoginMode(mode: ProviderLoginModeMeta) {
  if (!mode.supported || !providerMeta.value) return;
  const previousMode = getProviderLoginModeMeta(providerMeta.value.value, form.login_mode);
  if (!form.name.trim() || form.name === previousMode?.defaultName) {
    form.name = mode.defaultName;
  }
  if (!form.display_name.trim() || form.display_name === previousMode?.defaultDisplayName) {
    form.display_name = mode.defaultDisplayName;
  }
  form.login_mode = mode.value;
}

function handleBack() {
  if (route.query.from === 'list') {
    void router.push({ path: '/core/oauth-provider', query: { category: category.value } });
    return;
  }
  void router.push({ path: '/core/oauth-provider/create', query: { category: category.value } });
}

function handleBackToCatalog() {
  void router.push({ path: '/core/oauth-provider/create', query: { category: category.value } });
}

async function handleCopyCallback() {
  await copy(callbackUrl.value);
  copiedCallback.value = true;
  if (copiedTimer) clearTimeout(copiedTimer);
  copiedTimer = setTimeout(() => {
    copiedCallback.value = false;
  }, 1200);
  toast.success('回调地址已复制到剪贴板');
}

async function handleSubmit() {
  if (!providerMeta.value) return;
  if (!form.name.trim() || !form.display_name.trim() || !form.client_id.trim()) {
    toast.error('请填写完整标识、显示名称和 Client ID');
    return;
  }
  if (!form.client_secret.trim()) {
    toast.error('请输入 Client Secret');
    return;
  }
  if (isWeCom.value && !form.agent_id.trim() && !form.extra_config.includes('agent_id')) {
    toast.error('企业微信登录需要填写应用 Agent ID');
    return;
  }
  if (isGitLab.value && form.base_url.trim() && !isValidHttpUrl(form.base_url)) {
    toast.error('请输入合法的 GitLab 实例地址（http:// 或 https://）');
    return;
  }
  if (
    isCustom.value &&
    (!isValidHttpUrl(form.auth_url) ||
      !isValidHttpUrl(form.token_url) ||
      !isValidHttpUrl(form.userinfo_url))
  ) {
    toast.error('请填写合法的授权、令牌与用户信息端点 URL（http:// 或 https://）');
    return;
  }

  let extraConfig = '';
  try {
    extraConfig = buildProviderExtraConfig(providerMeta.value.value, form.extra_config, form);
  } catch {
    toast.error('扩展配置必须是合法的 JSON 对象');
    return;
  }

  submitting.value = true;
  try {
    await createOAuthProvider({
      name: form.name.trim(),
      display_name: form.display_name.trim(),
      provider_type: providerMeta.value.value,
      client_id: form.client_id.trim(),
      client_secret: form.client_secret.trim(),
      extra_config: extraConfig,
      status: form.status,
    });
    toast.success('创建成功');
    void router.push({ path: '/core/oauth-provider', query: { category: category.value } });
  } catch (error: any) {
    toast.error(error?.message || '创建失败');
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <!-- 顶部返回导航 -->
    <div class="shrink-0">
      <button
        type="button"
        class="inline-flex items-center gap-1.5 text-sm text-muted-foreground transition-colors hover:text-foreground"
        @click="handleBack"
      >
        <ArrowLeft class="h-4 w-4" />
        返回
      </button>
    </div>

    <!-- 未匹配到身份源类型的兜底提示 -->
    <div
      v-if="!providerMeta"
      class="rounded-2xl border border-[var(--hairline)] bg-surface py-16 text-center shadow-[var(--card-shadow)]"
    >
      <div class="text-sm font-medium text-foreground">未找到对应的身份源类型</div>
      <p class="mt-1 text-xs text-muted-foreground">请返回选择受支持的身份源重新配置</p>
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="mt-4 h-8 rounded-xl text-xs"
        @click="handleBackToCatalog"
      >
        返回选择身份源
      </Button>
    </div>

    <template v-else>
      <!-- 无卡片头部信息 -->
      <div class="flex shrink-0 flex-wrap items-center gap-4 py-1">
        <div
          class="flex h-12 w-12 shrink-0 items-center justify-center rounded-xl border border-[var(--hairline)] bg-surface p-2 shadow-[var(--card-shadow)]"
        >
          <img :src="providerMeta.icon" :alt="providerMeta.name" class="h-7 w-7 object-contain" />
        </div>

        <div class="min-w-0 space-y-1.5">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="truncate text-xl font-semibold tracking-tight text-foreground">
              配置{{ providerMeta.name }}认证源
            </h1>
            <span
              class="rounded-md border border-[var(--hairline)] bg-surface/80 px-2 py-0.5 text-xs font-medium text-foreground/80"
            >
              {{ categoryLabels[providerMeta.category] }}
            </span>
          </div>
          <p class="text-xs text-muted-foreground">
            {{ providerMeta.description }}
          </p>
        </div>
      </div>

      <!-- 主体配置表单卡片 -->
      <form
        class="flex min-h-0 flex-1 flex-col overflow-hidden"
        @submit.prevent="handleSubmit"
      >
        <div class="min-h-0 flex-1 space-y-4 overflow-y-auto pr-1 pb-4">
          <!-- 多场景：登录模式选择 -->
          <section
            v-if="loginModes.length > 0"
            class="rounded-2xl bg-surface p-6 shadow-[var(--card-shadow)]"
          >
            <div class="mb-4 border-b border-[var(--hairline)] pb-3">
              <h2 class="text-base font-semibold text-foreground">登录模式</h2>
              <p class="mt-1 text-xs text-muted-foreground">
                选择要接入的{{ providerMeta.name }}登录场景，当前支持{{ supportedModeSummary }}。
              </p>
            </div>

            <div
              class="grid grid-cols-1 gap-2.5 sm:grid-cols-2"
              :class="loginModes.length >= 3 ? 'lg:grid-cols-3' : ''"
            >
              <button
                v-for="mode in loginModes"
                :key="mode.value"
                type="button"
                :disabled="!mode.supported"
                class="flex flex-col justify-between rounded-xl border p-3.5 text-left transition-all"
                :class="
                  !mode.supported
                    ? 'cursor-not-allowed border-[var(--hairline)] bg-canvas/40 opacity-60'
                    : form.login_mode === mode.value
                      ? 'border-pill-active-icon bg-accent-soft/45 shadow-xs'
                      : 'border-[var(--hairline)] bg-surface hover:border-foreground/20 hover:bg-surface-hover'
                "
                @click="handleSelectLoginMode(mode)"
              >
                <div class="flex items-start justify-between gap-2">
                  <span class="text-sm font-semibold text-foreground">{{ mode.name }}</span>
                  <div class="flex shrink-0 items-center gap-1.5">
                    <span
                      class="rounded bg-canvas px-1.5 py-0.5 text-[10px] font-medium text-muted-foreground"
                    >
                      {{ mode.scene }}
                    </span>
                    <span
                      v-if="!mode.supported"
                      class="rounded border border-[var(--hairline)] px-1.5 py-0.5 text-[10px] text-muted-foreground"
                    >
                      暂未接入
                    </span>
                  </div>
                </div>
                <p class="mt-2 line-clamp-2 text-xs leading-relaxed text-muted-foreground">
                  {{ mode.description }}
                </p>
              </button>
            </div>
          </section>

          <!-- 卡片 1：基本信息 -->
          <section class="rounded-2xl bg-surface p-6 shadow-[var(--card-shadow)]">
            <div class="mb-4 border-b border-[var(--hairline)] pb-3">
              <h2 class="text-base font-semibold text-foreground">基本信息</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)]">
              <div
                class="grid grid-cols-1 gap-2 py-4 first:pt-0 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="cfg-display-name">显示名称</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="cfg-display-name"
                  v-model="form.display_name"
                  :placeholder="`例如：${providerMeta.name}`"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="cfg-name">唯一标识</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <div class="space-y-1.5">
                  <Input
                    id="cfg-name"
                    v-model="form.name"
                    :placeholder="`例如：${providerMeta.value}`"
                    class="font-mono text-xs"
                  />
                  <p class="text-xs text-muted-foreground">
                    用于唯一区分当前认证源配置，建议使用字母、数字或连字符。
                  </p>
                </div>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 last:pb-0 md:grid-cols-[200px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <div>
                  <Label>启用状态</Label>
                </div>
                <div class="flex items-center justify-between gap-4">
                  <span class="text-xs text-muted-foreground">
                    启用后，用户可在登录页与个人中心使用该身份源登录或绑定账号。
                  </span>
                  <Switch
                    :model-value="form.status === 1"
                    @update:model-value="(checked) => (form.status = checked ? 1 : 2)"
                  />
                </div>
              </div>
            </div>
          </section>

          <!-- 卡片 2：凭据与回调 -->
          <section class="rounded-2xl bg-surface p-6 shadow-[var(--card-shadow)]">
            <div class="mb-4 border-b border-[var(--hairline)] pb-3">
              <h2 class="text-base font-semibold text-foreground">凭据与回调</h2>
            </div>

            <div class="divide-y divide-[var(--hairline)]">
              <div
                v-if="!isWeChatMiniProgram"
                class="grid grid-cols-1 gap-2 py-4 first:pt-0 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="cfg-callback-url">回调地址</Label>
                </div>
                <div class="space-y-1.5">
                  <div class="flex gap-2">
                    <Input
                      id="cfg-callback-url"
                      :model-value="callbackUrl"
                      readonly
                      class="font-mono text-xs text-muted-foreground"
                    />
                    <Button
                      type="button"
                      variant="outline"
                      size="icon"
                      class="h-9 w-9 shrink-0"
                      title="复制回调地址"
                      @click="handleCopyCallback"
                    >
                      <Check v-if="copiedCallback" class="h-4 w-4 text-emerald-500" />
                      <Copy v-else class="h-4 w-4" />
                    </Button>
                  </div>
                  <p class="text-xs text-muted-foreground">
                    {{
                      isWeChatMpOAuth
                        ? '请将该域名配置到微信公众号后台「网页授权域名」中。'
                        : '请将该地址配置到对应开放平台应用的授权回调域 / 重定向 URI 中。'
                    }}
                  </p>
                </div>
              </div>

              <div
                v-else
                class="grid grid-cols-1 gap-2 py-4 first:pt-0 md:grid-cols-[200px_minmax(0,1fr)] md:items-center md:gap-6"
              >
                <div>
                  <Label>接入方式</Label>
                </div>
                <p class="text-xs text-muted-foreground">
                  微信小程序在客户端调用 <code class="font-mono">wx.login()</code> 获取临时登录凭证 <code class="font-mono">code</code> 后换取用户 OpenID，无需配置网页回调地址。
                </p>
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="cfg-client-id">{{ clientIdLabel }}</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="cfg-client-id"
                  v-model="form.client_id"
                  placeholder="请输入应用 Client ID / AppID / CorpID"
                  class="font-mono text-xs"
                />
              </div>

              <div
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="cfg-client-secret">{{ clientSecretLabel }}</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="cfg-client-secret"
                  v-model="form.client_secret"
                  type="password"
                  autocomplete="new-password"
                  placeholder="请输入应用 Client Secret"
                  class="font-mono text-xs"
                />
              </div>

              <!-- 微信网页授权可选 Scope -->
              <div
                v-if="isWeChatMpOAuth"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="cfg-wechat-scope">授权范围 (Scope)</Label>
                </div>
                <div class="space-y-1.5">
                  <Input
                    id="cfg-wechat-scope"
                    v-model="form.scope"
                    placeholder="snsapi_userinfo"
                    class="font-mono text-xs"
                  />
                  <p class="text-xs text-muted-foreground">
                    留空默认使用 <code class="font-mono">snsapi_userinfo</code>（弹出授权页获取昵称头像），静默授权可填 <code class="font-mono">snsapi_base</code>。
                  </p>
                </div>
              </div>

              <!-- 企业微信专属字段 -->
              <div
                v-if="isWeCom"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="flex items-center gap-1 md:pt-2">
                  <Label for="cfg-agent-id">企业微信 Agent ID</Label>
                  <span class="text-xs text-destructive">*</span>
                </div>
                <Input
                  id="cfg-agent-id"
                  v-model="form.agent_id"
                  placeholder="例如：1000002"
                  class="font-mono text-xs"
                />
              </div>

              <!-- GitLab 专属字段 -->
              <div
                v-if="isGitLab"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="cfg-gitlab-url">GitLab 实例地址</Label>
                </div>
                <div class="space-y-1.5">
                  <Input
                    id="cfg-gitlab-url"
                    v-model="form.base_url"
                    placeholder="https://gitlab.com"
                    class="font-mono text-xs"
                  />
                  <p class="text-xs text-muted-foreground">
                    留空默认连接 gitlab.com；如需接入私有化部署实例，请填写根地址。
                  </p>
                </div>
              </div>

              <!-- Microsoft Entra ID 专属字段 -->
              <div
                v-if="isMicrosoft"
                class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="cfg-ms-tenant">租户 ID / Tenant</Label>
                </div>
                <div class="space-y-1.5">
                  <Input
                    id="cfg-ms-tenant"
                    v-model="form.tenant"
                    placeholder="common"
                    class="font-mono text-xs"
                  />
                  <p class="text-xs text-muted-foreground">
                    留空默认使用 common（支持组织和个人账号），仅限单组织请填写 Directory Tenant ID。
                  </p>
                </div>
              </div>

              <!-- 自定义 OAuth 2.0 / OIDC 端点 -->
              <template v-if="isCustom">
                <div
                  class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
                >
                  <div class="flex items-center gap-1 md:pt-2">
                    <Label for="cfg-auth-url">授权端点 (Auth URL)</Label>
                    <span class="text-xs text-destructive">*</span>
                  </div>
                  <Input
                    id="cfg-auth-url"
                    v-model="form.auth_url"
                    placeholder="https://idp.example.com/oauth2/authorize"
                    class="font-mono text-xs"
                  />
                </div>

                <div
                  class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
                >
                  <div class="flex items-center gap-1 md:pt-2">
                    <Label for="cfg-token-url">令牌端点 (Token URL)</Label>
                    <span class="text-xs text-destructive">*</span>
                  </div>
                  <Input
                    id="cfg-token-url"
                    v-model="form.token_url"
                    placeholder="https://idp.example.com/oauth2/token"
                    class="font-mono text-xs"
                  />
                </div>

                <div
                  class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
                >
                  <div class="flex items-center gap-1 md:pt-2">
                    <Label for="cfg-userinfo-url">用户信息端点 (UserInfo URL)</Label>
                    <span class="text-xs text-destructive">*</span>
                  </div>
                  <Input
                    id="cfg-userinfo-url"
                    v-model="form.userinfo_url"
                    placeholder="https://idp.example.com/oauth2/userinfo"
                    class="font-mono text-xs"
                  />
                </div>

                <div
                  class="grid grid-cols-1 gap-2 py-4 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
                >
                  <div class="md:pt-2">
                    <Label for="cfg-scope">授权范围 (Scope)</Label>
                  </div>
                  <Input
                    id="cfg-scope"
                    v-model="form.scope"
                    placeholder="openid profile email"
                    class="font-mono text-xs"
                  />
                </div>
              </template>

              <div
                class="grid grid-cols-1 gap-2 py-4 last:pb-0 md:grid-cols-[200px_minmax(0,1fr)] md:items-start md:gap-6"
              >
                <div class="md:pt-2">
                  <Label for="cfg-extra-config">扩展配置 (JSON，可选)</Label>
                </div>
                <Textarea
                  id="cfg-extra-config"
                  v-model="form.extra_config"
                  class="min-h-[84px] font-mono text-xs"
                  placeholder='例如：{"custom_param":"value"}'
                />
              </div>
            </div>
          </section>
        </div>

        <!-- 吸底操作栏 -->
        <div
          class="flex shrink-0 items-center justify-end gap-2.5 border-t border-[var(--hairline)] pt-3.5"
        >
          <Button type="button" variant="outline" :disabled="submitting" @click="handleBack">
            取消
          </Button>
          <Button type="submit" :disabled="submitting">
            {{ submitting ? '提交中...' : '创建身份源' }}
          </Button>
        </div>
      </form>
    </template>
  </div>
</template>
