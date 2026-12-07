<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useDebounceFn } from "@vueuse/core";
import { ArrowUpRight } from "lucide-vue-next";
import { createKubaiIcon, KubaiIcon } from "@cool/shared/components/kubai-icons";
import { ListAgents, isAgentRuntimeEnabled, type Agent } from "@cool/api/mindcore/v1/agent";
import { Card, CardDescription, CardHeader, CardTitle } from "@cool/ui/components/ui/card";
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
      <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Card
          v-for="agent in agents"
          :key="agent.id"
          class="group gap-0 rounded-2xl border-0 bg-surface py-0 shadow-[var(--card-shadow)] transition-transform duration-150 hover:-translate-y-0.5"
        >
          <button
            type="button"
            data-kubai-trigger
            class="flex min-h-40 w-full flex-col text-left disabled:cursor-not-allowed disabled:opacity-60"
            :disabled="!isAgentRuntimeEnabled(agent)"
            @click="openAgent(agent)"
          >
            <CardHeader class="flex-1 gap-3.5 px-4 pt-4 pb-3">
              <div class="flex items-start justify-between gap-3">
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
                <span class="rounded-md bg-canvas px-2 py-0.5 text-[11px] font-medium text-muted-foreground">
                  Agent
                </span>
              </div>

              <div class="min-w-0">
                <CardTitle class="truncate text-sm leading-5" :title="agent.name">
                  {{ agent.name || "未命名 Agent" }}
                </CardTitle>
                <CardDescription class="mt-1 line-clamp-2 text-xs leading-5">
                  {{ agent.description || "暂无描述" }}
                </CardDescription>
              </div>
            </CardHeader>

            <div class="flex items-center justify-between px-4 pb-3 text-xs">
              <span v-if="!isAgentRuntimeEnabled(agent)" class="text-muted-foreground">
                暂不可用
              </span>
              <span v-else class="text-muted-foreground">开始对话</span>
              <ArrowUpRight
                class="size-4 text-muted-foreground transition-colors group-hover:text-pill-active-icon"
              />
            </div>
          </button>
          <div class="border-t border-[var(--hairline)] px-4 py-2.5">
            <FavoriteButton resource-type="agent" :resource-id="String(agent.id)" />
          </div>
        </Card>
      </div>
    </main>
  </div>
</template>
