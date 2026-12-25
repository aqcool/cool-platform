<script setup lang="ts">
import { reactive, ref } from 'vue';
import { CheckCircle2, MapPin, ShieldCheck } from 'lucide-vue-next';
import BlurReveal from '@/components/inspira/BlurReveal.vue';
import CardSpotlight from '@/components/inspira/CardSpotlight.vue';
import FlickeringGrid from '@/components/inspira/FlickeringGrid.vue';
import GlowingBorderCard from '@/components/inspira/GlowingBorderCard.vue';
import TextGenerateEffect from '@/components/inspira/TextGenerateEffect.vue';
import { PRODUCTS, type ProductSlug } from '@/data/products';

const productSlugs: ProductSlug[] = [
  'archive-refine',
  'smart-catalog',
  'archive-review',
  'mindcore',
  'polaris-iam',
];

const form = reactive({
  name: '',
  company: '',
  contact: '',
  selectedProducts: ['archive-refine'] as ProductSlug[],
  message: '',
});

const submitted = ref(false);

function toggleProduct(slug: ProductSlug) {
  const idx = form.selectedProducts.indexOf(slug);
  if (idx >= 0) {
    form.selectedProducts.splice(idx, 1);
  } else {
    form.selectedProducts.push(slug);
  }
}

function handleSubmit() {
  if (!form.name.trim() || !form.contact.trim()) return;
  submitted.value = true;
}
</script>

<template>
  <div class="relative min-h-[85vh] overflow-hidden bg-[var(--canvas)] pt-28 pb-24 text-[var(--foreground)] md:pt-36">
    <FlickeringGrid :square-size="4" :grid-gap="10" :max-opacity="0.18" />
    <div class="relative z-10 mx-auto max-w-[1200px] px-6">
      <div class="grid gap-12 lg:grid-cols-[1fr_1.15fr]">
        <div>
          <h1 class="text-3xl font-bold leading-tight tracking-tight text-[var(--foreground)] sm:text-5xl">
            <TextGenerateEffect text="联系我们" :delay="0.04" :stagger="0.06" />
          </h1>
          <BlurReveal :delay="0.14">
            <p class="mt-4 text-base leading-relaxed text-[var(--muted-foreground)]">
              预约产品演示、获取试用版本或咨询部署方案，我们将在 1 个工作日内回复。
            </p>
          </BlurReveal>

          <BlurReveal :delay="0.08">
            <div class="mt-8 space-y-3.5">
              <CardSpotlight class="console-surface flex items-start gap-3.5 rounded-2xl p-4">
                <MapPin class="mt-0.5 h-5 w-5 shrink-0 text-[var(--pill-active-icon)]" />
                <div>
                  <div class="text-sm font-semibold text-[var(--foreground)]">公司信息</div>
                  <div class="mt-1 text-xs text-[var(--muted-foreground)]">武汉灵创引擎网络科技有限公司 · 中国武汉</div>
                </div>
              </CardSpotlight>

              <CardSpotlight class="console-surface flex items-start gap-3.5 rounded-2xl p-4">
                <ShieldCheck class="mt-0.5 h-5 w-5 shrink-0 text-[var(--pill-active-icon)]" />
                <div>
                  <div class="text-sm font-semibold text-[var(--foreground)]">交付与服务保障</div>
                  <div class="mt-1 text-xs text-[var(--muted-foreground)]">
                    提供安装部署、标准协议集成联调与本地化技术支持。
                  </div>
                </div>
              </CardSpotlight>
            </div>
          </BlurReveal>
        </div>

        <BlurReveal :delay="0.12">
          <GlowingBorderCard border-radius="26px" :duration="11">
            <div class="relative overflow-hidden p-7 md:p-9">
            <div v-if="submitted" class="relative z-10 py-14 text-center">
              <CheckCircle2 class="mx-auto h-12 w-12 text-[var(--pill-active-icon)]" />
              <h2 class="mt-4 text-xl font-bold text-[var(--foreground)]">已收到您的留言</h2>
              <p class="mx-auto mt-2 max-w-sm text-sm text-[var(--muted-foreground)]">
                已登记您的联系信息，{{ form.name }}。我们将尽快与您取得联系，安排产品演示或发送试用包。
              </p>
              <button
                type="button"
                class="console-surface mt-7 rounded-full px-5 py-2 text-xs font-medium text-[var(--foreground)] hover:bg-[var(--surface-hover)]"
                @click="submitted = false"
              >
                返回继续填写
              </button>
            </div>

            <form v-else class="relative z-10 space-y-5" @submit.prevent="handleSubmit">
              <div>
                <h2 class="text-xl font-bold text-[var(--foreground)]">预约演示与试用</h2>
                <p class="mt-1 text-xs text-[var(--muted-foreground)]">留下联系方式与意向产品，我们将尽快安排产品演示或发送试用版本。</p>
              </div>

              <div class="grid gap-4 sm:grid-cols-2">
                <div>
                  <label class="mb-1.5 block text-xs font-medium text-[var(--muted-foreground)]">您的称呼 *</label>
                  <input
                    v-model="form.name"
                    type="text"
                    required
                    placeholder="例如：张先生 / 李女士"
                    class="w-full rounded-xl border border-[var(--hairline)] bg-[var(--canvas)] px-3.5 py-2.5 text-sm text-[var(--foreground)] placeholder:text-[var(--text-eyebrow)] outline-none transition focus:border-[var(--brand-bg)]"
                  />
                </div>
                <div>
                  <label class="mb-1.5 block text-xs font-medium text-[var(--muted-foreground)]">单位 / 档案馆名称</label>
                  <input
                    v-model="form.company"
                    type="text"
                    placeholder="选填"
                    class="w-full rounded-xl border border-[var(--hairline)] bg-[var(--canvas)] px-3.5 py-2.5 text-sm text-[var(--foreground)] placeholder:text-[var(--text-eyebrow)] outline-none transition focus:border-[var(--brand-bg)]"
                  />
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium text-[var(--muted-foreground)]">联系方式（手机 / 微信 / 单位邮箱）*</label>
                <input
                  v-model="form.contact"
                  type="text"
                  required
                  placeholder="填写手机号、微信号或单位邮箱"
                  class="w-full rounded-xl border border-[var(--hairline)] bg-[var(--canvas)] px-3.5 py-2.5 text-sm text-[var(--foreground)] placeholder:text-[var(--text-eyebrow)] outline-none transition focus:border-[var(--brand-bg)]"
                />
              </div>

              <div>
                <label class="mb-2 block text-xs font-medium text-[var(--muted-foreground)]">意向产品（可多选）</label>
                <div class="flex flex-wrap gap-2">
                  <button
                    v-for="slug in productSlugs"
                    :key="slug"
                    type="button"
                    class="inline-flex cursor-pointer items-center gap-1.5 rounded-full py-1.5 pr-3 pl-2 text-xs font-medium transition"
                    :class="
                      form.selectedProducts.includes(slug)
                        ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)]'
                        : 'bg-[var(--canvas)] text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
                    "
                    @click="toggleProduct(slug)"
                  >
                    <span
                      class="flex h-4 w-4 shrink-0 items-center justify-center rounded-full"
                      :class="form.selectedProducts.includes(slug) ? 'bg-white/95 p-[1.5px]' : ''"
                    >
                      <img
                        :src="PRODUCTS[slug].logo"
                        :alt="PRODUCTS[slug].shortName"
                        class="h-full w-full object-contain"
                      />
                    </span>
                    <span>{{ PRODUCTS[slug].shortName }}</span>
                  </button>
                </div>
              </div>

              <div>
                <label class="mb-1.5 block text-xs font-medium text-[var(--muted-foreground)]">需求说明</label>
                <textarea
                  v-model="form.message"
                  rows="3"
                  placeholder="请简要说明您的业务场景、档案规模或部署需求"
                  class="w-full rounded-xl border border-[var(--hairline)] bg-[var(--canvas)] px-3.5 py-2.5 text-sm text-[var(--foreground)] placeholder:text-[var(--text-eyebrow)] outline-none transition focus:border-[var(--brand-bg)]"
                />
              </div>

              <button
                type="submit"
                class="w-full cursor-pointer rounded-full bg-[var(--brand-bg)] py-3 text-sm font-medium text-[var(--brand-fg)] transition hover:opacity-90"
              >
                提交需求
              </button>
            </form>
            </div>
          </GlowingBorderCard>
        </BlurReveal>
      </div>
    </div>
  </div>
</template>
