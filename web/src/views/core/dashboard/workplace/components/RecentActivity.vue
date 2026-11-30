<template>
  <div class="bg-white dark:bg-gray-800 rounded-xl shadow-sm hover:shadow-md p-5 transition-all duration-200 border border-gray-100 dark:border-gray-700 flex flex-col min-h-0 overflow-hidden">
    <div class="flex items-center justify-between mb-4 shrink-0">
      <h2 class="text-base font-semibold text-gray-900 dark:text-gray-100 tracking-tight flex items-center gap-2">
        <Clock class="h-5 w-5 text-gray-400" />
        最近活动
      </h2>
      <Button
        variant="ghost"
        size="sm"
        class="text-primary h-8 px-3 text-sm hover:bg-primary/10 focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 font-medium transition-colors duration-200"
        aria-label="查看全部活动"
        @click="handleViewAll"
      >
        查看全部
        <ArrowRight class="h-4 w-4 ml-1" aria-hidden="true" />
      </Button>
    </div>

    <!-- 加载状态 -->
    <div v-if="loading" class="flex items-center justify-center py-8" role="status" aria-label="加载中">
      <Spinner class="h-5 w-5 animate-spin" />
      <span class="sr-only">加载中...</span>
    </div>

    <!-- 空状态 -->
    <div v-else-if="recentItems.length === 0" class="flex flex-col items-center justify-center py-10" role="status">
      <div class="w-14 h-14 rounded-2xl bg-linear-to-br from-gray-100 to-gray-200 dark:from-gray-700 dark:to-gray-600 flex items-center justify-center mb-4">
        <Clock class="h-7 w-7 text-gray-400 dark:text-gray-500" aria-hidden="true" />
      </div>
      <p class="text-sm font-medium text-gray-600 dark:text-gray-400">暂无最近活动</p>
      <p class="text-xs text-gray-400 dark:text-gray-500 mt-1.5">创建智能体或应用后将在此显示</p>
    </div>

    <!-- 活动列表 -->
    <ul v-else class="space-y-2 overflow-y-auto flex-1 min-h-0" role="list" aria-label="最近活动列表">
      <li
        v-for="(item, index) in recentItems"
        :key="`${item.type}-${item.id}`"
        class="animate-fade-in-up"
        :style="{ animationDelay: `${index * 50}ms` }"
      >
        <button
          type="button"
          class="flex items-center gap-4 p-4 rounded-xl hover:bg-gray-50 dark:hover:bg-gray-700/50 cursor-pointer transition-all duration-200 w-full text-left focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800 group border border-transparent hover:border-gray-200/80 dark:hover:border-gray-600/80"
          :aria-label="`编辑 ${item.name}`"
          @click="handleItemClick(item)"
        >
          <!-- 图标 -->
          <div class="w-11 h-11 rounded-xl flex items-center justify-center shrink-0 transition-transform duration-200 group-hover:scale-110 shadow-sm" :class="getItemStyle(item.type).bgColor">
            <component :is="getItemStyle(item.type).icon" class="h-5.5 w-5.5" :class="getItemStyle(item.type).textColor" aria-hidden="true" />
          </div>

          <!-- 信息 -->
          <div class="flex-1 min-w-0">
            <div class="flex items-center gap-2.5">
              <span class="text-sm font-semibold text-gray-900 dark:text-gray-100 truncate group-hover:text-primary transition-colors duration-200">{{ item.name }}</span>
              <Badge :class="getStatusStyle(item.status).color" class="text-xs px-2 py-0.5 rounded-full">
                {{ getStatusStyle(item.status).label }}
              </Badge>
            </div>
            <div class="flex items-center gap-2.5 mt-1.5">
              <span class="text-xs text-gray-500 dark:text-gray-400 font-medium">{{ getItemStyle(item.type).label }}</span>
              <span class="text-xs text-gray-300 dark:text-gray-600" aria-hidden="true">•</span>
              <span class="text-xs text-gray-400 dark:text-gray-500">{{ formatTime(item.updated_at) }}</span>
            </div>
          </div>

          <!-- 操作按钮 -->
          <Button
            variant="ghost"
            size="sm"
            class="shrink-0 h-9 w-9 p-0 opacity-0 group-hover:opacity-100 transition-opacity duration-200 hover:bg-primary/10 focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2 dark:focus-visible:ring-offset-gray-800"
            :aria-label="`运行 ${item.name}`"
            @click.stop="handleRun(item)"
          >
            <Play class="h-4.5 w-4.5" aria-hidden="true" />
          </Button>
        </button>
      </li>
    </ul>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import { Spinner } from '@/components/ui/spinner';
import { ArrowRight, Clock, Play, Bot, AppWindow } from 'lucide-vue-next';
import { ListAgents } from '@/api/mindcore/v1/agent';
import { ListApps } from '@/api/mindcore/v1/app';

interface RecentItem {
  id: number;
  name: string;
  type: 'agent' | 'app';
  status: number;
  updated_at: string;
  ref_id?: number;
}

const router = useRouter();
const loading = ref(false);
const recentItems = ref<RecentItem[]>([]);

const typeStyles = {
  agent: {
    label: '智能体',
    icon: Bot,
    bgColor: 'bg-green-50 dark:bg-green-900/50',
    textColor: 'text-green-600 dark:text-green-400',
  },
  app: {
    label: '应用',
    icon: AppWindow,
    bgColor: 'bg-blue-50 dark:bg-blue-900/50',
    textColor: 'text-blue-600 dark:text-blue-400',
  },
};

const statusStyles: Record<number, { label: string; color: string }> = {
  1: { label: '草稿', color: 'bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-300' },
  2: { label: '已发布', color: 'bg-green-100 text-green-600 dark:bg-green-900/50 dark:text-green-400' },
  3: { label: '已下线', color: 'bg-yellow-100 text-yellow-600 dark:bg-yellow-900/50 dark:text-yellow-400' },
  4: { label: '已删除', color: 'bg-red-100 text-red-600 dark:bg-red-900/50 dark:text-red-400' },
};

function getItemStyle(type: string) {
  return typeStyles[type as keyof typeof typeStyles] || typeStyles.agent;
}

function getStatusStyle(status: number) {
  return statusStyles[status] || statusStyles[1];
}

function formatTime(timeStr: string): string {
  if (!timeStr) return '';
  const date = new Date(timeStr);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const days = Math.floor(diff / (1000 * 60 * 60 * 24));

  if (days === 0) return '今天';
  if (days === 1) return '昨天';
  if (days < 7) return `${days}天前`;
  return date.toLocaleDateString('zh-CN');
}

async function loadRecentItems() {
  loading.value = true;
  try {
    const [agentsRes, appsRes] = await Promise.all([
      ListAgents({ page_size: 5, order_by: 'updated_at desc' }),
      ListApps({ page_size: 5, order_by: 'updated_at desc' }),
    ]);

    const agents: RecentItem[] = (agentsRes.items || []).map((a: any) => ({
      id: a.id,
      name: a.name || '未命名智能体',
      type: 'agent' as const,
      status: a.status || 1,
      updated_at: a.updated_at || a.createdAt,
      ref_id: a.id,
    }));

    const apps: RecentItem[] = (appsRes.items || []).map((a: any) => ({
      id: a.id,
      name: a.name || '未命名应用',
      type: 'app' as const,
      status: a.status || 1,
      updated_at: a.updated_at || a.createdAt,
      ref_id: a.id,
    }));

    // 合并并按更新时间排序
    recentItems.value = [...agents, ...apps]
      .sort((a, b) => new Date(b.updated_at).getTime() - new Date(a.updated_at).getTime())
      .slice(0, 5);
  } catch (error) {
    console.error('加载最近活动失败', error);
  } finally {
    loading.value = false;
  }
}

function handleViewAll() {
  router.push('/mindcore/develop');
}

function handleItemClick(item: RecentItem) {
  if (item.type === 'agent') {
    router.push({ path: '/mindcore/agents/edit', query: { id: item.ref_id || item.id } });
  } else {
    router.push({ path: '/mindcore/apps/edit', query: { id: item.ref_id || item.id } });
  }
}

function handleRun(item: RecentItem) {
  if (item.type === 'app') {
    router.push({ path: '/chat/index', query: { app_id: item.ref_id || item.id } });
  } else {
    router.push({ path: '/chat/index', query: { agent_id: item.ref_id || item.id } });
  }
}

onMounted(() => {
  loadRecentItems();
});
</script>