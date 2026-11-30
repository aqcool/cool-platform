<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-5 transition-all duration-200 border border-gray-100 dark:border-gray-700 flex flex-col min-h-0 overflow-hidden">
    <div class="flex items-center justify-between mb-4 shrink-0">
      <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100 tracking-tight flex items-center gap-2">
        <Layers class="h-5 w-5 text-gray-400" />
        资源概览
      </h2>
      <Button
        variant="ghost"
        size="sm"
        class="text-primary h-8 px-3 text-sm hover:bg-primary/10 focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 font-medium transition-colors duration-200"
        aria-label="查看全部资源"
        @click="handleViewAll"
      >
        查看全部
        <ArrowRight class="h-4 w-4 ml-1" aria-hidden="true" />
      </Button>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="flex items-center justify-center py-10" role="status" aria-label="加载中">
      <Spinner class="h-5 w-5 animate-spin" />
      <span class="sr-only">加载中...</span>
    </div>

    <!-- 资源列表 -->
    <ul v-else class="space-y-2 overflow-y-auto flex-1 min-h-0" role="list" aria-label="资源概览列表">
      <!-- 工作流 -->
      <li>
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          aria-label="查看工作流列表"
          @click="handleNavigate('workflow')"
        >
          <div class="w-11 h-11 rounded-xl bg-linear-to-br from-primary/20 to-primary/10 dark:from-primary/30 dark:to-primary/20 flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm">
            <GitBranch class="h-5.5 w-5.5 text-primary" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-primary transition-colors duration-200">工作流</div>
            <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 font-medium">{{ workflowCount }} 个工作流</div>
          </div>
          <ArrowRight class="h-4.5 w-4.5 text-gray-400 dark:text-gray-500 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200" aria-hidden="true" />
        </button>
      </li>

      <!-- 知识库 -->
      <li>
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          aria-label="查看知识库列表"
          @click="handleNavigate('knowledge')"
        >
          <div class="w-11 h-11 rounded-xl bg-linear-to-br from-amber-100/80 to-amber-50/80 dark:from-amber-900/50 dark:to-amber-800/30 flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm">
            <BookOpen class="h-5.5 w-5.5 text-amber-600 dark:text-amber-400" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-amber-600 dark:group-hover:text-amber-400 transition-colors duration-200">知识库</div>
            <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 font-medium">{{ knowledgeCount }} 个知识库</div>
          </div>
          <ArrowRight class="h-4.5 w-4.5 text-gray-400 dark:text-gray-500 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200" aria-hidden="true" />
        </button>
      </li>

      <!-- 提示词 -->
      <li>
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          aria-label="查看提示词列表"
          @click="handleNavigate('prompt')"
        >
          <div class="w-11 h-11 rounded-xl bg-linear-to-br from-yellow-100/80 to-yellow-50/80 dark:from-yellow-900/50 dark:to-yellow-800/30 flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm">
            <Sparkles class="h-5.5 w-5.5 text-yellow-600 dark:text-yellow-400" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-yellow-600 dark:group-hover:text-yellow-400 transition-colors duration-200">提示词</div>
            <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 font-medium">{{ promptCount }} 个提示词</div>
          </div>
          <ArrowRight class="h-4.5 w-4.5 text-gray-400 dark:text-gray-500 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200" aria-hidden="true" />
        </button>
      </li>

      <!-- 插件 -->
      <li>
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          aria-label="查看插件列表"
          @click="handleNavigate('plugin')"
        >
          <div class="w-11 h-11 rounded-xl bg-linear-to-br from-indigo-100/80 to-indigo-50/80 dark:from-indigo-900/50 dark:to-indigo-800/30 flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm">
            <Plug class="h-5.5 w-5.5 text-indigo-600 dark:text-indigo-400" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-indigo-600 dark:group-hover:text-indigo-400 transition-colors duration-200">插件</div>
            <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 font-medium">{{ pluginCount }} 个插件</div>
          </div>
          <ArrowRight class="h-4.5 w-4.5 text-gray-400 dark:text-gray-500 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200" aria-hidden="true" />
        </button>
      </li>

      <!-- 数据库 -->
      <li>
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          aria-label="查看数据库列表"
          @click="handleNavigate('database')"
        >
          <div class="w-11 h-11 rounded-xl bg-linear-to-br from-cyan-100/80 to-cyan-50/80 dark:from-cyan-900/50 dark:to-cyan-800/30 flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm">
            <Database class="h-5.5 w-5.5 text-cyan-600 dark:text-cyan-400" aria-hidden="true" />
          </div>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-semibold text-gray-900 dark:text-gray-100 group-hover:text-cyan-600 dark:group-hover:text-cyan-400 transition-colors duration-200">数据库</div>
            <div class="text-xs text-gray-500 dark:text-gray-400 mt-1 font-medium">{{ databaseCount }} 个数据库</div>
          </div>
          <ArrowRight class="h-4.5 w-4.5 text-gray-400 dark:text-gray-500 shrink-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200" aria-hidden="true" />
        </button>
      </li>
    </ul>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { Button } from '@/components/ui/button';
import { Spinner } from '@/components/ui/spinner';
import { ArrowRight, Layers, GitBranch, BookOpen, Sparkles, Plug, Database } from 'lucide-vue-next';
import { ListWorkflows } from '@/api/mindcore/v1/workflow';
import { ListKnowledges } from '@/api/mindcore/v1/knowledge';
import { ListPrompts } from '@/api/mindcore/v1/prompt';
import { ListPlugins } from '@/api/mindcore/v1/plugin';
import { ListDatabases } from '@/api/mindcore/v1/database';

const router = useRouter();
const loading = ref(false);
const workflowCount = ref(0);
const knowledgeCount = ref(0);
const promptCount = ref(0);
const pluginCount = ref(0);
const databaseCount = ref(0);

async function loadResourceCounts() {
  loading.value = true;
  try {
    // 并行调用各资源类型的 API
    const [workflows, knowledges, prompts, plugins, databases] = await Promise.all([
      ListWorkflows({ page_size: 1 }).catch(() => ({ total: 0 })),
      ListKnowledges({ page_size: 1 }).catch(() => ({ total: 0 })),
      ListPrompts({ page_size: 1 }).catch(() => ({ total: 0 })),
      ListPlugins({ page_size: 1 }).catch(() => ({ total: 0 })),
      ListDatabases({ page_size: 1 }).catch(() => ({ total: 0 })),
    ]);

    workflowCount.value = workflows?.total || 0;
    knowledgeCount.value = knowledges?.total || 0;
    promptCount.value = prompts?.total || 0;
    pluginCount.value = plugins?.total || 0;
    databaseCount.value = databases?.total || 0;
  } catch (error) {
    console.error('加载资源概览失败', error);
  } finally {
    loading.value = false;
  }
}

function handleViewAll() {
  router.push('/mindcore/library');
}

function handleNavigate(type: string) {
  router.push({ path: '/mindcore/library', query: { tab: type } });
}

onMounted(() => {
  loadResourceCounts();
});
</script>