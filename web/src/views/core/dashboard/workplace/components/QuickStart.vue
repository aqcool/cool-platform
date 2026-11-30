<template>
  <div>
    <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100 mb-4 tracking-tight flex items-center gap-2">
      <Sparkles class="h-4 w-4 text-primary" />
      快速开始
    </h2>
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
      <!-- 创建智能体 -->
      <button
        type="button"
        class="group cursor-pointer rounded-xl border border-gray-200/80 dark:border-gray-700/80 p-5 transition-all duration-300 hover:border-primary hover:shadow-lg hover:shadow-primary/10 dark:hover:shadow-primary/20 bg-white dark:bg-gray-800 text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 hover:-translate-y-1"
        aria-label="创建新的智能体"
        @click="handleCreate('agent')"
      >
        <div class="aspect-4/3 rounded-lg bg-linear-to-br from-primary/10 to-blue-50/80 dark:from-primary/20 dark:to-blue-900/30 mb-4 flex items-center justify-center overflow-hidden relative group-hover:scale-[1.03] transition-transform duration-300">
          <div class="absolute inset-0 flex flex-col items-center justify-center gap-2 p-3">
            <div class="flex items-start gap-1.5 w-full max-w-36">
              <div class="bg-white dark:bg-gray-700 rounded px-2 py-1.5 shadow-sm text-[10px] text-gray-400 dark:text-gray-300">你好，介绍一下自己</div>
              <div class="w-6 h-6 rounded-full bg-primary/20 dark:bg-primary/30 flex items-center justify-center">
                <Bot class="h-3 w-3 text-primary" aria-hidden="true" />
              </div>
            </div>
            <div class="bg-white dark:bg-gray-700 rounded px-2.5 py-2 shadow-sm w-full max-w-28">
              <div class="h-1.5 bg-gray-100 dark:bg-gray-600 rounded w-full mb-1.5"></div>
              <div class="h-1.5 bg-gray-100 dark:bg-gray-600 rounded w-3/4"></div>
            </div>
          </div>
        </div>
        <div class="text-center">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100 mb-1 group-hover:text-primary transition-colors duration-200">创建智能体</h3>
          <p class="text-xs text-gray-500 dark:text-gray-400">配置智能体的行为和能力</p>
        </div>
      </button>

      <!-- 创建应用 -->
      <button
        type="button"
        class="group cursor-pointer rounded-xl border border-gray-200/80 dark:border-gray-700/80 p-5 transition-all duration-300 hover:border-blue-500 hover:shadow-lg hover:shadow-blue-500/10 dark:hover:shadow-blue-500/20 bg-white dark:bg-gray-800 text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 hover:-translate-y-1"
        aria-label="创建新的应用"
        @click="handleCreate('app')"
      >
        <div class="aspect-4/3 rounded-lg bg-linear-to-br from-blue-50/80 to-indigo-50/80 dark:from-blue-900/30 dark:to-indigo-900/30 mb-4 flex items-center justify-center overflow-hidden relative group-hover:scale-[1.03] transition-transform duration-300">
          <div class="absolute inset-0 flex items-center justify-center">
            <div class="bg-white dark:bg-gray-700 rounded shadow-md p-2.5 w-28">
              <div class="flex items-center gap-1 mb-2">
                <span class="text-[10px] text-gray-400 dark:text-gray-300">10:09</span>
                <div class="flex gap-1 ml-auto">
                  <div class="w-2 h-2 rounded-full bg-gray-200 dark:bg-gray-600"></div>
                  <div class="w-2 h-2 rounded-full bg-gray-200 dark:bg-gray-600"></div>
                  <div class="w-2 h-2 rounded-full bg-gray-200 dark:bg-gray-600"></div>
                </div>
              </div>
              <h4 class="text-xs font-medium text-gray-900 dark:text-gray-100 mb-1.5">数据分析助手</h4>
              <div class="flex items-center gap-1 mb-2">
                <div class="h-1 bg-gray-100 dark:bg-gray-600 rounded w-8"></div>
                <div class="h-1 bg-gray-100 dark:bg-gray-600 rounded w-5"></div>
              </div>
              <div class="bg-gray-50 dark:bg-gray-600 rounded p-1.5 mb-1.5">
                <div class="flex items-center gap-1.5">
                  <div class="w-5 h-5 bg-blue-100 dark:bg-blue-500 rounded flex items-center justify-center">
                    <AppWindow class="h-2.5 w-2.5 text-blue-600 dark:text-blue-100" aria-hidden="true" />
                  </div>
                  <div>
                    <div class="text-[10px] font-medium text-gray-900 dark:text-gray-100">数据分析助手</div>
                    <div class="h-1 bg-gray-200 dark:bg-gray-500 rounded w-5 mt-0.5"></div>
                  </div>
                </div>
              </div>
              <div class="text-[10px] text-gray-400 dark:text-gray-300">智能分析业务数据</div>
            </div>
          </div>
        </div>
        <div class="text-center">
          <div class="flex items-center justify-center gap-1.5 mb-1">
            <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-blue-600 dark:group-hover:text-blue-400 transition-colors duration-200">创建应用</h3>
            <span class="px-2 py-0.5 text-[10px] font-medium text-primary bg-primary/10 rounded-full">Beta</span>
          </div>
          <p class="text-xs text-gray-500 dark:text-gray-400">构建具备完整界面的业务应用</p>
        </div>
      </button>

      <!-- 创建工作流 -->
      <button
        type="button"
        class="group cursor-pointer rounded-xl border border-gray-200/80 dark:border-gray-700/80 p-5 transition-all duration-300 hover:border-green-500 hover:shadow-lg hover:shadow-green-500/10 dark:hover:shadow-green-500/20 bg-white dark:bg-gray-800 text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 hover:-translate-y-1"
        aria-label="创建新的工作流"
        @click="handleCreate('workflow')"
      >
        <div class="aspect-4/3 rounded-lg bg-linear-to-br from-green-50/80 to-emerald-50/80 dark:from-green-900/30 dark:to-emerald-900/30 mb-4 flex items-center justify-center overflow-hidden relative group-hover:scale-[1.03] transition-transform duration-300">
          <div class="absolute inset-0 flex items-center justify-center">
            <div class="flex items-center gap-2">
              <div class="w-10 h-10 rounded-lg bg-green-100 dark:bg-green-500 flex items-center justify-center">
                <CirclePlay class="h-5 w-5 text-green-600 dark:text-green-100" aria-hidden="true" />
              </div>
              <ArrowRight class="h-4 w-4 text-gray-300 dark:text-gray-600" aria-hidden="true" />
              <div class="w-10 h-10 rounded-lg bg-blue-100 dark:bg-blue-500 flex items-center justify-center">
                <Sparkles class="h-5 w-5 text-blue-600 dark:text-blue-100" aria-hidden="true" />
              </div>
              <ArrowRight class="h-4 w-4 text-gray-300 dark:text-gray-600" aria-hidden="true" />
              <div class="w-10 h-10 rounded-lg bg-primary/20 dark:bg-primary/30 flex items-center justify-center">
                <CircleStop class="h-5 w-5 text-primary" aria-hidden="true" />
              </div>
            </div>
          </div>
        </div>
        <div class="text-center">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100 mb-1 group-hover:text-green-600 dark:group-hover:text-green-400 transition-colors duration-200">创建工作流</h3>
          <p class="text-xs text-gray-500 dark:text-gray-400">可视化编排 AI 工作流程</p>
        </div>
      </button>

      <!-- 创建知识库 -->
      <button
        type="button"
        class="group cursor-pointer rounded-xl border border-gray-200/80 dark:border-gray-700/80 p-5 transition-all duration-300 hover:border-amber-500 hover:shadow-lg hover:shadow-amber-500/10 dark:hover:shadow-amber-500/20 bg-white dark:bg-gray-800 text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 hover:-translate-y-1"
        aria-label="创建新的知识库"
        @click="handleCreate('knowledge')"
      >
        <div class="aspect-4/3 rounded-lg bg-linear-to-br from-amber-50/80 to-orange-50/80 dark:from-amber-900/30 dark:to-orange-900/30 mb-4 flex items-center justify-center overflow-hidden relative group-hover:scale-[1.03] transition-transform duration-300">
          <div class="absolute inset-0 flex items-center justify-center">
            <div class="flex flex-col gap-2">
              <div class="flex items-center gap-2 bg-white dark:bg-gray-700 rounded px-2.5 py-1.5 shadow-sm">
                <FileText class="h-4 w-4 text-amber-500 dark:text-amber-400" aria-hidden="true" />
                <div class="h-1.5 bg-gray-100 dark:bg-gray-600 rounded w-14"></div>
              </div>
              <div class="flex items-center gap-2 bg-white dark:bg-gray-700 rounded px-2.5 py-1.5 shadow-sm">
                <FileText class="h-4 w-4 text-orange-500 dark:text-orange-400" aria-hidden="true" />
                <div class="h-1.5 bg-gray-100 dark:bg-gray-600 rounded w-12"></div>
              </div>
              <div class="flex items-center gap-2 bg-white dark:bg-gray-700 rounded px-2.5 py-1.5 shadow-sm">
                <FileText class="h-4 w-4 text-amber-500 dark:text-amber-400" aria-hidden="true" />
                <div class="h-1.5 bg-gray-100 dark:bg-gray-600 rounded w-13"></div>
              </div>
            </div>
          </div>
        </div>
        <div class="text-center">
          <h3 class="text-sm font-semibold text-gray-900 dark:text-gray-100 mb-1 group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors duration-200">创建知识库</h3>
          <p class="text-xs text-gray-500 dark:text-gray-400">上传文档构建知识库</p>
        </div>
      </button>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useRouter } from 'vue-router';
import { Bot, AppWindow, Sparkles, FileText, ArrowRight, CirclePlay, CircleStop } from 'lucide-vue-next';

const router = useRouter();

function handleCreate(type: 'agent' | 'app' | 'workflow' | 'knowledge') {
  switch (type) {
    case 'agent':
      router.push('/mindcore/develop');
      break;
    case 'app':
      router.push('/mindcore/develop');
      break;
    case 'workflow':
      router.push('/mindcore/library/workflow');
      break;
    case 'knowledge':
      router.push('/mindcore/library');
      break;
  }
}
</script>
