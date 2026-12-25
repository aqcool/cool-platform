<script setup lang="ts">
import { computed, ref } from 'vue';
import { ArrowRight, Check, Plus } from 'lucide-vue-next';
import { FAQ_ITEMS, PRODUCT_LINES, PRODUCTS, type ProductSlug } from '@/data/products';
import BlurReveal from '@/components/inspira/BlurReveal.vue';
import CardSpotlight from '@/components/inspira/CardSpotlight.vue';
import GlareCard3D from '@/components/inspira/GlareCard3D.vue';
import GlowingBorderCard from '@/components/inspira/GlowingBorderCard.vue';
import MarqueeStrip from '@/components/inspira/MarqueeStrip.vue';
import ShimmerButton from '@/components/inspira/ShimmerButton.vue';
import HeroArchiveShowcase from '@/components/HeroArchiveShowcase.vue';
import SilkShaderBackground from '@/components/inspira/SilkShaderBackground.vue';

const capabilityItems = [
  'DA/T 107—2026 开放审核规范',
  '鄂档办发〔2026〕18号',
  'GPU 批量影像精修',
  '版面识别与自动著录',
  '三级审批与离线复核',
  '多模态馆藏知识库',
  '原件页码精准溯源',
  'OIDC / SAML 2.0 / SCIM',
  '按全宗权限隔离',
  '信创环境适配',
];

const emit = defineEmits<{ (e: 'open-contact'): void }>();

const tabOrder: ProductSlug[] = [
  'archive-refine',
  'smart-catalog',
  'archive-review',
  'mindcore',
  'polaris-iam',
];
const activeSlug = ref<ProductSlug>('archive-refine');
const activeProduct = computed(() => PRODUCTS[activeSlug.value]);
const openFaq = ref<number | null>(0);
</script>

<template>
  <div class="bg-[var(--canvas)] text-[var(--foreground)]">
    <!-- 1. Hero (Inspira Silk WebGL Background + Editorial One-Screen) -->
    <section
      class="relative flex flex-col overflow-hidden bg-[var(--canvas)] pt-24 pb-10 lg:h-[100svh] lg:min-h-[640px] lg:max-h-[880px] lg:justify-center lg:pt-20 lg:pb-10"
    >
      <SilkShaderBackground />
      <div class="relative z-10 mx-auto w-full max-w-[1240px] px-6">
        <HeroArchiveShowcase @open-contact="emit('open-contact')" />
      </div>
    </section>

    <!-- Seamless Industry Standards & Capabilities Marquee -->
    <div class="border-y border-[var(--hairline)] bg-[var(--canvas)] py-4">
      <div class="mx-auto max-w-[1240px] px-6">
        <MarqueeStrip :items="capabilityItems" :duration="36" />
      </div>
    </div>

    <!-- 2. 3-Line Product Directory -->
    <section id="products" class="border-b border-[var(--hairline)] bg-[var(--canvas)] py-20 md:py-26">
      <div class="mx-auto max-w-[1200px] px-6">
        <BlurReveal>
          <div class="mb-14 max-w-2xl">
            <h2 class="text-3xl font-bold tracking-tight text-[var(--foreground)] sm:text-4xl">
              面向档案全流程的软件产品
            </h2>
            <p class="mt-3 text-sm leading-relaxed text-[var(--muted-foreground)] sm:text-base">
              涵盖数字化加工、开放审核、馆藏知识库与统一身份认证，支持按需单独部署。
            </p>
          </div>
        </BlurReveal>

        <div class="divide-y divide-[var(--hairline)]">
          <div
            v-for="(line, lineIdx) in PRODUCT_LINES"
            :key="line.id"
            class="py-12 first:pt-0 last:pb-0"
          >
            <BlurReveal :delay="lineIdx * 0.05">
              <div class="mb-6 flex flex-col gap-1.5 md:flex-row md:items-baseline md:gap-4">
                <h3 class="shrink-0 text-lg font-semibold text-[var(--foreground)]">
                  <span class="mr-2 font-mono-code text-xs text-[var(--text-eyebrow)]">0{{ lineIdx + 1 }}</span>{{ line.title }}
                </h3>
                <p class="text-sm leading-relaxed text-[var(--muted-foreground)]">{{ line.subtitle }}</p>
              </div>
            </BlurReveal>

            <div
              class="grid gap-5 sm:grid-cols-2"
              :class="line.slugs.length >= 3 ? 'lg:grid-cols-3' : ''"
            >
              <BlurReveal v-for="(slug, cardIdx) in line.slugs" :key="slug" :delay="cardIdx * 0.06">
                <GlareCard3D class="console-surface h-full rounded-2xl hover:border-[var(--brand-bg)]/45 hover:shadow-[0_22px_48px_-22px_rgba(28,25,23,0.18)]">
                  <RouterLink
                    :to="`/products/${slug}`"
                    class="group flex h-full flex-col justify-between p-6"
                  >
                    <div>
                      <div class="flex items-center justify-between gap-2">
                        <div class="flex min-w-0 items-center gap-2.5">
                          <img
                            :src="PRODUCTS[slug].logo"
                            :alt="PRODUCTS[slug].name"
                            class="h-7 w-7 shrink-0 rounded-lg object-contain transition-transform duration-300 group-hover:scale-105"
                          />
                          <span class="truncate text-lg font-semibold text-[var(--foreground)]">
                            {{ PRODUCTS[slug].name }}
                          </span>
                        </div>
                        <span class="shrink-0 rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--pill-active-icon)]">
                          {{ PRODUCTS[slug].tag }}
                        </span>
                      </div>

                      <p class="mt-3 text-sm leading-relaxed text-[var(--muted-foreground)]">
                        {{ PRODUCTS[slug].summary }}
                      </p>

                      <div
                        v-if="PRODUCTS[slug].outcomes[0]"
                        class="mt-4 flex items-baseline gap-2.5 rounded-xl bg-[var(--canvas)] px-3.5 py-2.5"
                      >
                        <span class="shrink-0 whitespace-nowrap text-sm font-bold text-[var(--foreground)]">
                          {{ PRODUCTS[slug].outcomes[0].value }}
                        </span>
                        <span class="text-xs text-[var(--muted-foreground)]">
                          {{ PRODUCTS[slug].outcomes[0].label }}
                        </span>
                      </div>

                      <div class="mt-4 flex flex-wrap gap-1.5">
                        <span
                          v-for="badge in PRODUCTS[slug].badges.slice(0, 4)"
                          :key="badge"
                          class="whitespace-nowrap rounded-md bg-[var(--canvas)] px-2 py-0.5 text-[11px] text-[var(--muted-foreground)]"
                        >
                          {{ badge }}
                        </span>
                      </div>
                    </div>

                    <div class="mt-6 flex items-center justify-between border-t border-[var(--hairline)] pt-4 text-xs font-medium">
                      <span class="text-[var(--text-eyebrow)]">{{ PRODUCTS[slug].delivery }}</span>
                      <span class="inline-flex items-center gap-1 text-[var(--pill-active-icon)]">
                        了解详情
                        <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-1" />
                      </span>
                    </div>
                  </RouterLink>
                </GlareCard3D>
              </BlurReveal>
            </div>
          </div>
        </div>
      </div>
    </section>

    <!-- 3. Measurable Commercial Value Showcase -->
    <section class="border-b border-[var(--hairline)] bg-[var(--surface)] py-22">
      <div class="mx-auto max-w-[1200px] px-6">
        <BlurReveal>
          <div class="max-w-2xl">
            <h2 class="text-3xl font-bold tracking-tight text-[var(--foreground)] sm:text-4xl">
              核心功能与<span class="text-[var(--muted-foreground)]">交付方式</span>
            </h2>
            <p class="mt-3 text-sm text-[var(--muted-foreground)] sm:text-base">
              从单机客户端到容器集群，适配不同规模档案馆与加工单位的业务要求。
            </p>
          </div>
        </BlurReveal>

        <!-- Brand-Icon Pill Switcher -->
        <div class="mt-8 flex flex-wrap gap-2">
          <button
            v-for="slug in tabOrder"
            :key="slug"
            type="button"
            class="inline-flex cursor-pointer items-center gap-2 rounded-full py-2 pr-4 pl-2.5 text-sm font-medium transition-all duration-200"
            :class="
              activeSlug === slug
                ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)] shadow-xs'
                : 'bg-[var(--canvas)] text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
            "
            @click="activeSlug = slug"
          >
            <span
              class="flex h-5 w-5 shrink-0 items-center justify-center rounded-full"
              :class="activeSlug === slug ? 'bg-white/95 p-[1.5px]' : ''"
            >
              <img :src="PRODUCTS[slug].logo" :alt="PRODUCTS[slug].shortName" class="h-full w-full object-contain" />
            </span>
            <span>{{ PRODUCTS[slug].shortName }}</span>
          </button>
        </div>

        <GlowingBorderCard class="mt-9" border-radius="26px" :duration="10">
          <div class="bg-[var(--canvas)] p-7 md:p-10">
            <Transition name="page-fade" mode="out-in">
              <div :key="activeSlug" class="relative z-10 grid gap-8 lg:grid-cols-[1.15fr_1fr]">
                <div class="flex flex-col justify-between gap-6">
                  <div>
                    <div class="flex items-center gap-3">
                      <div class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-[var(--surface)] p-1.5 ring-1 ring-[var(--hairline)]">
                        <img :src="activeProduct.logo" :alt="activeProduct.name" class="h-full w-full object-contain" />
                      </div>
                      <div>
                        <div class="font-mono-code text-xs font-medium text-[var(--pill-active-icon)]">
                          {{ activeProduct.lineLabel }} · {{ activeProduct.tag }}
                        </div>
                        <h3 class="mt-0.5 text-2xl font-bold text-[var(--foreground)]">{{ activeProduct.name }}</h3>
                      </div>
                    </div>
                    <p class="mt-3 text-sm leading-relaxed text-[var(--muted-foreground)]">
                      {{ activeProduct.description }}
                    </p>

                    <ul class="mt-6 space-y-3">
                      <li
                        v-for="feat in activeProduct.features"
                        :key="feat.title"
                        class="flex items-start gap-2.5 text-sm text-[var(--muted-foreground)]"
                      >
                        <Check class="mt-0.5 h-4 w-4 shrink-0 text-[var(--pill-active-icon)]" />
                        <span><strong class="text-[var(--foreground)]">{{ feat.title }}：</strong>{{ feat.description }}</span>
                      </li>
                    </ul>
                  </div>

                  <div class="flex flex-wrap gap-3 pt-2">
                    <ShimmerButton :to="`/products/${activeProduct.slug}`" class="px-5 py-2.5">
                      产品详情
                      <ArrowRight class="h-4 w-4" />
                    </ShimmerButton>
                    <RouterLink
                      :to="`/docs/${activeProduct.docSlug}`"
                      class="console-surface inline-flex items-center gap-1.5 rounded-full px-5 py-2.5 text-sm font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
                    >
                      产品文档
                    </RouterLink>
                  </div>
                </div>

                <div class="flex flex-col justify-between gap-3.5">
                  <div class="grid gap-3.5">
                    <CardSpotlight
                      v-for="(item, idx) in activeProduct.outcomes"
                      :key="item.value"
                      class="console-surface rounded-2xl p-5"
                    >
                      <div class="flex items-center justify-between">
                        <span class="font-mono-code text-[11px] text-[var(--text-eyebrow)]">0{{ idx + 1 }}</span>
                        <span class="h-1.5 w-1.5 rounded-full bg-[var(--brand-bg)]" />
                      </div>
                      <div class="mt-2 text-2xl font-bold tracking-tight text-[var(--foreground)]">
                        {{ item.value }}
                      </div>
                      <div class="mt-1 text-xs leading-relaxed text-[var(--muted-foreground)]">
                        {{ item.label }}
                      </div>
                    </CardSpotlight>
                  </div>

                  <div
                    class="console-surface flex items-center justify-between rounded-2xl px-5 py-3.5 text-xs text-[var(--muted-foreground)]"
                  >
                    <span>{{ activeProduct.delivery }}</span>
                    <button
                      type="button"
                      class="inline-flex cursor-pointer items-center gap-1 font-medium text-[var(--pill-active-icon)] hover:underline"
                      @click="emit('open-contact')"
                    >
                      预约演示
                      <ArrowRight class="h-3.5 w-3.5" />
                    </button>
                  </div>
                </div>
              </div>
            </Transition>
          </div>
        </GlowingBorderCard>
      </div>
    </section>

    <!-- 4. FAQ Asymmetric Accordion -->
    <section id="faq" class="border-b border-[var(--hairline)] bg-[var(--canvas)] py-20 md:py-24">
      <div class="mx-auto max-w-[1200px] px-6">
        <div class="grid gap-10 lg:grid-cols-[320px_1fr]">
          <BlurReveal>
            <h2 class="text-3xl font-bold tracking-tight text-[var(--foreground)]">
              常见问题
            </h2>
            <p class="mt-3 text-sm text-[var(--muted-foreground)]">
              涵盖授权方式、部署环境与交付周期。
            </p>
          </BlurReveal>

          <div class="divide-y divide-[var(--hairline)] border-y border-[var(--hairline)]">
            <div
              v-for="(item, idx) in FAQ_ITEMS"
              :key="item.q"
              class="relative py-5 pl-4 transition-colors"
            >
              <span
                class="pointer-events-none absolute top-5 bottom-5 left-0 w-[2px] rounded-full bg-[var(--brand-bg)] transition-opacity duration-300"
                :class="openFaq === idx ? 'opacity-100' : 'opacity-0'"
              />
              <button
                type="button"
                class="flex w-full cursor-pointer items-center justify-between gap-4 text-left text-base font-medium text-[var(--foreground)]"
                @click="openFaq = openFaq === idx ? null : idx"
              >
                <span>{{ item.q }}</span>
                <Plus
                  class="h-4 w-4 shrink-0 text-[var(--muted-foreground)] transition-transform duration-300"
                  :class="{ 'rotate-45 text-[var(--pill-active-icon)]': openFaq === idx }"
                />
              </button>
              <div
                class="grid transition-all duration-300 ease-out"
                :class="openFaq === idx ? 'mt-3 grid-rows-[1fr] opacity-100' : 'grid-rows-[0fr] opacity-0'"
              >
                <p class="overflow-hidden text-sm leading-relaxed text-[var(--muted-foreground)]">
                  {{ item.a }}
                </p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
