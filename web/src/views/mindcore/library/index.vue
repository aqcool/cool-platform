<template>
  <div class="flex h-full min-h-0 flex-col gap-4 overflow-hidden">
    <section
      class="relative shrink-0 overflow-hidden rounded-2xl border border-slate-200/80 bg-white px-5 py-4 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-slate-800 dark:bg-slate-950"
    >
      <div
        aria-hidden="true"
        class="absolute -right-10 -top-14 size-40 rounded-full bg-indigo-100/60 blur-3xl dark:bg-indigo-950/40"
      />
      <div
        aria-hidden="true"
        class="absolute right-24 top-8 size-1.5 rounded-full bg-indigo-400/50 shadow-[32px_-14px_0_-1px_rgba(99,102,241,0.3),58px_18px_0_-1px_rgba(14,165,233,0.25)]"
      />

      <div class="relative flex flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
        <div class="flex min-w-0 items-center gap-3.5">
          <WorkflowIconBadge :icon="activeTabMeta.icon" :tone="activeTabMeta.tone" size="lg" />
          <div class="min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="text-xl font-semibold tracking-tight text-slate-950 dark:text-slate-50">
                AI 资产库
              </h1>
              <Badge
                variant="secondary"
                class="h-5 rounded-md px-1.5 text-[10px] font-normal tabular-nums"
              >
                {{ total }} 个{{ activeTabMeta.label }}
              </Badge>
            </div>
            <p class="mt-1 text-xs leading-5 text-slate-500 dark:text-slate-400">
              {{ activeTabMeta.description }}，集中沉淀可复用的 AI 能力
            </p>
          </div>
        </div>

        <Button
          variant="outline"
          class="h-9 shrink-0 gap-2 rounded-lg bg-white/70 shadow-sm dark:bg-slate-950/70"
          @click="router.push('/mindcore/evaluation')"
        >
          <Activity class="size-4 text-indigo-600" />
          评测中心
        </Button>
      </div>
    </section>

    <section
      class="shrink-0 rounded-xl border border-slate-200/80 bg-white p-2 shadow-[0_1px_2px_rgba(15,23,42,0.03)] dark:border-slate-800 dark:bg-slate-950"
    >
      <div class="flex flex-col gap-2 xl:flex-row xl:items-center">
        <Tabs :model-value="activeResourceTab" class="min-w-0 flex-1">
          <TabsList
            class="h-auto max-w-full justify-start gap-1 overflow-x-auto bg-transparent p-0"
          >
            <TabsTrigger
              v-for="tab in resourceTabs"
              :key="tab.type"
              :value="tab.type"
              class="h-9 flex-none rounded-lg px-3 text-xs text-slate-500 data-[state=active]:bg-slate-100 data-[state=active]:text-slate-950 data-[state=active]:shadow-none dark:text-slate-400 dark:data-[state=active]:bg-slate-800 dark:data-[state=active]:text-slate-50"
              @click="handleTabChange(tab.type)"
            >
              <component :is="tab.icon" class="size-3.5" :stroke-width="1.9" />
              {{ tab.label }}
            </TabsTrigger>
          </TabsList>
        </Tabs>

        <div class="flex min-w-0 items-center gap-2 xl:ml-auto">
          <div class="min-w-0 flex-1 xl:w-64 xl:flex-none">
            <SearchBar
              v-model="searchParams.name"
              :placeholder="`搜索${activeTabMeta.label}`"
              @search="reloadTable"
            />
          </div>
          <Button
            class="h-9 shrink-0 gap-1.5 rounded-lg px-3 shadow-sm"
            @click="handleCreateResource(activeResourceTab)"
          >
            <Plus class="size-4" />
            新建{{ activeTabMeta.label }}
          </Button>
        </div>
      </div>
    </section>

    <div class="min-h-0 flex-1 overflow-y-auto rounded-xl">
      <div
        v-if="loading"
        class="flex min-h-full items-center justify-center rounded-xl border border-slate-200/70 bg-white/70 dark:border-slate-800 dark:bg-slate-950/70"
      >
        <div class="text-center">
          <Spinner class="mx-auto size-6" />
          <p class="mt-3 text-xs text-muted-foreground">正在加载{{ activeTabMeta.label }}</p>
        </div>
      </div>

      <section
        v-else-if="!dataList.length"
        class="flex min-h-full items-center justify-center rounded-xl border border-dashed border-slate-200 bg-slate-50/55 px-6 py-12 dark:border-slate-800 dark:bg-slate-950/45"
      >
        <div class="max-w-sm text-center">
          <div class="relative mx-auto mb-5 flex size-20 items-center justify-center">
            <div
              aria-hidden="true"
              class="absolute inset-0 rounded-[22px] border border-slate-200 bg-white shadow-sm dark:border-slate-800 dark:bg-slate-900"
            />
            <div
              aria-hidden="true"
              class="absolute -left-1 top-3 size-2 rounded-full bg-indigo-200 ring-4 ring-indigo-50 dark:bg-indigo-700 dark:ring-indigo-950"
            />
            <div
              aria-hidden="true"
              class="absolute -right-1 bottom-4 size-1.5 rounded-full bg-sky-300 ring-4 ring-sky-50 dark:bg-sky-700 dark:ring-sky-950"
            />
            <WorkflowIconBadge
              :icon="activeTabMeta.icon"
              :tone="activeTabMeta.tone"
              size="lg"
              class="relative"
            />
          </div>
          <h2 class="text-base font-semibold text-slate-950 dark:text-slate-50">
            {{ hasSearch ? `没有找到相关${activeTabMeta.label}` : `还没有${activeTabMeta.label}` }}
          </h2>
          <p class="mx-auto mt-2 max-w-xs text-xs leading-5 text-slate-500 dark:text-slate-400">
            {{
              hasSearch
                ? "换个关键词试试，或清空搜索查看全部资产。"
                : activeTabMeta.emptyDescription
            }}
          </p>
          <div class="mt-5 flex justify-center">
            <Button v-if="hasSearch" variant="outline" class="h-9" @click="clearSearch">
              清空搜索
            </Button>
            <Button
              v-else
              class="h-9 gap-1.5 rounded-lg px-4 shadow-sm"
              @click="handleCreateResource(activeResourceTab)"
            >
              <Plus class="size-4" />
              新建{{ activeTabMeta.label }}
            </Button>
          </div>
        </div>
      </section>

      <section v-else class="grid grid-cols-1 gap-4 pb-1 md:grid-cols-2 xl:grid-cols-3">
        <Card
          v-for="item in dataList"
          :key="item.id"
          class="group gap-0 overflow-hidden border-slate-200/80 py-0 shadow-[0_1px_2px_rgba(15,23,42,0.04)] transition-[border-color,box-shadow,transform] duration-200 hover:-translate-y-0.5 hover:border-slate-300 hover:shadow-[0_10px_24px_rgba(15,23,42,0.08)] motion-reduce:transform-none motion-reduce:transition-none dark:border-slate-800"
        >
          <div
            class="flex min-h-36 flex-1 cursor-pointer flex-col rounded-t-xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
            role="button"
            tabindex="0"
            @click="handleRowClick(item)"
            @keydown.enter="handleRowClick(item)"
            @keydown.space.prevent="handleRowClick(item)"
          >
            <CardHeader class="gap-3 px-4 pb-2 pt-4">
              <div class="flex items-start justify-between gap-3">
                <WorkflowIconBadge
                  :icon="getResourceIcon(item.resourceType || item.type, item.icon_uri)"
                  :tone="getResourceTone(item.resourceType || item.type)"
                  size="md"
                  interactive
                />
                <Badge
                  variant="outline"
                  class="shrink-0 rounded-md font-normal"
                  :class="getAssetStatus(item).class"
                >
                  {{ getAssetStatus(item).label }}
                </Badge>
              </div>
              <div>
                <CardTitle class="truncate text-sm leading-5" :title="item.name || '未命名'">
                  {{ item.name || "未命名" }}
                </CardTitle>
                <p class="mt-0.5 text-[10px] text-muted-foreground">
                  {{ activeTabMeta.label }}资产
                </p>
              </div>
            </CardHeader>

            <CardContent class="min-h-12 px-4 pb-3">
              <CardDescription
                class="line-clamp-2 text-xs leading-5"
                :title="getResourceDescription(item)"
              >
                {{ getResourceDescription(item) || `点击打开并配置${activeTabMeta.label}` }}
              </CardDescription>
            </CardContent>
          </div>

          <CardFooter
            class="mt-auto justify-between border-t border-border/60 bg-muted/20 px-3 py-1.5"
            @click.stop
          >
            <span class="text-[10px] text-muted-foreground">点击卡片打开</span>
            <div class="flex items-center gap-1">
              <Button
                v-if="activeResourceTab !== 'database'"
                variant="ghost"
                size="icon-sm"
                class="text-muted-foreground hover:text-foreground"
                title="查看运行记录"
                aria-label="查看运行记录"
                @click="handleOpenRunRecord(item)"
              >
                <Activity />
              </Button>
              <Button
                variant="ghost"
                size="icon-sm"
                class="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                title="删除"
                aria-label="删除"
                @click="handleDelete(item)"
              >
                <Trash2 />
              </Button>
            </div>
          </CardFooter>
        </Card>
      </section>
    </div>

    <div
      v-if="!loading && total > 0"
      class="flex shrink-0 flex-col gap-3 rounded-xl border border-slate-200/80 bg-white px-3 py-2 sm:flex-row sm:items-center sm:justify-between dark:border-slate-800 dark:bg-slate-950"
    >
      <div class="flex items-center gap-3">
        <span class="text-xs text-slate-500">共 {{ total }} 条</span>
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
      <div class="flex items-center gap-3">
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
        <div class="hidden shrink-0 items-center gap-2 whitespace-nowrap lg:flex">
          <span class="text-xs text-slate-500">跳至</span>
          <NumberField v-model="jumpPage" :min="1" :max="totalPages" class="h-8 w-16">
            <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
          </NumberField>
          <span class="text-xs text-slate-500">页</span>
        </div>
      </div>
    </div>

    <Edit ref="editRef" @reload-table="reloadTable" />
    <PluginEditDialog ref="pluginEditRef" @reload-table="reloadTable" />
    <DatabaseEditDialog ref="databaseEditRef" @reload-table="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch } from "vue";
import { useRouter, useRoute } from "vue-router";
import { toast } from "vue-sonner";
import { ListWorkflows, DeleteWorkflow } from "@/api/mindcore/v1/workflow";
import { ListKnowledges, DeleteKnowledge } from "@/api/mindcore/v1/knowledge";
import { ListPlugins, DeletePlugin } from "@/api/mindcore/v1/plugin";
import { ListDatabases, DeleteDatabase } from "@/api/mindcore/v1/database";
import { ListPromptTemplates, DeletePromptTemplate } from "@/api/mindcore/v1/prompt-template";
import { ListSkills, DeleteSkill } from "@/api/mindcore/v1/skill";
import { SearchBar } from "@/views/mindcore/shared/components";
import { useMindcorePagination } from "@/views/mindcore/shared/composables";
import { useConfirm } from "@/composables/useConfirm";
import WorkflowIconBadge from "@/components/workflow-editor/WorkflowIconBadge.vue";

import Edit from "./components/KnowledgeEditDialog.vue";
import PluginEditDialog from "./components/PluginEditDialog.vue";
import DatabaseEditDialog from "./components/DatabaseEditDialog.vue";

import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { NumberField, NumberFieldInput } from "@/components/ui/number-field";
import { Spinner } from "@/components/ui/spinner";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from "@/components/ui/pagination";
import {
  Activity,
  Plus,
  Trash2,
  ChevronLeft,
  ChevronRight,
  Plug,
  BookOpen,
  Database,
  TableProperties,
  Rows3,
  Boxes,
  Archive,
  Workflow,
  Sparkles,
  TextCursorInput,
} from "lucide-vue-next";

const router = useRouter();
const route = useRoute();
const confirm = useConfirm();
const editRef = ref();
const pluginEditRef = ref();
const databaseEditRef = ref();

const searchParams = reactive({
  name: "",
  type: null as string | null,
});

type ResourceType = "plugin" | "workflow" | "knowledge" | "database" | "prompt_template" | "skill";

const resourceTabs = [
  {
    type: "workflow",
    label: "工作流",
    icon: Workflow,
    description: "编排模型、工具与数据处理流程",
    emptyDescription: "创建第一个工作流，把模型、工具和业务数据连接成可运行的流程。",
    tone: "border-indigo-200/90 bg-indigo-50 text-indigo-700 dark:border-indigo-800 dark:bg-indigo-950/70 dark:text-indigo-300",
  },
  {
    type: "plugin",
    label: "插件",
    icon: Plug,
    description: "连接外部系统与业务服务",
    emptyDescription: "创建插件，将已有接口封装成 Agent 和工作流可以调用的工具。",
    tone: "border-orange-200/90 bg-orange-50 text-orange-700 dark:border-orange-800 dark:bg-orange-950/70 dark:text-orange-300",
  },
  {
    type: "knowledge",
    label: "知识库",
    icon: BookOpen,
    description: "组织可检索的业务知识内容",
    emptyDescription: "新建知识库并导入资料，为问答和工作流提供可靠的上下文。",
    tone: "border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950/70 dark:text-amber-300",
  },
  {
    type: "database",
    label: "数据库",
    icon: Database,
    description: "管理结构化业务数据连接",
    emptyDescription: "连接一个数据库，让工作流能够安全地查询和更新结构化数据。",
    tone: "border-cyan-200/90 bg-cyan-50 text-cyan-700 dark:border-cyan-800 dark:bg-cyan-950/70 dark:text-cyan-300",
  },
  {
    type: "prompt_template",
    label: "提示词",
    icon: TextCursorInput,
    description: "沉淀可复用的提示词模板",
    emptyDescription: "创建提示词模板，统一模型指令并在不同流程中重复使用。",
    tone: "border-violet-200/90 bg-violet-50 text-violet-700 dark:border-violet-800 dark:bg-violet-950/70 dark:text-violet-300",
  },
  {
    type: "skill",
    label: "技能",
    icon: Sparkles,
    description: "封装可组合的智能能力",
    emptyDescription: "创建技能，把稳定的操作方法封装成 Agent 可加载的能力。",
    tone: "border-rose-200/90 bg-rose-50 text-rose-700 dark:border-rose-800 dark:bg-rose-950/70 dark:text-rose-300",
  },
] satisfies Array<{
  type: ResourceType;
  label: string;
  icon: any;
  description: string;
  emptyDescription: string;
  tone: string;
}>;

const visibleResourceTabTypes = new Set<ResourceType>(resourceTabs.map((tab) => tab.type));

function normalizeResourceTab(tab: unknown): ResourceType {
  return visibleResourceTabTypes.has(tab as ResourceType) ? (tab as ResourceType) : "workflow";
}

function resolveRecordResourceType(record: any): ResourceType {
  const rawType =
    record.resourceType || record.resource_type || record.type || activeResourceTab.value;
  return visibleResourceTabTypes.has(rawType as ResourceType)
    ? (rawType as ResourceType)
    : activeResourceTab.value;
}

const activeResourceTab = ref<ResourceType>(normalizeResourceTab(route.query.tab));

const activeTabMeta = computed(
  () => resourceTabs.find((tab) => tab.type === activeResourceTab.value) || resourceTabs[0]
);
const hasSearch = computed(() => Boolean(searchParams.name.trim()));

function escapeAIPString(value: string) {
  return value.replace(/\\/g, "\\\\").replace(/"/g, '\\"');
}

const listFilter = computed(() => {
  const filters: string[] = [];
  const keyword = searchParams.name.trim();
  if (keyword) {
    filters.push(`name~"${escapeAIPString(keyword)}"`);
  }
  return filters.length > 0 ? filters.join(" AND ") : undefined;
});

function resolveListMethod(currentPage: number, currentPageSize: number) {
  const params = {
    page: currentPage,
    page_size: currentPageSize,
    filter: listFilter.value,
  };
  const tab = activeResourceTab.value;

  switch (tab) {
    case "workflow":
      return ListWorkflows(params);
    case "knowledge":
      return ListKnowledges(params);
    case "plugin":
      return ListPlugins(params);
    case "database":
      return ListDatabases(params);
    case "prompt_template":
      return ListPromptTemplates(params);
    case "skill":
      return ListSkills(params);
    default:
      return ListPlugins({ page: 1, page_size: 1, filter: "id=-1" });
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
      return (res.items || []).map((item: any) => Object.assign({}, item, { resourceType: tab }));
    },
    total: (res) => Number(res.total || 0),
    watchingStates: [activeResourceTab, listFilter],
  }
);

const jumpPage = ref(1);

watch(page, (value) => {
  jumpPage.value = value;
});

const resourceCreateOptions = [
  { type: "workflow", label: "工作流", icon: Workflow, route: "/mindcore/library/workflow" },
  { type: "plugin", label: "插件", icon: Plug, route: null, modal: "plugin" },
  { type: "knowledge", label: "知识库", icon: BookOpen, route: null, modal: "knowledge" },
  { type: "database", label: "数据库", icon: Database, route: null, modal: "database" },
  {
    type: "prompt_template",
    label: "提示词",
    icon: TextCursorInput,
    route: "/mindcore/library/prompt-template",
  },
  {
    type: "skill",
    label: "技能",
    icon: Sparkles,
    route: "/mindcore/library/skill",
  },
] satisfies Array<{
  type: ResourceType;
  label: string;
  icon: any;
  route: string | null;
  modal?: string;
}>;

const resourceDetailRoutes: Record<ResourceType, { path: string; queryParam: string }> = {
  workflow: { path: "/mindcore/library/workflow", queryParam: "id" },
  knowledge: { path: "/mindcore/library/knowledge", queryParam: "id" },
  plugin: { path: "/mindcore/library/plugin", queryParam: "id" },
  database: { path: "/mindcore/library/database", queryParam: "id" },
  prompt_template: { path: "/mindcore/library/prompt-template", queryParam: "id" },
  skill: { path: "/mindcore/library/skill", queryParam: "id" },
};

const resourceIconMap: Record<string, any> = {
  plugin: Plug,
  workflow: Workflow,
  knowledge: BookOpen,
  database: Database,
  prompt_template: TextCursorInput,
  skill: Sparkles,
};

const resourceToneMap = Object.fromEntries(resourceTabs.map((tab) => [tab.type, tab.tone]));

const databaseIconMap: Record<string, any> = {
  database: Database,
  table: TableProperties,
  rows: Rows3,
  boxes: Boxes,
  archive: Archive,
};

function getResourceIcon(type: string, iconUri?: string): any {
  if (type === "database" && iconUri) return databaseIconMap[iconUri] || Database;
  return resourceIconMap[type] || BookOpen;
}

function getResourceTone(type: string) {
  return (
    resourceToneMap[type] ||
    "border-slate-200 bg-slate-50 text-slate-700 dark:border-slate-700 dark:bg-slate-800 dark:text-slate-300"
  );
}

function getResourceDescription(item: any) {
  if (activeResourceTab.value === "prompt_template") return item.content || "";
  if (activeResourceTab.value === "database") return item.table_desc || "";
  return item.description || "";
}

function getAssetStatus(record: any) {
  const rawStatus = record.status;
  const normalizedStatus = typeof rawStatus === "string" ? rawStatus.toUpperCase() : rawStatus;
  const enabled =
    Number(normalizedStatus) === 1 ||
    normalizedStatus === "ACTIVE" ||
    normalizedStatus === "ENABLED" ||
    (typeof normalizedStatus === "string" &&
      (normalizedStatus.endsWith("_ACTIVE") || normalizedStatus.endsWith("_ENABLED")));

  return enabled
    ? {
        label: "启用",
        class: "border-emerald-200 bg-emerald-50 text-emerald-700",
      }
    : {
        label: "停用",
        class: "border-border bg-muted text-muted-foreground",
      };
}

function getResourceRunSource(record: any): string {
  const resourceType = resolveRecordResourceType(record);
  switch (resourceType) {
    case "workflow":
      return "workflow_execution";
    case "plugin":
      return "tool_execution";
    case "knowledge":
      return "knowledge";
    case "database":
      return "database_query_log";
    default:
      return "runtime";
  }
}

function getResourceRunQuery(record: any) {
  const resourceType = resolveRecordResourceType(record);
  switch (resourceType) {
    case "workflow":
      return {
        audit_source: "workflow_execution",
        execution_id: record.last_execution_id || record.execution_id || undefined,
        workflow_id: record.id,
      };
    case "plugin":
      return {
        audit_source: "tool_execution",
        plugin_id: record.id,
      };
    case "knowledge":
      return {
        audit_source: "knowledge",
        knowledge_id: record.id,
      };
    case "database":
      return {
        audit_source: "database_query_log",
        database_id: record.id,
      };
    default:
      return {
        audit_source: getResourceRunSource(record),
      };
  }
}

function handleTabChange(tabType: string) {
  const nextTab = normalizeResourceTab(tabType);
  activeResourceTab.value = nextTab;
  router.replace({ query: { ...route.query, tab: nextTab } });
}

function reloadTable() {
  page.value = 1;
  reload();
}

function clearSearch() {
  searchParams.name = "";
  page.value = 1;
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
  const option = resourceCreateOptions.find((opt) => opt.type === type);

  switch (option?.type) {
    case "workflow":
      router.push("/mindcore/library/workflow");
      return;
    case "knowledge":
      addTable();
      return;
    case "plugin":
      pluginEditRef.value.openModal();
      return;
    case "database":
      databaseEditRef.value.openModal(null);
      return;
    case "prompt_template":
      router.push({ path: option.route! });
      return;
    case "skill":
      router.push({ path: option.route! });
      return;
  }
}

async function handleDelete(record: any) {
  const resourceType = resolveRecordResourceType(record);
  const id = record.id;
  const ok = await confirm.show({
    title: "确认删除资产",
    content: `确定要删除「${record.name || id}」吗？`,
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!ok) return;

  try {
    switch (resourceType) {
      case "workflow":
        await DeleteWorkflow(id);
        break;
      case "knowledge":
        await DeleteKnowledge(id);
        break;
      case "plugin":
        await DeletePlugin(id);
        break;
      case "database":
        await DeleteDatabase(id);
        break;
      case "prompt_template":
        await DeletePromptTemplate(id);
        break;
      case "skill":
        await DeleteSkill(id);
        break;
    }
    toast.success("已删除资产");
    reload();
  } catch (error: any) {
    toast.error(error?.message || "删除资产失败");
  }
}

function handleRowClick(item: any) {
  const resourceType = resolveRecordResourceType(item);
  const detailConfig = resourceDetailRoutes[resourceType];

  router.push({
    path: detailConfig.path,
    query: { [detailConfig.queryParam]: item.id },
  });
}

function handleOpenRunRecord(item: any) {
  if (resolveRecordResourceType(item) === "workflow") {
    router.push({ name: "WorkflowEdit", query: { id: String(item.id), run: "1" } });
    return;
  }
  router.push({
    path: "/mindcore/runtime",
    query: getResourceRunQuery(item),
  });
}
</script>
