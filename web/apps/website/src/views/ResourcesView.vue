<script setup lang="ts">
import { ref } from 'vue';
import { ArrowRight, BookOpen, Code2, Download } from 'lucide-vue-next';
import { DOC_ARTICLES, PRODUCTS, type ProductSlug } from '@/data/products';
import BlurReveal from '@/components/inspira/BlurReveal.vue';
import CardHoverGroup from '@/components/inspira/CardHoverGroup.vue';
import FlickeringGrid from '@/components/inspira/FlickeringGrid.vue';
import GlareCard3D from '@/components/inspira/GlareCard3D.vue';
import TextGenerateEffect from '@/components/inspira/TextGenerateEffect.vue';

const emit = defineEmits<{ (e: 'open-contact'): void }>();

type TabKey = 'all' | 'downloads' | 'product-docs' | 'dev-docs';
const activeTab = ref<TabKey>('all');

const packages = [
  {
    name: '智能修图',
    slug: 'archive-refine' as ProductSlug,
    version: 'v2.1',
    platform: 'Windows 10 / 11 (x64)',
    format: 'Windows 安装程序 / 绿色版',
    size: '支持单机与局域网部署',
    note: '内置批量纠偏、去黑边、去底灰与双图对照质检工作台。',
  },
  {
    name: '智能著录',
    slug: 'smart-catalog' as ProductSlug,
    version: 'v2.2',
    platform: 'Windows 10 / 11 (x64)',
    format: 'Windows 安装程序 + 识别模型包',
    size: '支持单机与局域网部署',
    note: '面向档案馆与加工单位，提供单机版与局域网批量授权版。',
  },
  {
    name: '档案开放审核系统',
    slug: 'archive-review' as ProductSlug,
    version: 'v2.0',
    platform: 'Windows / 信创 Linux (x86_64 / ARM64)',
    format: '安装包 + 敏感词库与审批模板',
    size: '含安装脚本与部署手册',
    note: '面向各级档案馆，支持涉密隐私自动筛查、三级审批与规范出表。',
  },
  {
    name: '智脑中台',
    slug: 'mindcore' as ProductSlug,
    version: 'v2.0',
    platform: 'Linux (x86_64 / ARM64) · Docker / K8s',
    format: 'Docker 镜像包 + 模型配置模板',
    size: '含知识库与 OIDC 联调指南',
    note: '面向档案行业的智能体编排与多模态知识库系统，支持接入本地大模型。',
  },
  {
    name: '统一身份认证',
    slug: 'polaris-iam' as ProductSlug,
    version: 'v2.0',
    platform: 'Linux (x86_64 / ARM64) · Docker / K8s',
    format: 'Docker 镜像包 + Compose 编排',
    size: '含初始化脚本与运维手册',
    note: '支持信创环境与标准 Docker / K8s 容器化部署。',
  },
];

const productManuals: Array<{ slug: ProductSlug; title: string; desc: string; docSlug: string }> = [
  {
    slug: 'archive-refine',
    title: '智能修图 · 影像精修与批处理指南',
    desc: '说明纠偏、去黑边、去底灰参数配置以及服务端批量跑批与客户端质检流程。',
    docSlug: 'archive-refine-pipeline',
  },
  {
    slug: 'smart-catalog',
    title: '智能著录 · 档案著录操作与部署手册',
    desc: '包含运行环境目录、批量导入、字段规则配置、人工复核与标准目录导出说明。',
    docSlug: 'smart-catalog-deploy',
  },
  {
    slug: 'archive-review',
    title: '档案开放审核系统 · 审核与脱敏手册',
    desc: '包含批次导入、敏感词库配置、三级审批流转与 DA/T 107 报告导出说明。',
    docSlug: 'archive-review-guide',
  },
  {
    slug: 'mindcore',
    title: '智脑中台 · 智能体编排与多模态知识库指南',
    desc: '介绍多模态馆藏入库、按全宗权限隔离、档案智能体编排与单点登录对接步骤。',
    docSlug: 'mindcore-api',
  },
  {
    slug: 'polaris-iam',
    title: '统一身份认证 · 产品使用手册',
    desc: '涵盖多租户初始化、应用接入、组织同步、无密登录策略与审计日志导出说明。',
    docSlug: 'polaris-oidc',
  },
];
</script>

<template>
  <div class="bg-[var(--canvas)] text-[var(--foreground)]">
    <section class="relative overflow-hidden border-b border-[var(--hairline)] bg-[var(--canvas)] pt-28 pb-16 md:pt-36 md:pb-20">
      <FlickeringGrid :square-size="4" :grid-gap="9" :max-opacity="0.2" />
      <div class="relative z-10 mx-auto max-w-[1040px] px-6 text-center">
        <h1 class="text-3xl font-bold leading-[1.12] tracking-tight text-[var(--foreground)] sm:text-5xl">
          <TextGenerateEffect text="资源中心" :delay="0.04" :stagger="0.05" />
        </h1>
        <BlurReveal :delay="0.16">
          <p class="mx-auto mt-4 max-w-[600px] text-sm leading-relaxed text-[var(--muted-foreground)] sm:text-base">
            全线产品安装包、使用手册与开发接入文档。
          </p>
        </BlurReveal>

        <BlurReveal :delay="0.18">
          <div class="mt-8 flex flex-wrap justify-center gap-1.5">
            <button
              v-for="tab in [
                { key: 'all', label: '全部资源' },
                { key: 'downloads', label: '产品安装包' },
                { key: 'product-docs', label: '产品文档' },
                { key: 'dev-docs', label: '开发者文档' },
              ]"
              :key="tab.key"
              type="button"
              class="rounded-full px-4 py-2 text-sm font-medium transition"
              :class="
                activeTab === tab.key
                  ? 'bg-[var(--brand-bg)] text-[var(--brand-fg)] shadow-xs'
                  : 'console-surface text-[var(--muted-foreground)] hover:bg-[var(--surface-hover)] hover:text-[var(--foreground)]'
              "
              @click="activeTab = tab.key as TabKey"
            >
              {{ tab.label }}
            </button>
          </div>
        </BlurReveal>
      </div>
    </section>

    <div class="mx-auto max-w-[1200px] space-y-20 px-6 py-18">
      <!-- 1. Product Installers -->
      <section v-if="activeTab === 'all' || activeTab === 'downloads'" id="downloads" class="scroll-mt-24">
        <div class="mb-8">
          <h2 class="flex items-center gap-2.5 text-2xl font-bold text-[var(--foreground)] sm:text-3xl">
            <Download class="h-5 w-5 text-[var(--pill-active-icon)]" />
            产品安装包与镜像
          </h2>
          <p class="mt-2 text-sm text-[var(--muted-foreground)]">
            加工与审核软件提供 Windows 安装包；数字底座提供标准 Docker / K8s 容器镜像。
          </p>
        </div>

        <div class="space-y-5">
          <div class="grid gap-5 md:grid-cols-3">
            <GlareCard3D
              v-for="pkg in packages.slice(0, 3)"
              :key="pkg.name"
              class="console-surface flex h-full flex-col justify-between rounded-2xl p-6 hover:border-[var(--brand-bg)]/45"
            >
              <div>
                <div class="flex items-center justify-between gap-2">
                  <div class="inline-flex h-10 w-10 items-center justify-center overflow-hidden rounded-xl bg-[var(--canvas)] p-1.5 ring-1 ring-[var(--hairline)]">
                    <img :src="PRODUCTS[pkg.slug].logo" :alt="pkg.name" class="h-full w-full object-contain" />
                  </div>
                  <span class="rounded-full bg-[var(--canvas)] px-2.5 py-0.5 font-mono-code text-[11px] text-[var(--muted-foreground)]">
                    {{ pkg.version }}
                  </span>
                </div>

                <h3 class="mt-4 text-lg font-semibold text-[var(--foreground)]">{{ pkg.name }}</h3>
                <p class="mt-2 text-xs leading-relaxed text-[var(--muted-foreground)]">{{ pkg.note }}</p>

                <div class="mt-4 space-y-1.5 rounded-xl bg-[var(--canvas)] p-3 text-xs text-[var(--muted-foreground)]">
                  <div><span class="text-[var(--text-eyebrow)]">适用平台：</span>{{ pkg.platform }}</div>
                  <div><span class="text-[var(--text-eyebrow)]">交付形态：</span>{{ pkg.format }}</div>
                  <div><span class="text-[var(--text-eyebrow)]">部署说明：</span>{{ pkg.size }}</div>
                </div>
              </div>

              <div class="mt-5 flex items-center justify-between gap-2 border-t border-[var(--hairline)] pt-4">
                <RouterLink
                  :to="`/products/${pkg.slug}`"
                  class="text-xs font-medium text-[var(--muted-foreground)] transition hover:text-[var(--foreground)]"
                >
                  查看产品介绍
                </RouterLink>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-full bg-[var(--brand-bg)] px-3.5 py-1.5 text-xs font-medium text-[var(--brand-fg)] transition hover:opacity-90"
                  @click="emit('open-contact')"
                >
                  <Download class="h-3.5 w-3.5" />
                  获取安装包
                </button>
              </div>
            </GlareCard3D>
          </div>

          <div class="grid gap-5 md:grid-cols-2">
            <GlareCard3D
              v-for="pkg in packages.slice(3)"
              :key="pkg.name"
              class="console-surface flex h-full flex-col justify-between rounded-2xl p-6 hover:border-[var(--brand-bg)]/45"
            >
              <div>
                <div class="flex items-center justify-between gap-2">
                  <div class="inline-flex h-10 w-10 items-center justify-center overflow-hidden rounded-xl bg-[var(--canvas)] p-1.5 ring-1 ring-[var(--hairline)]">
                    <img :src="PRODUCTS[pkg.slug].logo" :alt="pkg.name" class="h-full w-full object-contain" />
                  </div>
                  <span class="rounded-full bg-[var(--canvas)] px-2.5 py-0.5 font-mono-code text-[11px] text-[var(--muted-foreground)]">
                    {{ pkg.version }}
                  </span>
                </div>

                <h3 class="mt-4 text-lg font-semibold text-[var(--foreground)]">{{ pkg.name }}</h3>
                <p class="mt-2 text-xs leading-relaxed text-[var(--muted-foreground)]">{{ pkg.note }}</p>

                <div class="mt-4 space-y-1.5 rounded-xl bg-[var(--canvas)] p-3 text-xs text-[var(--muted-foreground)]">
                  <div><span class="text-[var(--text-eyebrow)]">适用平台：</span>{{ pkg.platform }}</div>
                  <div><span class="text-[var(--text-eyebrow)]">交付形态：</span>{{ pkg.format }}</div>
                  <div><span class="text-[var(--text-eyebrow)]">部署说明：</span>{{ pkg.size }}</div>
                </div>
              </div>

              <div class="mt-5 flex items-center justify-between gap-2 border-t border-[var(--hairline)] pt-4">
                <RouterLink
                  :to="`/products/${pkg.slug}`"
                  class="text-xs font-medium text-[var(--muted-foreground)] transition hover:text-[var(--foreground)]"
                >
                  查看产品介绍
                </RouterLink>
                <button
                  type="button"
                  class="inline-flex items-center gap-1.5 rounded-full bg-[var(--brand-bg)] px-3.5 py-1.5 text-xs font-medium text-[var(--brand-fg)] transition hover:opacity-90"
                  @click="emit('open-contact')"
                >
                  <Download class="h-3.5 w-3.5" />
                  获取安装包
                </button>
              </div>
            </GlareCard3D>
          </div>
        </div>
      </section>

      <!-- 2. Product Manuals -->
      <section v-if="activeTab === 'all' || activeTab === 'product-docs'" id="product-docs" class="scroll-mt-24">
        <div class="mb-8">
          <h2 class="flex items-center gap-2.5 text-2xl font-bold text-[var(--foreground)] sm:text-3xl">
            <BookOpen class="h-5 w-5 text-[var(--pill-active-icon)]" />
            产品文档与使用手册
          </h2>
          <p class="mt-2 text-sm text-[var(--muted-foreground)]">
            面向业务操作人员与系统管理员的功能说明、部署步骤与日常运维文档。
          </p>
        </div>

        <CardHoverGroup>
          <div class="space-y-4">
            <div class="grid gap-4 md:grid-cols-3">
              <RouterLink
                v-for="doc in productManuals.slice(0, 3)"
                :key="doc.slug"
                data-hover-card
                :to="`/docs/${doc.docSlug}`"
                class="console-surface group flex items-start justify-between gap-4 rounded-2xl p-5 transition hover:border-[var(--brand-bg)]/40"
              >
                <div>
                  <div class="text-xs font-medium text-[var(--text-eyebrow)]">{{ PRODUCTS[doc.slug].lineLabel }}</div>
                  <h3 class="mt-1 text-base font-semibold text-[var(--foreground)]">{{ doc.title }}</h3>
                  <p class="mt-2 text-xs leading-relaxed text-[var(--muted-foreground)]">{{ doc.desc }}</p>
                </div>
                <ArrowRight class="mt-1 h-4 w-4 shrink-0 text-[var(--text-eyebrow)] transition group-hover:translate-x-1 group-hover:text-[var(--pill-active-icon)]" />
              </RouterLink>
            </div>

            <div class="grid gap-4 md:grid-cols-2">
              <RouterLink
                v-for="doc in productManuals.slice(3)"
                :key="doc.slug"
                data-hover-card
                :to="`/docs/${doc.docSlug}`"
                class="console-surface group flex items-start justify-between gap-4 rounded-2xl p-5 transition hover:border-[var(--brand-bg)]/40"
              >
                <div>
                  <div class="text-xs font-medium text-[var(--text-eyebrow)]">{{ PRODUCTS[doc.slug].lineLabel }}</div>
                  <h3 class="mt-1 text-base font-semibold text-[var(--foreground)]">{{ doc.title }}</h3>
                  <p class="mt-2 text-xs leading-relaxed text-[var(--muted-foreground)]">{{ doc.desc }}</p>
                </div>
                <ArrowRight class="mt-1 h-4 w-4 shrink-0 text-[var(--text-eyebrow)] transition group-hover:translate-x-1 group-hover:text-[var(--pill-active-icon)]" />
              </RouterLink>
            </div>
          </div>
        </CardHoverGroup>
      </section>

      <!-- 3. Developer Docs -->
      <section v-if="activeTab === 'all' || activeTab === 'dev-docs'" id="dev-docs" class="scroll-mt-24">
        <div class="mb-8 flex flex-wrap items-end justify-between gap-4">
          <div>
            <h2 class="flex items-center gap-2.5 text-2xl font-bold text-[var(--foreground)] sm:text-3xl">
              <Code2 class="h-5 w-5 text-[var(--pill-active-icon)]" />
              开发者文档与集成参考
            </h2>
            <p class="mt-2 text-sm text-[var(--muted-foreground)]">
              涵盖 OIDC / SAML / SCIM 协议对接、API 接口说明、Docker 容器部署与命令行参考。
            </p>
          </div>
          <RouterLink
            to="/docs"
            class="console-surface inline-flex items-center gap-1.5 rounded-full px-4 py-2 text-xs font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
          >
            进入完整文档中心
            <ArrowRight class="h-3.5 w-3.5 text-[var(--pill-active-icon)]" />
          </RouterLink>
        </div>

        <CardHoverGroup>
          <div class="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
            <RouterLink
              v-for="art in DOC_ARTICLES"
              :key="art.slug"
              data-hover-card
              :to="`/docs/${art.slug}`"
              class="console-surface group flex flex-col justify-between rounded-2xl p-5 transition hover:border-[var(--brand-bg)]/40"
            >
              <div>
                <div class="font-mono-code text-[11px] text-[var(--pill-active-icon)]">{{ art.group }}</div>
                <h3 class="mt-2 text-base font-semibold text-[var(--foreground)]">{{ art.title }}</h3>
                <p class="mt-2 line-clamp-2 text-xs leading-relaxed text-[var(--muted-foreground)]">{{ art.lead }}</p>
              </div>
              <div class="mt-4 inline-flex items-center gap-1 text-xs font-medium text-[var(--pill-active-icon)]">
                阅读文档
                <ArrowRight class="h-3.5 w-3.5 transition-transform group-hover:translate-x-1" />
              </div>
            </RouterLink>
          </div>
        </CardHoverGroup>
      </section>
    </div>
  </div>
</template>
