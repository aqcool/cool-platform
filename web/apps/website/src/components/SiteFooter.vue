<script setup lang="ts">
import companyLogo from '@/assets/brands/company.svg';
</script>

<template>
  <footer class="border-t border-[var(--hairline)] bg-[var(--surface)] text-[var(--muted-foreground)]">
    <div class="mx-auto max-w-[1200px] px-6 pt-16 pb-10">
      <div class="grid gap-10 md:grid-cols-[1.6fr_1fr_1fr_1fr]">
        <div class="space-y-3">
          <div class="flex items-center gap-2.5 text-base font-semibold text-[var(--foreground)]">
            <img :src="companyLogo" alt="武汉灵创引擎" class="h-7 w-7 object-contain" />
            <span>武汉灵创引擎网络科技有限公司</span>
          </div>
          <p class="max-w-xs text-sm leading-relaxed text-[var(--muted-foreground)]">
            专注档案数字化加工、开放审核软件及多模态知识库与智能体平台研发。
          </p>
        </div>

        <div>
          <h4 class="mb-3.5 text-xs font-semibold uppercase tracking-wider text-[var(--foreground)]">档案数字化加工</h4>
          <ul class="space-y-2.5 text-sm">
            <li><RouterLink to="/products/archive-refine" class="transition hover:text-[var(--foreground)]">智能修图</RouterLink></li>
            <li><RouterLink to="/products/smart-catalog" class="transition hover:text-[var(--foreground)]">智能著录</RouterLink></li>
            <li><RouterLink to="/products/archive-review" class="transition hover:text-[var(--foreground)]">档案开放审核系统</RouterLink></li>
          </ul>
        </div>

        <div>
          <h4 class="mb-3.5 text-xs font-semibold uppercase tracking-wider text-[var(--foreground)]">档案数字底座</h4>
          <ul class="space-y-2.5 text-sm">
            <li><RouterLink to="/products/mindcore" class="transition hover:text-[var(--foreground)]">智脑中台</RouterLink></li>
            <li><RouterLink to="/products/polaris-iam" class="transition hover:text-[var(--foreground)]">统一身份认证</RouterLink></li>
          </ul>
        </div>

        <div>
          <h4 class="mb-3.5 text-xs font-semibold uppercase tracking-wider text-[var(--foreground)]">资源与服务</h4>
          <ul class="space-y-2.5 text-sm">
            <li><RouterLink to="/solutions" class="transition hover:text-[var(--foreground)]">解决方案</RouterLink></li>
            <li><RouterLink to="/resources" class="transition hover:text-[var(--foreground)]">资源中心与安装包</RouterLink></li>
            <li><RouterLink to="/docs" class="transition hover:text-[var(--foreground)]">开发者文档</RouterLink></li>
            <li><RouterLink to="/contact" class="transition hover:text-[var(--foreground)]">联系我们</RouterLink></li>
          </ul>
        </div>
      </div>

      <div class="my-12 overflow-hidden text-center">
        <div class="dot-wordmark text-[clamp(44px,9vw,116px)] leading-none">LINGCHUANG</div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-3 border-t border-[var(--hairline)] pt-6 text-xs text-[var(--text-eyebrow)]">
        <span>© 2026 武汉灵创引擎网络科技有限公司 版权所有</span>
        <span class="font-mono-code">anqiang.cool · 简体中文</span>
      </div>
    </div>
  </footer>
</template>
