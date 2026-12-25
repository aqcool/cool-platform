<script setup lang="ts">
import { ArrowRight, Check } from 'lucide-vue-next';
import BlurReveal from '@/components/inspira/BlurReveal.vue';
import CardSpotlight from '@/components/inspira/CardSpotlight.vue';
import FlickeringGrid from '@/components/inspira/FlickeringGrid.vue';
import GlowingBorderCard from '@/components/inspira/GlowingBorderCard.vue';
import ShimmerButton from '@/components/inspira/ShimmerButton.vue';
import TextGenerateEffect from '@/components/inspira/TextGenerateEffect.vue';

const emit = defineEmits<{ (e: 'open-contact'): void }>();

const solutions = [
  {
    code: '01',
    industry: '档案馆与机关单位',
    title: '馆内统一身份认证与多模态档案知识库',
    summary:
      '打通单点登录、多模态馆藏知识库与档案智能体编排，统一管理馆内账号权限与馆藏知识检索。',
    pains: [
      '馆内档案管理、编研、利用等系统账号分散，人员调岗或外包项目结束后权限回收慢',
      '馆藏文书、扫描件、照片与音视频分散存储，跨全宗查档和专题编研耗时高',
      '涉密与未开放馆藏严禁上传公网，缺少按全宗与密级隔离的私有知识库与智能体平台',
    ],
    outcomes: [
      { value: '1 次登录', label: '接入馆内自建系统与档案业务平台' },
      { value: '多模态检索', label: '文书、影像、图纸与音视频统一溯源检索' },
      { value: '按全宗隔离', label: '按全宗、部门与密级控制馆藏访问权限' },
    ],
    products: [
      { name: '统一身份认证', to: '/products/polaris-iam' },
      { name: '智脑中台', to: '/products/mindcore' },
    ],
  },
  {
    code: '02',
    industry: '档案馆与数字化加工单位',
    title: '档案影像批量精修与自动著录',
    summary:
      '针对纸质档案扫描后的修图与录入瓶颈，提供服务端批量处理与客户端协同复核软件，减少人工逐页修图和录入工作量。',
    pains: [
      '历史纸质档案泛黄、倾斜、黑边多，人工逐页修图耗时长',
      '纯人工录入题名、文号、责任者与日期速度慢且容易错漏',
      '涉密与政务档案严禁联网，公有云 OCR 方案无法使用',
    ],
    outcomes: [
      { value: '批处理修图', label: 'GPU 后台自动纠偏、裁边、去黑边与去底灰' },
      { value: '字段自动回填', label: '本地模型抽取题名、文号、责任者与日期' },
      { value: '双屏质检', label: '服务端批量跑批，客户端原图对照复核' },
    ],
    products: [
      { name: '智能修图', to: '/products/archive-refine' },
      { name: '智能著录', to: '/products/smart-catalog' },
    ],
  },
  {
    code: '03',
    industry: '各级档案馆与政府机关',
    title: '到期馆藏开放审核与规范出表',
    summary:
      '依据 DA/T 107—2026 规范，结合 19 类控制规则、敏感词库与本地语义模型定位涉密及隐私风险，配合三级人工审核与报告导出。',
    pains: [
      '到期拟开放馆藏数量大，人工逐页翻阅初筛耗时且人手不足',
      '不同审核员对涉密标识、个人隐私及敏感表述的判定尺度不一',
      '初审、复审、终审意见及开放审核报告依赖手工整理，核对成本高',
    ],
    outcomes: [
      { value: '19 类规则', label: '依据 DA/T 107—2026 定位涉密与个人隐私风险' },
      { value: '三级审批', label: '支持初审、复审、终审与离线复核包回填' },
      { value: '规范出表', label: '一键导出开放审核报告、审批表与明细表' },
    ],
    products: [{ name: '档案开放审核系统', to: '/products/archive-review' }],
  },
];

// 加工线优先：修图著录 → 开放审核 → 档案数字底座
const orderedSolutions = [solutions[1], solutions[2], solutions[0]];
</script>

<template>
  <div class="bg-[var(--canvas)] text-[var(--foreground)]">
    <section class="relative overflow-hidden border-b border-[var(--hairline)] bg-[var(--canvas)] pt-28 pb-16 md:pt-36 md:pb-22">
      <FlickeringGrid :square-size="4" :grid-gap="9" :max-opacity="0.2" />
      <div class="relative z-10 mx-auto max-w-[1040px] px-6 text-center">
        <h1 class="text-3xl font-bold leading-[1.12] tracking-tight text-[var(--foreground)] sm:text-5xl md:text-6xl">
          <TextGenerateEffect text="档案行业解决方案" :delay="0.04" :stagger="0.045" />
        </h1>
        <BlurReveal :delay="0.16">
          <p class="mx-auto mt-5 max-w-[640px] text-base leading-relaxed text-[var(--muted-foreground)]">
            围绕数字化加工、到期开放审核与馆藏知识利用三大核心场景，提供成熟的软件组合与部署方案。
          </p>
        </BlurReveal>
      </div>
    </section>

    <section class="bg-[var(--canvas)] pt-16 pb-10">
      <div class="mx-auto max-w-[1200px] space-y-8 px-6">
        <BlurReveal v-for="(sol, idx) in orderedSolutions" :key="sol.code">
          <GlowingBorderCard border-radius="26px" :duration="10 + idx * 2">
            <div class="relative z-10 grid gap-8 p-7 md:p-10 lg:grid-cols-[1.2fr_1fr]">
              <div>
                <div class="flex items-center gap-3 font-mono-code text-xs">
                  <span class="font-semibold text-[var(--pill-active-icon)]">0{{ idx + 1 }}</span>
                  <span class="text-[var(--text-eyebrow)]">·</span>
                  <span class="text-[var(--muted-foreground)]">{{ sol.industry }}</span>
                </div>
                <h2 class="mt-3 text-2xl font-bold text-[var(--foreground)] sm:text-3xl">{{ sol.title }}</h2>
                <p class="mt-3 text-sm leading-relaxed text-[var(--muted-foreground)] sm:text-base">
                  {{ sol.summary }}
                </p>

                <div class="mt-6">
                  <div class="mb-2.5 text-xs font-semibold text-[var(--text-eyebrow)]">
                    针对问题
                  </div>
                  <ul class="space-y-2.5">
                    <li v-for="pain in sol.pains" :key="pain" class="flex items-start gap-2.5 text-sm text-[var(--muted-foreground)]">
                      <Check class="mt-0.5 h-4 w-4 shrink-0 text-[var(--pill-active-icon)]" />
                      <span>{{ pain }}</span>
                    </li>
                  </ul>
                </div>

                <div class="mt-7 flex flex-wrap items-center gap-2.5">
                  <RouterLink
                    v-for="prod in sol.products"
                    :key="prod.to"
                    :to="prod.to"
                    class="inline-flex items-center gap-1.5 rounded-full bg-[var(--accent-soft)] px-4 py-2 text-xs font-medium text-[var(--pill-active-icon)] transition hover:opacity-85"
                  >
                    {{ prod.name }}
                    <ArrowRight class="h-3.5 w-3.5" />
                  </RouterLink>
                </div>
              </div>

              <div class="flex flex-col justify-between gap-3.5">
                <div class="grid gap-3.5">
                  <CardSpotlight
                    v-for="(item, oIdx) in sol.outcomes"
                    :key="item.value"
                    class="rounded-2xl border border-[var(--hairline)] bg-[var(--canvas)] p-5"
                  >
                    <div class="flex items-center justify-between">
                      <span class="font-mono-code text-[11px] text-[var(--text-eyebrow)]">0{{ oIdx + 1 }}</span>
                      <span class="h-1.5 w-1.5 rounded-full bg-[var(--brand-bg)]" />
                    </div>
                    <div class="mt-2 text-2xl font-bold text-[var(--foreground)]">{{ item.value }}</div>
                    <div class="mt-1 text-xs text-[var(--muted-foreground)]">{{ item.label }}</div>
                  </CardSpotlight>
                </div>

                <button
                  type="button"
                  class="flex cursor-pointer items-center justify-between rounded-2xl bg-[var(--canvas)] px-5 py-3.5 text-xs font-medium text-[var(--foreground)] transition hover:bg-[var(--surface-hover)]"
                  @click="emit('open-contact')"
                >
                  <span>获取该方案的详细配置与报价</span>
                  <ArrowRight class="h-4 w-4 text-[var(--pill-active-icon)]" />
                </button>
              </div>
            </div>
          </GlowingBorderCard>
        </BlurReveal>
      </div>
    </section>

    <section class="bg-[var(--canvas)] pb-20">
      <div class="mx-auto max-w-[1200px] px-6 text-center">
        <div class="console-surface rounded-[26px] px-8 py-14">
          <h2 class="text-2xl font-bold text-[var(--foreground)] sm:text-3xl">需要结合馆内现有系统做对接评估？</h2>
          <p class="mx-auto mt-3 max-w-lg text-sm text-[var(--muted-foreground)]">
            告知您的网络环境、档案体量或对接协议，我们将提供对应部署清单与演示安排。
          </p>
          <div class="mt-7 flex justify-center gap-3">
            <ShimmerButton @click="emit('open-contact')">
              预约演示
              <ArrowRight class="h-4 w-4" />
            </ShimmerButton>
          </div>
        </div>
      </div>
    </section>
  </div>
</template>
