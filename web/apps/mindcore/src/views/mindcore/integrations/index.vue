<script setup lang="ts">
import { computed, onActivated, onMounted, ref } from "vue";
import { useRouter } from "vue-router";
import { Ellipsis, Power, Trash2 } from "lucide-vue-next";
import { KubaiIcon } from "@cool/shared/components/kubai-icons";
import { toast } from "vue-sonner";
import {
  DeleteIntegration,
  DisableIntegration,
  EnableIntegration,
  INTEGRATION_HEALTH,
  INTEGRATION_STATUS,
  ListIntegrations,
  ListIntegrationTemplates,
  type IntegrationStatus,
  type IntegrationSummary,
  type IntegrationTemplate,
} from "@cool/api/mindcore/v1/integration";
import { Badge } from "@cool/ui/components/ui/badge";
import { Button } from "@cool/ui/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@cool/ui/components/ui/dropdown-menu";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@cool/ui/components/ui/empty";
import { Input } from "@cool/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@cool/ui/components/ui/select";
import { Skeleton } from "@cool/ui/components/ui/skeleton";
import { useConfirm } from "@cool/shared/composables/useConfirm";
import { cn } from "@cool/ui/lib/utils";
import {
  getProviderIcon,
  usesDarkProviderIconBackground,
} from "@/views/mindcore/shared/model-icons";

const router = useRouter();
const confirm = useConfirm();

const loading = ref(false);
const keyword = ref("");
const status = ref<"all" | IntegrationStatus>("all");
const integrations = ref<IntegrationSummary[]>([]);
const templates = ref<IntegrationTemplate[]>([]);

const templateMap = computed(() => new Map(templates.value.map((item) => [item.key, item])));
const hasFilter = computed(() => Boolean(keyword.value.trim()) || status.value !== "all");

async function loadTemplates() {
  try {
    const templateResult = await ListIntegrationTemplates();
    templates.value = templateResult.items || [];
  } catch {
    templates.value = [];
  }
}

async function load() {
  loading.value = true;
  try {
    const [, integrationResult] = await Promise.all([
      loadTemplates(),
      ListIntegrations({
        page: 1,
        page_size: 200,
        keyword: keyword.value.trim() || undefined,
        status: status.value === "all" ? undefined : status.value,
      }),
    ]);
    integrations.value = integrationResult.items || [];
  } finally {
    loading.value = false;
  }
}

function createIntegration() {
  void router.push({ name: "MindcoreIntegrationCreate" });
}

function openDetail(id: string) {
  void router.push({ name: "MindcoreIntegrationDetail", params: { id } });
}

function clearFilter() {
  keyword.value = "";
  status.value = "all";
  void load();
}

async function toggleIntegrationStatus(item: IntegrationSummary) {
  try {
    if (item.status === INTEGRATION_STATUS.ACTIVE) {
      await DisableIntegration(item.id);
      toast.success("集成已停用");
    } else {
      await EnableIntegration(item.id);
      toast.success("集成已启用");
    }
    await load();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "状态更新失败");
  }
}

async function deleteIntegration(item: IntegrationSummary) {
  const approved = await confirm.show({
    title: "删除集成？",
    content: `确定要删除「${item.name}」吗？`,
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!approved) return;

  try {
    await DeleteIntegration(item.id);
    toast.success("集成已删除");
    await load();
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "删除集成失败");
  }
}

function providerName(item: IntegrationSummary) {
  return templateMap.value.get(item.template_key)?.name || item.provider_key;
}

function providerIcon(item: IntegrationSummary) {
  const template = templateMap.value.get(item.template_key);
  return getProviderIcon(item.provider_key, template?.icon || "");
}

function providerIconNeedsDarkBackground(item: IntegrationSummary) {
  const template = templateMap.value.get(item.template_key);
  return usesDarkProviderIconBackground(item.provider_key, template?.icon || "");
}

function endpointHost(value: string) {
  if (!value) return "未配置地址";
  try {
    return new URL(value).host;
  } catch {
    return value;
  }
}

function statusMeta(item: IntegrationSummary) {
  if (item.status === INTEGRATION_STATUS.ACTIVE) {
    return {
      label: "已启用",
      class: "border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-950/60 dark:text-emerald-300",
    };
  }
  if (item.status === INTEGRATION_STATUS.ERROR || item.health === INTEGRATION_HEALTH.UNHEALTHY) {
    return {
      label: "异常",
      class: "border-destructive/30 bg-destructive/10 text-destructive",
    };
  }
  if (item.status === INTEGRATION_STATUS.DISABLED) {
    return {
      label: "已停用",
      class: "border-border bg-muted text-muted-foreground",
    };
  }
  return {
    label: "未启动",
    class: "border-amber-200 bg-amber-50 text-amber-700 dark:border-amber-800 dark:bg-amber-950/60 dark:text-amber-300",
  };
}

let hasActivatedOnce = false;
onMounted(load);
onActivated(() => {
  if (!hasActivatedOnce) {
    hasActivatedOnce = true;
    return;
  }
  void load();
});
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-4">
      <div class="min-w-0">
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">集成管理</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">管理模型与外部服务连接</p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <div class="relative w-56 sm:w-64">
          <KubaiIcon
            name="search"
            :size="16"
            surface="surface"
            trigger="none"
            class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-muted-foreground"
          />
          <Input
            v-model="keyword"
            class="h-9 rounded-xl border-border/50 bg-surface pl-9 shadow-[var(--mc-elev-pill)]"
            placeholder="搜索名称或服务商"
            @keyup.enter="load"
          />
        </div>
        <Select v-model="status" @update:model-value="load">
          <SelectTrigger
            class="h-9 w-32 rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
          >
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectGroup>
              <SelectItem value="all">全部状态</SelectItem>
              <SelectItem :value="INTEGRATION_STATUS.ACTIVE">已启用</SelectItem>
              <SelectItem :value="INTEGRATION_STATUS.DRAFT">未启动</SelectItem>
              <SelectItem :value="INTEGRATION_STATUS.DISABLED">已停用</SelectItem>
              <SelectItem :value="INTEGRATION_STATUS.ERROR">异常</SelectItem>
            </SelectGroup>
          </SelectContent>
        </Select>
      </div>
    </header>

    <main class="min-h-0 flex-1 overflow-y-auto">
      <div
        v-if="loading"
        class="grid grid-cols-1 gap-3.5 pb-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
      >
        <Skeleton v-for="index in 8" :key="index" class="h-[132px] w-full rounded-2xl" />
      </div>

      <Empty
        v-else-if="!integrations.length"
        class="min-h-[360px] rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/50"
      >
        <EmptyHeader>
          <EmptyMedia variant="icon" data-kubai-trigger>
            <KubaiIcon name="plug-zap" :size="22" variant="solid-tint" surface="surface" />
          </EmptyMedia>
          <EmptyTitle>{{ hasFilter ? "没有匹配的集成" : "暂无集成" }}</EmptyTitle>
          <EmptyDescription>
            {{ hasFilter ? "调整筛选条件后再试。" : "新建服务连接以启用模型与外部能力。" }}
          </EmptyDescription>
        </EmptyHeader>
        <EmptyContent>
          <Button v-if="hasFilter" variant="outline" class="h-9 rounded-xl" @click="clearFilter">
            清空筛选
          </Button>
          <Button v-else size="sm" data-kubai-trigger class="h-9 rounded-xl px-4" @click="createIntegration">
            <KubaiIcon name="plus" :size="15" surface="surface" />新建
          </Button>
        </EmptyContent>
      </Empty>

      <div
        v-else
        class="grid grid-cols-1 gap-3.5 pb-4 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4"
      >
        <button
          type="button"
          data-kubai-trigger
          class="group flex min-h-[132px] flex-col items-center justify-center gap-2 rounded-2xl bg-surface p-4 text-muted-foreground shadow-[var(--card-shadow)] transition-all duration-200 hover:-translate-y-0.5 hover:text-foreground hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          @click="createIntegration"
        >
          <span
            class="flex size-9 items-center justify-center rounded-xl bg-canvas text-muted-foreground transition-colors group-hover:bg-accent-soft group-hover:text-pill-active-icon"
          >
            <KubaiIcon name="plus" :size="18" surface="canvas" />
          </span>
          <span class="text-sm font-medium">新建</span>
        </button>

        <article
          v-for="item in integrations"
          :key="item.id"
          role="button"
          tabindex="0"
          data-kubai-trigger
          class="group flex min-h-[132px] cursor-pointer flex-col justify-between rounded-2xl bg-surface p-4 shadow-[var(--card-shadow)] transition-all duration-200 hover:-translate-y-0.5 hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          @click="openDetail(item.id)"
          @keydown.enter="openDetail(item.id)"
          @keydown.space.prevent="openDetail(item.id)"
        >
          <div class="flex items-start gap-3">
            <span
              :class="
                cn(
                  'flex size-10 shrink-0 items-center justify-center rounded-xl bg-surface-hover',
                  providerIconNeedsDarkBackground(item) && 'bg-slate-950'
                )
              "
            >
              <img
                v-if="providerIcon(item)"
                :src="providerIcon(item)"
                :alt="providerName(item)"
                class="size-6 object-contain"
              />
              <KubaiIcon v-else name="plug-zap" :size="18" variant="solid-tint" surface="surface" />
            </span>

            <div class="min-w-0 flex-1">
              <div class="truncate text-sm font-semibold text-foreground">{{ item.name }}</div>
              <div class="mt-0.5 truncate text-xs text-muted-foreground">
                {{ providerName(item) }}
              </div>
            </div>

            <div class="shrink-0" @click.stop>
              <DropdownMenu>
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="size-7 rounded-lg text-muted-foreground opacity-0 transition-opacity group-hover:opacity-100 focus-visible:opacity-100 data-[state=open]:opacity-100"
                    aria-label="更多操作"
                  >
                    <Ellipsis class="size-4" />
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuGroup>
                    <DropdownMenuItem @click="toggleIntegrationStatus(item)">
                      <Power />{{ item.status === INTEGRATION_STATUS.ACTIVE ? "停用" : "启用" }}
                    </DropdownMenuItem>
                    <DropdownMenuItem
                      class="text-destructive focus:text-destructive"
                      @click="deleteIntegration(item)"
                    >
                      <Trash2 />删除
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>

          <div class="mt-4 flex items-center justify-between gap-2 pt-1">
            <span class="min-w-0 truncate font-mono text-[11px] text-muted-foreground">
              {{ endpointHost(item.endpoint) }}
            </span>
            <Badge
              variant="outline"
              class="shrink-0 rounded-md px-1.5 py-0 text-[11px] font-normal"
              :class="statusMeta(item).class"
            >
              {{ statusMeta(item).label }}
            </Badge>
          </div>
        </article>
      </div>
    </main>
  </div>
</template>
