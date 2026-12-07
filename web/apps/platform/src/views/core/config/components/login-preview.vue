<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { createReusableTemplate, useResizeObserver } from '@vueuse/core';
import {
  Building2,
  Check,
  KeyRound,
  Lock,
  Maximize2,
  Monitor,
  Moon,
  Smartphone,
  Sun,
} from 'lucide-vue-next';
import type { LoginConfig } from '@cool/api/polaris/v1/configuration-schema';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import dingtalkIcon from '@/assets/social/dingtalk.png';
import larkIcon from '@/assets/social/lark.png';
import qqIcon from '@/assets/social/qq.png';
import wechatIcon from '@/assets/social/wechat.png';
import wecomIcon from '@/assets/social/wecom.png';

interface SocialPreviewItem {
  key: string;
  label: string;
}

const DESKTOP_W = 1080;
const DESKTOP_H = 675; // 16:10 标准桌面浏览器视口比例
const MOBILE_SCREEN_W = 402;
const MOBILE_SCREEN_H = 874; // iPhone 18 Pro 6.3" 视口比例 (19.5:9)
const MOBILE_FRAME_W = 434; // 含 4px 侧边按键 + 12px 钛金属中框与超窄黑边
const MOBILE_FRAME_H = 900;

const props = defineProps<{
  config: LoginConfig;
  logoSrc: string;
  socialProviders: SocialPreviewItem[];
}>();

const SOCIAL_ICON_MAP: Record<string, string> = {
  dingtalk: dingtalkIcon,
  wecom: wecomIcon,
  feishu: larkIcon,
  wechat_open: wechatIcon,
  qq: qqIcon,
};

const [DefinePreviewViewport, ReusePreviewViewport] = createReusableTemplate<{
  scale: number;
}>();

const previewDevice = ref<'desktop' | 'mobile'>('desktop');
const previewPage = ref<'signin' | 'signup'>('signin');
const previewDark = ref(false);
const previewLang = ref<'zh' | 'en'>(
  props.config.default_language?.toLowerCase().startsWith('en') ? 'en' : 'zh'
);
const expandedOpen = ref(false);

const stageRef = ref<HTMLElement | null>(null);
const stageSize = ref({ width: 0, height: 0 });
const expandedStageRef = ref<HTMLElement | null>(null);
const expandedStageSize = ref({ width: 0, height: 0 });

useResizeObserver(stageRef, (entries) => {
  const rect = entries[0]?.contentRect;
  if (rect) {
    stageSize.value = { width: rect.width, height: rect.height };
  }
});

useResizeObserver(expandedStageRef, (entries) => {
  const rect = entries[0]?.contentRect;
  if (rect) {
    expandedStageSize.value = { width: rect.width, height: rect.height };
  }
});

watch(
  () => props.config.default_language,
  (lang) => {
    previewLang.value = lang?.toLowerCase().startsWith('en') ? 'en' : 'zh';
  }
);

watch(
  () => props.config.register_enable,
  (enabled) => {
    if (enabled !== 1 && previewPage.value === 'signup') {
      previewPage.value = 'signin';
    }
  }
);

const logicalWidth = computed(() =>
  previewDevice.value === 'desktop' ? DESKTOP_W : MOBILE_FRAME_W
);
const logicalHeight = computed(() =>
  previewDevice.value === 'desktop' ? DESKTOP_H : MOBILE_FRAME_H
);

function calcScale(
  containerW: number,
  containerH: number,
  targetW: number,
  targetH: number,
  fallback: number,
  maxScale: number
): number {
  if (containerW <= 0 || containerH <= 0) return fallback;
  const usableW = Math.max(120, containerW - 32);
  const usableH = Math.max(120, containerH - 32);
  const next = Math.min(usableW / targetW, usableH / targetH, maxScale);
  return Math.max(0.28, next);
}

const studioScale = computed(() => {
  const usableW = stageSize.value.width > 0 ? Math.max(200, stageSize.value.width - 32) : 538;
  if (previewDevice.value === 'desktop') {
    return Math.min(Math.max(0.32, usableW / DESKTOP_W), 1);
  }
  return Math.min(Math.max(0.38, usableW / MOBILE_FRAME_W), 580 / MOBILE_FRAME_H, 0.68);
});

const expandedScale = computed(() =>
  calcScale(
    expandedStageSize.value.width,
    expandedStageSize.value.height,
    logicalWidth.value,
    logicalHeight.value,
    previewDevice.value === 'desktop' ? 0.88 : 0.78,
    previewDevice.value === 'desktop' ? 1 : 0.92
  )
);

const isEn = computed(() => previewLang.value === 'en');
const effectiveDark = computed(() =>
  Boolean(props.config.dark_mode_enable && previewDark.value)
);
const displayProjectName = computed(
  () => props.config.projectName?.trim() || 'Cool Platform'
);

const previewBgImage = computed(() =>
  effectiveDark.value
    ? new URL('@/assets/images/bg_dark.webp', import.meta.url).href
    : new URL('@/assets/images/bg_light.webp', import.meta.url).href
);

const gridOverlayStyle = computed(() => {
  const line = effectiveDark.value ? 'rgba(255, 255, 255, 0.05)' : 'rgba(0, 0, 0, 0.035)';
  return {
    backgroundImage: `linear-gradient(${line} 1px, transparent 1px), linear-gradient(90deg, ${line} 1px, transparent 1px)`,
    backgroundSize: '40px 40px',
  };
});

const brandAccentColor = computed(() => {
  const color = props.config.brand_color?.trim() || '';
  return /^#[0-9a-fA-F]{6}$/.test(color) ? color : '#18181B';
});

const mobileAccentGlowStyle = computed(() => {
  const hex = brandAccentColor.value.replace('#', '');
  const r = Number.parseInt(hex.slice(0, 2), 16);
  const g = Number.parseInt(hex.slice(2, 4), 16);
  const b = Number.parseInt(hex.slice(4, 6), 16);
  return {
    background: `radial-gradient(ellipse 85% 42% at 50% 0%, rgba(${r}, ${g}, ${b}, ${effectiveDark.value ? '0.24' : '0.14'}) 0%, transparent 72%)`,
  };
});

const brandForegroundColor = computed(() => {
  const hex = brandAccentColor.value.replace('#', '');
  const r = Number.parseInt(hex.slice(0, 2), 16);
  const g = Number.parseInt(hex.slice(2, 4), 16);
  const b = Number.parseInt(hex.slice(4, 6), 16);
  const luminance = (r * 299 + g * 587 + b * 114) / 1000;
  return luminance >= 150 ? '#18181B' : '#FFFFFF';
});

const brandLinkStyle = computed(() => {
  const color = props.config.brand_color?.trim() || '';
  if (!/^#[0-9a-fA-F]{6}$/.test(color) || color.toUpperCase() === '#18181B') {
    return undefined;
  }
  return { color };
});

const enabledIdentifiers = computed(() => {
  const list = props.config.signin_methods
    .filter((item) => item.password || item.verification_code)
    .map((item) => item.identifier);
  return list.length > 0 ? list : (['username'] as const);
});

const signupIdentifiers = computed(() =>
  props.config.signup_identifiers.length > 0
    ? props.config.signup_identifiers
    : (['username'] as const)
);

const hasTermsLinks = computed(() =>
  Boolean(props.config.terms_of_use_url?.trim() || props.config.privacy_policy_url?.trim())
);

const showTermsCheckbox = computed(() => {
  if (props.config.agree_to_terms_policy === 'manual') return true;
  if (previewPage.value === 'signup' && props.config.agree_to_terms_policy === 'manual_registration') {
    return true;
  }
  return false;
});

const showOAuthSection = computed(
  () => Boolean(props.config.social_login_enable) && props.socialProviders.length > 0
);

function getIdentifierLabel(key: string) {
  if (key === 'email') return isEn.value ? 'Email' : '邮箱';
  if (key === 'mobile') return isEn.value ? 'Phone' : '手机号';
  return isEn.value ? 'Username' : '用户名';
}

function getSignupPlaceholder(key: string) {
  if (key === 'email') return isEn.value ? 'name@company.com' : '请输入邮箱地址';
  if (key === 'mobile') return isEn.value ? 'Enter phone number' : '请输入手机号码';
  return isEn.value ? 'Enter username' : '请输入用户名';
}

const signInIdentifierLabel = computed(() =>
  enabledIdentifiers.value.map((id) => getIdentifierLabel(id)).join(' / ')
);

const signInPlaceholder = computed(() => {
  const list = enabledIdentifiers.value;
  if (isEn.value) {
    return `Enter ${list.map((id) => getIdentifierLabel(id).toLowerCase()).join(', ')}`;
  }
  return `请输入${list.map((id) => getIdentifierLabel(id)).join('、')}`;
});

const activeFeatureBadges = computed(() => {
  const items: string[] = [];
  if (props.config.captcha_enable === 1) items.push('安全验证');
  if (showOAuthSection.value) items.push(`社交 ${props.socialProviders.length}`);
  if (props.config.passkey_enable) items.push('通行密钥');
  if (props.config.sso_enable) items.push('SSO');
  return items.length > 0 ? items : ['标准账号登录'];
});

function togglePreviewLang() {
  previewLang.value = previewLang.value === 'zh' ? 'en' : 'zh';
}
</script>

<template>
  <aside
    class="flex flex-col overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface"
  >
    <!-- 可复用的真实 Web / Mobile 视口模板（同时用于右侧舞台与放大弹窗） -->
    <DefinePreviewViewport v-slot="{ scale }">
      <!-- 桌面端 16:10 浏览器视口（完全保持原有桌面效果） -->
      <div
        v-if="previewDevice === 'desktop'"
        class="relative shrink-0 overflow-hidden rounded-xl border border-[var(--hairline)] shadow-xl transition-all duration-150"
        :style="{
          width: `${Math.round(logicalWidth * scale)}px`,
          height: `${Math.round(logicalHeight * scale)}px`,
        }"
      >
        <div
          class="flex origin-top-left flex-col overflow-hidden"
          :class="effectiveDark ? 'bg-slate-950 text-white' : 'bg-[#f4f7fb] text-slate-900'"
          :style="{
            width: `${logicalWidth}px`,
            height: `${logicalHeight}px`,
            transform: `scale(${scale})`,
          }"
        >
          <!-- 桌面浏览器地址栏 -->
          <div
            class="flex h-9 shrink-0 items-center justify-between border-b px-4"
            :class="
              effectiveDark
                ? 'border-slate-800 bg-slate-900/95 text-slate-400'
                : 'border-slate-200/80 bg-white/95 text-slate-500'
            "
          >
            <div class="flex items-center gap-1.5">
              <span class="h-2.5 w-2.5 rounded-full bg-rose-400/80" />
              <span class="h-2.5 w-2.5 rounded-full bg-amber-400/80" />
              <span class="h-2.5 w-2.5 rounded-full bg-emerald-400/80" />
            </div>

            <div
              class="flex h-6 w-80 items-center justify-center gap-1.5 rounded-md border px-3 text-[11px]"
              :class="
                effectiveDark
                  ? 'border-slate-800 bg-slate-950/80 text-slate-300'
                  : 'border-slate-200 bg-slate-50 text-slate-600'
              "
            >
              <img
                v-if="config.favicon_url?.trim()"
                :src="config.favicon_url.trim()"
                alt=""
                class="h-3.5 w-3.5 shrink-0 object-contain"
              />
              <Lock v-else class="h-3 w-3 shrink-0 opacity-70" />
              <span class="truncate font-mono">
                https://auth.cool-platform.local/{{ previewPage === 'signup' ? 'register' : 'login' }}
              </span>
            </div>

            <div class="w-10" />
          </div>

          <!-- 真实认证页面视口主体 -->
          <div class="relative flex min-h-0 flex-1 flex-col overflow-hidden">
            <img
              :src="previewBgImage"
              alt=""
              class="pointer-events-none absolute inset-0 h-full w-full object-cover"
              aria-hidden="true"
            />
            <div
              class="pointer-events-none absolute inset-0"
              :style="gridOverlayStyle"
              aria-hidden="true"
            />

            <!-- 认证页顶部导航栏 -->
            <div
              class="relative z-10 flex items-center justify-between gap-4"
              :class="previewDevice === 'desktop' ? 'px-10 pt-7' : 'px-5 pt-6'"
            >
              <div class="flex min-w-0 items-center gap-2.5">
                <img
                  :src="logoSrc"
                  alt="Logo"
                  class="shrink-0 object-contain"
                  :class="previewDevice === 'desktop' ? 'h-8 w-8' : 'h-7 w-7'"
                />
                <span
                  class="truncate font-bold tracking-tight"
                  :class="[
                    previewDevice === 'desktop' ? 'text-base' : 'text-sm',
                    effectiveDark ? 'text-white' : 'text-slate-900',
                  ]"
                >
                  {{ displayProjectName }}
                </span>
              </div>

              <div class="flex shrink-0 items-center gap-1.5">
                <button
                  v-if="config.dark_mode_enable"
                  type="button"
                  class="inline-flex h-8 w-8 items-center justify-center rounded-lg border transition-colors"
                  :class="
                    effectiveDark
                      ? 'border-white/15 bg-white/10 text-white/80 hover:text-white'
                      : 'border-black/10 bg-white/70 text-slate-700 hover:bg-white'
                  "
                  @click="previewDark = !previewDark"
                >
                  <Moon v-if="effectiveDark" class="h-4 w-4" />
                  <Sun v-else class="h-4 w-4" />
                </button>

                <button
                  v-if="config.i18n_switch"
                  type="button"
                  class="inline-flex h-8 items-center justify-center rounded-lg border px-2.5 text-xs font-medium transition-colors"
                  :class="
                    effectiveDark
                      ? 'border-white/15 bg-white/10 text-white/80 hover:text-white'
                      : 'border-black/10 bg-white/70 text-slate-700 hover:bg-white'
                  "
                  @click="togglePreviewLang"
                >
                  {{ isEn ? 'EN' : '中文' }}
                </button>
              </div>
            </div>

            <!-- 主体：桌面端 16:10 宽屏双栏；移动端居中单栏 -->
            <div
              class="relative z-10 flex min-h-0 flex-1 items-center"
              :class="
                previewDevice === 'desktop'
                  ? 'mx-auto grid w-full max-w-[980px] grid-cols-[minmax(0,1fr)_400px] gap-12 px-10 pb-8'
                  : 'justify-center px-4 pb-6'
              "
            >
              <!-- 左侧品牌展示区（桌面端） -->
              <div v-if="previewDevice === 'desktop'" class="min-w-0 space-y-5">
                <span
                  class="inline-flex items-center rounded-full border px-3 py-1 text-xs font-medium tracking-wide"
                  :class="
                    effectiveDark
                      ? 'border-blue-500/25 bg-blue-500/10 text-blue-300'
                      : 'border-blue-500/20 bg-blue-500/8 text-blue-700'
                  "
                >
                  {{ displayProjectName }}
                </span>

                <div class="space-y-3">
                  <div
                    class="text-4xl leading-tight font-bold tracking-tight"
                    :class="effectiveDark ? 'text-white' : 'text-slate-900'"
                  >
                    <template v-if="isEn">
                      AI Powered,<br />
                      <span class="bg-linear-to-r from-blue-500 to-violet-500 bg-clip-text text-transparent">
                        Smart Future
                      </span>
                    </template>
                    <template v-else>
                      AI 赋能，<br />
                      <span class="bg-linear-to-r from-blue-500 to-violet-500 bg-clip-text text-transparent">
                        智创未来
                      </span>
                    </template>
                  </div>
                  <p
                    class="max-w-md text-base leading-relaxed"
                    :class="effectiveDark ? 'text-slate-300' : 'text-slate-600'"
                  >
                    {{
                      isEn
                        ? 'Unified identity, enterprise workspace, and seamless access control.'
                        : '企业级统一身份认证与智能协作平台，兼顾安全与便捷登录体验。'
                    }}
                  </p>
                </div>

                <div class="space-y-2.5 pt-2">
                  <p
                    class="text-xs font-medium"
                    :class="effectiveDark ? 'text-slate-300' : 'text-slate-700'"
                  >
                    {{ isEn ? 'Turn your AI ideas into reality' : '你的 AI 创意，即刻落地' }}
                  </p>
                  <div class="flex items-center gap-1.5">
                    <span class="h-1 w-10 rounded-full bg-linear-to-r from-blue-500 to-blue-400" />
                    <span
                      class="h-1 w-5 rounded-full"
                      :class="effectiveDark ? 'bg-white/20' : 'bg-black/15'"
                    />
                    <span
                      class="h-1 w-5 rounded-full"
                      :class="effectiveDark ? 'bg-white/20' : 'bg-black/15'"
                    />
                  </div>
                </div>
              </div>

              <!-- 右侧认证玻璃卡片 -->
              <div
                class="w-full rounded-2xl border shadow-xl backdrop-blur-md"
                :class="[
                  previewDevice === 'desktop' ? 'p-7' : 'p-5',
                  effectiveDark
                    ? 'border-slate-800/90 bg-slate-900/92 text-slate-100'
                    : 'border-slate-200/90 bg-white/95 text-slate-900',
                ]"
              >
                <!-- 标题区 -->
                <div class="mb-5 space-y-1">
                  <div class="truncate text-lg font-bold tracking-tight">
                    <template v-if="previewPage === 'signup'">
                      {{ isEn ? `Create ${displayProjectName} account` : `注册 ${displayProjectName}` }}
                    </template>
                    <template v-else>
                      {{ isEn ? `Sign in to ${displayProjectName}` : `登录 ${displayProjectName}` }}
                    </template>
                  </div>
                  <div
                    class="text-xs"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    <template v-if="previewPage === 'signup'">
                      {{ isEn ? 'Fill in your details to get started.' : '填写以下信息以创建新账号。' }}
                    </template>
                    <template v-else>
                      {{ isEn ? 'Welcome! Sign in to continue.' : '欢迎回来，请验证身份以继续访问。' }}
                    </template>
                  </div>
                </div>

                <!-- 登录表单视图 -->
                <div v-if="previewPage === 'signin'" class="space-y-3.5">
                  <div class="space-y-1.5">
                    <div class="flex items-center justify-between text-xs font-medium">
                      <span>{{ signInIdentifierLabel }}</span>
                      <span
                        v-if="(config.forgot_password_methods?.length ?? 0) > 0"
                        class="text-[11px] font-normal"
                        :style="brandLinkStyle"
                      >
                        {{ isEn ? 'Forgot password?' : '忘记密码？' }}
                      </span>
                    </div>
                    <div
                      class="flex h-10 items-center rounded-lg border px-3 text-xs"
                      :class="
                        effectiveDark
                          ? 'border-slate-700 bg-slate-950 text-slate-400'
                          : 'border-slate-200 bg-white text-slate-400'
                      "
                    >
                      <span class="truncate">{{ signInPlaceholder }}</span>
                    </div>
                  </div>

                  <!-- 条款确认 -->
                  <div
                    v-if="showTermsCheckbox"
                    class="flex items-start gap-2 text-[11px] leading-snug"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    <span
                      class="mt-0.5 flex h-3.5 w-3.5 shrink-0 items-center justify-center rounded-[4px]"
                      :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                    >
                      <Check class="h-2.5 w-2.5" />
                    </span>
                    <span>
                      {{ isEn ? 'I agree to the ' : '我已阅读并同意' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                      {{ isEn ? ' and ' : '与' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Privacy Policy' : '隐私条款' }}</span>
                    </span>
                  </div>
                  <div
                    v-else-if="hasTermsLinks"
                    class="text-[11px] leading-snug"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    {{ isEn ? 'By continuing, you agree to ' : '继续登录即表示您同意' }}
                    <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                    {{ isEn ? ' & ' : '与' }}
                    <span :style="brandLinkStyle">{{ isEn ? 'Privacy' : '隐私条款' }}</span>
                  </div>

                  <!-- 主提交按钮 -->
                  <div
                    class="flex h-10 w-full items-center justify-center rounded-lg text-sm font-semibold shadow-xs"
                    :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                  >
                    {{ isEn ? 'Continue' : '下一步 / 登录' }}
                  </div>

                  <!-- 无密 / 企业 SSO 入口 -->
                  <div
                    v-if="config.passkey_enable || config.sso_enable"
                    class="grid gap-2"
                    :class="config.passkey_enable && config.sso_enable ? 'grid-cols-2' : 'grid-cols-1'"
                  >
                    <div
                      v-if="config.passkey_enable"
                      class="flex h-9 items-center justify-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium"
                      :class="
                        effectiveDark
                          ? 'border-slate-700 bg-slate-800/60 text-slate-200'
                          : 'border-slate-200 bg-slate-50 text-slate-700'
                      "
                    >
                      <KeyRound class="h-3.5 w-3.5 shrink-0" />
                      <span class="truncate">{{ isEn ? 'Passkey' : '通行密钥' }}</span>
                    </div>
                    <div
                      v-if="config.sso_enable"
                      class="flex h-9 items-center justify-center gap-1.5 rounded-lg border px-2.5 text-xs font-medium"
                      :class="
                        effectiveDark
                          ? 'border-slate-700 bg-slate-800/60 text-slate-200'
                          : 'border-slate-200 bg-slate-50 text-slate-700'
                      "
                    >
                      <Building2 class="h-3.5 w-3.5 shrink-0" />
                      <span class="truncate">{{ isEn ? 'Enterprise SSO' : '企业 SSO' }}</span>
                    </div>
                  </div>

                  <!-- 第三方 OAuth 登录 -->
                  <div v-if="showOAuthSection" class="pt-1">
                    <div class="relative flex items-center justify-center py-2">
                      <div
                        class="absolute inset-x-0 border-t"
                        :class="effectiveDark ? 'border-slate-800' : 'border-slate-200/80'"
                      />
                      <span
                        class="relative px-2.5 text-[11px]"
                        :class="effectiveDark ? 'bg-slate-900 text-slate-400' : 'bg-white text-slate-400'"
                      >
                        {{ isEn ? 'Or continue with' : '或通过第三方登录' }}
                      </span>
                    </div>

                    <div class="mt-1 flex flex-wrap items-center justify-center gap-2">
                      <template v-for="provider in socialProviders" :key="provider.key">
                        <span
                          v-if="SOCIAL_ICON_MAP[provider.key]"
                          class="inline-flex h-8 w-8 items-center justify-center rounded-lg border"
                          :class="
                            effectiveDark
                              ? 'border-slate-800 bg-slate-800/80'
                              : 'border-slate-200/80 bg-slate-50'
                          "
                          :title="provider.label"
                        >
                          <img
                            :src="SOCIAL_ICON_MAP[provider.key]"
                            :alt="provider.label"
                            class="h-4 w-4 object-contain"
                          />
                        </span>
                        <span
                          v-else
                          class="inline-flex h-8 items-center rounded-lg border px-2.5 text-xs font-medium"
                          :class="
                            effectiveDark
                              ? 'border-slate-800 bg-slate-800/80 text-slate-200'
                              : 'border-slate-200/80 bg-slate-50 text-slate-700'
                          "
                        >
                          {{ provider.label }}
                        </span>
                      </template>
                    </div>
                  </div>

                  <!-- 自助注册入口 -->
                  <div
                    v-if="config.register_enable === 1"
                    class="pt-1 text-center text-xs"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    {{ isEn ? "Don't have an account? " : '还没有账号？' }}
                    <button
                      type="button"
                      class="font-medium hover:underline"
                      :style="brandLinkStyle"
                      @click="previewPage = 'signup'"
                    >
                      {{ isEn ? 'Sign up' : '立即注册' }}
                    </button>
                  </div>
                </div>

                <!-- 注册表单视图 -->
                <div v-else class="space-y-3">
                  <div v-for="idKey in signupIdentifiers" :key="idKey" class="space-y-1">
                    <div class="flex items-center justify-between text-xs font-medium">
                      <span>{{ getIdentifierLabel(idKey) }}</span>
                      <span
                        v-if="config.signup_verify_required && (idKey === 'email' || idKey === 'mobile')"
                        class="text-[10px] font-normal"
                        :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                      >
                        {{ isEn ? 'Verification required' : '需验证码验证' }}
                      </span>
                    </div>
                    <div
                      class="flex h-9 items-center rounded-lg border px-3 text-xs"
                      :class="
                        effectiveDark
                          ? 'border-slate-700 bg-slate-950 text-slate-400'
                          : 'border-slate-200 bg-white text-slate-400'
                      "
                    >
                      <span class="truncate">{{ getSignupPlaceholder(idKey) }}</span>
                    </div>
                  </div>

                  <div v-if="config.signup_require_password" class="space-y-1">
                    <div class="text-xs font-medium">{{ isEn ? 'Password' : '设置密码' }}</div>
                    <div
                      class="flex h-9 items-center rounded-lg border px-3 text-xs"
                      :class="
                        effectiveDark
                          ? 'border-slate-700 bg-slate-950 text-slate-400'
                          : 'border-slate-200 bg-white text-slate-400'
                      "
                    >
                      <span>••••••••</span>
                    </div>
                  </div>

                  <div
                    v-if="showTermsCheckbox"
                    class="flex items-start gap-2 pt-0.5 text-[11px] leading-snug"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    <span
                      class="mt-0.5 flex h-3.5 w-3.5 shrink-0 items-center justify-center rounded-[4px]"
                      :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                    >
                      <Check class="h-2.5 w-2.5" />
                    </span>
                    <span>
                      {{ isEn ? 'I agree to the ' : '我已阅读并同意' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                      {{ isEn ? ' and ' : '与' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Privacy Policy' : '隐私条款' }}</span>
                    </span>
                  </div>

                  <div
                    class="flex h-10 w-full items-center justify-center rounded-lg text-sm font-semibold shadow-xs"
                    :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                  >
                    {{ isEn ? 'Create account' : '创建账号' }}
                  </div>

                  <div
                    class="pt-1 text-center text-xs"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    {{ isEn ? 'Already have an account? ' : '已有账号？' }}
                    <button
                      type="button"
                      class="font-medium hover:underline"
                      :style="brandLinkStyle"
                      @click="previewPage = 'signin'"
                    >
                      {{ isEn ? 'Sign in' : '返回登录' }}
                    </button>
                  </div>
                </div>

                <!-- 支持联系方式 -->
                <div
                  v-if="config.support_email || config.support_website_url"
                  class="mt-4 flex flex-wrap items-center justify-center gap-2 border-t pt-3 text-[11px]"
                  :class="
                    effectiveDark
                      ? 'border-slate-800 text-slate-400'
                      : 'border-slate-200/70 text-slate-500'
                  "
                >
                  <span v-if="config.support_email">{{ config.support_email }}</span>
                  <span v-if="config.support_email && config.support_website_url">·</span>
                  <span v-if="config.support_website_url">{{ isEn ? 'Help & Support' : '帮助支持' }}</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 移动端 iPhone 18 Pro 钛金属机身与移动端专属登录页美化 -->
      <div
        v-else
        class="relative shrink-0 select-none"
        :style="{
          width: `${Math.round(MOBILE_FRAME_W * scale)}px`,
          height: `${Math.round(MOBILE_FRAME_H * scale)}px`,
        }"
      >
        <div
          class="relative origin-top-left"
          :style="{
            width: `${MOBILE_FRAME_W}px`,
            height: `${MOBILE_FRAME_H}px`,
            transform: `scale(${scale})`,
          }"
        >
          <!-- 左侧物理按键：操作按钮 + 音量加/减 -->
          <span
            class="absolute top-[142px] left-0 h-[30px] w-[4px] rounded-l-[3px] shadow-xs"
            style="background: linear-gradient(180deg, #8e8a82 0%, #4b4843 50%, #7d7971 100%)"
          />
          <span
            class="absolute top-[194px] left-0 h-[54px] w-[4px] rounded-l-[3px] shadow-xs"
            style="background: linear-gradient(180deg, #8e8a82 0%, #4b4843 50%, #7d7971 100%)"
          />
          <span
            class="absolute top-[260px] left-0 h-[54px] w-[4px] rounded-l-[3px] shadow-xs"
            style="background: linear-gradient(180deg, #8e8a82 0%, #4b4843 50%, #7d7971 100%)"
          />

          <!-- 右侧物理按键：电源键 + 相机控制键 -->
          <span
            class="absolute top-[214px] right-0 h-[78px] w-[4px] rounded-r-[3px] shadow-xs"
            style="background: linear-gradient(180deg, #8e8a82 0%, #4b4843 50%, #7d7971 100%)"
          />
          <span
            class="absolute top-[566px] right-[0.5px] h-[54px] w-[3px] rounded-r-[3px]"
            style="background: linear-gradient(180deg, #5d5a54 0%, #2f2d2a 50%, #57544e 100%)"
          />

          <!-- iPhone 18 Pro 钛金属外框 -->
          <div
            class="mx-[4px] h-full w-[426px] rounded-[60px] p-[3px] shadow-[0_26px_60px_-18px_rgba(15,23,42,0.45),0_8px_20px_-8px_rgba(15,23,42,0.28)]"
            style="
              background: linear-gradient(
                145deg,
                #8f8b82 0%,
                #47443f 22%,
                #22201e 50%,
                #54504a 78%,
                #858178 100%
              );
            "
          >
            <!-- 超窄黑边 OLED 面板框 -->
            <div
              class="relative h-full w-full rounded-[57px] bg-[#07070a] p-[9px] ring-1 ring-white/15"
            >
              <!-- 顶部微缝听筒 -->
              <span
                class="pointer-events-none absolute top-[5px] left-1/2 z-30 h-[3px] w-[52px] -translate-x-1/2 rounded-full bg-zinc-800/90"
              />

              <!-- OLED 屏幕视口（402 × 874） -->
              <div
                class="relative flex h-full w-full flex-col overflow-hidden rounded-[48px]"
                :class="effectiveDark ? 'bg-slate-950 text-white' : 'bg-[#f4f7fb] text-slate-900'"
              >
                <!-- 真实背景图 + 建筑网格 + 主题色顶部柔光 -->
                <img
                  :src="previewBgImage"
                  alt=""
                  class="pointer-events-none absolute inset-0 h-full w-full object-cover"
                  aria-hidden="true"
                />
                <div
                  class="pointer-events-none absolute inset-0"
                  :style="gridOverlayStyle"
                  aria-hidden="true"
                />
                <div
                  class="pointer-events-none absolute inset-0"
                  :style="mobileAccentGlowStyle"
                  aria-hidden="true"
                />

                <!-- iOS 状态栏 + 紧凑灵动岛 -->
                <div
                  class="relative z-20 flex h-[54px] shrink-0 items-center justify-between px-7 pt-1.5"
                  :class="effectiveDark ? 'text-white' : 'text-slate-900'"
                >
                  <span class="w-12 text-[15px] font-semibold tracking-tight tabular-nums">
                    9:41
                  </span>

                  <!-- 紧凑灵动岛 -->
                  <div
                    class="flex h-[26px] w-[104px] items-center justify-end rounded-full bg-[#050507] pr-2.5 shadow-inner ring-1 ring-white/10"
                  >
                    <span
                      class="h-2.5 w-2.5 rounded-full ring-1 ring-white/10"
                      style="
                        background: radial-gradient(
                          circle at 35% 35%,
                          #3b82f6 0%,
                          #1e1b4b 55%,
                          #09090b 100%
                        );
                      "
                    />
                  </div>

                  <!-- 信号 / Wi-Fi / 电池图标 -->
                  <div class="flex w-12 items-center justify-end gap-1.5">
                    <svg class="h-3 w-4" viewBox="0 0 18 12" fill="currentColor" aria-hidden="true">
                      <rect x="0" y="8" width="3" height="4" rx="0.8" />
                      <rect x="4.5" y="5.5" width="3" height="6.5" rx="0.8" />
                      <rect x="9" y="3" width="3" height="9" rx="0.8" />
                      <rect x="13.5" y="0.5" width="3" height="11.5" rx="0.8" />
                    </svg>
                    <svg class="h-3 w-3.5" viewBox="0 0 16 12" fill="currentColor" aria-hidden="true">
                      <path
                        d="M8 9.8a1.3 1.3 0 1 1 0 2.6 1.3 1.3 0 0 1 0-2.6Zm-3.1-2a4.6 4.6 0 0 1 6.2 0 .75.75 0 0 1-1.05 1.07 3.1 3.1 0 0 0-4.1 0A.75.75 0 0 1 4.9 7.8Zm-2.6-2.7a8.2 8.2 0 0 1 11.4 0 .75.75 0 1 1-1.04 1.08 6.7 6.7 0 0 0-9.32 0A.75.75 0 0 1 2.3 5.1Z"
                      />
                    </svg>
                    <div class="flex items-center gap-[1.5px]">
                      <div
                        class="flex h-[11px] w-[21px] items-center rounded-[3.5px] border p-[1.5px]"
                        :class="effectiveDark ? 'border-white/55' : 'border-slate-900/55'"
                      >
                        <div class="h-full w-4/5 rounded-[1.5px] bg-current" />
                      </div>
                      <span
                        class="h-[4px] w-[1.5px] rounded-r-full"
                        :class="effectiveDark ? 'bg-white/55' : 'bg-slate-900/55'"
                      />
                    </div>
                  </div>
                </div>

                <!-- 顶部浮动外观与语言切换 -->
                <div class="relative z-10 flex items-center justify-end gap-2 px-5 pt-1">
                  <button
                    v-if="config.dark_mode_enable"
                    type="button"
                    class="inline-flex h-8.5 w-8.5 items-center justify-center rounded-full border backdrop-blur-md transition-colors"
                    :class="
                      effectiveDark
                        ? 'border-white/15 bg-white/10 text-white/85 hover:bg-white/15'
                        : 'border-black/10 bg-white/75 text-slate-700 hover:bg-white'
                    "
                    @click="previewDark = !previewDark"
                  >
                    <Moon v-if="effectiveDark" class="h-4 w-4" />
                    <Sun v-else class="h-4 w-4" />
                  </button>

                  <button
                    v-if="config.i18n_switch"
                    type="button"
                    class="inline-flex h-8.5 items-center justify-center rounded-full border px-3 text-xs font-medium backdrop-blur-md transition-colors"
                    :class="
                      effectiveDark
                        ? 'border-white/15 bg-white/10 text-white/85 hover:bg-white/15'
                        : 'border-black/10 bg-white/75 text-slate-700 hover:bg-white'
                    "
                    @click="togglePreviewLang"
                  >
                    {{ isEn ? 'EN' : '中文' }}
                  </button>
                </div>

                <!-- 移动端主视觉与表单居中区域（适配 19.5:9 竖屏拇指热区） -->
                <div class="relative z-10 flex min-h-0 flex-1 flex-col justify-center pb-4">
                  <!-- 移动端居中品牌识别区 -->
                  <div class="flex flex-col items-center px-6 pt-2 pb-6 text-center">
                    <div
                      class="flex h-16 w-16 items-center justify-center rounded-[20px] border p-2.5 shadow-lg backdrop-blur-md"
                      :class="
                        effectiveDark
                          ? 'border-white/15 bg-slate-900/80'
                          : 'border-white/80 bg-white/90'
                      "
                    >
                      <img :src="logoSrc" alt="Logo" class="h-full w-full object-contain" />
                    </div>

                    <h2
                      class="mt-4 max-w-full truncate text-[22px] font-bold tracking-tight"
                      :class="effectiveDark ? 'text-white' : 'text-slate-900'"
                    >
                      <template v-if="previewPage === 'signup'">
                        {{ isEn ? `Join ${displayProjectName}` : `注册 ${displayProjectName}` }}
                      </template>
                      <template v-else>
                        {{ displayProjectName }}
                      </template>
                    </h2>
                    <p
                      class="mt-1 text-[13px]"
                      :class="effectiveDark ? 'text-slate-300' : 'text-slate-600'"
                    >
                      <template v-if="previewPage === 'signup'">
                        {{ isEn ? 'Create your account to continue' : '填写以下信息完成账号创建' }}
                      </template>
                      <template v-else>
                        {{ isEn ? 'Welcome back, sign in to continue' : '欢迎回来，请验证身份以继续访问' }}
                      </template>
                    </p>
                  </div>

                  <!-- 移动端高质感磨砂玻璃表单卡片 -->
                  <div
                    class="mx-5 rounded-[28px] border p-5 shadow-[0_18px_42px_-16px_rgba(15,23,42,0.22)] backdrop-blur-xl"
                    :class="
                      effectiveDark
                        ? 'border-slate-800/90 bg-slate-900/90 text-slate-100'
                        : 'border-white/90 bg-white/92 text-slate-900'
                    "
                  >
                  <!-- 登录视图 -->
                  <div v-if="previewPage === 'signin'" class="space-y-4">
                    <div class="space-y-2">
                      <div class="flex items-center justify-between text-xs font-medium">
                        <span>{{ signInIdentifierLabel }}</span>
                        <span
                          v-if="(config.forgot_password_methods?.length ?? 0) > 0"
                          class="text-xs font-normal"
                          :style="brandLinkStyle"
                        >
                          {{ isEn ? 'Forgot?' : '忘记密码？' }}
                        </span>
                      </div>
                      <div
                        class="flex h-12 items-center rounded-xl border px-3.5 text-sm"
                        :class="
                          effectiveDark
                            ? 'border-slate-700/90 bg-slate-950/90 text-slate-400'
                            : 'border-slate-200 bg-slate-50/70 text-slate-400'
                        "
                      >
                        <span class="truncate">{{ signInPlaceholder }}</span>
                      </div>
                    </div>

                    <!-- 服务条款 -->
                    <div
                      v-if="showTermsCheckbox"
                      class="flex items-start gap-2 text-xs leading-snug"
                      :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                    >
                      <span
                        class="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-[5px]"
                        :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                      >
                        <Check class="h-2.5 w-2.5" />
                      </span>
                      <span>
                        {{ isEn ? 'I agree to ' : '我已阅读并同意' }}
                        <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                        {{ isEn ? ' & ' : '与' }}
                        <span :style="brandLinkStyle">{{ isEn ? 'Privacy' : '隐私条款' }}</span>
                      </span>
                    </div>
                    <div
                      v-else-if="hasTermsLinks"
                      class="text-xs leading-snug"
                      :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                    >
                      {{ isEn ? 'By continuing, you agree to ' : '继续即表示同意' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                      {{ isEn ? ' & ' : '与' }}
                      <span :style="brandLinkStyle">{{ isEn ? 'Privacy' : '隐私条款' }}</span>
                    </div>

                    <!-- 主按钮 -->
                    <div
                      class="flex h-12 w-full items-center justify-center rounded-xl text-[15px] font-semibold shadow-sm"
                      :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                    >
                      {{ isEn ? 'Continue' : '登录' }}
                    </div>

                    <!-- 无密 / SSO -->
                    <div
                      v-if="config.passkey_enable || config.sso_enable"
                      class="grid gap-2.5"
                      :class="config.passkey_enable && config.sso_enable ? 'grid-cols-2' : 'grid-cols-1'"
                    >
                      <div
                        v-if="config.passkey_enable"
                        class="flex h-11 items-center justify-center gap-1.5 rounded-xl border px-3 text-xs font-medium"
                        :class="
                          effectiveDark
                            ? 'border-slate-700 bg-slate-800/70 text-slate-200'
                            : 'border-slate-200 bg-slate-50 text-slate-700'
                        "
                      >
                        <KeyRound class="h-4 w-4 shrink-0" />
                        <span class="truncate">{{ isEn ? 'Passkey' : '通行密钥' }}</span>
                      </div>
                      <div
                        v-if="config.sso_enable"
                        class="flex h-11 items-center justify-center gap-1.5 rounded-xl border px-3 text-xs font-medium"
                        :class="
                          effectiveDark
                            ? 'border-slate-700 bg-slate-800/70 text-slate-200'
                            : 'border-slate-200 bg-slate-50 text-slate-700'
                        "
                      >
                        <Building2 class="h-4 w-4 shrink-0" />
                        <span class="truncate">{{ isEn ? 'SSO' : '企业 SSO' }}</span>
                      </div>
                    </div>

                    <!-- 第三方 OAuth 登录 -->
                    <div v-if="showOAuthSection" class="pt-1">
                      <div class="relative flex items-center justify-center py-2">
                        <div
                          class="absolute inset-x-0 border-t"
                          :class="effectiveDark ? 'border-slate-800' : 'border-slate-200/80'"
                        />
                        <span
                          class="relative px-3 text-[11px]"
                          :class="effectiveDark ? 'bg-slate-900 text-slate-400' : 'bg-white text-slate-400'"
                        >
                          {{ isEn ? 'Or continue with' : '其他登录方式' }}
                        </span>
                      </div>

                      <div class="mt-1.5 flex flex-wrap items-center justify-center gap-2.5">
                        <template v-for="provider in socialProviders" :key="provider.key">
                          <span
                            v-if="SOCIAL_ICON_MAP[provider.key]"
                            class="inline-flex h-11 w-11 items-center justify-center rounded-xl border"
                            :class="
                              effectiveDark
                                ? 'border-slate-800 bg-slate-800/80'
                                : 'border-slate-200/80 bg-slate-50'
                            "
                            :title="provider.label"
                          >
                            <img
                              :src="SOCIAL_ICON_MAP[provider.key]"
                              :alt="provider.label"
                              class="h-5 w-5 object-contain"
                            />
                          </span>
                          <span
                            v-else
                            class="inline-flex h-11 items-center rounded-xl border px-3 text-xs font-medium"
                            :class="
                              effectiveDark
                                ? 'border-slate-800 bg-slate-800/80 text-slate-200'
                                : 'border-slate-200/80 bg-slate-50 text-slate-700'
                            "
                          >
                            {{ provider.label }}
                          </span>
                        </template>
                      </div>
                    </div>
                  </div>

                  <!-- 注册视图 -->
                  <div v-else class="space-y-3.5">
                    <div v-for="idKey in signupIdentifiers" :key="idKey" class="space-y-1.5">
                      <div class="flex items-center justify-between text-xs font-medium">
                        <span>{{ getIdentifierLabel(idKey) }}</span>
                        <span
                          v-if="config.signup_verify_required && (idKey === 'email' || idKey === 'mobile')"
                          class="text-[11px] font-normal"
                          :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                        >
                          {{ isEn ? 'Verification required' : '需验证码验证' }}
                        </span>
                      </div>
                      <div
                        class="flex h-11 items-center rounded-xl border px-3.5 text-sm"
                        :class="
                          effectiveDark
                            ? 'border-slate-700/90 bg-slate-950/90 text-slate-400'
                            : 'border-slate-200 bg-slate-50/70 text-slate-400'
                        "
                      >
                        <span class="truncate">{{ getSignupPlaceholder(idKey) }}</span>
                      </div>
                    </div>

                    <div v-if="config.signup_require_password" class="space-y-1.5">
                      <div class="text-xs font-medium">{{ isEn ? 'Password' : '设置密码' }}</div>
                      <div
                        class="flex h-11 items-center rounded-xl border px-3.5 text-sm"
                        :class="
                          effectiveDark
                            ? 'border-slate-700/90 bg-slate-950/90 text-slate-400'
                            : 'border-slate-200 bg-slate-50/70 text-slate-400'
                        "
                      >
                        <span>••••••••</span>
                      </div>
                    </div>

                    <div
                      v-if="showTermsCheckbox"
                      class="flex items-start gap-2 pt-0.5 text-xs leading-snug"
                      :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                    >
                      <span
                        class="mt-0.5 flex h-4 w-4 shrink-0 items-center justify-center rounded-[5px]"
                        :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                      >
                        <Check class="h-2.5 w-2.5" />
                      </span>
                      <span>
                        {{ isEn ? 'I agree to ' : '我已阅读并同意' }}
                        <span :style="brandLinkStyle">{{ isEn ? 'Terms' : '服务协议' }}</span>
                        {{ isEn ? ' & ' : '与' }}
                        <span :style="brandLinkStyle">{{ isEn ? 'Privacy' : '隐私条款' }}</span>
                      </span>
                    </div>

                    <div
                      class="flex h-12 w-full items-center justify-center rounded-xl text-[15px] font-semibold shadow-sm"
                      :style="{ backgroundColor: brandAccentColor, color: brandForegroundColor }"
                    >
                      {{ isEn ? 'Create account' : '创建账号' }}
                    </div>
                  </div>
                  </div>
                </div>

                <!-- 底部操作引导与技术支持 -->
                <div class="relative z-10 shrink-0 space-y-2.5 px-6 pt-3 pb-2 text-center">
                  <div
                    v-if="config.register_enable === 1"
                    class="text-[13px]"
                    :class="effectiveDark ? 'text-slate-300' : 'text-slate-600'"
                  >
                    <template v-if="previewPage === 'signin'">
                      {{ isEn ? "Don't have an account? " : '还没有账号？' }}
                      <button
                        type="button"
                        class="font-semibold hover:underline"
                        :style="brandLinkStyle"
                        @click="previewPage = 'signup'"
                      >
                        {{ isEn ? 'Sign up' : '立即注册' }}
                      </button>
                    </template>
                    <template v-else>
                      {{ isEn ? 'Already have an account? ' : '已有账号？' }}
                      <button
                        type="button"
                        class="font-semibold hover:underline"
                        :style="brandLinkStyle"
                        @click="previewPage = 'signin'"
                      >
                        {{ isEn ? 'Sign in' : '返回登录' }}
                      </button>
                    </template>
                  </div>

                  <div
                    v-if="config.support_email || config.support_website_url"
                    class="flex flex-wrap items-center justify-center gap-2 text-xs"
                    :class="effectiveDark ? 'text-slate-400' : 'text-slate-500'"
                  >
                    <span v-if="config.support_email">{{ config.support_email }}</span>
                    <span v-if="config.support_email && config.support_website_url">·</span>
                    <span v-if="config.support_website_url">
                      {{ isEn ? 'Help & Support' : '帮助支持' }}
                    </span>
                  </div>
                </div>

                <!-- iOS Home Indicator -->
                <div class="relative z-10 flex shrink-0 justify-center pt-1 pb-2.5">
                  <span
                    class="h-[5px] w-[134px] rounded-full"
                    :class="effectiveDark ? 'bg-white/75' : 'bg-slate-900/75'"
                  />
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </DefinePreviewViewport>

    <!-- 预览工具栏 -->
    <div class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-b border-[var(--hairline)] px-4 py-3">
      <div class="flex items-center gap-3">
        <span class="text-sm font-semibold text-foreground">实时预览</span>

        <div
          v-if="config.register_enable === 1"
          class="inline-flex h-7 items-center rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
          role="group"
          aria-label="预览页面"
        >
          <button
            type="button"
            class="inline-flex h-5.5 items-center rounded-md px-2 text-[11px] transition-colors"
            :class="
              previewPage === 'signin'
                ? 'bg-surface font-medium text-foreground shadow-xs'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="previewPage = 'signin'"
          >
            登录页
          </button>
          <button
            type="button"
            class="inline-flex h-5.5 items-center rounded-md px-2 text-[11px] transition-colors"
            :class="
              previewPage === 'signup'
                ? 'bg-surface font-medium text-foreground shadow-xs'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="previewPage = 'signup'"
          >
            注册页
          </button>
        </div>
      </div>

      <div class="flex items-center gap-1.5">
        <Button
          type="button"
          variant="outline"
          size="icon"
          class="h-7.5 w-7.5"
          :disabled="!config.dark_mode_enable"
          :title="
            config.dark_mode_enable
              ? effectiveDark
                ? '切换为浅色预览'
                : '切换为深色预览'
              : '已关闭深色模式'
          "
          @click="previewDark = !previewDark"
        >
          <Sun v-if="effectiveDark" class="h-3.5 w-3.5" />
          <Moon v-else class="h-3.5 w-3.5" />
        </Button>

        <div
          class="inline-flex h-7.5 items-center rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
          role="group"
          aria-label="预览设备"
        >
          <button
            type="button"
            title="桌面网页"
            class="inline-flex h-6 items-center gap-1 rounded-md px-2 text-[11px] transition-colors"
            :class="
              previewDevice === 'desktop'
                ? 'bg-surface font-medium text-foreground shadow-xs'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="previewDevice = 'desktop'"
          >
            <Monitor class="h-3 w-3" />
            桌面
          </button>
          <button
            type="button"
            title="移动设备"
            class="inline-flex h-6 items-center gap-1 rounded-md px-2 text-[11px] transition-colors"
            :class="
              previewDevice === 'mobile'
                ? 'bg-surface font-medium text-foreground shadow-xs'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="previewDevice = 'mobile'"
          >
            <Smartphone class="h-3 w-3" />
            移动
          </button>
        </div>

        <Button
          type="button"
          variant="outline"
          size="icon"
          class="h-7.5 w-7.5"
          title="放大预览"
          aria-label="放大预览"
          @click="expandedOpen = true"
        >
          <Maximize2 class="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>

    <!-- 居中自适应缩放舞台（始终保持真实 16:10 桌面比例或 375x667 手机比例） -->
    <div
      ref="stageRef"
      class="flex items-center justify-center overflow-hidden bg-muted/25 p-4"
    >
      <ReusePreviewViewport :scale="studioScale" />
    </div>

    <!-- 底部视口比例与能力摘要栏 -->
    <div
      class="flex shrink-0 flex-wrap items-center justify-between gap-2 border-t border-[var(--hairline)] px-4 py-2 text-[11px] text-muted-foreground"
    >
      <span class="font-mono">
        {{
          previewDevice === 'desktop'
            ? `桌面 ${DESKTOP_W} × ${DESKTOP_H} (16:10)`
            : `iPhone 18 Pro · ${MOBILE_SCREEN_W} × ${MOBILE_SCREEN_H}`
        }}
        · {{ Math.round(studioScale * 100) }}%
      </span>

      <div class="flex flex-wrap items-center gap-1.5">
        <span
          v-for="badge in activeFeatureBadges"
          :key="badge"
          class="rounded border border-[var(--hairline)] bg-canvas px-1.5 py-0.5 text-[10px]"
        >
          {{ badge }}
        </span>
      </div>
    </div>

    <!-- 全尺寸放大预览弹窗 -->
    <Dialog v-model:open="expandedOpen">
      <DialogContent class="flex h-[88vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-6xl">
        <DialogHeader class="shrink-0 flex-row items-center justify-between border-b border-[var(--hairline)] px-6 py-3.5 pr-12">
          <DialogTitle class="text-sm font-semibold">
            {{ displayProjectName }} · {{ previewPage === 'signup' ? '注册页预览' : '登录页预览' }}
          </DialogTitle>
          <div class="flex items-center gap-2">
            <div
              v-if="config.register_enable === 1"
              class="inline-flex h-7 items-center rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
            >
              <button
                type="button"
                class="inline-flex h-5.5 items-center rounded-md px-2 text-[11px] transition-colors"
                :class="
                  previewPage === 'signin'
                    ? 'bg-surface font-medium text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="previewPage = 'signin'"
              >
                登录页
              </button>
              <button
                type="button"
                class="inline-flex h-5.5 items-center rounded-md px-2 text-[11px] transition-colors"
                :class="
                  previewPage === 'signup'
                    ? 'bg-surface font-medium text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="previewPage = 'signup'"
              >
                注册页
              </button>
            </div>
            <div
              class="inline-flex h-7 items-center rounded-lg border border-[var(--hairline)] bg-canvas p-0.5"
            >
              <button
                type="button"
                class="inline-flex h-5.5 items-center gap-1 rounded-md px-2 text-[11px] transition-colors"
                :class="
                  previewDevice === 'desktop'
                    ? 'bg-surface font-medium text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="previewDevice = 'desktop'"
              >
                <Monitor class="h-3 w-3" />
                桌面
              </button>
              <button
                type="button"
                class="inline-flex h-5.5 items-center gap-1 rounded-md px-2 text-[11px] transition-colors"
                :class="
                  previewDevice === 'mobile'
                    ? 'bg-surface font-medium text-foreground shadow-xs'
                    : 'text-muted-foreground hover:text-foreground'
                "
                @click="previewDevice = 'mobile'"
              >
                <Smartphone class="h-3 w-3" />
                移动
              </button>
            </div>
          </div>
        </DialogHeader>

        <div
          ref="expandedStageRef"
          class="flex min-h-0 flex-1 items-center justify-center overflow-hidden bg-muted/30 p-4"
        >
          <ReusePreviewViewport :scale="expandedScale" />
        </div>
      </DialogContent>
    </Dialog>
  </aside>
</template>
