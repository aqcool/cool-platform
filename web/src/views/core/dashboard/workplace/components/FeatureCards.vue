<script setup lang="ts">
import { ArrowRight, Bot, GitBranch, Database } from 'lucide-vue-next'
import type { Component } from 'vue'
import { useRouter } from 'vue-router'

interface FeatureCard {
  title: string
  description: string
  cta: string
  icon: Component
  to: string
}

const router = useRouter()

const cards: FeatureCard[] = [
  {
    title: '业务数据库',
    description: '维护结构化数据表，供 Agent 和工作流在运行时读写。',
    cta: '进入数据库',
    icon: Database,
    to: '/mindcore/library?tab=database',
  },
  {
    title: '项目管理',
    description: '配置指令、模型和能力绑定，形成可运行的 AI 中台实体。',
    cta: '进入项目',
    icon: Bot,
    to: '/mindcore/develop',
  },
  {
    title: '工作流编排',
    description: '组合模型、插件、知识库和数据库，沉淀可追踪的业务流程。',
    cta: '进入工作流',
    icon: GitBranch,
    to: '/mindcore/library?tab=workflow',
  },
]

function go(path: string) {
  router.push(path)
}
</script>

<template>
  <div class="grid grid-cols-1 gap-4 md:grid-cols-3">
    <button
      v-for="card in cards"
      :key="card.title"
      type="button"
      class="group flex h-full flex-col rounded-lg border border-slate-200 bg-white p-5 text-left shadow-sm transition hover:border-slate-300 hover:bg-slate-50 hover:shadow-md"
      @click="go(card.to)"
    >
      <div
        class="mb-5 flex size-10 items-center justify-center rounded-lg bg-slate-100 text-slate-700 transition group-hover:bg-slate-950 group-hover:text-white"
      >
        <component :is="card.icon" class="h-5 w-5" />
      </div>
      <h3 class="text-base font-semibold text-slate-950">{{ card.title }}</h3>
      <p class="mt-2 flex-1 text-sm leading-6 text-slate-500">
        {{ card.description }}
      </p>
      <span
        class="mt-5 inline-flex items-center gap-1 text-sm font-medium text-slate-700 transition-colors group-hover:text-slate-950"
      >
        {{ card.cta }}
        <ArrowRight class="h-4 w-4 transition-transform group-hover:translate-x-0.5" />
      </span>
    </button>
  </div>
</template>
