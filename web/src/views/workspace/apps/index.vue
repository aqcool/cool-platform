<script setup lang="ts">
import { onMounted, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useDebounceFn } from "@vueuse/core";
import { ArrowUpRight, Bot, Boxes, Search } from "lucide-vue-next";
import { ListAgents, isAgentRuntimeEnabled, type Agent } from "@/api/mindcore/v1/agent";
import { Card, CardDescription, CardHeader, CardTitle } from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { EmptyState } from "@/views/mindcore/shared/components";

import FavoriteButton from '@/components/mindcore/FavoriteButton.vue';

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
  <div
    class="mx-auto flex h-full min-h-0 w-full max-w-6xl flex-col gap-5 overflow-hidden px-4 py-5 sm:px-6"
  >
    <header class="flex shrink-0 flex-col gap-4 sm:flex-row sm:items-end sm:justify-between">
      <div class="min-w-0">
        <h1 class="text-xl font-semibold tracking-tight text-foreground">应用中心</h1>
        <p class="mt-1 text-sm text-muted-foreground">
          {{ loading ? "正在加载" : `${agents.length} 个应用` }}
        </p>
      </div>

      <div class="relative w-full sm:w-72">
        <Search
          class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
        />
        <Input v-model="keyword" class="h-9 bg-background pl-9" placeholder="搜索应用" />
      </div>
    </header>

    <main class="min-h-0 flex-1 overflow-y-auto">
      <div v-if="loading" class="flex h-48 items-center justify-center">
        <Spinner class="size-6" />
      </div>
      <EmptyState
        v-else-if="agents.length === 0"
        class="min-h-64 rounded-lg border border-dashed"
        :icon="Boxes"
        message="暂无已发布应用"
      />
      <div v-else class="grid grid-cols-1 gap-4 md:grid-cols-2 xl:grid-cols-3">
        <Card
          v-for="agent in agents"
          :key="agent.id"
          class="group gap-0 py-0 transition-colors hover:border-primary/30"
        >
          <button
            type="button"
            class="flex min-h-44 w-full flex-col text-left disabled:cursor-not-allowed disabled:opacity-60"
            :disabled="!isAgentRuntimeEnabled(agent)"
            @click="openAgent(agent)"
          >
            <CardHeader class="flex-1 gap-4 px-4 pt-4 pb-3">
              <div class="flex items-start justify-between gap-3">
                <div
                  class="flex size-10 shrink-0 items-center justify-center overflow-hidden rounded-lg border bg-primary/5 text-primary"
                >
                  <img
                    v-if="agent.icon_uri"
                    :src="agent.icon_uri"
                    :alt="agent.name"
                    class="size-full object-cover"
                  />
                  <Bot v-else class="size-4.5" />
                </div>
                <span class="text-xs text-muted-foreground">Agent</span>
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

            <div class="flex items-center justify-between px-4 pb-4 text-xs">
              <span v-if="!isAgentRuntimeEnabled(agent)" class="text-muted-foreground">
                暂不可用
              </span>
              <span v-else class="text-muted-foreground">打开应用</span>
              <ArrowUpRight
                class="size-4 text-muted-foreground transition-colors group-hover:text-primary"
              />
            </div>
          </button>
          <div class="px-4 pb-4"><FavoriteButton resource-type="agent" :resource-id="String(agent.id)" /></div>
        </Card>
      </div>
    </main>
  </div>
</template>
