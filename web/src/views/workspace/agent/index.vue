<script setup lang="ts">
import { DownloadArtifact } from "@/api/mindcore/v1/artifact";
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowUp,
  Bot,
  Check,
  ChevronDown,
  Copy,
  Library,
  Lightbulb,
  PanelLeft,
  Sparkles,
  Square,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  GetAgent,
  RunAgentChat,
  isAgentRuntimeEnabled,
  type Agent,
  type AgentChatEvent,
} from "@/api/mindcore/v1/agent";
import { GetIntegration, ListIntegrations, type Integration } from "@/api/mindcore/v1/integration";
import {
  ListKnowledges,
  isKnowledgeRuntimeEnabled,
  type Knowledge,
} from "@/api/mindcore/v1/knowledge";
import {
  DeleteSession,
  GetSession,
  ListSessions,
  type Session,
  type SessionEvent,
} from "@/api/mindcore/v1/session";
import { ListSkills, type Skill } from "@/api/mindcore/v1/skill";
import {
  Artifact,
  ArtifactContent,
  ArtifactDescription,
  ArtifactHeader,
  ArtifactTitle,
} from "@/components/ai-elements/artifact";
import {
  Attachment,
  AttachmentInfo,
  AttachmentPreview,
  Attachments,
} from "@/components/ai-elements/attachments";
import {
  Conversation,
  ConversationContent,
  ConversationScrollButton,
} from "@/components/ai-elements/conversation";
import {
  Message,
  MessageActions,
  MessageContent,
  MessageResponse,
  MessageToolbar,
} from "@/components/ai-elements/message";
import {
  ModelSelector,
  ModelSelectorContent,
  ModelSelectorEmpty,
  ModelSelectorGroup,
  ModelSelectorInput,
  ModelSelectorItem,
  ModelSelectorList,
  ModelSelectorName,
  ModelSelectorTrigger,
} from "@/components/ai-elements/model-selector";
import {
  PromptInput,
  PromptInputBody,
  PromptInputButton,
  PromptInputFooter,
  PromptInputSubmit,
  PromptInputSpeechButton,
  PromptInputTextarea,
  PromptInputTools,
  type PromptInputMessage,
} from "@/components/ai-elements/prompt-input";
import { Reasoning, ReasoningContent, ReasoningTrigger } from "@/components/ai-elements/reasoning";
import { Sources, SourcesContent, SourcesTrigger } from "@/components/ai-elements/sources";
import { Source } from "@/components/ai-elements/sources";
import {
  Tool,
  ToolContent,
  ToolHeader,
  ToolInput,
  ToolOutput,
} from "@/components/ai-elements/tool";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Spinner } from "@/components/ui/spinner";
import { CodeBlock } from "@/components/ai-elements/code-block";
import { useUserStore } from "@/store/modules/user";
import {
  integrationToRuntimeModelOptions,
  matchesRuntimeModelOption,
  parseRuntimeModelReference,
  type RuntimeModelOption,
} from "@/views/mindcore/shared/model-options";
import AgentSessionSidebar, { type AgentSessionItem } from "./components/AgentSessionSidebar.vue";
import PromptActionMenu from "./components/PromptActionMenu.vue";
import PromptAttachmentList from "./components/PromptAttachmentList.vue";

type RuntimeEvent = {
  id: string;
  type: string;
  content: string;
  status: "running" | "complete" | "error";
  data: Record<string, unknown>;
};

type ChatMessage = {
  id: string;
  role: "user" | "assistant";
  content: string;
  status?: "streaming" | "complete" | "error";
  agentRunId?: string | number;
  workflowExecutionId?: string | number;
  runtimeEvents: RuntimeEvent[];
  attachments?: ChatAttachment[];
};

type ChatAttachment = PromptInputMessage["files"][number] & { id: string };

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const agent = ref<Agent | null>(null);
const loading = ref(true);
const sending = ref(false);
const sessionId = ref(
  String(route.query.session_id || `agent-${route.params.agentId}-${Date.now()}`)
);
const messages = ref<ChatMessage[]>([]);
const activeController = ref<AbortController | null>(null);
const sessions = ref<Session[]>([]);
const sessionsLoading = ref(false);
const historyLoading = ref(false);
const mobileSessionsOpen = ref(false);
const integrations = ref<Integration[]>([]);
const knowledges = ref<Knowledge[]>([]);
const skills = ref<Skill[]>([]);
const runtimeResourcesLoading = ref(false);
const modelSelectorOpen = ref(false);
const knowledgeSelectorOpen = ref(false);
const skillSelectorOpen = ref(false);
const selectedModel = ref("");
const selectedKnowledgeIds = ref<string[]>([]);
const selectedSkillNames = ref<string[]>([]);
const planModeEnabled = ref(false);

const agentId = computed(() => String(route.params.agentId || ""));
const currentUser = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || "用户",
  avatar: userStore.info?.avatar || "",
}));
const userAvatarFallback = computed(() => currentUser.value.name.charAt(0).toUpperCase() || "U");
const sessionItems = computed<AgentSessionItem[]>(() => {
  return sessions.value
    .filter((session) => sessionAgentId(session) === agentId.value)
    .map((session) => ({
      id: session.id,
      title: sessionTitle(session.events),
      updatedAt: session.updated_at || session.created_at,
    }))
    .toSorted((left, right) => Date.parse(right.updatedAt) - Date.parse(left.updatedAt));
});
const modelOptions = computed<RuntimeModelOption[]>(() =>
  integrationToRuntimeModelOptions(integrations.value, { type: "chat" })
);
const selectedModelOption = computed(() =>
  modelOptions.value.find((option) => matchesRuntimeModelOption(option, selectedModel.value))
);
const selectedModelLabel = computed(() => {
  if (selectedModelOption.value) return selectedModelOption.value.displayName;
  const reference = parseRuntimeModelReference(selectedModel.value);
  return reference?.model || "选择模型";
});
const enabledKnowledges = computed(() => knowledges.value.filter(isKnowledgeRuntimeEnabled));
const enabledSkills = computed(() => skills.value.filter((skill) => Number(skill.status) === 1));

function parseAgentSkillNames(raw?: string) {
  if (!raw?.trim()) return [];
  try {
    const parsed = JSON.parse(raw) as Record<string, unknown>;
    const value = parsed?.skills ?? parsed?.skill_names ?? parsed?.skill_list;
    if (!Array.isArray(value)) return [];
    return value
      .map((item) => {
        if (typeof item === "string") return item;
        if (!item || typeof item !== "object") return "";
        const skill = item as Record<string, unknown>;
        return skill.name ?? skill.skill ?? skill.skill_name ?? skill.id ?? "";
      })
      .map((name) => String(name).trim())
      .filter(Boolean);
  } catch {
    return raw
      .split(/[\n,]/)
      .map((name) => name.trim())
      .filter(Boolean);
  }
}

function parseJson(raw?: string) {
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

function firstText(value: unknown): string {
  if (value == null) return "";
  if (typeof value === "string") return value;
  if (Array.isArray(value)) return value.map(firstText).filter(Boolean).join("\n");
  if (typeof value !== "object") return String(value);
  const object = value as Record<string, any>;
  const direct = object.text || object.content || object.answer || object.output || object.message;
  if (direct) return firstText(direct);
  if (object.choices?.length) {
    return firstText(object.choices[0]?.message || object.choices[0]?.delta || object.choices[0]);
  }
  if (object.parts?.length) return firstText(object.parts);
  if (object.response) return firstText(object.response);
  return "";
}

function sessionEventText(event?: SessionEvent) {
  if (!event) return "";
  return firstText(parseJson(event.content_json) || parseJson(event.raw_json) || "").trim();
}

function sessionAgentId(session: Session) {
  const state = parseJson(session.state_json);
  if (!state || typeof state !== "object") return "";
  return String((state as Record<string, unknown>).agent_id || "");
}

function sessionTitle(events: SessionEvent[] = []) {
  const firstUserMessage = events.find((event) => event.author === "user");
  return (
    sessionEventText(firstUserMessage || events[0])
      .replace(/\s+/g, " ")
      .trim() || "新会话"
  );
}

function runtimeMetadata(event: SessionEvent) {
  const raw = parseJson(event.raw_json);
  const extensions = raw?.extensions || raw?.Extensions || raw?.metadata || raw?.Metadata;
  const value = extensions?.["mindcore.runtime"] || extensions?.mindcore_runtime;
  if (typeof value === "string") return parseJson(value) || {};
  return value && typeof value === "object" ? value : {};
}

function restoredRuntimeEvents(runtime: Record<string, any>): RuntimeEvent[] {
  const reasoning = typeof runtime.reasoning === "string" ? runtime.reasoning.trim() : "";
  if (!reasoning) return [];
  return [
    {
      id: "reasoning",
      type: "reasoning.delta",
      content: reasoning,
      status: "complete",
      data: {},
    },
  ];
}

function restoreMessages(events: SessionEvent[] = []): ChatMessage[] {
  const restored: ChatMessage[] = [];
  for (const event of events) {
    if (event.author !== "user" && event.author !== "assistant") continue;
    const content = sessionEventText(event);
    if (!content) continue;
    const previous = restored.at(-1);
    if (previous?.role === event.author && previous.content === content) continue;
    const runtime = runtimeMetadata(event);
    restored.push({
      id: event.id || `${event.created_at}-${event.author}`,
      role: event.author,
      content,
      status: "complete",
      agentRunId: runtime.agent_run_id || runtime.agentRunId,
      workflowExecutionId:
        runtime.workflow_execution_id || runtime.workflowExecutionId || undefined,
      runtimeEvents: restoredRuntimeEvents(runtime),
    });
  }
  return restored;
}

function syncSessionQuery(value?: string) {
  const query = { ...route.query };
  if (value) query.session_id = value;
  else delete query.session_id;
  void router.replace({ query });
}

function newSession() {
  activeController.value?.abort();
  activeController.value = null;
  sending.value = false;
  sessionId.value = `agent-${agentId.value}-${Date.now()}`;
  messages.value = [];
  syncSessionQuery();
  mobileSessionsOpen.value = false;
}

async function loadSessions() {
  sessionsLoading.value = true;
  try {
    const result = await ListSessions({ page: 1, page_size: 100, only_meta: false });
    sessions.value = result.items || [];
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载会话失败");
  } finally {
    sessionsLoading.value = false;
  }
}

async function selectSession(id: string, force = false) {
  if (!id || (!force && id === sessionId.value) || sending.value) return;
  const summary = sessions.value.find(
    (session) => session.id === id && sessionAgentId(session) === agentId.value
  );
  if (!summary) return;
  historyLoading.value = true;
  try {
    const detail = await GetSession({ session_id: id, event_limit: 200 });
    sessionId.value = detail.id;
    messages.value = restoreMessages(detail.events);
    syncSessionQuery(detail.id);
    mobileSessionsOpen.value = false;
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载会话失败");
  } finally {
    historyLoading.value = false;
  }
}

async function deleteSession(id: string) {
  if (!id || sending.value) return;
  try {
    await DeleteSession(id);
    sessions.value = sessions.value.filter((session) => session.id !== id);
    if (id === sessionId.value) {
      const next = sessions.value
        .filter((session) => sessionAgentId(session) === agentId.value)
        .toSorted(
          (left, right) =>
            Date.parse(right.updated_at || right.created_at) -
            Date.parse(left.updated_at || left.created_at)
        )[0];
      if (next) await selectSession(next.id, true);
      else newSession();
    }
    await loadSessions();
    toast.success("已删除会话");
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "删除会话失败");
  }
}

function copyContent(content: string) {
  void navigator.clipboard.writeText(content);
  toast.success("已复制回答");
}

function handlePromptInputError(error: { code: string; message: string }) {
  const errorMessages: Record<string, string> = {
    accept: "不支持该文件类型",
    max_file_size: "文件不能超过 10 MB",
    max_files: "最多添加 5 个文件",
  };
  toast.error(errorMessages[error.code] || error.message);
}

function eventText(value: unknown) {
  return typeof value === "string" ? value : value == null ? "" : JSON.stringify(value);
}

function eventData(event: AgentChatEvent) {
  return event.data || {};
}

function runtimeEventId(event: AgentChatEvent) {
  const data = eventData(event);
  const callId = eventText(data.tool_call_id);
  if (callId) return `${event.event}:${callId}`;
  return `${event.event}:${Date.now()}:${Math.random().toString(36).slice(2, 8)}`;
}

function isToolRuntimeEvent(type: string) {
  return [
    "tool.started",
    "tool.completed",
    "knowledge.started",
    "knowledge.retrieved",
    "skill.started",
    "skill.completed",
    "database.started",
    "database.completed",
  ].includes(type);
}

function isInteractiveRuntimeEvent(type: string) {
  return (
    isToolRuntimeEvent(type) ||
    ["reasoning.delta", "plan.updated", "artifact.created"].includes(type)
  );
}

function reasoningRuntimeEvents(message: ChatMessage) {
  return message.runtimeEvents.filter((event) => event.type === "reasoning.delta");
}

function otherRuntimeEvents(message: ChatMessage) {
  return message.runtimeEvents.filter(
    (event) => event.type !== "reasoning.delta" && event.type !== "plan.updated"
  );
}

function completeReasoning(message: ChatMessage) {
  for (const event of reasoningRuntimeEvents(message)) {
    if (event.status === "running") event.status = "complete";
  }
}

function toolState(event: RuntimeEvent) {
  if (event.status === "error") return "output-error" as const;
  if (event.status === "complete") return "output-available" as const;
  return "input-available" as const;
}

function runtimeToolName(event: RuntimeEvent) {
  const name = eventText(event.data.tool_name);
  if (name) return name;
  if (event.type.startsWith("knowledge")) return "knowledge_search";
  if (event.type.startsWith("skill")) return "skill";
  if (event.type.startsWith("database")) return "database";
  return "Agent tool";
}

function runtimeToolInput(event: RuntimeEvent) {
  const raw = event.data.arguments;
  if (typeof raw !== "string") return raw || {};
  try {
    return JSON.parse(raw);
  } catch {
    return raw;
  }
}

function runtimeOutput(event: RuntimeEvent) {
  return event.data.output || event.content || "";
}

function runtimeSources(event: RuntimeEvent) {
  return Array.isArray(event.data.sources)
    ? (event.data.sources as Array<Record<string, unknown>>)
    : [];
}

function messageSources(message: ChatMessage) {
  const seen = new Set<string>();
  return message.runtimeEvents.flatMap(runtimeSources).filter((source) => {
    const key = eventText(source.url || source.ref || source.title || source.name);
    if (!key || seen.has(key)) return false;
    seen.add(key);
    return true;
  });
}

function sourceHref(source: Record<string, unknown>) {
  const href = eventText(source.url || source.ref);
  return /^(https?:\/\/|\/)/.test(href) ? href : "#";
}

function selectRuntimeModel(option: RuntimeModelOption) {
  if (!option.available) return;
  selectedModel.value = option.value;
  modelSelectorOpen.value = false;
}

function toggleKnowledge(knowledgeId: string) {
  selectedKnowledgeIds.value = selectedKnowledgeIds.value.includes(knowledgeId)
    ? selectedKnowledgeIds.value.filter((id) => id !== knowledgeId)
    : [...selectedKnowledgeIds.value, knowledgeId];
}

function toggleSkill(skillName: string) {
  selectedSkillNames.value = selectedSkillNames.value.includes(skillName)
    ? selectedSkillNames.value.filter((name) => name !== skillName)
    : [...selectedSkillNames.value, skillName];
}

async function loadRuntimeResources() {
  runtimeResourcesLoading.value = true;
  try {
    const [integrationSet, knowledgeSet, skillSet] = await Promise.all([
      ListIntegrations({ page: 1, page_size: 100 }).send(true),
      ListKnowledges({ page: 1, page_size: 100, order_by: "updated_at desc" }).send(true),
      ListSkills({ page: 1, page_size: 100 }).send(true),
    ]);
    integrations.value = await Promise.all(
      (integrationSet.items || []).map((item) => GetIntegration(String(item.id)).send(true))
    );
    knowledges.value = knowledgeSet.items || [];
    skills.value = skillSet.items || [];
  } catch (error) {
    integrations.value = [];
    knowledges.value = [];
    skills.value = [];
    toast.error(error instanceof Error ? error.message : "加载运行资源失败");
  } finally {
    runtimeResourcesLoading.value = false;
  }
}

function runtimeCode(value: unknown) {
  if (typeof value === "string") {
    try {
      return JSON.stringify(JSON.parse(value), null, 2);
    } catch {
      return value;
    }
  }
  return JSON.stringify(value ?? {}, null, 2);
}

function upsertRuntimeEvent(message: ChatMessage, event: AgentChatEvent) {
  const data = eventData(event);
  const callId = eventText(data.tool_call_id);
  const nodeFamily =
    event.node_id && isToolRuntimeEvent(event.event) ? `node:${event.node_id}` : "";
  const family =
    event.event === "reasoning.delta"
      ? "reasoning"
      : event.event === "plan.updated"
      ? "plan"
      : callId
      ? `call:${callId}`
      : nodeFamily;
  const index = family ? message.runtimeEvents.findIndex((item) => item.id === family) : -1;
  if (event.event === "reasoning.delta" && index >= 0) {
    message.runtimeEvents[index].content += event.content || "";
    message.runtimeEvents[index].status = message.status === "streaming" ? "running" : "complete";
    return;
  }
  if (event.event === "plan.updated" && index >= 0) {
    message.runtimeEvents[index].content = event.content || message.runtimeEvents[index].content;
    message.runtimeEvents[index].data = { ...message.runtimeEvents[index].data, ...data };
    return;
  }
  if (
    (callId || nodeFamily) &&
    index >= 0 &&
    (event.event.endsWith(".completed") || event.event.endsWith(".retrieved"))
  ) {
    const current = message.runtimeEvents[index];
    current.type = event.event;
    current.status = event.event === "tool.completed" && data.error ? "error" : "complete";
    current.content = event.content || current.content;
    current.data = { ...current.data, ...data };
    return;
  }
  const item: RuntimeEvent = {
    id: family || runtimeEventId(event),
    type: event.event,
    content: event.content || "",
    status:
      event.event.endsWith(".completed") ||
      event.event.endsWith(".retrieved") ||
      event.event === "artifact.created"
        ? "complete"
        : "running",
    data: { ...data },
  };
  message.runtimeEvents.push(item);
}

async function submit(message: PromptInputMessage) {
  const content = message.text.trim();
  if ((!content && message.files.length === 0) || !agent.value || sending.value) return;
  const requestContent = content || "请处理所选附件";
  const attachments: ChatAttachment[] = message.files.map((file, index) => ({
    ...file,
    id: `${Date.now()}-attachment-${index}`,
  }));
  const userMessage: ChatMessage = {
    id: `${Date.now()}-user`,
    role: "user",
    content,
    runtimeEvents: [],
    attachments,
  };
  const assistantMessage = reactive<ChatMessage>({
    id: `${Date.now()}-assistant`,
    role: "assistant",
    content: "",
    status: "streaming",
    runtimeEvents: [],
  });
  messages.value.push(userMessage, assistantMessage);
  sending.value = true;
  const controller = new AbortController();
  activeController.value = controller;
  try {
    const runtimeInput: Record<string, unknown> = {
      content: requestContent,
      input: requestContent,
      query: requestContent,
      content_type: attachments.length ? "multimodal" : "text",
    };
    if (selectedModel.value) runtimeInput.model_override = selectedModel.value;
    runtimeInput.knowledge_ids = selectedKnowledgeIds.value;
    runtimeInput.skill_names = selectedSkillNames.value;
    runtimeInput.plan_mode = planModeEnabled.value;
    if (attachments.length) {
      runtimeInput.attachments = attachments.map((file) => ({
        filename: file.filename,
        media_type: file.mediaType,
      }));
    }
    await RunAgentChat(
      {
        agent_id: agent.value.id,
        session_id: sessionId.value,
        content: requestContent,
        content_type: attachments.length ? "multimodal" : "text",
        input_json: JSON.stringify(runtimeInput),
      },
      (event: AgentChatEvent) => {
        if (event.session_id) sessionId.value = event.session_id;
        assistantMessage.agentRunId = event.agent_run_id || assistantMessage.agentRunId;
        assistantMessage.workflowExecutionId =
          event.workflow_execution_id || assistantMessage.workflowExecutionId;
        if (isInteractiveRuntimeEvent(event.event)) {
          upsertRuntimeEvent(assistantMessage, event);
        }
        if (event.event === "message.delta") {
          completeReasoning(assistantMessage);
          assistantMessage.content += event.content || "";
        } else if (event.event === "message.completed") {
          completeReasoning(assistantMessage);
          if (event.content) assistantMessage.content = event.content;
          assistantMessage.status = "complete";
        } else if (event.event === "chat.error") {
          completeReasoning(assistantMessage);
          const dataMessage = typeof event.data?.message === "string" ? event.data.message : "";
          assistantMessage.content = dataMessage || event.content || "Agent 运行失败";
          assistantMessage.status = "error";
        } else if (event.event === "chat.completed") {
          completeReasoning(assistantMessage);
          if (!assistantMessage.content)
            assistantMessage.content = "运行完成，但没有返回文本结果。";
          assistantMessage.status = "complete";
        }
      },
      controller.signal
    );
    if (assistantMessage.status === "streaming") {
      completeReasoning(assistantMessage);
      assistantMessage.status = "complete";
      if (!assistantMessage.content) assistantMessage.content = "运行完成，但没有返回文本结果。";
    }
  } catch (error) {
    completeReasoning(assistantMessage);
    if (controller.signal.aborted) {
      assistantMessage.content = "已停止本次运行";
    } else {
      assistantMessage.content = error instanceof Error ? error.message : "Agent 运行失败";
    }
    assistantMessage.status = "error";
    toast.error(assistantMessage.content);
  } finally {
    if (activeController.value === controller) activeController.value = null;
    sending.value = false;
    syncSessionQuery(sessionId.value);
    void loadSessions();
  }
}

function stopRun() {
  activeController.value?.abort();
}

async function loadAgent() {
  loading.value = true;
  try {
    agent.value = await GetAgent(agentId.value);
    if (!agent.value) throw new Error("Agent 不存在");
    if (!isAgentRuntimeEnabled(agent.value)) throw new Error("Agent 当前不可运行");
    selectedModel.value = agent.value.model_info || "";
    selectedKnowledgeIds.value = (agent.value.knowledge_config?.bindings ?? []).map((binding) =>
      String(binding.knowledge_id)
    );
    selectedSkillNames.value = parseAgentSkillNames(agent.value.bot_ext_info);
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载 Agent 失败");
    void router.replace({ name: "WorkspaceApps" });
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  await loadAgent();
  if (!agent.value) return;
  await Promise.all([loadSessions(), loadRuntimeResources()]);
  const requestedSessionId = String(route.query.session_id || "");
  if (
    requestedSessionId &&
    sessions.value.some(
      (session) => session.id === requestedSessionId && sessionAgentId(session) === agentId.value
    )
  ) {
    await selectSession(requestedSessionId, true);
  }
});
const artifactDownloads = reactive(new Set<Record<string, unknown>>());
async function downloadRuntimeArtifact(data: Record<string, unknown>) {
  artifactDownloads.add(data);
  try {
    const name = String(data.name || "");
    if (!name) throw new Error("制品缺少文件名");
    const version = data.version === undefined ? undefined : Number(data.version);
    await DownloadArtifact({ session_id: String(data.session_id || sessionId.value), name, version });
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "下载失败");
  } finally {
    artifactDownloads.delete(data);
  }
}
</script>

<template>
  <div v-if="loading" class="flex h-full items-center justify-center bg-background">
    <Spinner class="size-6" />
  </div>
  <div v-else-if="agent" class="flex h-full min-h-0 flex-col overflow-hidden bg-muted/20">
    <header class="flex h-12 shrink-0 items-center px-3 sm:px-4">
      <div class="flex min-w-0 items-center gap-2.5">
        <Button
          variant="ghost"
          size="icon-sm"
          class="md:hidden"
          aria-label="打开会话列表"
          @click="mobileSessionsOpen = true"
        >
          <PanelLeft />
        </Button>
        <Avatar class="size-7 rounded-lg">
          <AvatarImage v-if="agent.icon_uri" :src="agent.icon_uri" :alt="agent.name" />
          <AvatarFallback class="rounded-lg"><Bot class="size-4" /></AvatarFallback>
        </Avatar>
        <h1 class="truncate text-sm font-medium">{{ agent.name }}</h1>
      </div>
    </header>

    <main class="flex min-h-0 flex-1">
      <AgentSessionSidebar
        :items="sessionItems"
        :active-id="sessionId"
        :loading="sessionsLoading"
        :disabled="sending || historyLoading"
        @new-session="newSession"
        @select-session="selectSession"
        @delete-session="deleteSession"
      />
      <section class="flex min-w-0 flex-1 flex-col overflow-hidden bg-background md:rounded-tl-2xl">
        <Conversation class="min-h-0 flex-1" aria-label="Agent 对话">
          <ConversationContent
            class="mx-auto min-h-full w-full max-w-3xl gap-8 px-4 py-6 sm:px-6 sm:py-8"
          >
            <template v-if="messages.length">
              <Message
                v-for="message in messages"
                :key="message.id"
                :from="message.role"
                class="max-w-full"
              >
                <Avatar
                  v-if="message.role === 'assistant'"
                  class="size-8 shrink-0 ring-1 ring-border"
                >
                  <AvatarImage v-if="agent.icon_uri" :src="agent.icon_uri" :alt="agent.name" />
                  <AvatarFallback><Bot /></AvatarFallback>
                </Avatar>
                <Avatar v-else class="order-2 size-8 shrink-0 ring-1 ring-border">
                  <AvatarImage
                    v-if="currentUser.avatar"
                    :src="currentUser.avatar"
                    :alt="currentUser.name"
                  />
                  <AvatarFallback>{{ userAvatarFallback }}</AvatarFallback>
                </Avatar>
                <MessageContent
                  :class="message.role === 'assistant' ? 'min-w-0 flex-1' : 'order-1'"
                >
                  <Attachments
                    v-if="message.attachments?.length"
                    variant="inline"
                    class="mb-2 justify-end"
                  >
                    <Attachment
                      v-for="attachment in message.attachments"
                      :key="attachment.id"
                      :data="attachment"
                    >
                      <AttachmentPreview />
                      <AttachmentInfo />
                    </Attachment>
                  </Attachments>
                  <Reasoning
                    v-for="runtimeEvent in reasoningRuntimeEvents(message)"
                    :key="runtimeEvent.id"
                    :is-streaming="runtimeEvent.status === 'running'"
                    class="max-w-xl"
                  >
                    <ReasoningTrigger />
                    <ReasoningContent :content="runtimeEvent.content" />
                  </Reasoning>
                  <div
                    v-if="message.role === 'assistant' && otherRuntimeEvents(message).length"
                    class="mb-3 flex flex-col gap-2"
                  >
                    <template
                      v-for="runtimeEvent in otherRuntimeEvents(message)"
                      :key="runtimeEvent.id"
                    >
                      <Tool
                        v-if="isToolRuntimeEvent(runtimeEvent.type)"
                        class="max-w-xl border-border bg-background"
                      >
                        <ToolHeader
                          type="dynamic-tool"
                          :state="toolState(runtimeEvent)"
                          :tool-name="runtimeToolName(runtimeEvent)"
                          :title="runtimeToolName(runtimeEvent)"
                        />
                        <ToolContent>
                          <ToolInput
                            v-if="runtimeEvent.data.arguments"
                            :input="runtimeToolInput(runtimeEvent)"
                          />
                          <ToolOutput
                            :output="runtimeOutput(runtimeEvent)"
                            :error-text="
                              runtimeEvent.status === 'error' ? runtimeEvent.content : ''
                            "
                          />
                        </ToolContent>
                      </Tool>
                      <Artifact
                        v-else-if="runtimeEvent.type === 'artifact.created'"
                        class="max-w-xl"
                      >
                        <ArtifactHeader
                          ><ArtifactTitle>{{
                            eventText(runtimeEvent.data.name || "运行产物")
                          }}</ArtifactTitle
                          ><ArtifactDescription>{{
                            eventText(runtimeEvent.data.ref || "artifact://")
                          }}</ArtifactDescription></ArtifactHeader
                        >
                        <ArtifactContent>
                          <Button
                            variant="outline"
                            size="sm"
                            :disabled="artifactDownloads.has(runtimeEvent.data)"
                            @click="downloadRuntimeArtifact(runtimeEvent.data)"
                          >{{ artifactDownloads.has(runtimeEvent.data) ? "下载中" : "下载制品" }}</Button>
                          <CodeBlock :code="runtimeCode(runtimeEvent.data)" language="json" />
                        </ArtifactContent>
                      </Artifact>
                    </template>
                  </div>
                  <MessageResponse
                    v-if="message.role === 'assistant'"
                    :content="message.content"
                    :class="
                      message.status === 'error' ? 'text-destructive' : 'prose prose-sm max-w-none'
                    "
                  />
                  <span v-else>{{ message.content }}</span>
                  <Sources
                    v-if="message.role === 'assistant' && messageSources(message).length"
                    class="mt-3"
                  >
                    <SourcesTrigger :count="messageSources(message).length">
                      <span class="font-medium">引用 {{ messageSources(message).length }}</span>
                      <ChevronDown data-icon="inline-end" />
                    </SourcesTrigger>
                    <SourcesContent>
                      <Source
                        v-for="(source, sourceIndex) in messageSources(message)"
                        :key="sourceIndex"
                        :href="sourceHref(source)"
                        :title="eventText(source.title || source.name || `来源 ${sourceIndex + 1}`)"
                      />
                    </SourcesContent>
                  </Sources>
                  <MessageToolbar
                    v-if="message.role === 'assistant' && message.status !== 'streaming'"
                    ><MessageActions
                      ><Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label="复制回答"
                        @click="copyContent(message.content)"
                        ><Copy data-icon="inline-start" /></Button></MessageActions
                  ></MessageToolbar>
                </MessageContent>
              </Message>
            </template>
          </ConversationContent>
          <ConversationScrollButton class="bottom-4" />
        </Conversation>
        <div class="shrink-0 bg-background px-3 pb-3 pt-1 sm:px-6 sm:pb-4">
          <div class="mx-auto w-full max-w-3xl">
            <PromptInput
              class="[&_[data-slot=input-group]]:rounded-[22px] [&_[data-slot=input-group]]:border-border/50 [&_[data-slot=input-group]]:bg-background [&_[data-slot=input-group]]:shadow-md [&_[data-slot=input-group]]:shadow-foreground/5 [&_[data-slot=input-group]]:focus-within:!ring-0"
              accept="image/*,.pdf,.txt,.md,.csv,.doc,.docx,.xls,.xlsx,.ppt,.pptx"
              multiple
              global-drop
              :max-files="5"
              :max-file-size="10 * 1024 * 1024"
              @submit="submit"
              @error="handlePromptInputError"
            >
              <PromptAttachmentList />
              <PromptInputBody>
                <PromptInputTextarea
                  :readonly="sending || historyLoading"
                  :aria-readonly="sending || historyLoading"
                  class="min-h-20 max-h-44 px-4 pb-1 pt-3 text-sm sm:text-base"
                  placeholder="输入消息"
                />
              </PromptInputBody>
              <PromptInputFooter class="px-2.5 pb-2.5 pt-1">
                <PromptInputTools class="min-w-0 flex-1">
                  <PromptActionMenu :disabled="runtimeResourcesLoading" />
                  <Popover v-model:open="knowledgeSelectorOpen">
                    <PopoverTrigger as-child>
                      <PromptInputButton
                        :disabled="runtimeResourcesLoading"
                        class="rounded-full"
                        aria-label="选择知识库"
                        title="选择知识库"
                      >
                        <Library data-icon="inline-start" />
                        <span>知识库</span>
                        <span v-if="selectedKnowledgeIds.length" class="text-muted-foreground">
                          {{ selectedKnowledgeIds.length }}
                        </span>
                      </PromptInputButton>
                    </PopoverTrigger>
                    <PopoverContent
                      side="top"
                      align="start"
                      :side-offset="12"
                      class="w-80 rounded-2xl p-0 shadow-lg"
                    >
                      <Command>
                        <CommandInput placeholder="搜索知识库" />
                        <CommandList class="max-h-72">
                          <CommandEmpty>没有匹配的知识库</CommandEmpty>
                          <CommandGroup heading="知识库">
                            <CommandItem
                              v-for="knowledge in enabledKnowledges"
                              :key="knowledge.id"
                              :value="`${knowledge.name} ${knowledge.id}`"
                              class="gap-2"
                              @select="toggleKnowledge(knowledge.id)"
                            >
                              <Library class="size-4 shrink-0 text-muted-foreground" />
                              <span class="min-w-0 flex-1 truncate">{{ knowledge.name }}</span>
                              <Check
                                class="size-4 shrink-0"
                                :class="
                                  selectedKnowledgeIds.includes(knowledge.id)
                                    ? 'opacity-100'
                                    : 'opacity-0'
                                "
                              />
                            </CommandItem>
                          </CommandGroup>
                        </CommandList>
                      </Command>
                    </PopoverContent>
                  </Popover>
                  <Popover v-model:open="skillSelectorOpen">
                    <PopoverTrigger as-child>
                      <PromptInputButton
                        :disabled="runtimeResourcesLoading"
                        class="rounded-full"
                        aria-label="选择技能"
                        title="选择技能"
                      >
                        <Sparkles data-icon="inline-start" />
                        <span>技能</span>
                        <span v-if="selectedSkillNames.length" class="text-muted-foreground">
                          {{ selectedSkillNames.length }}
                        </span>
                      </PromptInputButton>
                    </PopoverTrigger>
                    <PopoverContent
                      side="top"
                      align="start"
                      :side-offset="12"
                      class="w-80 rounded-2xl p-0 shadow-lg"
                    >
                      <Command>
                        <CommandInput placeholder="搜索技能" />
                        <CommandList class="max-h-72">
                          <CommandEmpty>没有匹配的技能</CommandEmpty>
                          <CommandGroup heading="技能">
                            <CommandItem
                              v-for="skill in enabledSkills"
                              :key="skill.id"
                              :value="`${skill.name} ${skill.description} ${skill.id}`"
                              class="items-start gap-2"
                              @select="toggleSkill(skill.name)"
                            >
                              <Sparkles class="mt-0.5 size-4 shrink-0 text-muted-foreground" />
                              <span class="min-w-0 flex-1">
                                <span class="block truncate">{{ skill.name }}</span>
                                <span
                                  v-if="skill.description"
                                  class="text-muted-foreground block truncate text-xs"
                                >
                                  {{ skill.description }}
                                </span>
                              </span>
                              <Check
                                class="mt-0.5 size-4 shrink-0"
                                :class="
                                  selectedSkillNames.includes(skill.name)
                                    ? 'opacity-100'
                                    : 'opacity-0'
                                "
                              />
                            </CommandItem>
                          </CommandGroup>
                        </CommandList>
                      </Command>
                    </PopoverContent>
                  </Popover>
                  <PromptInputButton
                    :variant="planModeEnabled ? 'secondary' : 'ghost'"
                    :disabled="sending || historyLoading"
                    class="rounded-full"
                    :aria-pressed="planModeEnabled"
                    aria-label="计划模式"
                    title="计划模式"
                    @click="planModeEnabled = !planModeEnabled"
                  >
                    <Lightbulb data-icon="inline-start" />
                    <span>计划模式</span>
                  </PromptInputButton>
                </PromptInputTools>
                <PromptInputTools class="shrink-0 gap-0.5">
                  <ModelSelector v-model:open="modelSelectorOpen">
                    <ModelSelectorTrigger as-child>
                      <PromptInputButton
                        :disabled="runtimeResourcesLoading"
                        aria-label="切换模型"
                        title="切换模型"
                        class="rounded-full"
                      >
                        <span class="max-w-28 truncate sm:max-w-40">{{ selectedModelLabel }}</span>
                        <ChevronDown data-icon="inline-end" />
                      </PromptInputButton>
                    </ModelSelectorTrigger>
                    <ModelSelectorContent title="选择模型">
                      <ModelSelectorInput placeholder="搜索模型" />
                      <ModelSelectorList>
                        <ModelSelectorEmpty>没有可用模型</ModelSelectorEmpty>
                        <ModelSelectorGroup heading="模型">
                          <ModelSelectorItem
                            v-for="option in modelOptions"
                            :key="option.id"
                            :value="`${option.provider} ${option.displayName} ${option.modelName}`"
                            @select="selectRuntimeModel(option)"
                          >
                            <Check
                              v-if="selectedModelOption?.id === option.id"
                              data-icon="inline-start"
                            />
                            <ModelSelectorName>
                              {{ option.provider }} / {{ option.displayName }}
                            </ModelSelectorName>
                          </ModelSelectorItem>
                        </ModelSelectorGroup>
                      </ModelSelectorList>
                    </ModelSelectorContent>
                  </ModelSelector>
                  <PromptInputSpeechButton
                    class="rounded-full"
                    aria-label="语音输入"
                    title="语音输入"
                  />
                  <PromptInputButton
                    v-if="sending"
                    class="size-10 rounded-full"
                    aria-label="停止生成"
                    @click="stopRun"
                  >
                    <Square data-icon="inline-start" />
                  </PromptInputButton>
                  <PromptInputSubmit
                    v-else
                    class="size-10 rounded-full"
                    aria-label="发送消息"
                    :disabled="historyLoading"
                  >
                    <ArrowUp data-icon="inline-start" />
                  </PromptInputSubmit>
                </PromptInputTools>
              </PromptInputFooter>
            </PromptInput>
          </div>
        </div>
      </section>
    </main>

    <Sheet v-model:open="mobileSessionsOpen">
      <SheetContent side="left" class="w-72 p-0">
        <SheetHeader class="border-b px-4 py-3 text-left">
          <SheetTitle>会话</SheetTitle>
          <SheetDescription class="sr-only">选择、新建或删除当前 Agent 的会话</SheetDescription>
        </SheetHeader>
        <AgentSessionSidebar
          mobile
          :items="sessionItems"
          :active-id="sessionId"
          :loading="sessionsLoading"
          :disabled="sending || historyLoading"
          @new-session="newSession"
          @select-session="selectSession"
          @delete-session="deleteSession"
        />
      </SheetContent>
    </Sheet>
  </div>
</template>
