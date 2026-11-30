<template>
  <div class="h-full min-h-0 overflow-hidden flex flex-col bg-white">
    <!-- Header -->
    <div class="flex items-center justify-between px-6 pt-5 pb-4">
      <h1 class="text-xl font-medium text-gray-900">资源库</h1>
      <div class="flex items-center gap-3">
        <SearchBar
          v-model="searchParams.name"
          placeholder="搜索资源"
          class="w-56"
          @search="reloadTable"
        />
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button class="gap-2 h-9">
              <Plus class="h-4 w-4" />
              新建
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-44">
            <DropdownMenuItem
              v-for="resource in resourceCreateOptions"
              :key="resource.type"
              class="gap-3"
              @click="handleCreateResource(resource.type)"
            >
              <component :is="resource.icon" class="h-4 w-4 text-muted-foreground" />
              <span>{{ resource.label }}</span>
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="flex items-center gap-4 px-6 pb-3">
      <Tabs :model-value="activeResourceTab" @update:model-value="handleTabChange">
        <TabsList>
          <TabsTrigger
            v-for="tab in resourceTabs"
            :key="tab.type"
            :value="tab.type"
          >
            {{ tab.label }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </div>

    <!-- Card Grid Content -->
    <div class="flex-1 min-h-0 overflow-auto px-6">
      <!-- Loading -->
      <div v-if="loading" class="flex items-center justify-center h-32">
        <Spinner class="h-6 w-6" />
      </div>

      <!-- Empty -->
      <EmptyState v-else-if="dataList.length === 0" class="py-16" />

      <!-- Card Grid -->
      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4 gap-4 py-2">
        <div
          v-for="item in dataList"
          :key="item.id"
          class="group relative bg-white border border-gray-200 rounded-lg p-4 hover:border-gray-300 hover:shadow-sm transition-all cursor-pointer"
          @click="handleRowClick(item)"
        >
          <!-- Card Header: Icon + Name -->
          <div class="flex items-start gap-3 mb-3">
            <div class="flex items-center justify-center w-10 h-10 rounded-lg shrink-0 bg-gray-50">
              <component
                :is="getResourceIcon(item.resourceType || item.type)"
                class="h-5 w-5"
                :class="getResourceIconColor(item.resourceType || item.type)"
              />
            </div>
            <div class="min-w-0 flex-1">
              <div class="text-sm font-medium text-gray-900 truncate">
                {{ item.name || '未命名' }}
              </div>
              <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-gray-100 text-gray-600 mt-1">
                {{ typeLabelMap[item.resourceType] || typeLabelMap[item.type] || item.resourceType || '-' }}
              </span>
            </div>
          </div>

          <!-- Description -->
          <div v-if="item.description" class="text-xs text-gray-500 line-clamp-2 mb-3 min-h-8">
            {{ item.description }}
          </div>
          <div v-else class="text-xs text-gray-300 mb-3 min-h-8">暂无描述</div>

          <!-- Footer: Time + Actions -->
          <div class="flex items-center justify-between text-xs text-gray-400">
            <span>{{ formatDate(item.updatedAt) || '-' }}</span>
            <div class="flex items-center gap-1 opacity-0 group-hover:opacity-100 transition-opacity" @click.stop>
              <Button
                variant="ghost"
                size="icon"
                class="h-7 w-7"
                @click="handleEdit(item)"
              >
                <Pencil class="h-3.5 w-3.5 text-gray-500" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                class="h-7 w-7 hover:bg-red-50"
                @click="handleDelete(item)"
              >
                <Trash2 class="h-3.5 w-3.5 text-red-500" />
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Pagination -->
    <div class="flex items-center justify-between gap-4 px-6 py-3 border-t border-gray-100">
      <div class="flex items-center gap-3">
        <span class="text-sm text-gray-500">共 {{ total }} 条</span>
        <Select :model-value="pageSize" @update:model-value="handlePageSizeChange">
          <SelectTrigger class="h-8 w-20">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem :value="10">10</SelectItem>
            <SelectItem :value="20">20</SelectItem>
            <SelectItem :value="50">50</SelectItem>
          </SelectContent>
        </Select>
      </div>
      <div class="flex items-center gap-4">
        <Pagination
          v-model:page="page"
          :total="total"
          :items-per-page="pageSize"
          :sibling-count="1"
          show-edges
          @update:page="handlePageChange"
        >
          <PaginationContent v-slot="{ items }" class="flex items-center gap-1">
            <PaginationPrevious class="h-8 w-8 p-0">
              <ChevronLeft class="h-4 w-4" />
            </PaginationPrevious>
            <template v-for="(item, index) in items" :key="index">
              <PaginationItem
                v-if="item.type === 'page'"
                :value="item.value"
                :is-active="item.value === page"
                class="h-8 min-w-8 text-sm"
              >
                {{ item.value }}
              </PaginationItem>
              <PaginationEllipsis v-else class="h-8 min-w-8" />
            </template>
            <PaginationNext class="h-8 w-8 p-0">
              <ChevronRight class="h-4 w-4" />
            </PaginationNext>
          </PaginationContent>
        </Pagination>
        <div class="flex items-center gap-2">
          <span class="text-sm text-gray-500">跳至</span>
          <NumberField
            v-model="jumpPage"
            :min="1"
            :max="totalPages"
            class="h-8 w-16"
          >
            <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
          </NumberField>
          <span class="text-sm text-gray-500">页</span>
        </div>
      </div>
    </div>

    <!-- Dialogs -->
    <Edit ref="editRef" @reload-table="reloadTable" />
    <PromptEditDialog ref="promptEditRef" @reload-table="reloadTable" />
    <PluginEditDialog ref="pluginEditRef" @reload-table="reloadTable" />
    <DatabaseEditDialog ref="databaseEditRef" @reload-table="reloadTable" />
    <MemoryEditDialog ref="memoryEditRef" @reload-table="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { toast } from 'vue-sonner';
import { usePermission } from '@/composables/usePermission';
import { ListWorkflows, DeleteWorkflow } from '@/api/mindcore/v1/workflow';
import { ListKnowledges, DeleteKnowledge } from '@/api/mindcore/v1/knowledge';
import { ListPrompts, DeletePrompt } from '@/api/mindcore/v1/prompt';
import { ListPlugins, DeletePlugin } from '@/api/mindcore/v1/plugin';
import { ListDatabases, DeleteDatabase } from '@/api/mindcore/v1/database';
import { ListMemoryVariables, DeleteMemoryVariable } from '@/api/mindcore/v1/memory';
import { EmptyState, SearchBar } from '@/views/mindcore/shared/components';
import { useMindcorePagination } from '@/views/mindcore/shared/composables';

import Edit from './components/KnowledgeEditDialog.vue';
import PromptEditDialog from './components/PromptEditDialog.vue';
import PluginEditDialog from './components/PluginEditDialog.vue';
import DatabaseEditDialog from './components/DatabaseEditDialog.vue';
import MemoryEditDialog from './components/MemoryEditDialog.vue';

import { Button } from '@/components/ui/button';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Spinner } from '@/components/ui/spinner';
import {
  Select, SelectContent, SelectItem, SelectTrigger, SelectValue,
} from '@/components/ui/select';
import {
  Pagination, PaginationContent, PaginationEllipsis, PaginationItem, PaginationNext, PaginationPrevious,
} from '@/components/ui/pagination';
import {
  DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Tabs, TabsList, TabsTrigger,
} from '@/components/ui/tabs';

import {
  Plus, Trash2, Pencil, ChevronLeft, ChevronRight,
  Plug, GitBranch, MessageCircle, BookOpen, Lightbulb,
  Database, CreditCard, Workflow, Sparkles, Volume2, Brain,
} from 'lucide-vue-next';

const router = useRouter();
const route = useRoute();
const editRef = ref();
const promptEditRef = ref();
const pluginEditRef = ref();
const databaseEditRef = ref();
const memoryEditRef = ref();

const searchParams = reactive({
  name: '',
  type: null as string | null,
});

type ResourceType =
  | 'plugin'
  | 'workflow'
  | 'conversation_flow'
  | 'knowledge'
  | 'prompt'
  | 'database'
  | 'card'
  | 'voice'
  | 'memory';

type MetadataResourceType = 'conversation_flow' | 'card' | 'voice';

const METADATA_TABS = new Set<ResourceType>(['conversation_flow', 'card', 'voice']);

const resourceTabs = [
  { type: 'plugin', label: '插件' },
  { type: 'workflow', label: '工作流' },
  { type: 'conversation_flow', label: '对话流' },
  { type: 'knowledge', label: '知识库' },
  { type: 'prompt', label: '提示词' },
  { type: 'database', label: '数据库' },
  { type: 'card', label: '卡片' },
  { type: 'voice', label: '音色' },
  { type: 'memory', label: '记忆库' },
] satisfies Array<{ type: ResourceType; label: string }>;

const visibleResourceTabTypes = new Set<ResourceType>(
  resourceTabs.map(tab => tab.type)
);

function normalizeResourceTab(tab: unknown): ResourceType {
  return visibleResourceTabTypes.has(tab as ResourceType)
    ? (tab as ResourceType)
    : 'plugin';
}

const activeResourceTab = ref<ResourceType>(
  normalizeResourceTab(route.query.tab)
);

const listFilter = computed(() => {
  const filters: string[] = [];
  if (searchParams.name) {
    filters.push(`name~"${searchParams.name}"`);
  }
  return filters.length > 0 ? filters.join(' AND ') : undefined;
});

function resolveListMethod(currentPage: number, currentPageSize: number) {
  const params = {
    page: currentPage,
    page_size: currentPageSize,
    filter: listFilter.value,
  };
  const tab = activeResourceTab.value;

  if (METADATA_TABS.has(tab)) {
    return ListPlugins({ page: 1, page_size: 1, filter: 'id=-1' });
  }

  switch (tab) {
    case 'workflow':
      return ListWorkflows(params);
    case 'knowledge':
      return ListKnowledges(params);
    case 'prompt':
      return ListPrompts(params);
    case 'plugin':
      return ListPlugins(params);
    case 'database':
      return ListDatabases(params);
    case 'memory':
      return ListMemoryVariables(params);
    default:
      return ListPlugins({ page: 1, page_size: 1, filter: 'id=-1' });
  }
}

const {
  loading,
  data: dataList,
  page,
  pageSize,
  pageCount: totalPages,
  total,
  reload,
} = useMindcorePagination(
  (currentPage, currentPageSize) => resolveListMethod(currentPage, currentPageSize),
  {
    initialPageSize: 10,
    data: (res) => {
      const tab = activeResourceTab.value;
      if (METADATA_TABS.has(tab)) {
        return [];
      }
      return (res.items || []).map((item: any) => ({ ...item, resourceType: tab }));
    },
    total: (res) => {
      if (METADATA_TABS.has(activeResourceTab.value)) {
        return 0;
      }
      return Number(res.total || 0);
    },
    watchingStates: [activeResourceTab, listFilter],
  }
);

const jumpPage = ref(1);

watch(page, (value) => {
  jumpPage.value = value;
});

const resourceCreateOptions = [
  { type: 'plugin', label: '插件', icon: Plug, route: null, modal: 'plugin' },
  { type: 'workflow', label: '工作流', icon: GitBranch, route: '/mindcore/library/workflow' },
  { type: 'conversation_flow', label: '对话流', icon: MessageCircle, route: null, modal: 'metadata' },
  { type: 'knowledge', label: '知识库', icon: BookOpen, route: null, modal: 'knowledge' },
  { type: 'prompt', label: '提示词', icon: Lightbulb, route: null, modal: 'prompt' },
  { type: 'database', label: '数据库', icon: Database, route: null, modal: 'database' },
  { type: 'card', label: '卡片', icon: CreditCard, route: null, modal: 'metadata' },
  { type: 'voice', label: '音色', icon: Volume2, route: null, modal: 'metadata' },
  { type: 'memory', label: '记忆库', icon: Brain, route: null, modal: 'memory' },
] satisfies Array<{ type: ResourceType; label: string; icon: any; route: string | null; modal?: string }>;

const resourceDetailRoutes: Record<string, { path: string | null; queryParam: string }> = {
  workflow: { path: '/mindcore/library/workflow', queryParam: 'id' },
  knowledge: { path: '/mindcore/library/knowledge', queryParam: 'id' },
  plugin: { path: '/mindcore/library/plugin', queryParam: 'id' },
  conversation_flow: { path: '/mindcore/library/workflow', queryParam: 'id' },
  prompt: { path: null, queryParam: '' },
  database: { path: '/mindcore/library/database/detail', queryParam: 'id' },
  card: { path: null, queryParam: '' },
  voice: { path: null, queryParam: '' },
  memory: { path: null, queryParam: '' },
};

const typeLabelMap: Record<string, string> = {
  document: '知识库',
  faq: '知识库',
  plugin: '插件',
  workflow: '工作流',
  conversation_flow: '对话流',
  knowledge: '知识库',
  prompt: '提示词',
  database: '数据库',
  card: '卡片',
  voice: '音色',
  memory: '记忆库',
};

const resourceIconMap: Record<string, any> = {
  document: BookOpen,
  faq: BookOpen,
  plugin: Plug,
  workflow: Workflow,
  conversation_flow: MessageCircle,
  knowledge: BookOpen,
  prompt: Sparkles,
  database: Database,
  card: CreditCard,
  voice: Volume2,
  memory: Brain,
};

const resourceIconColorMap: Record<string, string> = {
  document: 'text-blue-600',
  faq: 'text-blue-600',
  plugin: 'text-purple-600',
  workflow: 'text-green-600',
  conversation_flow: 'text-orange-600',
  knowledge: 'text-blue-600',
  prompt: 'text-yellow-600',
  database: 'text-indigo-600',
  card: 'text-rose-600',
  voice: 'text-pink-600',
  memory: 'text-cyan-600',
};

function getResourceIcon(type: string): any {
  return resourceIconMap[type] || BookOpen;
}

function getResourceIconColor(type: string): string {
  return resourceIconColorMap[type] || 'text-gray-600';
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).replace(/\//g, '-');
}

function handleTabChange(tabType: string) {
  activeResourceTab.value = tabType as ResourceType;
  router.replace({ query: { ...route.query, tab: tabType } });
}

function reloadTable() {
  page.value = 1;
  reload();
}

function handlePageChange(nextPage: number) {
  if (nextPage < 1 || nextPage > totalPages.value) return;
  page.value = nextPage;
}

function handlePageSizeChange(size: number) {
  pageSize.value = size;
  page.value = 1;
}

function handleJumpPage() {
  const nextPage = Math.max(1, Math.min(jumpPage.value, totalPages.value));
  handlePageChange(nextPage);
}

function addTable() {
  editRef.value.openModal(null);
}

function handleCreateResource(type: ResourceType) {
  const option = resourceCreateOptions.find(opt => opt.type === type);
  if (!option) return;

  if (option.route) {
    router.push(option.route);
    return;
  }
  if (option.modal === 'knowledge') {
    addTable();
    return;
  }
  if (option.modal === 'prompt') {
    promptEditRef.value.openModal(null);
    return;
  }
  if (option.modal === 'plugin') {
    pluginEditRef.value.openModal();
    return;
  }
  if (option.modal === 'database') {
    databaseEditRef.value.openModal(null);
    return;
  }
  if (option.modal === 'memory') {
    memoryEditRef.value.openModal(null);
    return;
  }
  if (option.modal === 'metadata') {
    // metadata 类型资源（conversation_flow, card, voice）暂无后端 API
    toast.info('该资源类型正在迁移中，暂不可用');
    return;
  }
  toast.info('该资源类型的基础创建入口正在迁移中');
}

function handleEdit(record: any) {
  const resourceType = record.resourceType || record.resource_type || record.type;

  if (resourceType === 'knowledge' || resourceType === 'document' || resourceType === 'faq') {
    editRef.value.openModal(record);
    return;
  }
  if (resourceType === 'prompt') {
    promptEditRef.value.openModal(record);
    return;
  }
  if (resourceType === 'plugin') {
    router.push({ path: '/mindcore/library/plugin', query: { id: record.id } });
    return;
  }
  if (resourceType === 'workflow') {
    router.push({ path: '/mindcore/library/workflow', query: { id: record.id } });
    return;
  }
  if (resourceType === 'database') {
    databaseEditRef.value.openModal(record);
    return;
  }
  if (resourceType === 'memory') {
    memoryEditRef.value.openModal(record);
    return;
  }
  if (isMetadataResourceType(resourceType)) {
    toast.info('该资源类型正在迁移中，暂不可用');
    return;
  }
  toast.info('该资源类型的编辑功能正在迁移中');
}

function handleDelete(record: any) {
  const resourceType = record.resourceType || record.resource_type || record.type;
  const id = record.id;

  // 根据资源类型调用对应的删除 API
  if (resourceType === 'workflow') {
    DeleteWorkflow(id).then(() => reload());
  } else if (resourceType === 'knowledge') {
    DeleteKnowledge(id).then(() => reload());
  } else if (resourceType === 'prompt') {
    DeletePrompt(id).then(() => reload());
  } else if (resourceType === 'plugin') {
    DeletePlugin(id).then(() => reload());
  } else if (resourceType === 'database') {
    DeleteDatabase(id).then(() => reload());
  } else if (resourceType === 'memory') {
    DeleteMemoryVariable(id).then(() => reload());
  } else {
    toast.error('该资源类型暂不支持删除');
  }
}

function handleRowClick(item: any) {
  const resourceType = item.resourceType || item.resource_type;
  const detailConfig = resourceDetailRoutes[resourceType];

  if (!detailConfig || !detailConfig.path) {
    if (resourceType === 'conversation_flow') {
      router.push({ path: '/mindcore/library/workflow', query: { id: item.id, mode: 'chatflow' } });
      return;
    }
    if (resourceType === 'memory') {
      memoryEditRef.value.openModal(item);
      return;
    }
    if (isMetadataResourceType(resourceType)) {
      toast.info('该资源类型正在迁移中，暂不可用');
      return;
    }
    toast.info('该资源类型的详情页面正在迁移中');
    return;
  }
  router.push({
    path: detailConfig.path,
    query: { [detailConfig.queryParam]: item.id },
  });
}

function isMetadataResourceType(type: string): type is MetadataResourceType {
  return type === 'conversation_flow' || type === 'card' || type === 'voice';
}
</script>
