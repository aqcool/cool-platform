<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useDebounceFn } from "@vueuse/core";
import { ArrowUpRight } from "lucide-vue-next";
import { createKubaiIcon, KubaiIcon } from "@cool/shared/components/kubai-icons";
import { ListAgents, isAgentRuntimeEnabled, type Agent } from "@cool/api/mindcore/v1/agent";
import { Card, CardDescription, CardTitle } from "@cool/ui/components/ui/card";
import { Input } from "@cool/ui/components/ui/input";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { EmptyState } from "@/views/mindcore/shared/components";

import FavoriteButton from '@/components/mindcore/FavoriteButton.vue';

const emptyAppsIcon = createKubaiIcon("cube");
const router = useRouter();
const loading = ref(true);
const agents = ref<Agent[]>([]);
const keyword = ref("");

async function loadAgents() {
  loading.value = true;
  try {
    const response = await ListAgents({
      page: 1,
      page_size: 100,
      status: 1,
      published_only: true,
      keyword: keyword.value.trim() || undefined,
      order_by: "published_at desc",
    });
    agents.value = response?.items || [];
  } finally {
    loading.value = false;
  }
}

function openAgent(agent: Agent) {
  if (!isAgentRuntimeEnabled(agent)) return;
  void router.push({ name: "WorkspaceAgentChat", params: { agentId: String(agent.id) } });
}

onMounted(() => void loadAgents());
watch(
  keyword,
  useDebounceFn(() => void loadAgents(), 250)
);
</script>

<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-hidden">
    <header class="flex shrink-0 flex-col gap-4 sm:flex-row sm:items-center sm:justify-between">
      <div class="min-w-0">
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">应用中心</h1>
      </div>

      <div class="relative w-full sm:w-64">
        <KubaiIcon
          name="search"
          :size="16"
          surface="surface"
          trigger="none"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          v-model="keyword"
          class="h-9 rounded-xl border-border/50 bg-surface pl-9 shadow-[var(--mc-elev-pill)]"
          placeholder="搜索已发布应用..."
        />
      </div>
    </header>

    <main class="min-h-0 flex-1 overflow-y-auto pb-4">
      <div v-if="loading" class="flex h-48 items-center justify-center">
        <Spinner class="size-6 text-muted-foreground" />
      </div>
      <EmptyState
        v-else-if="agents.length === 0"
        class="min-h-64 rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/50"
        :icon="emptyAppsIcon"
        message="暂无已发布应用"
      />
      <div v-else class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <Card
          v-for="agent in agents"
          :key="agent.id"
          role="button"
          tabindex="0"
          data-kubai-trigger
          class="group flex min-h-36 flex-col justify-between gap-0 rounded-2xl border-0 bg-surface p-4 text-left shadow-[var(--card-shadow)] transition-all duration-150 hover:-translate-y-0.5 hover:shadow-[var(--card-shadow-hover)] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring"
          :class="isAgentRuntimeEnabled(agent) ? 'cursor-pointer' : 'cursor-not-allowed opacity-60'"
          @click="openAgent(agent)"
          @keydown.enter="openAgent(agent)"
          @keydown.space.prevent="openAgent(agent)"
        >
          <div class="space-y-3">
            <div class="flex items-start justify-between gap-2">
              <div
                class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-[10px] bg-accent-soft text-pill-active-icon"
              >
                <img
                  v-if="agent.icon_uri"
                  :src="agent.icon_uri"
                  :alt="agent.name"
                  class="size-full object-cover"
                />
                <KubaiIcon v-else name="bot" :size="20" variant="solid-tint" surface="pill" />
              </div>
              <div class="flex items-center gap-1" @click.stop>
                <FavoriteButton resource-type="agent" :resource-id="String(agent.id)" icon-only />
              </div>
            </div>

            <div class="min-w-0">
              <CardTitle class="truncate text-sm leading-5" :title="agent.name">
                {{ agent.name || "未命名 Agent" }}
              </CardTitle>
              <CardDescription class="mt-1 line-clamp-2 text-xs leading-5">
                {{ agent.description || "暂无描述" }}
              </CardDescription>
            </div>
          </div>

          <div class="mt-4 flex items-center justify-between text-xs">
            <span v-if="!isAgentRuntimeEnabled(agent)" class="text-muted-foreground">
              暂不可用
            </span>
            <span v-else class="text-muted-foreground">开始对话</span>
            <ArrowUpRight
              class="size-4 text-muted-foreground transition-colors group-hover:text-pill-active-icon"
            />
          </div>
        </Card>
      </div>
    </main>
  </div>
</template>
