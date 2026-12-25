<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { ArrowRight, ArrowUpRight, BookOpen, Check } from 'lucide-vue-next';
import { PRODUCTS, type ProductSlug } from '@/data/products';
import AuroraWarmBackground from '@/components/inspira/AuroraWarmBackground.vue';
import BlurReveal from '@/components/inspira/BlurReveal.vue';
import CardSpotlight from '@/components/inspira/CardSpotlight.vue';
import GlareCard3D from '@/components/inspira/GlareCard3D.vue';
import GlowingBorderCard from '@/components/inspira/GlowingBorderCard.vue';
import ShimmerButton from '@/components/inspira/ShimmerButton.vue';
import TextGenerateEffect from '@/components/inspira/TextGenerateEffect.vue';

const emit = defineEmits<{ (e: 'open-contact'): void }>();
const route = useRoute();
const router = useRouter();

const slug = computed(() => String(route.params.slug || 'polaris-iam') as ProductSlug);
const product = computed(() => PRODUCTS[slug.value] ?? PRODUCTS['polaris-iam']);

watch(
  product,
  (p) => {
    if (!PRODUCTS[slug.value]) {
      void router.replace('/products/polaris-iam');
      return;
    }
    document.title = `${p.name} · 武汉灵创引擎`;
  },
  { immediate: true }
);

const activeOcrIdx = ref(0);
const comparePct = ref(50);
const reviewRedacted = ref(true);

function handleCompareMove(event: MouseEvent | TouchEvent) {
  const el = event.currentTarget as HTMLElement | null;
  if (!el) return;
  const clientX = 'touches' in event ? event.touches[0]?.clientX ?? 0 : event.clientX;
  const rect = el.getBoundingClientRect();
  comparePct.value = Math.max(8, Math.min(92, ((clientX - rect.left) / rect.width) * 100));
}
</script>

<template>
  <div class="bg-[var(--canvas)] text-[var(--foreground)]">
    <!-- Product Hero -->
    <section class="relative overflow-hidden border-b border-[var(--hairline)] bg-[var(--canvas)] pt-28 pb-16 md:pt-32 md:pb-24">
      <AuroraWarmBackground />
      <div class="relative z-10 mx-auto max-w-[1200px] px-6">
        <div class="grid items-center gap-12 lg:grid-cols-[1.05fr_1fr]">
          <div>
            <div class="flex items-center gap-3">
              <div class="flex h-11 w-11 shrink-0 items-center justify-center rounded-xl bg-[var(--surface)] p-1.5 ring-1 ring-[var(--hairline)]">
                <img :src="product.logo" :alt="product.name" class="h-full w-full object-contain" />
              </div>
              <span
                class="inline-flex items-center gap-2 rounded-full bg-[var(--accent-soft)] px-3.5 py-1 text-xs font-medium text-[var(--pill-active-icon)]"
              >
                <span class="h-1.5 w-1.5 rounded-full bg-[var(--brand-bg)]" />
                {{ product.lineLabel }} · {{ product.tag }}
              </span>
            </div>

            <h1 class="mt-4 text-3xl font-bold leading-[1.14] tracking-tight text-[var(--foreground)] sm:text-5xl">
              <TextGenerateEffect :key="product.slug" :text="product.headlineLead" :delay="0.03" :stagger="0.035" />
              <br />
              <span class="text-[var(--muted-foreground)]">{{ product.headlineAccent }}</span>
            </h1>

            <p class="mt-5 text-base leading-relaxed text-[var(--muted-foreground)]">
              {{ product.description }}
            </p>

            <div class="mt-6 flex flex-wrap gap-2">
              <span
                v-for="b in product.badges"
                :key="b"
                class="console-surface rounded-md px-2.5 py-1 text-xs text-[var(--muted-foreground)]"
              >
                {{ b }}
              </span>
            </div>

            <div class="mt-8 flex flex-wrap gap-3">
              <ShimmerButton
                v-if="product.liveUrl"
                :href="product.liveUrl"
                target="_blank"
                class="py-2.5"
              >
                {{ product.liveLabel }}
                <ArrowUpRight class="h-4 w-4" />
              </ShimmerButton>
              <ShimmerButton
                v-else
                class="py-2.5"
                @click="emit('open-contact')"
              >
                预约演示
                <ArrowRight class="h-4 w-4" />
              </ShimmerButton>

              <RouterLink
                :to="`/docs/${product.docSlug}`"
                class="console-surface inline-flex items-center gap-1.5 rounded-full px-5 py-2.5 text-sm font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
              >
                <BookOpen class="h-4 w-4 text-[var(--pill-active-icon)]" />
                查看产品文档
              </RouterLink>
            </div>
          </div>

          <!-- Interactive Preview Stage -->
          <BlurReveal :delay="0.1">
            <GlowingBorderCard border-radius="24px" :duration="10">
              <div class="relative overflow-hidden p-6">
              <!-- Polaris IAM -->
              <template v-if="product.slug === 'polaris-iam'">
                <div class="mb-4 flex items-center justify-between font-mono-code text-xs text-[var(--text-eyebrow)]">
                  <span>统一身份认证门户</span>
                  <span class="text-[var(--pill-active-icon)]">● OIDC / SAML 2.0</span>
                </div>
                <div class="space-y-2.5 text-sm">
                  <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
                    <span class="font-medium text-[var(--foreground)]">单点登录（SSO）</span>
                    <span class="font-mono-code text-xs text-[var(--pill-active-icon)]">302 静默跳转</span>
                  </div>
                  <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
                    <span class="font-medium text-[var(--foreground)]">调岗与外包会话即时吊销</span>
                    <span class="font-mono-code text-xs text-[var(--muted-foreground)]">全应用同步回收</span>
                  </div>
                  <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
                    <span class="font-medium text-[var(--foreground)]">Passkey 无密与多因素认证</span>
                    <span class="font-mono-code text-xs text-[var(--muted-foreground)]">WebAuthn / MFA</span>
                  </div>
                  <div class="flex items-center justify-between rounded-xl bg-[var(--canvas)] px-4 py-3">
                    <span class="font-medium text-[var(--foreground)]">组织架构自动同步</span>
                    <span class="font-mono-code text-xs text-[var(--muted-foreground)]">SCIM 2.0</span>
                  </div>
                </div>
              </template>

              <!-- MindCore -->
              <template v-else-if="product.slug === 'mindcore'">
                <div class="mb-4 flex items-center justify-between font-mono-code text-xs text-[var(--text-eyebrow)]">
                  <span>智脑中台 · 多模态知识库</span>
                  <span class="text-[var(--pill-active-icon)]">● 多模态 · 可溯源</span>
                </div>
                <div class="grid grid-cols-3 gap-2.5 text-center text-xs">
                  <div class="rounded-xl bg-[var(--accent-soft)] p-3 font-medium text-[var(--pill-active-icon)]">多模态知识库</div>
                  <div class="rounded-xl bg-[var(--canvas)] p-3 font-medium text-[var(--foreground)]">智能体编排</div>
                  <div class="rounded-xl bg-[var(--canvas)] p-3 font-medium text-[var(--foreground)]">按全宗鉴权</div>
                </div>
                <div class="mt-4 rounded-xl bg-[var(--canvas)] p-4 text-xs leading-relaxed text-[var(--muted-foreground)]">
                  <div class="font-mono-code text-[11px] font-medium text-[var(--pill-active-icon)]">多模态溯源检索 · 直达档号</div>
                  <p class="mt-2">
                    已从全宗 001 文书卷宗与历史扫描影像中定位 4 处相关记录（001-001-0002-021 等），并自动汇总专题编研时间线。
                  </p>
                </div>
              </template>

              <!-- SmartCatalog -->
              <template v-else-if="product.slug === 'smart-catalog'">
                <div class="mb-3 font-mono-code text-xs text-[var(--text-eyebrow)]">
                  智能著录 · 字段自动映射预览
                </div>
                <div class="grid gap-3 sm:grid-cols-2">
                  <div class="rounded-xl bg-[var(--canvas)] p-3.5 text-xs leading-7 text-[var(--muted-foreground)]">
                    <div>
                      责任者：
                      <span
                        class="cursor-pointer rounded px-1.5 py-0.5 transition"
                        :class="activeOcrIdx === 0 ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)]' : 'bg-[var(--surface)] text-[var(--foreground)]'"
                        @mouseenter="activeOcrIdx = 0"
                      >湖北省档案馆办公室</span>
                    </div>
                    <div>
                      文号：
                      <span
                        class="cursor-pointer rounded px-1.5 py-0.5 transition"
                        :class="activeOcrIdx === 1 ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)]' : 'bg-[var(--surface)] text-[var(--foreground)]'"
                        @mouseenter="activeOcrIdx = 1"
                      >鄂档办发〔2026〕18号</span>
                    </div>
                    <div>
                      题名：
                      <span
                        class="cursor-pointer rounded px-1.5 py-0.5 transition"
                        :class="activeOcrIdx === 2 ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)]' : 'bg-[var(--surface)] text-[var(--foreground)]'"
                        @mouseenter="activeOcrIdx = 2"
                      >数字化档案加工规范</span>
                    </div>
                    <div>
                      日期：
                      <span
                        class="cursor-pointer rounded px-1.5 py-0.5 transition"
                        :class="activeOcrIdx === 3 ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)]' : 'bg-[var(--surface)] text-[var(--foreground)]'"
                        @mouseenter="activeOcrIdx = 3"
                      >2026-12-08</span>
                    </div>
                  </div>
                  <div class="space-y-2 text-xs">
                    <div
                      v-for="(pair, idx) in [
                        ['责任者', '湖北省档案馆办公室'],
                        ['发文字号', '鄂档办发〔2026〕18号'],
                        ['文件题名', '数字化档案加工规范'],
                        ['成文日期', '20261208'],
                      ]"
                      :key="pair[0]"
                      class="flex items-center justify-between rounded-lg border px-3 py-2 transition"
                      :class="
                        activeOcrIdx === idx
                          ? 'border-[var(--brand-bg)] bg-[var(--accent-soft)] font-semibold text-[var(--foreground)]'
                          : 'border-[var(--hairline)] bg-[var(--canvas)] text-[var(--muted-foreground)]'
                      "
                    >
                      <span>{{ pair[0] }}</span>
                      <span class="font-mono-code">{{ pair[1] }}</span>
                    </div>
                  </div>
                </div>
              </template>

              <!-- ArchiveRefine -->
              <template v-else-if="product.slug === 'archive-refine'">
                <div class="mb-3 font-mono-code text-xs text-[var(--text-eyebrow)]">
                  影像精修 · 拖动中线对比前后效果
                </div>
                <div
                  class="relative h-52 cursor-ew-resize select-none overflow-hidden rounded-xl border border-[var(--hairline)]"
                  @mousemove="handleCompareMove"
                  @touchmove="handleCompareMove"
                >
                  <span class="pointer-events-none absolute top-3 left-3 z-10 rounded-full bg-black/70 px-2.5 py-0.5 text-[11px] text-white">
                    原始扫描件
                  </span>
                  <span class="pointer-events-none absolute top-3 right-3 z-10 rounded-full bg-[var(--brand-bg)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--brand-fg)]">
                    智能修图精修
                  </span>
                  <div class="absolute inset-0 flex items-center justify-center bg-[#1c1a17]">
                    <div class="relative w-60 -rotate-[4deg] bg-[#cdb98f] px-5 py-4 text-[#4a3f30] shadow-[inset_0_0_28px_rgba(80,55,20,0.55)]">
                      <div class="absolute top-3 right-7 h-7 w-12 rounded-full bg-[#7a5a2a]/30 blur-[3px]" />
                      <div class="absolute bottom-6 left-5 h-5 w-16 rounded-full bg-[#6b4f24]/25 blur-[4px]" />
                      <div class="mb-2.5 text-center text-xs font-semibold tracking-widest">关于馆藏档案整理的报告</div>
                      <div class="mb-1.5 h-1.5 w-11/12 bg-[#5f4f3a]/60" />
                      <div class="mb-1.5 h-1.5 w-4/5 bg-[#5f4f3a]/60" />
                      <div class="mb-1.5 h-1.5 w-11/12 bg-[#5f4f3a]/60" />
                      <div class="h-1.5 w-2/3 bg-[#5f4f3a]/60" />
                      <div class="mt-3 ml-auto grid h-11 w-11 place-items-center rounded-full border-2 border-[#a8574a]/55 text-[8px] font-bold text-[#a8574a]/60">档案馆</div>
                    </div>
                  </div>
                  <div
                    class="absolute inset-0 flex items-center justify-center bg-[var(--canvas)]"
                    :style="{ clipPath: `inset(0 0 0 ${comparePct}%)` }"
                  >
                    <div class="w-60 border border-black/10 bg-white px-5 py-4 text-[#141416] shadow-md">
                      <div class="mb-2.5 text-center text-xs font-semibold tracking-widest">关于馆藏档案整理的报告</div>
                      <div class="mb-1.5 h-1.5 w-11/12 bg-[#27272a]" />
                      <div class="mb-1.5 h-1.5 w-4/5 bg-[#27272a]" />
                      <div class="mb-1.5 h-1.5 w-11/12 bg-[#27272a]" />
                      <div class="h-1.5 w-2/3 bg-[#27272a]" />
                      <div class="mt-3 ml-auto grid h-11 w-11 place-items-center rounded-full border-2 border-[#c81e1e] text-[8px] font-bold text-[#c81e1e]">档案馆</div>
                    </div>
                  </div>
                  <div
                    class="pointer-events-none absolute top-0 bottom-0 w-0.5 bg-[var(--brand-bg)]"
                    :style="{ left: `${comparePct}%` }"
                  >
                    <div class="absolute top-1/2 left-1/2 grid h-8 w-8 -translate-x-1/2 -translate-y-1/2 place-items-center rounded-full bg-[var(--brand-bg)] text-xs font-bold text-[var(--brand-fg)] shadow">
                      ⇄
                    </div>
                  </div>
                </div>
              </template>

              <!-- Archive Review System -->
              <template v-else>
                <div class="mb-3 flex items-center justify-between font-mono-code text-xs text-[var(--text-eyebrow)]">
                  <span>开放鉴定 · 敏感风险自动标引</span>
                  <button
                    type="button"
                    class="rounded-full bg-[var(--accent-soft)] px-2.5 py-0.5 text-[11px] font-medium text-[var(--pill-active-icon)] transition hover:opacity-85"
                    @click="reviewRedacted = !reviewRedacted"
                  >
                    {{ reviewRedacted ? '已开启一键脱敏' : '预览原文风险' }}
                  </button>
                </div>
                <div class="space-y-3">
                  <div class="rounded-xl bg-[var(--canvas)] p-4 text-xs leading-7 text-[var(--muted-foreground)]">
                    <div class="font-medium text-[var(--foreground)]">《1998 年单位改制安置方案（节选）》</div>
                    <p class="mt-1.5">
                      经研究决定，同意对原职工
                      <span
                        class="mx-0.5 rounded px-1.5 py-0.5 font-mono-code transition"
                        :class="reviewRedacted ? 'bg-[var(--foreground)] text-[var(--foreground)] select-none' : 'bg-amber-500/20 text-amber-600 dark:text-amber-400'"
                      >张某某</span>
                      （身份证号
                      <span
                        class="mx-0.5 rounded px-1.5 py-0.5 font-mono-code transition"
                        :class="reviewRedacted ? 'bg-[var(--foreground)] text-[var(--foreground)] select-none' : 'bg-red-500/20 text-red-600 dark:text-red-400'"
                      >4201061968****1234</span>
                      ）按政策予以安置，相关补偿标准参照内部纪要执行。
                    </p>
                  </div>
                  <div class="grid grid-cols-3 gap-2 text-center text-xs">
                    <div class="rounded-xl bg-[var(--canvas)] p-2.5">
                      <div class="text-[11px] text-[var(--text-eyebrow)]">命中规则</div>
                      <div class="mt-0.5 font-semibold text-[var(--foreground)]">个人隐私 ×2</div>
                    </div>
                    <div class="rounded-xl bg-[var(--canvas)] p-2.5">
                      <div class="text-[11px] text-[var(--text-eyebrow)]">研判建议</div>
                      <div class="mt-0.5 font-semibold text-[var(--pill-active-icon)]">脱敏后开放</div>
                    </div>
                    <div class="rounded-xl bg-[var(--canvas)] p-2.5">
                      <div class="text-[11px] text-[var(--text-eyebrow)]">审批状态</div>
                      <div class="mt-0.5 font-semibold text-[var(--foreground)]">复审通过</div>
                    </div>
                  </div>
                </div>
              </template>
              </div>
            </GlowingBorderCard>
          </BlurReveal>
        </div>

        <!-- Outcomes Strip -->
        <div class="mt-14 grid gap-4 md:grid-cols-3">
          <GlareCard3D
            v-for="(item, idx) in product.outcomes"
            :key="item.value"
            class="console-surface rounded-2xl px-6 py-5 hover:border-[var(--brand-bg)]/45"
          >
            <div class="flex items-center justify-between">
              <span class="font-mono-code text-[11px] text-[var(--text-eyebrow)]">0{{ idx + 1 }}</span>
              <span class="h-1.5 w-1.5 rounded-full bg-[var(--brand-bg)]" />
            </div>
            <div class="mt-2 text-2xl font-bold tracking-tight text-[var(--foreground)]">{{ item.value }}</div>
            <div class="mt-1 text-sm text-[var(--muted-foreground)]">{{ item.label }}</div>
          </GlareCard3D>
        </div>
      </div>
    </section>

    <!-- Core Features & Scenarios -->
    <section class="bg-[var(--surface)] py-20">
      <div class="mx-auto max-w-[1200px] px-6">
        <h2 class="text-2xl font-bold tracking-tight text-[var(--foreground)] sm:text-3xl">核心功能</h2>
        <div class="mt-8 grid gap-6 md:grid-cols-3">
          <BlurReveal v-for="(feat, fIdx) in product.features" :key="feat.title" :delay="fIdx * 0.06">
            <CardSpotlight class="console-surface h-full rounded-2xl bg-[var(--canvas)] p-6">
              <div class="mb-3 inline-flex h-8 w-8 items-center justify-center rounded-lg bg-[var(--accent-soft)] text-[var(--pill-active-icon)]">
                <Check class="h-4 w-4" />
              </div>
              <h3 class="text-base font-semibold text-[var(--foreground)]">{{ feat.title }}</h3>
              <p class="mt-2 text-sm leading-relaxed text-[var(--muted-foreground)]">{{ feat.description }}</p>
            </CardSpotlight>
          </BlurReveal>
        </div>

        <h2 class="mt-16 text-2xl font-bold tracking-tight text-[var(--foreground)] sm:text-3xl">适用场景</h2>
        <div class="mt-6 grid gap-6 md:grid-cols-2">
          <CardSpotlight
            v-for="sc in product.scenarios"
            :key="sc.title"
            class="console-surface rounded-2xl bg-[var(--canvas)] p-6"
          >
            <h3 class="text-base font-semibold text-[var(--foreground)]">{{ sc.title }}</h3>
            <p class="mt-2 text-sm leading-relaxed text-[var(--muted-foreground)]">{{ sc.description }}</p>
          </CardSpotlight>
        </div>
      </div>
    </section>
  </div>
</template>
