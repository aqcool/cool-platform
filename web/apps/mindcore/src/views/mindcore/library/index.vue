<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div class="min-w-0">
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">
          {{ props.mode === "knowledge" ? "知识管理" : "能力管理" }}
        </h1>
        <p class="mt-1 text-[13px] text-muted-foreground">
          {{
            props.mode === "knowledge"
              ? "组织可检索的业务知识内容与多模态分块"
              : "编排可复用的工作流、插件、数据库、提示词与技能"
          }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="w-56 sm:w-64">
          <SearchBar
            v-model="searchParams.name"
            :placeholder="`搜索${activeTabMeta.label}`"
            @search="reloadTable"
          />
        </div>
        <Button
          v-if="activeResourceTab === 'skill'"
          variant="outline"
          size="sm"
          class="h-9 shrink-0 gap-1.5 rounded-xl border-[var(--hairline)] bg-surface px-3.5 text-xs font-medium hover:bg-surface-hover"
          @click="handleImportSkill"
        >
          <Upload class="size-3.5" />
          离线导入
        </Button>
      </div>
    </header>

    <div
      v-if="displayedResourceTabs.length > 0"
      class="shrink-0 border-b border-[var(--hairline)]"
    >
      <Tabs :model-value="activeResourceTab">
        <TabsList class="-mb-px h-10 max-w-full justify-start gap-6 overflow-x-auto rounded-none bg-transparent p-0">
          <TabsTrigger
            v-for="tab in displayedResourceTabs"
            :key="tab.type"
            :value="tab.type"
            data-kubai-trigger
            class="h-full flex-none gap-1.5 rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            @click="handleTabChange(tab.type)"
          >
            <component
              :is="tab.icon"
              :size="16"
              :active="activeResourceTab === tab.type"
              surface="canvas"
            />
            {{ tab.label }}
          </TabsTrigger>
        </TabsList>
      </Tabs>
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto">
      <div
        v-if="loading"
        class="flex min-h-full items-center justify-center rounded-2xl bg-surface/65 shadow-[var(--card-shadow)]"
      >
        <div class="text-center">
          <Spinner class="mx-auto size-6" />
          <p class="mt-3 text-xs text-muted-foreground">正在加载{{ activeTabMeta.label }}</p>
        </div>
      </div>

      <section
        v-else-if="!dataList.length"
        class="flex min-h-full items-center justify-center rounded-2xl border border-dashed border-border/70 bg-surface/55 px-6 py-12"
      >
        <div class="max-w-sm text-center">
          <div data-kubai-trigger class="relative mx-auto mb-5 flex size-20 items-center justify-center">
            <div
              aria-hidden="true"
              class="absolute inset-0 rounded-[22px] bg-surface shadow-[var(--card-shadow)]"
            />
            <WorkflowIconBadge
              :icon="activeTabMeta.icon"
              :tone="activeTabMeta.tone"
              size="lg"
              class="relative"
            />
          </div>
          <h2 class="text-base font-semibold text-foreground">
            {{ hasSearch ? `没有找到相关${activeTabMeta.label}` : `还没有${activeTabMeta.label}` }}
          </h2>
          <p class="mx-auto mt-2 max-w-xs text-xs leading-5 text-muted-foreground">
            {{
              hasSearch
                ? "换个关键词试试，或清空搜索查看全部资产。"
                : activeTabMeta.emptyDescription
            }}
          </p>
          <div class="mt-5 flex flex-wrap justify-center gap-2">
            <Button v-if="hasSearch" variant="outline" class="h-9 rounded-xl" @click="clearSearch">
              清空搜索
            </Button>
            <template v-else>
              <Button
                v-if="activeResourceTab === 'skill'"
                variant="outline"
                class="h-9 gap-1.5 rounded-xl border-[var(--hairline)] bg-surface px-4 hover:bg-surface-hover"
                @click="handleImportSkill"
              >
                <Upload class="size-4" />
                离线导入
              </Button>
              <Button
                data-kubai-trigger
                class="h-9 gap-1.5 rounded-xl px-4 shadow-sm"
                @click="handleCreateResource(activeResourceTab)"
              >
                <KubaiIcon name="plus" :size="16" surface="surface" />
                新建{{ activeTabMeta.label }}
              </Button>
            </template>
          </div>
        </div>
      </section>

      <section v-else class="grid grid-cols-1 gap-4 pb-2 md:grid-cols-2 xl:grid-cols-3">
        <button
          type="button"
          data-kubai-trigger
          class="group flex min-h-44 flex-col items-center justify-center gap-2.5 rounded-2xl bg-surface p-4 text-muted-foreground shadow-[var(--card-shadow)] transition-all duration-200 hover:-translate-y-0.5 hover:text-foreground hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring motion-reduce:transform-none motion-reduce:transition-none"
          @click="handleCreateResource(activeResourceTab)"
        >
          <span
            class="flex size-10 items-center justify-center rounded-xl bg-canvas text-muted-foreground transition-colors group-hover:bg-accent-soft group-hover:text-pill-active-icon"
          >
            <KubaiIcon name="plus" :size="18" surface="canvas" />
          </span>
          <span class="text-sm font-medium">新建</span>
        </button>

        <Card
          v-for="item in dataList"
          :key="item.id"
          data-kubai-trigger
          class="group gap-0 overflow-hidden rounded-2xl border-0 bg-surface py-0 shadow-[var(--card-shadow)] transition-all duration-200 hover:-translate-y-0.5 hover:shadow-[var(--card-shadow-hover)] motion-reduce:transform-none motion-reduce:transition-none"
        >
          <div
            class="flex min-h-36 flex-1 cursor-pointer flex-col rounded-t-2xl focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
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
            class="mt-auto justify-between border-t border-[var(--hairline)] bg-surface-hover/40 px-3 py-1.5"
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
                data-kubai-trigger
                class="text-muted-foreground hover:bg-destructive/10 hover:text-destructive"
                title="删除"
                aria-label="删除"
                @click="handleDelete(item)"
              >
                <KubaiIcon name="trash" :size="15" surface="surface" />
              </Button>
            </div>
          </CardFooter>
        </Card>
      </section>
    </div>

    <div
      v-if="!loading && total > 0"
      class="flex shrink-0 flex-col gap-3 rounded-2xl border-0 bg-surface px-4 py-2.5 shadow-[var(--card-shadow)] sm:flex-row sm:items-center sm:justify-between"
    >
      <div class="flex items-center gap-3">
        <span class="text-xs text-muted-foreground">共 {{ total }} 条</span>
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
          <span class="text-xs text-muted-foreground">跳至</span>
          <NumberField v-model="jumpPage" :min="1" :max="totalPages" class="h-8 w-16">
            <NumberFieldInput class="text-center" @keyup.enter="handleJumpPage" />
          </NumberField>
          <span class="text-xs text-muted-foreground">页</span>
        </div>
      </div>
    </div>

    <PluginEditDialog ref="pluginEditRef" @reload-table="reloadTable" />
    <DatabaseEditDialog ref="databaseEditRef" @reload-table="reloadTable" />
    <SkillImportDialog ref="skillImportRef" @reload-table="reloadTable" />
  </div>
</template>

<script lang="ts" setup>
import { ref, reactive, computed, watch, onActivated } from "vue";
import { useRouter, useRoute } from "vue-router";
import { toast } from "vue-sonner";
import { ListWorkflows, DeleteWorkflow } from "@cool/api/mindcore/v1/workflow";
import { ListKnowledges, DeleteKnowledge } from "@cool/api/mindcore/v1/knowledge";
import { ListPlugins, DeletePlugin } from "@cool/api/mindcore/v1/plugin";
import { ListDatabases, DeleteDatabase } from "@cool/api/mindcore/v1/database";
import { ListPromptTemplates, DeletePromptTemplate } from "@cool/api/mindcore/v1/prompt-template";
import { ListSkills, DeleteSkill } from "@cool/api/mindcore/v1/skill";
import { SearchBar } from "@/views/mindcore/shared/components";
import { useMindcorePagination } from "@/views/mindcore/shared/composables";
import { useConfirm } from "@cool/shared/composables/useConfirm";
import WorkflowIconBadge from "@/components/workflow-editor/WorkflowIconBadge.vue";

import PluginEditDialog from "./components/PluginEditDialog.vue";
import DatabaseEditDialog from "./components/DatabaseEditDialog.vue";
import SkillImportDialog from "./components/SkillImportDialog.vue";

import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@cool/ui/components/ui/card";
import { NumberField, NumberFieldInput } from "@cool/ui/components/ui/number-field";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Tabs, TabsList, TabsTrigger } from "@cool/ui/components/ui/tabs";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import {
  Pagination,
  PaginationContent,
  PaginationEllipsis,
  PaginationItem,
  PaginationNext,
  PaginationPrevious,
} from "@cool/ui/components/ui/pagination";
import {
  Activity,
  ChevronLeft,
  ChevronRight,
  Upload,
} from "lucide-vue-next";
import { createKubaiIcon, KubaiIcon } from "@cool/shared/components/kubai-icons";

const workflowIcon = createKubaiIcon("workflow");
const plugIcon = createKubaiIcon("plug");
const bookOpenIcon = createKubaiIcon("book-open");
const databaseIcon = createKubaiIcon("database");
const promptTemplateIcon = createKubaiIcon("text-cursor-input");
const skillIcon = createKubaiIcon("sparkles");
const tableIcon = createKubaiIcon("table");
const rowsIcon = createKubaiIcon("rows");
const cubeIcon = createKubaiIcon("cube");
const archiveIcon = createKubaiIcon("archive");

const props = withDefaults(
  defineProps<{
    mode?: "knowledge" | "tools";
  }>(),
  {
    mode: "tools",
  }
);

const router = useRouter();
const route = useRoute();
const confirm = useConfirm();
const pluginEditRef = ref();
const databaseEditRef = ref();
const skillImportRef = ref();

const searchParams = reactive({
  name: "",
  type: null as string | null,
});

type ResourceType = "plugin" | "workflow" | "knowledge" | "database" | "prompt_template" | "skill";

const resourceTabs = [
  {
    type: "workflow",
    label: "工作流",
    icon: workflowIcon,
    description: "编排模型、工具与数据处理流程",
    emptyDescription: "创建第一个工作流，把模型、工具和业务数据连接成可运行的流程。",
    tone: "border-indigo-200/90 bg-indigo-50 text-indigo-700 dark:border-indigo-800 dark:bg-indigo-950/70 dark:text-indigo-300",
  },
  {
    type: "plugin",
    label: "插件",
    icon: plugIcon,
    description: "连接外部系统与业务服务",
    emptyDescription: "创建插件，将已有接口封装成 Agent 和工作流可以调用的工具。",
    tone: "border-orange-200/90 bg-orange-50 text-orange-700 dark:border-orange-800 dark:bg-orange-950/70 dark:text-orange-300",
  },
  {
    type: "knowledge",
    label: "知识库",
    icon: bookOpenIcon,
    description: "组织可检索的业务知识内容",
    emptyDescription: "新建知识库并导入资料，为问答和工作流提供可靠的上下文。",
    tone: "border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950/70 dark:text-amber-300",
  },
  {
    type: "database",
    label: "数据库",
    icon: databaseIcon,
    description: "管理结构化业务数据连接",
    emptyDescription: "连接一个数据库，让工作流能够安全地查询和更新结构化数据。",
    tone: "border-cyan-200/90 bg-cyan-50 text-cyan-700 dark:border-cyan-800 dark:bg-cyan-950/70 dark:text-cyan-300",
  },
  {
    type: "prompt_template",
    label: "提示词",
    icon: promptTemplateIcon,
    description: "沉淀可复用的提示词模板",
    emptyDescription: "创建提示词模板，统一模型指令并在不同流程中重复使用。",
    tone: "border-violet-200/90 bg-violet-50 text-violet-700 dark:border-violet-800 dark:bg-violet-950/70 dark:text-violet-300",
  },
  {
    type: "skill",
    label: "技能",
    icon: skillIcon,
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
const displayedResourceTabs = computed(() =>
  props.mode === "knowledge" ? [] : resourceTabs.filter((tab) => tab.type !== "knowledge")
);

function normalizeResourceTab(tab: unknown): ResourceType {
  if (props.mode === "knowledge") return "knowledge";
  return visibleResourceTabTypes.has(tab as ResourceType) && tab !== "knowledge"
    ? (tab as ResourceType)
    : "workflow";
}

function resolveRecordResourceType(record: any): ResourceType {
  const rawType =
    record.resourceType || record.resource_type || record.type || activeResourceTab.value;
  return visibleResourceTabTypes.has(rawType as ResourceType)
    ? (rawType as ResourceType)
    : activeResourceTab.value;
}

const activeResourceTab = ref<ResourceType>(normalizeResourceTab(route.query.tab));

watch(
  [() => props.mode, () => route.query.tab],
  ([mode, rawTab]) => {
    // 知识管理已拆分为独立一级菜单，旧带 tab=knowledge 的能力库链接自动重定向过去
    if (mode === "tools" && rawTab === "knowledge") {
      router.replace({ path: "/mindcore/knowledge" });
      return;
    }
    const nextTab = normalizeResourceTab(rawTab);
    if (activeResourceTab.value !== nextTab) {
      activeResourceTab.value = nextTab;
    }
  },
  { immediate: true }
);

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
  { type: "workflow", label: "工作流", icon: workflowIcon, route: "/mindcore/library/workflow" },
  { type: "plugin", label: "插件", icon: plugIcon, route: null, modal: "plugin" },
  { type: "knowledge", label: "知识库", icon: bookOpenIcon, route: "/mindcore/knowledge/new" },
  { type: "database", label: "数据库", icon: databaseIcon, route: null, modal: "database" },
  {
    type: "prompt_template",
    label: "提示词",
    icon: promptTemplateIcon,
    route: "/mindcore/library/prompt-template",
  },
  {
    type: "skill",
    label: "技能",
    icon: skillIcon,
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
  plugin: plugIcon,
  workflow: workflowIcon,
  knowledge: bookOpenIcon,
  database: databaseIcon,
  prompt_template: promptTemplateIcon,
  skill: skillIcon,
};

const resourceToneMap = Object.fromEntries(resourceTabs.map((tab) => [tab.type, tab.tone]));

const databaseIconMap: Record<string, any> = {
  database: databaseIcon,
  table: tableIcon,
  rows: rowsIcon,
  boxes: cubeIcon,
  archive: archiveIcon,
};

function getResourceIcon(type: string, iconUri?: string): any {
  if (type === "database" && iconUri) return databaseIconMap[iconUri] || databaseIcon;
  return resourceIconMap[type] || bookOpenIcon;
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

let hasActivatedOnce = false;
onActivated(() => {
  if (!hasActivatedOnce) {
    hasActivatedOnce = true;
    return;
  }
  reload();
});

function handleImportSkill() {
  skillImportRef.value?.openModal();
}

function handleCreateResource(type: ResourceType) {
  const option = resourceCreateOptions.find((opt) => opt.type === type);

  switch (option?.type) {
    case "workflow":
      router.push("/mindcore/library/workflow");
      return;
    case "knowledge":
      router.push("/mindcore/knowledge/new");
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
