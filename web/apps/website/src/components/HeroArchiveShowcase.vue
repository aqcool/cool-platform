<script setup lang="ts">
import { ArrowDown, ArrowRight, ArrowUpRight } from 'lucide-vue-next';
import { PRODUCTS, type ProductSlug } from '@/data/products';
import GlareCard3D from '@/components/inspira/GlareCard3D.vue';
import ShimmerButton from '@/components/inspira/ShimmerButton.vue';
import TextGenerateEffect from '@/components/inspira/TextGenerateEffect.vue';

const emit = defineEmits<{ (e: 'open-contact'): void }>();

interface HeroProductItem {
  num: string;
  slug: ProductSlug;
  summary: string;
  capability: string;
}

const HERO_ITEMS: HeroProductItem[] = [
  {
    num: '01',
    slug: 'archive-refine',
    summary: '自动纠偏、裁切黑边与去底灰，还原清晰纸面影像。',
    capability: '批量影像精修',
  },
  {
    num: '02',
    slug: 'smart-catalog',
    summary: '版面识别与字段提取，自动生成规范馆藏目录条目。',
    capability: '自动著录建档',
  },
  {
    num: '03',
    slug: 'archive-review',
    summary: '敏感内容辅助标示与离线复核，严守档案开放红线。',
    capability: '合规开放审校',
  },
  {
    num: '04',
    slug: 'mindcore',
    summary: '融合馆藏文书、照片与图纸，支持溯源问答与智慧编研。',
    capability: '多模态知识库',
  },
  {
    num: '05',
    slug: 'polaris-iam',
    summary: '全馆系统统一账号、单点登录与细粒度权限审计。',
    capability: '统一身份管控',
  },
];
</script>

<template>
  <div class="flex flex-col gap-12 lg:gap-16">
    <!-- Top: Editorial Asymmetric Statement -->
    <div class="grid items-end gap-6 lg:grid-cols-12 lg:gap-10">
      <div class="lg:col-span-7">
        <h1
          class="text-[38px] font-bold leading-[1.08] tracking-[-0.04em] text-[var(--foreground)] sm:text-[50px] lg:text-[58px] xl:text-[64px]"
        >
          <TextGenerateEffect text="以智能，" :delay="0.04" :stagger="0.05" />
          <br />
          <TextGenerateEffect text="激活每一卷档案" :delay="0.22" :stagger="0.045" />
        </h1>
      </div>

      <div class="flex flex-col gap-5 lg:col-span-5 lg:pb-1">
        <p class="max-w-[440px] text-sm leading-[1.75] text-[var(--muted-foreground)] sm:text-[15px]">
          面向档案馆与数字化加工一线，提供影像精修、智能著录、开放审核、智脑中台与统一身份认证全套自研软件。
        </p>

        <div class="flex flex-wrap items-center gap-3">
          <ShimmerButton class="!px-5 !py-2.5 !text-sm" @click="emit('open-contact')">
            预约演示
            <ArrowRight class="h-4 w-4" />
          </ShimmerButton>

          <a
            href="#products"
            class="inline-flex items-center gap-1.5 rounded-full border border-[var(--hairline)] bg-[var(--surface)]/85 px-5 py-2.5 text-sm font-medium text-[var(--foreground)] backdrop-blur-md transition hover:bg-[var(--surface)]"
          >
            了解产品
            <ArrowDown class="h-4 w-4 text-[var(--muted-foreground)]" />
          </a>
        </div>
      </div>
    </div>

    <!-- Bottom: Clean 2-Group / 5-Product Ledger (Minimal Dividers) -->
    <div class="flex flex-col">
      <!-- Group Header Row (No extra hairline rules) -->
      <div class="mb-3 hidden grid-cols-5 gap-4 lg:grid">
        <div class="col-span-3 pl-1">
          <span class="text-xs font-semibold tracking-wide text-[var(--text-eyebrow)]">
            档案数字化加工
          </span>
        </div>
        <div class="col-span-2 pl-1">
          <span class="text-xs font-semibold tracking-wide text-[var(--text-eyebrow)]">
            档案数字底座
          </span>
        </div>
      </div>

      <!-- 5 Product 3D Glare Cards (Inspira UI 3D Perspective + Specular Glare) -->
      <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-5 lg:gap-4">
        <GlareCard3D
          v-for="item in HERO_ITEMS"
          :key="item.slug"
          class="group rounded-2xl border border-[var(--hairline)] bg-[var(--surface)]/82 shadow-[var(--card-shadow)] backdrop-blur-md hover:border-[var(--brand-bg)]/45 hover:bg-[var(--surface)]/95 hover:shadow-[0_22px_48px_-20px_rgba(28,25,23,0.2)]"
        >
          <RouterLink
            :to="`/products/${item.slug}`"
            class="relative flex h-full flex-col justify-between overflow-hidden rounded-2xl p-5"
          >
            <!-- Subtle top amber accent rule on hover -->
            <span
              class="pointer-events-none absolute inset-x-0 top-0 h-[2px] origin-left scale-x-0 bg-[var(--brand-bg)] transition-transform duration-300 ease-out group-hover:scale-x-100"
            />

            <div>
              <div class="flex items-center justify-between">
                <img
                  :src="PRODUCTS[item.slug].logo"
                  :alt="PRODUCTS[item.slug].shortName"
                  class="h-9 w-9 rounded-xl object-contain transition-transform duration-300 group-hover:scale-105"
                />
                <span class="font-mono-code text-xs font-medium text-[var(--text-eyebrow)]">
                  {{ item.num }}
                </span>
              </div>

              <h2 class="mt-4 text-[16px] font-semibold tracking-tight text-[var(--foreground)]">
                {{ PRODUCTS[item.slug].shortName }}
              </h2>

              <p class="mt-1.5 text-xs leading-[1.65] text-[var(--muted-foreground)]">
                {{ item.summary }}
              </p>
            </div>

            <div class="mt-5 flex items-center justify-between text-xs">
              <span class="font-medium text-[var(--text-eyebrow)]">
                {{ item.capability }}
              </span>
              <ArrowUpRight
                class="h-3.5 w-3.5 text-[var(--muted-foreground)] transition-all duration-200 group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-[var(--brand-bg)]"
              />
            </div>
          </RouterLink>
        </GlareCard3D>
      </div>
    </div>
  </div>
</template>
