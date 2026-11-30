<template>
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-3">
    <!-- 智能体 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-4 transition-all duration-200 border border-gray-100 dark:border-gray-700 hover:border-green-200 dark:hover:border-green-700 group">
      <div class="flex items-center justify-between mb-2">
        <div class="w-9 h-9 rounded-lg bg-green-50 dark:bg-green-900/50 flex items-center justify-center group-hover:scale-110 transition-transform duration-200">
          <Bot class="h-4 w-4 text-green-600 dark:text-green-400" aria-hidden="true" />
        </div>
        <Badge variant="secondary" class="text-xs">
          {{ agentStats.published }} 已发布
        </Badge>
      </div>
      <div class="text-2xl font-bold text-gray-900 dark:text-gray-100 tracking-tight">{{ agentStats.total }}</div>
      <div class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">智能体</div>
    </div>

    <!-- 应用 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-4 transition-all duration-200 border border-gray-100 dark:border-gray-700 hover:border-blue-200 dark:hover:border-blue-700 group">
      <div class="flex items-center justify-between mb-2">
        <div class="w-9 h-9 rounded-lg bg-blue-50 dark:bg-blue-900/50 flex items-center justify-center group-hover:scale-110 transition-transform duration-200">
          <AppWindow class="h-4 w-4 text-blue-600 dark:text-blue-400" aria-hidden="true" />
        </div>
        <Badge variant="secondary" class="text-xs">
          {{ appStats.published }} 已发布
        </Badge>
      </div>
      <div class="text-2xl font-bold text-gray-900 dark:text-gray-100 tracking-tight">{{ appStats.total }}</div>
      <div class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">应用</div>
    </div>

    <!-- 工作流 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-4 transition-all duration-200 border border-gray-100 dark:border-gray-700 hover:border-primary/30 dark:hover:border-primary/50 group">
      <div class="flex items-center justify-between mb-2">
        <div class="w-9 h-9 rounded-lg bg-primary/10 dark:bg-primary/20 flex items-center justify-center group-hover:scale-110 transition-transform duration-200">
          <GitBranch class="h-4 w-4 text-primary" aria-hidden="true" />
        </div>
        <Badge variant="secondary" class="text-xs">
          {{ workflowStats.published }} 已发布
        </Badge>
      </div>
      <div class="text-2xl font-bold text-gray-900 dark:text-gray-100 tracking-tight">{{ workflowStats.total }}</div>
      <div class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">工作流</div>
    </div>

    <!-- 知识库 -->
    <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-4 transition-all duration-200 border border-gray-100 dark:border-gray-700 hover:border-amber-200 dark:hover:border-amber-700 group">
      <div class="flex items-center justify-between mb-2">
        <div class="w-9 h-9 rounded-lg bg-amber-50 dark:bg-amber-900/50 flex items-center justify-center group-hover:scale-110 transition-transform duration-200">
          <BookOpen class="h-4 w-4 text-amber-600 dark:text-amber-400" aria-hidden="true" />
        </div>
        <Badge variant="secondary" class="text-xs">
          {{ knowledgeStats.documents }} 文档
        </Badge>
      </div>
      <div class="text-2xl font-bold text-gray-900 dark:text-gray-100 tracking-tight">{{ knowledgeStats.total }}</div>
      <div class="text-sm text-gray-500 dark:text-gray-400 mt-0.5">知识库</div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { Badge } from '@/components/ui/badge';
import { Bot, AppWindow, GitBranch, BookOpen } from 'lucide-vue-next';
import { ListAgents } from '@/api/mindcore/v1/agent';
import { ListApps } from '@/api/mindcore/v1/app';
import { ListWorkflows } from '@/api/mindcore/v1/workflow';
import { ListKnowledges } from '@/api/mindcore/v1/knowledge';

const agentStats = ref({ total: 0, published: 0 });
const appStats = ref({ total: 0, published: 0 });
const workflowStats = ref({ total: 0, published: 0 });
const knowledgeStats = ref({ total: 0, documents: 0 });

async function loadStats() {
  try {
    // 加载智能体统计
    const agentsRes = await ListAgents({ page_size: 100 });
    if (agentsRes) {
      agentStats.value.total = agentsRes.total || 0;
      agentStats.value.published = (agentsRes.items || []).filter((a: any) => a.status === 2).length;
    }

    // 加载应用统计
    const appsRes = await ListApps({ page_size: 100 });
    if (appsRes) {
      appStats.value.total = appsRes.total || 0;
      appStats.value.published = (appsRes.items || []).filter((a: any) => a.status === 2).length;
    }

    // 加载工作流统计
    const workflowsRes = await ListWorkflows({ page_size: 100 });
    if (workflowsRes) {
      workflowStats.value.total = workflowsRes.total || 0;
      workflowStats.value.published = (workflowsRes.items || []).filter((w: any) => w.status === 2).length;
    }

    // 加载知识库统计
    const knowledgesRes = await ListKnowledges({ page_size: 100 });
    if (knowledgesRes) {
      knowledgeStats.value.total = knowledgesRes.total || 0;
      knowledgeStats.value.documents = (knowledgesRes.items || []).reduce(
        (sum: number, k: any) => sum + (k.document_count || 0),
        0
      );
    }
  } catch (error) {
    console.error('加载统计数据失败', error);
  }
}

onMounted(() => {
  loadStats();
});
</script>