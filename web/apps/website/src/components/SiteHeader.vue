<script setup lang="ts">
import { computed, ref } from 'vue';
import { useRoute } from 'vue-router';
import { useWindowScroll } from '@vueuse/core';
import { ArrowUpRight, BookOpen, ChevronDown, Code2, Download, Menu, X } from 'lucide-vue-next';
import { PRODUCT_LINES, PRODUCTS } from '@/data/products';
import ThemeSwitcher from '@/components/ThemeSwitcher.vue';
import companyLogo from '@/assets/brands/company.svg';

const route = useRoute();
const { y } = useWindowScroll();

const isScrolled = computed(() => y.value > 16);

const productMenuOpen = ref(false);
const resourceMenuOpen = ref(false);
const mobileOpen = ref(false);

const isHomeRoute = computed(() => route.path === '/');
const isProductRoute = computed(() => route.path.startsWith('/products/'));
const isSolutionsRoute = computed(() => route.path.startsWith('/solutions'));
const isResourceRoute = computed(
  () => route.path.startsWith('/resources') || route.path.startsWith('/docs')
);
const isContactRoute = computed(() => route.path.startsWith('/contact'));
</script>

<template>
  <header
    class="fixed inset-x-0 top-0 z-50 px-4 transition-all duration-300 ease-out"
    :class="isScrolled ? 'pt-3' : 'pt-2'"
  >
    <div
      class="mx-auto flex max-w-[1200px] items-center justify-between rounded-full text-[var(--foreground)] transition-all duration-300 ease-out"
      :class="
        isScrolled
          ? 'console-glass h-14 px-5'
          : 'h-16 border border-transparent bg-transparent px-2 shadow-none'
      "
    >
      <!-- Brand -->
      <RouterLink to="/" class="flex items-center gap-2.5 text-[15px] font-semibold tracking-tight">
        <img :src="companyLogo" alt="灵创引擎" class="h-7 w-7 object-contain" />
        <span>灵创引擎</span>
      </RouterLink>

      <!-- Desktop Nav: 首页 / 产品 / 解决方案 / 资源中心 / 联系我们 -->
      <nav class="hidden items-center gap-1 md:flex" aria-label="主导航">
        <RouterLink
          to="/"
          class="rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors"
          :class="
            isHomeRoute
              ? 'bg-[var(--pill-active-bg)] text-[var(--pill-active-fg)]'
              : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
          "
        >
          首页
        </RouterLink>

        <!-- 产品 Dropdown -->
        <div
          class="relative"
          @mouseenter="productMenuOpen = true"
          @mouseleave="productMenuOpen = false"
        >
          <button
            type="button"
            class="inline-flex items-center gap-1 rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors"
            :class="
              isProductRoute || productMenuOpen
                ? 'bg-[var(--pill-active-bg)] text-[var(--pill-active-fg)]'
                : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
            "
            @click="productMenuOpen = !productMenuOpen"
          >
            产品
            <ChevronDown class="h-3.5 w-3.5 transition-transform" :class="{ 'rotate-180': productMenuOpen }" />
          </button>

          <div v-show="productMenuOpen" class="absolute left-0 top-full pt-3">
            <div
              class="console-surface grid w-[650px] grid-cols-[1.35fr_1fr] overflow-hidden rounded-2xl shadow-[var(--popover-shadow)]"
            >
              <div class="space-y-3 p-4">
                <div v-for="line in PRODUCT_LINES" :key="line.id">
                  <div class="px-2.5 pb-1 text-[11px] font-semibold text-[var(--text-eyebrow)]">
                    {{ line.title }}
                  </div>
                  <div class="space-y-0.5">
                    <RouterLink
                      v-for="slug in line.slugs"
                      :key="slug"
                      :to="`/products/${slug}`"
                      class="group flex items-center justify-between rounded-xl px-2.5 py-2 transition-colors hover:bg-[var(--surface-hover)]"
                      @click="productMenuOpen = false"
                    >
                      <div class="flex items-center gap-2.5">
                        <img
                          :src="PRODUCTS[slug].logo"
                          :alt="PRODUCTS[slug].shortName"
                          class="h-7 w-7 shrink-0 rounded-lg object-contain"
                        />
                        <div>
                          <div class="text-sm font-medium text-[var(--foreground)]">
                            {{ PRODUCTS[slug].shortName }}
                          </div>
                          <div class="text-xs text-[var(--muted-foreground)]">{{ PRODUCTS[slug].tag }}</div>
                        </div>
                      </div>
                      <span
                        class="h-1.5 w-1.5 rounded-full bg-[var(--hairline)] transition-colors group-hover:bg-[var(--brand-bg)]"
                      />
                    </RouterLink>
                  </div>
                </div>
              </div>

              <div class="flex flex-col justify-between border-l border-[var(--hairline)] bg-[var(--canvas)] p-4">
                <div class="space-y-2">
                  <div class="px-1 text-[11px] font-semibold text-[var(--text-eyebrow)]">快速入口</div>
                  <RouterLink
                    to="/solutions"
                    class="console-surface flex items-center justify-between rounded-xl px-3 py-2.5 text-sm font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
                    @click="productMenuOpen = false"
                  >
                    <span>行业解决方案</span>
                    <ArrowUpRight class="h-4 w-4 text-[var(--muted-foreground)]" />
                  </RouterLink>
                  <RouterLink
                    to="/docs"
                    class="console-surface flex items-center justify-between rounded-xl px-3 py-2.5 text-sm font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
                    @click="productMenuOpen = false"
                  >
                    <span>接口与部署文档</span>
                    <ArrowUpRight class="h-4 w-4 text-[var(--muted-foreground)]" />
                  </RouterLink>
                </div>

                <RouterLink
                  to="/resources#downloads"
                  class="console-surface mt-4 flex items-center justify-between rounded-xl px-3 py-2.5 text-xs font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
                  @click="productMenuOpen = false"
                >
                  <span class="inline-flex items-center gap-1.5">
                    <Download class="h-3.5 w-3.5 text-[var(--pill-active-icon)]" />
                    获取产品安装包
                  </span>
                  <span>→</span>
                </RouterLink>
              </div>
            </div>
          </div>
        </div>

        <RouterLink
          to="/solutions"
          class="rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors"
          :class="
            isSolutionsRoute
              ? 'bg-[var(--pill-active-bg)] text-[var(--pill-active-fg)]'
              : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
          "
        >
          解决方案
        </RouterLink>

        <!-- 资源中心 Dropdown -->
        <div
          class="relative"
          @mouseenter="resourceMenuOpen = true"
          @mouseleave="resourceMenuOpen = false"
        >
          <RouterLink
            to="/resources"
            class="inline-flex items-center gap-1 rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors"
            :class="
              isResourceRoute || resourceMenuOpen
                ? 'bg-[var(--pill-active-bg)] text-[var(--pill-active-fg)]'
                : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
            "
            @click="resourceMenuOpen = false"
          >
            资源中心
            <ChevronDown class="h-3.5 w-3.5 transition-transform" :class="{ 'rotate-180': resourceMenuOpen }" />
          </RouterLink>

          <div v-show="resourceMenuOpen" class="absolute left-0 top-full pt-3">
            <div class="console-surface w-[300px] space-y-1 rounded-2xl p-2.5 shadow-[var(--popover-shadow)]">
              <RouterLink
                to="/docs"
                class="flex items-start gap-3 rounded-xl px-3 py-2.5 transition-colors hover:bg-[var(--surface-hover)]"
                @click="resourceMenuOpen = false"
              >
                <Code2 class="mt-0.5 h-4 w-4 shrink-0 text-[var(--pill-active-icon)]" />
                <div>
                  <div class="text-sm font-medium text-[var(--foreground)]">开发者文档</div>
                  <div class="text-xs text-[var(--muted-foreground)]">API、OIDC / SAML / SCIM 与部署指南</div>
                </div>
              </RouterLink>

              <RouterLink
                to="/resources#product-docs"
                class="flex items-start gap-3 rounded-xl px-3 py-2.5 transition-colors hover:bg-[var(--surface-hover)]"
                @click="resourceMenuOpen = false"
              >
                <BookOpen class="mt-0.5 h-4 w-4 shrink-0 text-[var(--pill-active-icon)]" />
                <div>
                  <div class="text-sm font-medium text-[var(--foreground)]">产品文档</div>
                  <div class="text-xs text-[var(--muted-foreground)]">各产品操作手册、管理员指南与验收规范</div>
                </div>
              </RouterLink>

              <RouterLink
                to="/resources#downloads"
                class="flex items-start gap-3 rounded-xl px-3 py-2.5 transition-colors hover:bg-[var(--surface-hover)]"
                @click="resourceMenuOpen = false"
              >
                <Download class="mt-0.5 h-4 w-4 shrink-0 text-[var(--pill-active-icon)]" />
                <div>
                  <div class="text-sm font-medium text-[var(--foreground)]">产品安装包</div>
                  <div class="text-xs text-[var(--muted-foreground)]">Windows 安装包与 Docker 容器镜像</div>
                </div>
              </RouterLink>
            </div>
          </div>
        </div>

        <RouterLink
          to="/contact"
          class="rounded-full px-3.5 py-1.5 text-sm font-medium transition-colors"
          :class="
            isContactRoute
              ? 'bg-[var(--pill-active-bg)] text-[var(--pill-active-fg)]'
              : 'text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
          "
        >
          联系我们
        </RouterLink>
      </nav>

      <!-- Right Actions + Theme Switcher -->
      <div class="flex items-center gap-2">
        <ThemeSwitcher />

        <RouterLink
          to="/contact"
          class="hidden rounded-full bg-[var(--brand-bg)] px-4 py-1.5 text-sm font-medium text-[var(--brand-fg)] transition hover:opacity-90 md:inline-block"
        >
          预约演示
        </RouterLink>

        <button type="button" class="p-2 md:hidden" @click="mobileOpen = !mobileOpen">
          <X v-if="mobileOpen" class="h-5 w-5" />
          <Menu v-else class="h-5 w-5" />
        </button>
      </div>
    </div>

    <!-- Mobile Menu -->
    <div
      v-if="mobileOpen"
      class="console-surface mx-auto mt-2 max-w-[1200px] space-y-3 rounded-2xl px-6 py-4 shadow-[var(--popover-shadow)] md:hidden"
    >
      <div class="flex flex-wrap gap-2 border-b border-[var(--hairline)] pb-3 text-sm font-medium">
        <RouterLink to="/" class="rounded-full bg-[var(--canvas)] px-3 py-1" @click="mobileOpen = false">首页</RouterLink>
        <RouterLink to="/solutions" class="rounded-full bg-[var(--canvas)] px-3 py-1" @click="mobileOpen = false">解决方案</RouterLink>
        <RouterLink to="/resources" class="rounded-full bg-[var(--canvas)] px-3 py-1" @click="mobileOpen = false">资源中心</RouterLink>
        <RouterLink to="/docs" class="rounded-full bg-[var(--canvas)] px-3 py-1" @click="mobileOpen = false">开发者文档</RouterLink>
        <RouterLink to="/contact" class="rounded-full bg-[var(--canvas)] px-3 py-1" @click="mobileOpen = false">联系我们</RouterLink>
      </div>
      <div v-for="line in PRODUCT_LINES" :key="line.id" class="space-y-1">
        <div class="text-xs font-semibold text-[var(--text-eyebrow)]">{{ line.title }}</div>
        <RouterLink
          v-for="slug in line.slugs"
          :key="slug"
          :to="`/products/${slug}`"
          class="block py-1 text-sm font-medium text-[var(--foreground)]"
          @click="mobileOpen = false"
        >
          {{ PRODUCTS[slug].shortName }}
        </RouterLink>
      </div>
    </div>
  </header>
</template>
