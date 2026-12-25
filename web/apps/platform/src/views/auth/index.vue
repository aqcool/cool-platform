<template>
  <div
    class="view-account min-h-screen lg:h-screen flex justify-center items-center overflow-y-auto lg:overflow-hidden relative"
    :class="{ 'login-force-light': !effectiveDark }"
  >
    <!-- 背景图片 -->
    <img
      :src="bgImage"
      alt="background"
      class="absolute inset-0 w-full h-full object-cover"
      aria-hidden="true"
    />
    <!-- Architectural grid overlay -->
    <div class="architectural-grid absolute inset-0" aria-hidden="true"></div>

    <!-- Logo at top left (PC 端保留原位置与样式) -->
    <div class="hidden lg:flex absolute top-8 left-8 z-20 items-center gap-2.5">
      <img
        :src="effectiveLogo"
        alt="logo"
        class="w-11 h-11 object-contain"
        @error="logoLoadFailed = true"
      />
      <h1
        class="text-xl font-bold tracking-tight"
        :class="effectiveDark ? 'text-white' : 'text-slate-900'"
      >
        {{ projectName }}
      </h1>
    </div>

    <!-- Top right controls -->
    <div class="absolute top-4 right-4 lg:top-8 lg:right-8 z-20 flex items-center gap-2 lg:gap-3">
      <!-- Theme toggle -->
      <button
        v-if="showDarkModeToggle"
        class="flex items-center justify-center w-9 h-9 rounded-full lg:rounded-lg border backdrop-blur-md lg:backdrop-blur-none transition-all duration-200"
        :class="
          effectiveDark
            ? 'bg-white/10 border-white/15 text-white/80 hover:bg-white/15 hover:border-white/25 hover:text-white'
            : 'bg-white/75 lg:bg-black/5 border-black/10 text-black/65 hover:bg-black/10 hover:border-black/20 hover:text-slate-900'
        "
        @click="toggleTheme"
        :title="isEn ? 'Toggle theme' : '切换主题'"
      >
        <Moon v-if="effectiveDark" class="w-5 h-5" />
        <Sun v-else class="w-5 h-5" />
      </button>
      <!-- Language toggle -->
      <button
        v-if="showLanguageToggle"
        class="flex items-center justify-center h-9 px-3 lg:w-9 lg:px-0 rounded-full lg:rounded-lg border backdrop-blur-md lg:backdrop-blur-none transition-all duration-200"
        :class="
          effectiveDark
            ? 'bg-white/10 border-white/15 text-white/80 hover:bg-white/15 hover:border-white/25 hover:text-white'
            : 'bg-white/75 lg:bg-black/5 border-black/10 text-black/65 hover:bg-black/10 hover:border-black/20 hover:text-slate-900'
        "
        @click="toggleLang"
        :title="isEn ? 'Switch language' : '切换语言'"
      >
        <span class="text-sm font-medium">{{ langButtonLabel }}</span>
      </button>
    </div>

    <div
      class="view-account-main w-full max-w-[440px] lg:max-w-[1200px] flex flex-col lg:flex-row gap-6 lg:gap-16 px-5 py-14 lg:p-12 relative z-10"
    >
      <!-- 移动端专属居中品牌识别头部（仅 < lg 显示，不影响 PC 端） -->
      <div class="flex flex-col items-center text-center lg:hidden">
        <div
          class="flex h-16 w-16 items-center justify-center rounded-[20px] border p-2.5 shadow-lg backdrop-blur-md"
          :class="effectiveDark ? 'border-white/15 bg-slate-900/80' : 'border-white/85 bg-white/90'"
        >
          <img
            :src="effectiveLogo"
            alt="logo"
            class="h-full w-full object-contain"
            @error="logoLoadFailed = true"
          />
        </div>
        <h1
          class="mt-3.5 text-xl font-bold tracking-tight"
          :class="effectiveDark ? 'text-white' : 'text-slate-900'"
        >
          {{ projectName }}
        </h1>
        <p class="mt-1 text-xs" :class="effectiveDark ? 'text-slate-300' : 'text-slate-600'">
          {{ isEn ? 'Explore the infinite possibilities of AI' : '探索 AI 的无限可能' }}
        </p>
      </div>

      <!-- Left: Brand section (PC 端保留) -->
      <div class="view-account-left hidden lg:flex flex-1 flex-col justify-center px-4 lg:px-8">
        <div class="max-w-xl">
          <!-- Brand kicker -->
          <span class="brand-kicker">Powered by the Cool Platform Team</span>

          <!-- Main headline -->
          <div class="text-wrap">
            <h1 :class="effectiveDark ? 'text-white' : 'text-slate-900'">
              <template v-if="isEn">
                AI Powered,
                <span
                  class="bg-linear-to-r from-blue-500 to-violet-500 bg-clip-text text-transparent"
                  >Smart Future</span
                >
              </template>
              <template v-else>
                AI 赋能，<span
                  class="bg-linear-to-r from-blue-500 to-violet-500 bg-clip-text text-transparent"
                  :class="effectiveDark ? 'from-blue-400 to-violet-400' : ''"
                  >智创未来</span
                >
              </template>
            </h1>
            <p class="subtitle" :class="effectiveDark ? 'text-slate-300' : 'text-slate-600'">
              {{ isEn ? 'Explore the infinite possibilities of AI' : '探索 AI 的无限可能' }}
            </p>
          </div>

          <!-- Feature carousel -->
          <div class="feature-carousel">
            <transition name="slide-fade" mode="out-in">
              <div :key="currentSlide" class="feature-slide">
                <div class="feature-desc" :class="effectiveDark ? 'text-slate-200' : 'text-slate-700'">
                  {{ features[currentSlide].desc }}
                </div>
              </div>
            </transition>
            <!-- Progress indicators -->
            <div class="progress-mark" aria-hidden="true">
              <i
                v-for="(_feature, index) in features"
                :key="index"
                :class="{ active: currentSlide === index }"
                @click="goToSlide(index)"
              ></i>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: Login form section -->
      <div class="view-account-right w-full lg:w-120">
        <div
          class="login-card rounded-[28px] lg:rounded-2xl shadow-xl p-6 sm:p-8 lg:p-10 border backdrop-blur-xl"
          :class="
            effectiveDark
              ? 'bg-card/95 border-border text-foreground'
              : 'bg-white/95 border-slate-200/80 text-slate-900'
          "
        >
          <header class="mb-6 lg:mb-8 text-center lg:text-left">
            <h2
              class="text-xl lg:text-2xl font-bold mb-2 lg:mb-3 tracking-tight"
              :class="effectiveDark ? 'text-foreground' : 'text-slate-900'"
            >
              {{ isEn ? `Sign in to ${projectName}` : `登录 ${projectName}` }}
            </h2>
            <div class="text-sm" :class="effectiveDark ? 'text-muted-foreground' : 'text-slate-500'">
              {{ isEn ? 'Welcome! Sign in to get started.' : '👋 欢迎！请登录以开始使用。' }}
            </div>
          </header>

          <main>
            <transition name="fade-slide" mode="out-in" appear>
              <LoginForm :locale="activeLocale" />
            </transition>
          </main>

          <footer
            v-if="supportEmail || supportWebsiteUrl"
            class="mt-6 flex flex-wrap items-center justify-center gap-3 border-t pt-4 text-xs"
            :class="effectiveDark ? 'border-border/60 text-muted-foreground' : 'border-slate-200/70 text-slate-500'"
          >
            <a
              v-if="supportEmail"
              :href="`mailto:${supportEmail}`"
              class="hover:underline"
            >
              {{ supportEmail }}
            </a>
            <span v-if="supportEmail && supportWebsiteUrl">·</span>
            <a
              v-if="supportWebsiteUrl"
              :href="supportWebsiteUrl"
              target="_blank"
              rel="noopener noreferrer"
              class="hover:underline"
            >
              {{ isEn ? 'Help & Support' : '帮助支持' }}
            </a>
          </footer>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { Sun, Moon } from 'lucide-vue-next';
import { computed, ref, onMounted, onUnmounted, watch } from 'vue';
import LoginForm from './login/index.vue';
import defaultLogo from '@cool/shared/assets/brands/polaris.svg';
import { useI18nStore } from '@cool/shared/store/modules/i18n';
import { useUserStore } from '@cool/shared/store/modules/user';
import { useProjectSettingStore } from '@cool/shared/store/modules/projectSetting';

type LoginLocale = 'zh-CN' | 'zh-TW' | 'en';

const userStore = useUserStore();
const i18nStore = useI18nStore();
const settingStore = useProjectSettingStore();

const projectName = computed(() => userStore.loginConfig?.projectName?.trim() || 'Cool Platform');
const logoLoadFailed = ref(false);
const effectiveLogo = computed(() => {
  const custom = userStore.loginConfig?.logo_url?.trim();
  if (custom && !logoLoadFailed.value) {
    return custom;
  }
  return defaultLogo;
});
const showDarkModeToggle = computed(() => userStore.loginConfig?.dark_mode_enable !== false);
const effectiveDark = computed(() => showDarkModeToggle.value && settingStore.darkTheme);
const showLanguageToggle = computed(() => Boolean(userStore.loginConfig?.i18n_switch));
const supportEmail = computed(() => userStore.loginConfig?.support_email?.trim() || '');
const supportWebsiteUrl = computed(() => userStore.loginConfig?.support_website_url?.trim() || '');

function normalizeLocale(raw?: string): LoginLocale {
  const lower = (raw || '').toLowerCase();
  if (lower.startsWith('en')) return 'en';
  if (lower.includes('tw') || lower.includes('hk') || lower.includes('hant')) return 'zh-TW';
  return 'zh-CN';
}

function resolveInitialLocale(): LoginLocale {
  const cfg = userStore.loginConfig;
  if (cfg?.i18n_switch && i18nStore.currentLocale) {
    return normalizeLocale(i18nStore.currentLocale);
  }
  if (cfg?.auto_detect_language !== false && typeof navigator !== 'undefined') {
    return normalizeLocale(navigator.language);
  }
  return normalizeLocale(cfg?.default_language);
}

const activeLocale = ref<LoginLocale>(resolveInitialLocale());
const isEn = computed(() => activeLocale.value === 'en');
const langButtonLabel = computed(() => (activeLocale.value === 'en' ? 'EN' : 'ZH'));

watch(
  () => userStore.loginConfig,
  () => {
    activeLocale.value = resolveInitialLocale();
  },
  { deep: false }
);

watch(
  () => userStore.loginConfig?.logo_url,
  () => {
    logoLoadFailed.value = false;
  }
);

const initialTitle = typeof document !== 'undefined' ? document.title : '';
watch(
  [projectName, isEn],
  ([name, en]) => {
    if (typeof document === 'undefined') return;
    document.title = en ? `Sign in - ${name}` : `登录 - ${name}`;
  },
  { immediate: true }
);

let originalFaviconHref: string | null = null;
watch(
  () => userStore.loginConfig?.favicon_url,
  (faviconUrl) => {
    if (typeof document === 'undefined') return;
    const iconEl = document.querySelector<HTMLLinkElement>('link[rel*="icon"]');
    if (!iconEl) return;
    if (originalFaviconHref === null) {
      originalFaviconHref = iconEl.getAttribute('href') || '';
    }
    const nextHref = faviconUrl?.trim();
    iconEl.href = nextHref || originalFaviconHref;
  },
  { immediate: true }
);

let customStyleEl: HTMLStyleElement | null = null;
watch(
  () => userStore.loginConfig?.custom_css,
  (cssText) => {
    if (typeof document === 'undefined') return;
    const trimmed = cssText?.trim() || '';
    if (!trimmed) {
      customStyleEl?.remove();
      customStyleEl = null;
      return;
    }
    if (!customStyleEl) {
      customStyleEl = document.createElement('style');
      customStyleEl.setAttribute('data-cool-login-custom-css', 'true');
      document.head.appendChild(customStyleEl);
    }
    customStyleEl.textContent = trimmed;
  },
  { immediate: true }
);

// Background image based on effective theme
const bgImage = computed(() => {
  return effectiveDark.value
    ? new URL('@/assets/images/bg_dark.webp', import.meta.url).href
    : new URL('@/assets/images/bg_light.webp', import.meta.url).href;
});

function toggleTheme() {
  settingStore.setDarkTheme(!settingStore.darkTheme);
}

function toggleLang() {
  const next: LoginLocale = activeLocale.value === 'en' ? 'zh-CN' : 'en';
  activeLocale.value = next;
  i18nStore.setLocale(next);
}

// Feature carousel
const features = computed(() =>
  isEn.value
    ? [
        { desc: 'Turn your AI ideas into reality' },
        { desc: 'Build production agents with zero code' },
        { desc: 'Connect everything, create without limits' },
      ]
    : [
        { desc: '你的 AI 创意，即刻落地' },
        { desc: '零代码打造专业级智能体' },
        { desc: '连接万物，创造无限' },
      ]
);

const currentSlide = ref(0);
let slideInterval: ReturnType<typeof setInterval> | null = null;

function goToSlide(index: number) {
  currentSlide.value = index;
  resetInterval();
}

function nextSlide() {
  currentSlide.value = (currentSlide.value + 1) % features.value.length;
}

function resetInterval() {
  if (slideInterval) {
    clearInterval(slideInterval);
  }
  slideInterval = setInterval(nextSlide, 4000);
}

onMounted(() => {
  void userStore.LoadLoginConfig().catch(() => undefined);
  resetInterval();
});

onUnmounted(() => {
  if (slideInterval) {
    clearInterval(slideInterval);
  }
  customStyleEl?.remove();
  customStyleEl = null;
  if (typeof document !== 'undefined') {
    if (initialTitle) {
      document.title = initialTitle;
    }
    if (originalFaviconHref !== null) {
      const iconEl = document.querySelector<HTMLLinkElement>('link[rel*="icon"]');
      if (iconEl) {
        iconEl.href = originalFaviconHref;
      }
    }
  }
});
</script>

<style scoped>
/* Transition animations */
.fade-slide-enter-active,
.fade-slide-leave-active {
  transition: all 0.3s ease;
}

.fade-slide-enter-from {
  opacity: 0;
  transform: translateX(10px);
}

.fade-slide-leave-to {
  opacity: 0;
  transform: translateX(-10px);
}

/* Slide fade animation for carousel */
.slide-fade-enter-active,
.slide-fade-leave-active {
  transition: all 0.5s ease;
}

.slide-fade-enter-from {
  opacity: 0;
  transform: translateY(20px);
}

.slide-fade-leave-to {
  opacity: 0;
  transform: translateY(-20px);
}

/* Architectural grid overlay - dark mode */
.architectural-grid {
  background-image:
    linear-gradient(rgba(0, 0, 0, 0.04) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 0, 0, 0.04) 1px, transparent 1px),
    linear-gradient(rgba(0, 0, 0, 0.02) 1px, transparent 1px),
    linear-gradient(90deg, rgba(0, 0, 0, 0.02) 1px, transparent 1px);
  background-size:
    120px 120px,
    120px 120px,
    24px 24px,
    24px 24px;
  mask-image: radial-gradient(ellipse 80% 70% at 50% 50%, black 30%, transparent 100%);
  -webkit-mask-image: radial-gradient(ellipse 80% 70% at 50% 50%, black 30%, transparent 100%);
}

.architectural-grid::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(
    to bottom,
    rgba(255, 255, 255, 0.05) 0%,
    rgba(255, 255, 255, 0.15) 100%
  );
}

:global(.dark) .view-account:not(.login-force-light) .architectural-grid {
  background-image:
    linear-gradient(rgba(255, 255, 255, 0.06) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.06) 1px, transparent 1px),
    linear-gradient(rgba(255, 255, 255, 0.02) 1px, transparent 1px),
    linear-gradient(90deg, rgba(255, 255, 255, 0.02) 1px, transparent 1px);
}

:global(.dark) .view-account:not(.login-force-light) .architectural-grid::after {
  background: linear-gradient(to bottom, rgba(0, 0, 0, 0.1) 0%, rgba(0, 0, 0, 0.3) 100%);
}

/* Brand panel styles */
.brand-kicker {
  display: inline-block;
  font-size: 13px;
  font-weight: 500;
  color: rgba(59, 130, 246, 0.9);
  text-transform: uppercase;
  letter-spacing: 0.08em;
  margin-bottom: 20px;
  padding: 4px 12px;
  background: rgba(59, 130, 246, 0.08);
  border-radius: 100px;
  border: 1px solid rgba(59, 130, 246, 0.12);
}

:global(.dark) .brand-kicker {
  background: rgba(59, 130, 246, 0.1);
  border: 1px solid rgba(59, 130, 246, 0.15);
}

.text-wrap h1 {
  font-size: 42px;
  font-weight: 700;
  line-height: 1.15;
  letter-spacing: -0.02em;
  margin-bottom: 12px;
}

.text-wrap .subtitle {
  font-size: 18px;
  font-weight: 400;
  line-height: 1.6;
  margin-bottom: 48px;
}

/* Feature carousel */
.feature-carousel {
  position: relative;
  min-height: 80px;
}

.feature-slide {
  margin-bottom: 24px;
}

.feature-desc {
  font-size: 16px;
  line-height: 1.7;
  font-weight: 400;
}

/* Progress mark indicator */
.progress-mark {
  display: flex;
  gap: 8px;
  align-items: center;
}

.progress-mark i {
  display: block;
  width: 32px;
  height: 3px;
  border-radius: 2px;
  background: rgba(0, 0, 0, 0.15);
  transition: all 0.3s ease;
  cursor: pointer;
}

:global(.dark) .progress-mark i {
  background: rgba(255, 255, 255, 0.2);
}

.progress-mark i.active {
  width: 48px;
  background: linear-gradient(90deg, #3b82f6, #60a5fa);
}

.progress-mark i:hover {
  background: rgba(0, 0, 0, 0.3);
}

:global(.dark) .progress-mark i:hover {
  background: rgba(255, 255, 255, 0.4);
}
</style>
