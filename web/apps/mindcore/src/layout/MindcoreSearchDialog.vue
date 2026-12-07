<script setup lang="ts">
import { computed, nextTick, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { ArrowRight } from "lucide-vue-next";
import { KubaiIcon } from "@cool/shared/components/kubai-icons";
import { ListAgents, type Agent } from "@cool/api/mindcore/v1/agent";
import { ListKnowledges, type Knowledge } from "@cool/api/mindcore/v1/knowledge";
import { ListSkills, type Skill } from "@cool/api/mindcore/v1/skill";
import { ListWorkflows, type Workflow } from "@cool/api/mindcore/v1/workflow";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from "@cool/ui/components/ui/dialog";
import { Input } from "@cool/ui/components/ui/input";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { useMindcoreSessions } from "@/composables/useMindcoreSessions";

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  "update:open": [value: boolean];
}>();

const router = useRouter();
const { recentSessions, loadSessions, resolveDefaultAgentId } = useMindcoreSessions();

const keyword = ref("");
const loading = ref(false);
const agents = ref<Agent[]>([]);
const knowledges = ref<Knowledge[]>([]);
const workflows = ref<Workflow[]>([]);
const skills = ref<Skill[]>([]);
const listContainerRef = ref<HTMLElement | null>(null);

const normalizedKeyword = computed(() => keyword.value.trim().toLowerCase());

const sessionHits = computed(() => {
  const kw = normalizedKeyword.value;
  return recentSessions.value
    .filter((item) => !kw || item.title.toLowerCase().includes(kw))
    .slice(0, 6);
});

const agentHits = computed(() => {
  const kw = normalizedKeyword.value;
  return agents.value
    .filter((agent) => !kw || `${agent.name} ${agent.description || ""}`.toLowerCase().includes(kw))
    .slice(0, 5);
});

const knowledgeHits = computed(() => {
  const kw = normalizedKeyword.value;
  if (!kw) return [];
  return knowledges.value
    .filter((item) => item.name.toLowerCase().includes(kw))
    .slice(0, 4);
});

const workflowHits = computed(() => {
  const kw = normalizedKeyword.value;
  if (!kw) return [];
  return workflows.value
    .filter((item) => `${item.name} ${item.description || ""}`.toLowerCase().includes(kw))
    .slice(0, 4);
});

const skillHits = computed(() => {
  const kw = normalizedKeyword.value;
  if (!kw) return [];
  return skills.value
    .filter((item) => `${item.name} ${item.description || ""}`.toLowerCase().includes(kw))
    .slice(0, 4);
});

const hasAnyResults = computed(
  () =>
    sessionHits.value.length > 0 ||
    agentHits.value.length > 0 ||
    knowledgeHits.value.length > 0 ||
    workflowHits.value.length > 0 ||
    skillHits.value.length > 0
);

async function refreshSearchIndex() {
  loading.value = true;
  try {
    const [, agentRes, kbRes, wfRes, skRes] = await Promise.all([
      loadSessions().catch(() => undefined),
      ListAgents({ page: 1, page_size: 100, status: 1, published_only: true }).catch(() => ({
        items: [],
      })),
      ListKnowledges({ page: 1, page_size: 100 }).catch(() => ({ items: [] })),
      ListWorkflows({ page: 1, page_size: 100 }).catch(() => ({ items: [] })),
      ListSkills({ page: 1, page_size: 100 }).catch(() => ({ items: [] })),
    ]);
    agents.value = agentRes.items || [];
    knowledges.value = kbRes.items || [];
    workflows.value = wfRes.items || [];
    skills.value = skRes.items || [];
  } finally {
    loading.value = false;
  }
}

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen) return;
    keyword.value = "";
    void refreshSearchIndex();
    await nextTick();
    const inputEl = document.getElementById("mindcore-global-search-input") as HTMLInputElement | null;
    inputEl?.focus();
  }
);

function close() {
  emit("update:open", false);
}

async function openSession(item: { id: string; agentId: string }) {
  const targetAgent = item.agentId || agents.value[0]?.id || (await resolveDefaultAgentId());
  close();
  if (!targetAgent) {
    void router.push({ name: "WorkspaceApps" });
    return;
  }
  void router.push({
    name: "WorkspaceAgentChat",
    params: { agentId: String(targetAgent) },
    query: { session_id: item.id },
  });
}

function openAgent(agent: Agent) {
  close();
  void router.push({
    name: "WorkspaceAgentChat",
    params: { agentId: String(agent.id) },
    query: { new: String(Date.now()) },
  });
}

function openKnowledge(item: Knowledge) {
  close();
  void router.push({ path: "/mindcore/library/knowledge", query: { id: String(item.id) } });
}

function openWorkflow(item: Workflow) {
  close();
  void router.push({ path: "/mindcore/library/workflow", query: { id: String(item.id) } });
}

function openSkill(item: Skill) {
  close();
  void router.push({ path: "/mindcore/library/skill", query: { id: String(item.id) } });
}

function handleEnter() {
  const firstItem = listContainerRef.value?.querySelector<HTMLButtonElement>("[data-search-item]");
  firstItem?.click();
}
</script>

<template>
  <Dialog :open="open" @update:open="emit('update:open', $event)">
    <DialogContent
      class="gap-3 overflow-hidden rounded-2xl border border-[var(--hairline)] bg-popover p-4 shadow-[var(--popover-shadow)] sm:max-w-[540px]"
    >
      <DialogHeader class="gap-0">
        <DialogTitle class="text-[15px] font-semibold">搜索对话与资源</DialogTitle>
        <DialogDescription class="sr-only">
          搜索最近会话、已发布智能体与智能中枢资源
        </DialogDescription>
      </DialogHeader>

      <div class="relative">
        <KubaiIcon
          name="search"
          :size="16"
          surface="canvas"
          trigger="none"
          class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-muted-foreground"
        />
        <Input
          id="mindcore-global-search-input"
          v-model="keyword"
          class="h-10 rounded-xl border-[var(--hairline)] bg-canvas pl-9 text-sm"
          placeholder="搜索最近会话、应用、知识库、工作流或技能..."
          @keydown.enter.prevent="handleEnter"
        />
      </div>

      <div ref="listContainerRef" class="max-h-[340px] space-y-3 overflow-y-auto pr-0.5">
        <div v-if="loading && !hasAnyResults" class="flex items-center justify-center py-10">
          <Spinner class="size-5 text-muted-foreground" />
        </div>

        <template v-else-if="hasAnyResults">
          <div v-if="sessionHits.length" class="space-y-0.5">
            <div class="px-2 py-1 text-[11px] font-medium text-eyebrow">最近会话</div>
            <button
              v-for="item in sessionHits"
              :key="item.id"
              type="button"
              data-search-item
              data-kubai-trigger
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-surface-hover"
              @click="openSession(item)"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <KubaiIcon name="message-square" :size="16" surface="surface" class="text-muted-foreground" />
                <span class="truncate font-medium text-foreground">{{ item.title }}</span>
              </span>
              <span class="flex shrink-0 items-center gap-1 text-[11px] text-muted-foreground">
                打开
                <ArrowRight class="size-3" />
              </span>
            </button>
          </div>

          <div v-if="agentHits.length" class="space-y-0.5">
            <div class="px-2 py-1 text-[11px] font-medium text-eyebrow">应用与智能体</div>
            <button
              v-for="agent in agentHits"
              :key="agent.id"
              type="button"
              data-search-item
              data-kubai-trigger
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-surface-hover"
              @click="openAgent(agent)"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <KubaiIcon
                  name="bot"
                  :size="16"
                  variant="solid-tint"
                  surface="surface"
                  class="text-pill-active-icon"
                />
                <span class="min-w-0">
                  <span class="block truncate font-medium text-foreground">{{ agent.name }}</span>
                  <span
                    v-if="agent.description"
                    class="block truncate text-[11px] text-muted-foreground"
                  >
                    {{ agent.description }}
                  </span>
                </span>
              </span>
              <span class="shrink-0 rounded-md bg-accent-soft px-1.5 py-0.5 text-[10px] font-medium text-pill-active-icon">
                对话
              </span>
            </button>
          </div>

          <div
            v-if="knowledgeHits.length || workflowHits.length || skillHits.length"
            class="space-y-0.5"
          >
            <div class="px-2 py-1 text-[11px] font-medium text-eyebrow">智能中枢资源</div>
            <button
              v-for="kb in knowledgeHits"
              :key="`kb-${kb.id}`"
              type="button"
              data-search-item
              data-kubai-trigger
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-surface-hover"
              @click="openKnowledge(kb)"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <KubaiIcon name="book-open" :size="16" surface="surface" class="text-muted-foreground" />
                <span class="truncate font-medium text-foreground">{{ kb.name }}</span>
              </span>
              <span class="shrink-0 text-[11px] text-muted-foreground">知识库</span>
            </button>
            <button
              v-for="wf in workflowHits"
              :key="`wf-${wf.id}`"
              type="button"
              data-search-item
              data-kubai-trigger
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-surface-hover"
              @click="openWorkflow(wf)"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <KubaiIcon name="workflow" :size="16" surface="surface" class="text-muted-foreground" />
                <span class="truncate font-medium text-foreground">{{ wf.name }}</span>
              </span>
              <span class="shrink-0 text-[11px] text-muted-foreground">工作流</span>
            </button>
            <button
              v-for="sk in skillHits"
              :key="`sk-${sk.id}`"
              type="button"
              data-search-item
              data-kubai-trigger
              class="flex w-full items-center justify-between gap-2 rounded-xl px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-surface-hover"
              @click="openSkill(sk)"
            >
              <span class="flex min-w-0 items-center gap-2.5">
                <KubaiIcon name="sparkles" :size="16" surface="surface" class="text-muted-foreground" />
                <span class="truncate font-medium text-foreground">{{ sk.name }}</span>
              </span>
              <span class="shrink-0 text-[11px] text-muted-foreground">技能</span>
            </button>
          </div>
        </template>

        <div v-else class="py-8 text-center text-xs text-muted-foreground">
          未找到匹配的会话或资源
        </div>
      </div>
    </DialogContent>
  </Dialog>
</template>
