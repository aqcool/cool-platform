<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">项目管理</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">
          设计、调试并发布智能体与应用能力
        </p>
      </div>
    </header>

    <div class="flex shrink-0 flex-col gap-3 sm:flex-row sm:items-center sm:justify-between">
      <div class="flex min-w-0 flex-1 flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center">
        <div class="flex shrink-0 items-center gap-2">
          <span class="whitespace-nowrap text-xs text-muted-foreground">状态</span>
          <Select v-model="selectedStatus" @update:model-value="handleFilterChange">
            <SelectTrigger
              class="h-9 w-28 rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
            >
              <SelectValue placeholder="全部" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部</SelectItem>
              <SelectItem value="1">启用</SelectItem>
              <SelectItem value="2">停用</SelectItem>
            </SelectContent>
          </Select>
        </div>

        <Button
          v-if="hasActiveFilters"
          variant="ghost"
          size="sm"
          class="h-9 shrink-0 rounded-xl"
          @click="handleClearFilter"
        >
          清空
        </Button>

        <SearchBar
          v-model="searchName"
          placeholder="搜索智能体..."
          class="w-full sm:w-72 lg:w-80"
          @search="handleSearch"
        />
      </div>
    </div>

    <div class="min-h-0 flex-1 overflow-hidden">
      <div class="flex h-full flex-col">
        <div class="flex-1 overflow-auto pb-2">
          <div v-if="loading" class="flex h-64 items-center justify-center">
            <Spinner class="h-8 w-8 text-muted-foreground" />
          </div>

          <div
            v-else-if="displayItems.length > 0"
            class="grid grid-cols-1 gap-3.5 md:grid-cols-2 xl:grid-cols-4"
          >
            <button
              type="button"
              data-kubai-trigger
              class="group flex min-h-[126px] flex-col items-center justify-center gap-2 rounded-2xl bg-surface p-4 text-muted-foreground shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:text-foreground hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
              @click="openCreateDialog"
            >
              <span
                class="flex size-9 items-center justify-center rounded-xl bg-canvas text-muted-foreground transition-colors group-hover:bg-accent-soft group-hover:text-pill-active-icon"
              >
                <KubaiIcon name="plus" :size="18" surface="canvas" />
              </span>
              <span class="text-sm font-medium">新建</span>
            </button>

            <Card
              v-for="item in displayItems"
              :key="item.id"
              data-kubai-trigger
              class="cursor-pointer gap-0 rounded-2xl border-0 bg-surface py-0 shadow-[var(--card-shadow)] transition-transform duration-150 hover:-translate-y-0.5"
              @click="openAgent(item)"
            >
              <CardHeader class="px-4 pt-4 pb-2">
                <div class="flex min-w-0 items-center gap-2.5">
                  <div
                    class="flex size-8 shrink-0 items-center justify-center overflow-hidden rounded-[9px] bg-accent-soft text-pill-active-icon"
                  >
                    <img
                      v-if="item.icon_uri"
                      :src="item.icon_uri"
                      :alt="item.name"
                      class="size-full object-cover"
                    />
                    <KubaiIcon v-else name="bot" :size="18" variant="solid-tint" surface="pill" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <div class="flex min-w-0 items-center gap-1.5">
                      <CardTitle class="truncate text-sm" :title="item.name">
                        {{ item.name }}
                      </CardTitle>
                      <Badge v-if="item.isDefault" variant="secondary" class="shrink-0">默认</Badge>
                    </div>
                    <CardDescription class="mt-0.5 flex items-center gap-1.5 text-xs">
                      <span>智能体</span>
                      <span aria-hidden="true">·</span>
                      <span>{{ item.runtimeModeLabel }}</span>
                    </CardDescription>
                  </div>
                </div>

                <CardAction @click.stop>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon-sm" aria-label="更多操作">
                        <Ellipsis />
                      </Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuGroup>
                        <DropdownMenuItem @click="openAgent(item)">
                          <ExternalLink data-icon="inline-start" />
                          打开
                        </DropdownMenuItem>
                        <DropdownMenuItem
                          v-if="item.isDefault || canSetDefault(item)"
                          data-kubai-trigger
                          @click="handleDefault(item)"
                        >
                          <KubaiIcon name="star" :size="15" surface="surface" />
                          {{ item.isDefault ? "取消默认" : "设为默认" }}
                        </DropdownMenuItem>
                        <DropdownMenuItem variant="destructive" data-kubai-trigger @click="openDeleteDialog(item)">
                          <KubaiIcon name="trash" :size="15" surface="surface" />
                          删除
                        </DropdownMenuItem>
                      </DropdownMenuGroup>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </CardAction>
              </CardHeader>

              <CardContent class="flex flex-col gap-2 px-4 py-1">
                <p
                  class="text-muted-foreground truncate text-sm"
                  :title="item.description || '暂无描述'"
                >
                  {{ item.description || "暂无描述" }}
                </p>
              </CardContent>

              <CardFooter class="text-muted-foreground gap-1.5 px-4 pt-2 pb-4 text-xs">
                <span>{{ statusMap[item.status]?.label || "未知" }}</span>
                <span aria-hidden="true">·</span>
                <span>更新于 {{ formatTime(item.updated_at) || "-" }}</span>
              </CardFooter>
            </Card>
          </div>

          <EmptyState
            v-else
            :icon="emptyProjectIcon"
            message="当前筛选条件下暂无项目资产"
            action-label="新建"
            @action="openCreateDialog"
          />
        </div>

        <div
          v-if="pagination.total > 0"
          class="mt-4 flex shrink-0 items-center justify-between rounded-2xl bg-surface px-4 py-2.5 shadow-[var(--card-shadow)]"
        >
          <span class="text-xs text-muted-foreground">共 {{ pagination.total }} 条</span>
          <Select v-model="pagination.pageSize" @update:model-value="handlePageSizeChange">
            <SelectTrigger class="h-8 w-28 border-[var(--hairline)] bg-canvas/55 text-xs shadow-none">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem :value="10">10 条/页</SelectItem>
              <SelectItem :value="20">20 条/页</SelectItem>
              <SelectItem :value="50">50 条/页</SelectItem>
            </SelectContent>
          </Select>
        </div>
      </div>
    </div>

    <Dialog v-model:open="isCreateDialogOpen">
      <DialogContent class="gap-0 overflow-hidden p-0 sm:max-w-120">
        <DialogHeader class="border-b border-[var(--hairline)] px-6 py-4 pr-12">
          <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">创建智能体</DialogTitle>
        </DialogHeader>

        <div class="space-y-4 px-6 py-5">
          <div class="space-y-1.5">
            <Label for="create-name" class="text-xs font-medium text-foreground">
              智能体名称 <span class="text-destructive">*</span>
            </Label>
            <div class="relative">
              <Input
                id="create-name"
                v-model="createForm.name"
                maxlength="50"
                placeholder="给智能体起一个名字"
                class="h-9 border-[var(--hairline)] bg-canvas/55 pr-14 shadow-none focus-visible:bg-surface"
                @keyup.enter="handleCreateItem"
              />
              <span class="pointer-events-none absolute right-3 top-1/2 -translate-y-1/2 text-xs text-muted-foreground">
                {{ createForm.name.length }}/50
              </span>
            </div>
          </div>

          <div class="space-y-1.5">
            <Label for="create-desc" class="text-xs font-medium text-foreground">功能介绍</Label>
            <div class="relative">
              <Textarea
                id="create-desc"
                v-model="createForm.description"
                maxlength="500"
                placeholder="描述智能体的职责和能力"
                class="min-h-[100px] resize-none border-[var(--hairline)] bg-canvas/55 pb-7 shadow-none focus-visible:bg-surface"
              />
              <span class="pointer-events-none absolute bottom-2.5 right-3 text-xs text-muted-foreground">
                {{ (createForm.description || "").length }}/500
              </span>
            </div>
          </div>
        </div>

        <DialogFooter class="gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-4">
          <Button
            variant="outline"
            class="h-9 rounded-xl border-[var(--hairline)] bg-surface hover:bg-surface-hover"
            @click="isCreateDialogOpen = false"
          >
            取消
          </Button>
          <Button
            class="h-9 rounded-xl shadow-sm"
            :disabled="!createForm.name.trim() || isCreating"
            @click="handleCreateItem"
          >
            <Spinner v-if="isCreating" class="mr-1 h-4 w-4" />
            确认
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <AlertDialog v-model:open="isDeleteDialogOpen">
      <AlertDialogContent>
        <AlertDialogHeader>
          <AlertDialogTitle>确认删除</AlertDialogTitle>
          <AlertDialogDescription>
            确定要删除「{{ deleteItem?.name }}」吗？此操作不可恢复。
          </AlertDialogDescription>
        </AlertDialogHeader>
        <AlertDialogFooter>
          <AlertDialogCancel class="rounded-xl border-[var(--hairline)]">取消</AlertDialogCancel>
          <AlertDialogAction
            class="rounded-xl bg-destructive text-destructive-foreground hover:bg-destructive/90"
            :disabled="isDeleting"
            @click="handleDelete"
          >
            <Spinner v-if="isDeleting" class="mr-1 h-4 w-4" />
            删除
          </AlertDialogAction>
        </AlertDialogFooter>
      </AlertDialogContent>
    </AlertDialog>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted, watch } from "vue";
import { useRouter } from "vue-router";
import { toast } from "vue-sonner";
import {
  AGENT_RUNTIME_STATUS,
  CreateAgent,
  DeleteAgent,
  ListAgents,
  SetAgentDefault,
  normalizeAgentStatus,
  type Agent,
} from "@cool/api/mindcore/v1/agent";
import { EmptyState, SearchBar } from "@/views/mindcore/shared/components";
import { useMindcoreRequest } from "@/views/mindcore/shared/composables";

import { Button } from "@cool/ui/components/ui/button";
import { Input } from "@cool/ui/components/ui/input";
import { Textarea } from "@cool/ui/components/ui/textarea";
import {
  Card,
  CardAction,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from "@cool/ui/components/ui/card";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { Badge } from "@cool/ui/components/ui/badge";
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from "@cool/ui/components/ui/dialog";
import { Label } from "@cool/ui/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@cool/ui/components/ui/alert-dialog";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import { Ellipsis, ExternalLink } from "lucide-vue-next";
import { createKubaiIcon, KubaiIcon } from "@cool/shared/components/kubai-icons";

const emptyProjectIcon = createKubaiIcon("cube");

interface DisplayItem {
  id: string;
  name: string;
  description: string;
  status: number;
  published: boolean;
  isDefault: boolean;
  icon_uri: string;
  created_at: string;
  updated_at: string;
  runtimeModeLabel: string;
}

const statusMap: Record<number, { label: string }> = {
  [AGENT_RUNTIME_STATUS.ACTIVE]: { label: "启用" },
  [AGENT_RUNTIME_STATUS.DISABLED]: { label: "停用" },
  [AGENT_RUNTIME_STATUS.DELETED]: { label: "删除" },
};

const router = useRouter();
const searchName = ref("");
const selectedStatus = ref("all");

const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0,
});

function formatTime(timeStr: string): string {
  if (!timeStr) return "";
  const date = new Date(timeStr);
  const now = new Date();
  const diff = now.getTime() - date.getTime();
  const days = Math.floor(diff / (1000 * 60 * 60 * 24));

  if (days === 0) return "今天";
  if (days === 1) return "昨天";
  if (days < 7) return `${days}天前`;
  return date.toLocaleDateString("zh-CN");
}

function parseJsonValue(raw?: string): unknown {
  if (!raw?.trim()) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function hasEntryWorkflow(agent: Agent): boolean {
  const parsed = parseJsonValue(agent.workflow_info_list);
  return (
    Array.isArray(parsed) &&
    parsed.some((item) => item?.role === "entry" && Number(item?.workflow_id) > 0)
  );
}

function getRuntimeModeLabel(agent: Agent): string {
  if (agent.bot_mode === "multi_agent") return "多 Agent 协作";
  if (hasEntryWorkflow(agent)) return "Workflow 编排";
  return "自主运行";
}

function toDisplayItem(agent: Agent): DisplayItem {
  return {
    id: String(agent.id),
    name: agent.name || "未命名智能体",
    description: agent.description || "",
    status: normalizeAgentStatus(agent.status),
    published: Boolean(agent.published),
    isDefault: Boolean(agent.is_default),
    icon_uri: agent.icon_uri || "",
    created_at: agent.created_at || "",
    updated_at: agent.updated_at || agent.created_at || "",
    runtimeModeLabel: getRuntimeModeLabel(agent),
  };
}

const {
  loading,
  data: agentRes,
  error: agentError,
  send: loadData,
} = useMindcoreRequest(
  () =>
    ListAgents({
      page: pagination.page,
      page_size: pagination.pageSize,
      keyword: searchName.value.trim() || undefined,
      status: selectedStatus.value === "all" ? undefined : Number(selectedStatus.value),
      order_by: "updated_at desc",
    }),
  {
    immediate: false,
    watchingStates: [searchName, selectedStatus, () => pagination.page, () => pagination.pageSize],
  }
);

const displayItems = computed(() => (agentRes.value?.items || []).map(toDisplayItem));

watch(agentRes, (res) => {
  pagination.total = Number(res?.total || 0);
});

watch(agentError, (error) => {
  if (!error) return;
  toast.error("加载智能体失败");
});

const isCreateDialogOpen = ref(false);
const isCreating = ref(false);
const createForm = reactive({
  name: "",
  description: "",
});

const isDeleteDialogOpen = ref(false);
const isDeleting = ref(false);
const deleteItem = ref<DisplayItem | null>(null);

const hasActiveFilters = computed(() => searchName.value !== "" || selectedStatus.value !== "all");

function openCreateDialog() {
  createForm.name = "";
  createForm.description = "";
  isCreateDialogOpen.value = true;
}

async function handleCreateItem() {
  if (!createForm.name.trim() || isCreating.value) return;
  isCreating.value = true;
  try {
    const res = await CreateAgent({
      name: createForm.name.trim(),
      description: createForm.description.trim(),
    });
    if (!res?.id) {
      toast.error("创建失败：未返回智能体 ID");
      return;
    }
    toast.success("智能体已创建");
    isCreateDialogOpen.value = false;
    router.push({ path: "/mindcore/agents/edit", query: { id: String(res.id) } });
  } catch (err: any) {
    toast.error(err?.message || "创建失败，请重试");
  } finally {
    isCreating.value = false;
  }
}

function openAgent(item: DisplayItem) {
  router.push({ path: "/mindcore/agents/edit", query: { id: item.id } });
}

function canSetDefault(item: DisplayItem) {
  return item.status === AGENT_RUNTIME_STATUS.ACTIVE && item.published;
}

async function handleDefault(item: DisplayItem) {
  try {
    await SetAgentDefault(item.id, !item.isDefault);
    toast.success(item.isDefault ? "已取消默认 Agent" : "已设为默认 Agent");
    await loadData();
  } catch (err: any) {
    toast.error(err?.message || "更新默认 Agent 失败");
  }
}

function handleSearch() {
  pagination.page = 1;
  loadData();
}

function handleFilterChange() {
  pagination.page = 1;
  loadData();
}

function handleClearFilter() {
  searchName.value = "";
  selectedStatus.value = "all";
  pagination.page = 1;
  loadData();
}

function handlePageSizeChange(pageSize: number) {
  pagination.pageSize = pageSize;
  pagination.page = 1;
  loadData();
}

function openDeleteDialog(item: DisplayItem) {
  deleteItem.value = item;
  isDeleteDialogOpen.value = true;
}

async function handleDelete() {
  if (!deleteItem.value || isDeleting.value) return;
  isDeleting.value = true;
  try {
    await DeleteAgent(deleteItem.value.id);
    toast.success("智能体删除成功");
    isDeleteDialogOpen.value = false;
    deleteItem.value = null;
    loadData();
  } catch (err: any) {
    toast.error(err?.message || "删除失败，请重试");
  } finally {
    isDeleting.value = false;
  }
}

onMounted(() => {
  loadData();
});
</script>
