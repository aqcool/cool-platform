<template>
  <div
    class="view-account h-screen flex justify-center items-center overflow-hidden relative"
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

    <!-- Logo at top left -->
    <div class="absolute top-8 left-8 z-20 flex items-center gap-2.5">
      <img
        src="~@/assets/images/logo.png"
        alt="logo"
        class="w-11 h-11 object-contain"
      />
      <h1 class="text-xl font-bold tracking-tight text-slate-900 dark:text-white">{{ projectName }}</h1>
    </div>

    <!-- Top right controls -->
    <div class="absolute top-8 right-8 z-20 flex items-center gap-3">
      <!-- Theme toggle -->
      <button
        class="flex items-center justify-center w-9 h-9 rounded-lg bg-black/5 dark:bg-white/10 border border-black/10 dark:border-white/15 text-black/60 dark:text-white/80 hover:bg-black/10 dark:hover:bg-white/15 hover:border-black/20 dark:hover:border-white/25 hover:text-slate-900 dark:hover:text-white transition-all duration-200"
        @click="toggleTheme"
        title="切换主题"
      >
        <Moon v-if="isDark" class="w-5 h-5" />
        <Sun v-else class="w-5 h-5" />
      </button>
      <!-- Language toggle -->
      <button
        class="flex items-center justify-center w-9 h-9 rounded-lg bg-black/5 dark:bg-white/10 border border-black/10 dark:border-white/15 text-black/60 dark:text-white/80 hover:bg-black/10 dark:hover:bg-white/15 hover:border-black/20 dark:hover:border-white/25 hover:text-slate-900 dark:hover:text-white transition-all duration-200"
        @click="toggleLang"
        title="切换语言"
      >
        <span class="text-sm font-medium">{{ currentLang }}</span>
      </button>
    </div>

    <div
      class="view-account-main w-full max-w-[1200px] flex flex-col lg:flex-row gap-8 lg:gap-16 p-6 lg:p-12 relative z-10"
    >
      <!-- Left: Brand section -->
      <div class="view-account-left flex-1 flex flex-col justify-center px-4 lg:px-8">
        <div class="max-w-xl">
          <!-- Brand kicker -->
          <span class="brand-kicker">Powered by the Cool Platform Team</span>

          <!-- Main headline -->
          <div class="text-wrap">
            <h1 class="text-slate-900 dark:text-white">AI 赋能，<span class="bg-linear-to-r from-blue-500 to-violet-500 dark:from-blue-400 dark:to-violet-400 bg-clip-text text-transparent">智创未来</span></h1>
            <p class="subtitle text-slate-600 dark:text-slate-300">探索 AI 的无限可能</p>
          </div>

          <!-- Feature carousel -->
          <div class="feature-carousel">
            <transition name="slide-fade" mode="out-in">
              <div :key="currentSlide" class="feature-slide">
                <div class="feature-desc text-slate-700 dark:text-slate-200">{{ features[currentSlide].desc }}</div>
              </div>
            </transition>
            <!-- Progress indicators -->
            <div class="progress-mark" aria-hidden="true">
              <i
                v-for="(feature, index) in features"
                :key="index"
                :class="{ active: currentSlide === index }"
                @click="goToSlide(index)"
              ></i>
            </div>
          </div>
        </div>
      </div>

      <!-- Right: Login form section -->
      <div class="view-account-right lg:w-120">
        <div class="login-card rounded-2xl shadow-xl p-8 lg:p-10 bg-card/95 border-border backdrop-blur-xl">
          <header class="mb-8">
            <h2 class="text-2xl font-bold text-foreground mb-3 tracking-tight">
              登录 {{ projectName }}
            </h2>
            <div class="text-sm text-muted-foreground">
              👋 欢迎！请登录以开始使用。
            </div>
          </header>

          <main>
            <transition name="fade-slide" mode="out-in" appear>
              <LoginForm @update-active-module="handleUpdateActiveModule" @go-register="handleGoRegister" />
            </transition>
          </main>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { computed, ref, onMounted, onUnmounted } from 'vue';
import LoginForm from './login/index.vue';
import { useRouter } from 'vue-router';
import { useUserStore } from '@/store/modules/user';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { Sun, Moon, CircleHelp } from 'lucide-vue-next';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import { toast } from 'vue-sonner';

const userStore = useUserStore();
const settingStore = useProjectSettingStore();
const projectName = computed(() => userStore.loginConfig?.projectName || 'Cool Platform');

// Background image based on theme
const bgImage = computed(() => {
  return settingStore.darkTheme
    ? new URL('@/assets/images/bg_dark.webp', import.meta.url).href
    : new URL('@/assets/images/bg_light.webp', import.meta.url).href;
});

const router = useRouter();

// Theme toggle - use system setting
const isDark = computed(() => settingStore.darkTheme);
function toggleTheme() {
  // Toggle between dark (true) and light (false)
  settingStore.setDarkTheme(!settingStore.darkTheme);
}

// Language toggle
const currentLang = ref('ZH');
function toggleLang() {
  currentLang.value = currentLang.value === 'ZH' ? 'EN' : 'ZH';
}

// Feature carousel
const features = [
  { desc: '你的 AI 创意，即刻落地' },
  { desc: '零代码打造专业级智能体' },
  { desc: '连接万物，创造无限' },
];

const currentSlide = ref(0);
let slideInterval: ReturnType<typeof setInterval> | null = null;

function goToSlide(index: number) {
  currentSlide.value = index;
  resetInterval();
}

function nextSlide() {
  currentSlide.value = (currentSlide.value + 1) % features.length;
}

function resetInterval() {
  if (slideInterval) {
    clearInterval(slideInterval);
  }
  slideInterval = setInterval(nextSlide, 4000);
}

onMounted(() => {
  resetInterval();
});

onUnmounted(() => {
  if (slideInterval) {
    clearInterval(slideInterval);
  }
});

function handleUpdateActiveModule(key: string) {
  console.log('Active module changed:', key);
}

function handleGoRegister() {
  if (userStore.loginConfig?.register_enable !== 1) {
    toast('注册功能未开启', {
      description: '请联系管理员开通账号',
    });
    return;
  }
  router.push('/auth/register');
}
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
    background: linear-gradient(to bottom, rgba(255, 255, 255, 0.05) 0%, rgba(255, 255, 255, 0.15) 100%);
  }

  :global(.dark) .architectural-grid {
    background-image:
      linear-gradient(rgba(255, 255, 255, 0.06) 1px, transparent 1px),
      linear-gradient(90deg, rgba(255, 255, 255, 0.06) 1px, transparent 1px),
      linear-gradient(rgba(255, 255, 255, 0.02) 1px, transparent 1px),
      linear-gradient(90deg, rgba(255, 255, 255, 0.02) 1px, transparent 1px);
  }

  :global(.dark) .architectural-grid::after {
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
    background: linear-gradient(90deg, #3B82F6, #60A5FA);
  }

  .progress-mark i:hover {
    background: rgba(0, 0, 0, 0.3);
  }

  :global(.dark) .progress-mark i:hover {
    background: rgba(255, 255, 255, 0.4);
  }

</style>