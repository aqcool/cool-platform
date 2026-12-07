<script setup lang="ts">
import { DownloadArtifact } from "@cool/api/mindcore/v1/artifact";
import { computed, onMounted, reactive, ref, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import {
  ArrowUp,
  BookOpen,
  Bot,
  Check,
  ChevronDown,
  Copy,
  FileText,
  Lightbulb,
  Search,
  Sparkles,
  Square,
  X,
} from "lucide-vue-next";
import { toast } from "vue-sonner";
import {
  GetAgent,
  RunAgentChat,
  isAgentRuntimeEnabled,
  type Agent,
  type AgentChatEvent,
} from "@cool/api/mindcore/v1/agent";
import { GetIntegration, ListIntegrations, type Integration } from "@cool/api/mindcore/v1/integration";
import {
  ListKnowledges,
  isKnowledgeRuntimeEnabled,
  type Knowledge,
} from "@cool/api/mindcore/v1/knowledge";
import { GetSession, type SessionEvent } from "@cool/api/mindcore/v1/session";
import { ListSkills, type Skill } from "@cool/api/mindcore/v1/skill";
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
import { Source, Sources, SourcesContent, SourcesTrigger } from "@/components/ai-elements/sources";
import {
  Tool,
  ToolContent,
  ToolHeader,
  ToolInput,
  ToolOutput,
} from "@/components/ai-elements/tool";
import { Avatar, AvatarFallback, AvatarImage } from "@cool/ui/components/ui/avatar";
import { Button } from "@cool/ui/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@cool/ui/components/ui/command";
import { Popover, PopoverContent, PopoverTrigger } from "@cool/ui/components/ui/popover";
import { Spinner } from "@cool/ui/components/ui/spinner";
import { CodeBlock } from "@/components/ai-elements/code-block";
import { useUserStore } from "@cool/shared/store/modules/user";
import {
  extractSessionEventText,
  extractSessionTitle,
  parseSessionAgentId,
  parseSessionJson,
  useMindcoreSessions,
} from "@/composables/useMindcoreSessions";
import {
  integrationToRuntimeModelOptions,
  matchesRuntimeModelOption,
  parseRuntimeModelReference,
  type RuntimeModelOption,
} from "@/views/mindcore/shared/model-options";
import PromptActionMenu from "./components/PromptActionMenu.vue";
import PromptAttachmentList from "./components/PromptAttachmentList.vue";

type RuntimeEvent = {
  id: string;
  type: string;
  content: string;
  status: "running" | "complete" | "error";
  data: Record<string, unknown>;
};

type ChatAttachment = PromptInputMessage["files"][number] & { id: string };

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

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const {
  sessions,
  loadSessions,
  setActiveSessionId,
  setDefaultAgentId,
} = useMindcoreSessions();

const agent = ref<Agent | null>(null);
const loading = ref(true);
const sending = ref(false);
const sessionId = ref(
  String(route.query.session_id || `agent-${route.params.agentId}-${Date.now()}`)
);
const messages = ref<ChatMessage[]>([]);
const activeController = ref<AbortController | null>(null);
const historyLoading = ref(false);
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

const selectedKnowledgeItems = computed(() =>
  selectedKnowledgeIds.value
    .map((id) => enabledKnowledges.value.find((item) => String(item.id) === id))
    .filter((item): item is Knowledge => Boolean(item))
);

const activeChatTitle = computed(() => {
  const matched = sessions.value.find((item) => item.id === sessionId.value);
  if (matched) return extractSessionTitle(matched.events);
  const firstUser = messages.value.find((m) => m.role === "user")?.content?.trim();
  return firstUser ? firstUser.slice(0, 28) : "新对话";
});

const isNewChatStage = computed(() => messages.value.length === 0 && !historyLoading.value);

const quickPrompts = computed(() => {
  if (agent.value?.suggest_reply_info) {
    const parsed = parseSessionJson(agent.value.suggest_reply_info);
    if (Array.isArray(parsed) && parsed.length > 0) {
      const normalized = parsed
        .map((q) => (typeof q === "string" ? q : String(q?.question || q?.title || "")))
        .map((q) => q.trim())
        .filter(Boolean)
        .slice(0, 3);
      if (normalized.length > 0) {
        return normalized.map((prompt) => ({
          title: prompt.length > 16 ? `${prompt.slice(0, 16)}...` : prompt,
          prompt,
          icon: Search,
        }));
      }
    }
  }
  return [
    {
      title: "排查开票异常",
      icon: Search,
      prompt: "排查客户 ORD-20261202 开票异常原因，并给出处理建议",
    },
    {
      title: "查询对公退款规范",
      icon: BookOpen,
      prompt: "查询企业对公退款审批时限与开票冲红规范",
    },
    {
      title: "招投标合规周报",
      icon: FileText,
      prompt: "汇总本周招投标合规要求与交付能力对比，生成结构化摘要",
    },
  ];
});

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

function runtimeMetadata(event: SessionEvent) {
  const raw = parseSessionJson(event.raw_json);
  const extensions = raw?.extensions || raw?.Extensions || raw?.metadata || raw?.Metadata;
  const value = extensions?.["mindcore.runtime"] || extensions?.mindcore_runtime;
  if (typeof value === "string") return parseSessionJson(value) || {};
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
    const content = extractSessionEventText(event);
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
  delete query.new;
  if (value) query.session_id = value;
  else delete query.session_id;
  void router.replace({ query });
}

function newSession(clearResources = true) {
  activeController.value?.abort();
  activeController.value = null;
  sending.value = false;
  const nextId = `agent-${agentId.value}-${Date.now()}`;
  sessionId.value = nextId;
  setActiveSessionId("");
  messages.value = [];
  if (clearResources) {
    selectedKnowledgeIds.value = [];
    selectedSkillNames.value = [];
  }
}

async function selectSession(id: string, force = false) {
  if (!id || (!force && id === sessionId.value) || sending.value) return;
  historyLoading.value = true;
  try {
    const detail = await GetSession({ session_id: id, event_limit: 200 });
    sessionId.value = detail.id;
    setActiveSessionId(detail.id);
    messages.value = restoreMessages(detail.events);
    if (agent.value) {
      selectedModel.value = agent.value.model_info || selectedModel.value;
      selectedKnowledgeIds.value = (agent.value.knowledge_config?.bindings ?? []).map((binding) =>
        String(binding.knowledge_id)
      );
      selectedSkillNames.value = parseAgentSkillNames(agent.value.bot_ext_info);
    }
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载会话失败");
  } finally {
    historyLoading.value = false;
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

function clearKnowledges() {
  selectedKnowledgeIds.value = [];
}

function clearSkills() {
  selectedSkillNames.value = [];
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
        if (event.session_id) {
          sessionId.value = event.session_id;
          setActiveSessionId(event.session_id);
        }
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
    void loadSessions(true);
  }
}

function stopRun() {
  activeController.value?.abort();
}

async function loadAgent(id = agentId.value, applyBindings = true) {
  if (!id) return;
  loading.value = true;
  try {
    agent.value = await GetAgent(id);
    if (!agent.value) throw new Error("Agent 不存在");
    if (!isAgentRuntimeEnabled(agent.value)) throw new Error("Agent 当前不可运行");
    setDefaultAgentId(String(agent.value.id));
    selectedModel.value = agent.value.model_info || "";
    if (applyBindings) {
      selectedKnowledgeIds.value = (agent.value.knowledge_config?.bindings ?? []).map((binding) =>
        String(binding.knowledge_id)
      );
      selectedSkillNames.value = parseAgentSkillNames(agent.value.bot_ext_info);
    }
  } catch (error) {
    toast.error(error instanceof Error ? error.message : "加载 Agent 失败");
    void router.replace({ name: "WorkspaceApps" });
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  const hasSessionQuery = Boolean(route.query.session_id);
  await loadAgent(agentId.value, hasSessionQuery);
  if (!agent.value) return;
  await Promise.all([loadSessions(), loadRuntimeResources()]);
  const requestedSessionId = String(route.query.session_id || "");
  if (
    requestedSessionId &&
    sessions.value.some(
      (session) =>
        session.id === requestedSessionId &&
        (!parseSessionAgentId(session) || parseSessionAgentId(session) === agentId.value)
    )
  ) {
    await selectSession(requestedSessionId, true);
  } else {
    setActiveSessionId("");
  }
});

watch(
  [() => route.params.agentId, () => route.query.session_id, () => route.query.new],
  async ([nextAgentId, nextSessionId, nextNew], [prevAgentId, prevSessionId, prevNew]) => {
    if (route.name !== "WorkspaceAgentChat") return;
    const targetAgentId = String(nextAgentId || "");
    const targetSessionId = String(nextSessionId || "");
    if (targetAgentId && targetAgentId !== String(prevAgentId || "")) {
      await loadAgent(targetAgentId, Boolean(targetSessionId));
      if (!targetSessionId) newSession(true);
    }
    if (targetSessionId && targetSessionId !== String(prevSessionId || "") && targetSessionId !== sessionId.value) {
      await selectSession(targetSessionId, true);
      return;
    }
    if (!targetSessionId && nextNew && nextNew !== prevNew) {
      newSession(true);
    }
  }
);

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
  <div v-if="loading" class="flex h-full items-center justify-center bg-canvas">
    <Spinner class="size-6 text-muted-foreground" />
  </div>

  <div
    v-else-if="agent"
    class="flex h-full min-h-0 flex-col bg-canvas"
    :class="isNewChatStage ? 'items-center overflow-y-auto px-5 py-6 pb-[11vh]' : 'overflow-hidden'"
    :style="
      isNewChatStage
        ? {
            background:
              'radial-gradient(620px 280px at 50% 34%, var(--mc-ambient-glow), transparent 72%)',
          }
        : undefined
    "
  >
    <!-- 进行中会话视图：极简标题 + 无框对话流 -->
    <template v-if="!isNewChatStage">
      <header class="flex h-[46px] shrink-0 items-center px-4 sm:px-6">
        <div class="mx-auto w-full max-w-[780px] min-w-0">
          <h1
            class="truncate text-[14.5px] font-semibold tracking-tight text-foreground"
            :title="activeChatTitle"
          >
            {{ activeChatTitle }}
          </h1>
        </div>
      </header>

      <Conversation class="min-h-0 flex-1" aria-label="Agent 对话">
        <ConversationContent
          class="mx-auto min-h-full w-full max-w-[780px] gap-5 px-4 pb-5 pt-3 sm:px-6"
        >
          <div v-if="historyLoading" class="flex flex-1 items-center justify-center py-12">
            <Spinner class="size-5 text-muted-foreground" />
          </div>

          <template v-else>
            <Message
              v-for="message in messages"
              :key="message.id"
              :from="message.role"
              class="max-w-full"
            >
              <Avatar
                v-if="message.role === 'assistant'"
                class="mt-0.5 size-7 shrink-0 rounded-lg bg-surface shadow-[var(--mc-elev-pill)]"
              >
                <AvatarImage v-if="agent.icon_uri" :src="agent.icon_uri" :alt="agent.name" />
                <AvatarFallback class="rounded-lg bg-surface text-xs font-bold text-pill-active-icon">
                  <Bot class="size-3.5" />
                </AvatarFallback>
              </Avatar>
              <Avatar
                v-else
                class="order-2 mt-0.5 size-7 shrink-0 rounded-full ring-1 ring-[var(--hairline)]"
              >
                <AvatarImage
                  v-if="currentUser.avatar"
                  :src="currentUser.avatar"
                  :alt="currentUser.name"
                />
                <AvatarFallback class="text-[11px] font-semibold">{{ userAvatarFallback }}</AvatarFallback>
              </Avatar>

              <MessageContent
                :class="
                  message.role === 'assistant'
                    ? 'min-w-0 flex-1 rounded-[6px_18px_18px_18px] bg-surface p-4 shadow-[var(--card-shadow)]'
                    : 'order-1 !rounded-[18px_18px_6px_18px] !border !border-[var(--hairline)] !bg-[var(--mc-user-bubble)] !px-4 !py-2.5 !text-foreground'
                "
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
                      class="max-w-xl border-[var(--hairline)] bg-canvas/50"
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
                      class="max-w-xl border-[var(--hairline)]"
                    >
                      <ArtifactHeader>
                        <ArtifactTitle>{{
                          eventText(runtimeEvent.data.name || "运行产物")
                        }}</ArtifactTitle>
                        <ArtifactDescription>{{
                          eventText(runtimeEvent.data.ref || "artifact://")
                        }}</ArtifactDescription>
                      </ArtifactHeader>
                      <ArtifactContent>
                        <Button
                          variant="outline"
                          size="sm"
                          :disabled="artifactDownloads.has(runtimeEvent.data)"
                          @click="downloadRuntimeArtifact(runtimeEvent.data)"
                        >
                          {{ artifactDownloads.has(runtimeEvent.data) ? "下载中" : "下载制品" }}
                        </Button>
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

                <MessageToolbar v-if="message.role === 'assistant' && message.status !== 'streaming'">
                  <MessageActions>
                    <Button
                      variant="ghost"
                      size="icon-sm"
                      aria-label="复制回答"
                      @click="copyContent(message.content)"
                    >
                      <Copy data-icon="inline-start" />
                    </Button>
                  </MessageActions>
                </MessageToolbar>
              </MessageContent>
            </Message>
          </template>
        </ConversationContent>
        <ConversationScrollButton class="bottom-4" />
      </Conversation>
    </template>

    <!-- 统一 Agent 输入舱（新建对话居中 / 会话中底部浮起） -->
    <div
      :class="
        isNewChatStage
          ? 'my-auto w-full max-w-[700px]'
          : 'relative z-20 shrink-0 px-4 pb-4 pt-1.5 sm:px-6'
      "
    >
      <div :class="isNewChatStage ? '' : 'mx-auto w-full max-w-[780px]'">
        <div v-if="isNewChatStage" class="mb-6 flex items-center justify-center gap-3">
          <span
            class="flex size-[30px] shrink-0 items-center justify-center rounded-[9px] bg-accent-soft text-pill-active-icon"
            aria-hidden="true"
          >
            <svg
              class="size-4"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              stroke-width="2"
              stroke-linecap="round"
              stroke-linejoin="round"
            >
              <path d="M12 3l8 4.5v9L12 21l-8-4.5v-9L12 3z" />
              <path d="M12 12l8-4.5" />
              <path d="M12 12v9" />
              <path d="M12 12L4 7.5" />
            </svg>
          </span>
          <h1 class="text-[22px] font-semibold tracking-tight text-foreground sm:text-[25px]">
            今天想处理什么？
          </h1>
        </div>

        <PromptInput
          :class="[
            '[&_[data-slot=input-group]]:border-[var(--hairline)] [&_[data-slot=input-group]]:bg-surface [&_[data-slot=input-group]]:shadow-[var(--mc-composer-shadow)] [&_[data-slot=input-group]]:focus-within:!border-ring/45 [&_[data-slot=input-group]]:focus-within:!ring-0',
            isNewChatStage
              ? '[&_[data-slot=input-group]]:rounded-[22px]'
              : '[&_[data-slot=input-group]]:rounded-[20px]',
          ]"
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
              :class="
                isNewChatStage
                  ? 'min-h-[62px] max-h-44 px-4 pb-1 pt-3.5 text-sm sm:text-[14.5px]'
                  : 'min-h-12 max-h-44 px-4 pb-1 pt-3 text-sm'
              "
              :placeholder="
                isNewChatStage
                  ? '输入任何问题，或按需挂接知识库与 Skills...'
                  : '继续提问或补充指令，Enter 发送，Shift+Enter 换行...'
              "
            />
            <div
              v-if="selectedKnowledgeItems.length || selectedSkillNames.length"
              class="flex w-full flex-wrap gap-1.5 px-3.5 pt-1"
            >
              <span
                v-for="kb in selectedKnowledgeItems"
                :key="`chip-kb-${kb.id}`"
                class="inline-flex h-[25px] max-w-[220px] items-center gap-1.5 rounded-lg border border-[var(--hairline)] bg-canvas pl-2 pr-1 text-[11.5px] font-medium text-muted-foreground"
              >
                <BookOpen class="size-[11px] shrink-0 text-pill-active-icon" />
                <span class="truncate">{{ kb.name }}</span>
                <button
                  type="button"
                  class="flex size-4 shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                  aria-label="移除知识库"
                  @click="toggleKnowledge(String(kb.id))"
                >
                  <X class="size-2.5" />
                </button>
              </span>
              <span
                v-for="skName in selectedSkillNames"
                :key="`chip-sk-${skName}`"
                class="inline-flex h-[25px] max-w-[220px] items-center gap-1.5 rounded-lg border border-[var(--hairline)] bg-canvas pl-2 pr-1 font-mono text-[11px] font-medium text-muted-foreground"
              >
                <Sparkles class="size-[11px] shrink-0 text-violet-500" />
                <span class="truncate">{{ skName }}</span>
                <button
                  type="button"
                  class="flex size-4 shrink-0 items-center justify-center rounded text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                  aria-label="移除技能"
                  @click="toggleSkill(skName)"
                >
                  <X class="size-2.5" />
                </button>
              </span>
            </div>
          </PromptInputBody>
          <PromptInputFooter class="px-3 pb-2.5 pt-2">
            <PromptInputTools class="min-w-0 flex-1 gap-1">
              <PromptActionMenu :disabled="runtimeResourcesLoading" />
              <Popover v-model:open="knowledgeSelectorOpen">
                <PopoverTrigger as-child>
                  <PromptInputButton
                    :disabled="runtimeResourcesLoading"
                    class="h-[30px] rounded-[9px] px-2.5 text-xs"
                    :class="
                      selectedKnowledgeIds.length
                        ? 'bg-accent-soft font-medium text-pill-active-icon hover:bg-accent-soft'
                        : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                    "
                    aria-label="选择知识库"
                    title="选择检索的知识库"
                  >
                    <BookOpen class="size-3.5" />
                    <span>知识库</span>
                    <span
                      v-if="selectedKnowledgeIds.length"
                      class="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-accent-soft px-1 text-[10.5px] font-semibold tabular-nums"
                    >
                      {{ selectedKnowledgeIds.length }}
                    </span>
                    <ChevronDown class="size-3 opacity-60" />
                  </PromptInputButton>
                </PopoverTrigger>
                <PopoverContent
                  :side="isNewChatStage ? 'bottom' : 'top'"
                  align="start"
                  :side-offset="10"
                  class="w-72 rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]"
                >
                  <div
                    class="flex items-center justify-between px-3 pb-1 pt-2.5 text-[11.5px] font-semibold text-muted-foreground"
                  >
                    <span>检索知识库</span>
                    <button
                      v-if="selectedKnowledgeIds.length"
                      type="button"
                      class="rounded px-1.5 py-0.5 text-[11px] font-medium hover:bg-surface-hover hover:text-foreground"
                      @click="clearKnowledges"
                    >
                      清空
                    </button>
                  </div>
                  <Command class="bg-transparent">
                    <CommandInput placeholder="搜索知识库..." />
                    <CommandList class="max-h-56">
                      <CommandEmpty>没有匹配的知识库</CommandEmpty>
                      <CommandGroup>
                        <CommandItem
                          v-for="knowledge in enabledKnowledges"
                          :key="knowledge.id"
                          :value="`${knowledge.name} ${knowledge.id}`"
                          class="gap-2 rounded-lg"
                          @select="toggleKnowledge(String(knowledge.id))"
                        >
                          <BookOpen class="size-3.5 shrink-0 text-muted-foreground" />
                          <span class="min-w-0 flex-1 truncate">{{ knowledge.name }}</span>
                          <Check
                            class="size-3.5 shrink-0 text-pill-active-icon"
                            :class="
                              selectedKnowledgeIds.includes(String(knowledge.id))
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
                    class="h-[30px] rounded-[9px] px-2.5 text-xs"
                    :class="
                      selectedSkillNames.length
                        ? 'bg-accent-soft font-medium text-pill-active-icon hover:bg-accent-soft'
                        : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                    "
                    aria-label="选择技能"
                    title="挑选启用的 Skills"
                  >
                    <Sparkles class="size-3.5" />
                    <span>Skills</span>
                    <span
                      v-if="selectedSkillNames.length"
                      class="inline-flex h-4 min-w-4 items-center justify-center rounded-full bg-accent-soft px-1 text-[10.5px] font-semibold tabular-nums"
                    >
                      {{ selectedSkillNames.length }}
                    </span>
                    <ChevronDown class="size-3 opacity-60" />
                  </PromptInputButton>
                </PopoverTrigger>
                <PopoverContent
                  :side="isNewChatStage ? 'bottom' : 'top'"
                  align="start"
                  :side-offset="10"
                  class="w-72 rounded-2xl border border-[var(--hairline)] bg-popover p-0 shadow-[var(--popover-shadow)]"
                >
                  <div
                    class="flex items-center justify-between px-3 pb-1 pt-2.5 text-[11.5px] font-semibold text-muted-foreground"
                  >
                    <span>挑选 Skills</span>
                    <button
                      v-if="selectedSkillNames.length"
                      type="button"
                      class="rounded px-1.5 py-0.5 text-[11px] font-medium hover:bg-surface-hover hover:text-foreground"
                      @click="clearSkills"
                    >
                      清空
                    </button>
                  </div>
                  <Command class="bg-transparent">
                    <CommandInput placeholder="搜索技能..." />
                    <CommandList class="max-h-56">
                      <CommandEmpty>没有匹配的技能</CommandEmpty>
                      <CommandGroup>
                        <CommandItem
                          v-for="skill in enabledSkills"
                          :key="skill.id"
                          :value="`${skill.name} ${skill.description} ${skill.id}`"
                          class="items-start gap-2 rounded-lg"
                          @select="toggleSkill(skill.name)"
                        >
                          <Sparkles class="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
                          <span class="min-w-0 flex-1">
                            <span class="block truncate font-mono text-xs">{{ skill.name }}</span>
                            <span
                              v-if="skill.description"
                              class="block truncate text-[11px] text-muted-foreground"
                            >
                              {{ skill.description }}
                            </span>
                          </span>
                          <Check
                            class="mt-0.5 size-3.5 shrink-0 text-pill-active-icon"
                            :class="
                              selectedSkillNames.includes(skill.name) ? 'opacity-100' : 'opacity-0'
                            "
                          />
                        </CommandItem>
                      </CommandGroup>
                    </CommandList>
                  </Command>
                </PopoverContent>
              </Popover>

              <PromptInputButton
                :disabled="sending || historyLoading"
                class="h-[30px] rounded-[9px] px-2.5 text-xs"
                :class="
                  planModeEnabled
                    ? 'bg-accent-soft font-medium text-pill-active-icon hover:bg-accent-soft'
                    : 'text-muted-foreground hover:bg-surface-hover hover:text-foreground'
                "
                :aria-pressed="planModeEnabled"
                aria-label="计划模式"
                title="计划模式"
                @click="planModeEnabled = !planModeEnabled"
              >
                <Lightbulb class="size-3.5" />
                <span class="hidden sm:inline">计划</span>
              </PromptInputButton>
            </PromptInputTools>

            <PromptInputTools class="shrink-0 gap-1">
              <ModelSelector v-model:open="modelSelectorOpen">
                <ModelSelectorTrigger as-child>
                  <PromptInputButton
                    :disabled="runtimeResourcesLoading"
                    aria-label="切换模型"
                    title="切换对话模型"
                    class="h-[30px] rounded-[9px] px-2 text-xs font-medium text-muted-foreground hover:bg-surface-hover hover:text-foreground"
                  >
                    <span class="size-1.5 shrink-0 rounded-full bg-pill-active-icon" />
                    <span class="max-w-28 truncate font-mono sm:max-w-40">{{
                      selectedModelLabel
                    }}</span>
                    <ChevronDown class="size-3 opacity-60" />
                  </PromptInputButton>
                </ModelSelectorTrigger>
                <ModelSelectorContent title="选择模型">
                  <ModelSelectorInput placeholder="搜索模型..." />
                  <ModelSelectorList>
                    <ModelSelectorEmpty>没有可用模型</ModelSelectorEmpty>
                    <ModelSelectorGroup heading="切换对话模型">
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
                class="size-[30px] rounded-[9px]"
                aria-label="语音输入"
                title="语音输入"
              />
              <PromptInputButton
                v-if="sending"
                class="size-8 rounded-full"
                aria-label="停止生成"
                @click="stopRun"
              >
                <Square class="size-3.5" />
              </PromptInputButton>
              <PromptInputSubmit
                v-else
                class="size-8 rounded-full"
                aria-label="发送消息"
                :disabled="historyLoading"
              >
                <ArrowUp class="size-3.5" />
              </PromptInputSubmit>
            </PromptInputTools>
          </PromptInputFooter>
        </PromptInput>

        <div v-if="isNewChatStage" class="mt-3.5 flex flex-wrap items-center justify-center gap-2">
          <button
            v-for="qp in quickPrompts"
            :key="qp.title"
            type="button"
            class="inline-flex h-8 items-center gap-1.5 rounded-full border border-[var(--hairline)] bg-surface/70 px-3.5 text-xs font-medium text-muted-foreground transition-all hover:-translate-y-0.5 hover:border-transparent hover:bg-surface hover:text-foreground hover:shadow-[var(--mc-elev-pill)]"
            @click="submit({ text: qp.prompt, files: [] })"
          >
            <component :is="qp.icon" class="size-[13px] opacity-75" />
            <span>{{ qp.title }}</span>
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
