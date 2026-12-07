import { computed, ref } from "vue";
import { ListAgents } from "@cool/api/mindcore/v1/agent";
import {
  DeleteSession,
  ListSessions,
  type Session,
  type SessionEvent,
} from "@cool/api/mindcore/v1/session";

export interface RecentSessionItem {
  id: string;
  agentId: string;
  title: string;
  updatedAt: string;
}

const sessions = ref<Session[]>([]);
const loading = ref(false);
const loaded = ref(false);
const deletingId = ref<string | null>(null);
const activeSessionId = ref("");
const defaultAgentId = ref("");

let inflightLoad: Promise<void> | null = null;
let inflightDefaultAgent: Promise<string> | null = null;

export function parseSessionJson(raw?: string) {
  if (!raw) return null;
  try {
    return JSON.parse(raw);
  } catch {
    return null;
  }
}

export function extractFirstText(value: unknown): string {
  if (value == null) return "";
  if (typeof value === "string") return value;
  if (Array.isArray(value)) return value.map(extractFirstText).filter(Boolean).join("\n");
  if (typeof value !== "object") return String(value);
  const object = value as Record<string, any>;
  const direct = object.text || object.content || object.answer || object.output || object.message;
  if (direct) return extractFirstText(direct);
  if (object.choices?.length) {
    return extractFirstText(object.choices[0]?.message || object.choices[0]?.delta || object.choices[0]);
  }
  if (object.parts?.length) return extractFirstText(object.parts);
  if (object.response) return extractFirstText(object.response);
  return "";
}

export function extractSessionEventText(event?: SessionEvent) {
  if (!event) return "";
  return extractFirstText(parseSessionJson(event.content_json) || parseSessionJson(event.raw_json) || "").trim();
}

export function parseSessionAgentId(session: Session) {
  const state = parseSessionJson(session.state_json);
  if (!state || typeof state !== "object") return "";
  return String((state as Record<string, unknown>).agent_id || "");
}

export function extractSessionTitle(events: SessionEvent[] = []) {
  const firstUserMessage = events.find((event) => event.author === "user");
  return (
    extractSessionEventText(firstUserMessage || events[0])
      .replace(/\s+/g, " ")
      .trim() || "新会话"
  );
}

/** 获取默认可运行智能体 ID（优先默认发布，其次首个已发布） */
export async function resolveDefaultAgentId(force = false): Promise<string> {
  if (defaultAgentId.value && !force) return defaultAgentId.value;
  if (inflightDefaultAgent) return inflightDefaultAgent;
  inflightDefaultAgent = (async () => {
    try {
      const defRes = await ListAgents({
        page: 1,
        page_size: 1,
        status: 1,
        published_only: true,
        default_only: true,
      });
      const defTarget = defRes.items?.[0];
      if (defTarget?.id) {
        defaultAgentId.value = String(defTarget.id);
        return defaultAgentId.value;
      }
      const anyRes = await ListAgents({
        page: 1,
        page_size: 1,
        status: 1,
        published_only: true,
      });
      const anyTarget = anyRes.items?.[0];
      if (anyTarget?.id) {
        defaultAgentId.value = String(anyTarget.id);
        return defaultAgentId.value;
      }
      return "";
    } catch {
      return "";
    } finally {
      inflightDefaultAgent = null;
    }
  })();
  return inflightDefaultAgent;
}

const recentSessions = computed<RecentSessionItem[]>(() => {
  return sessions.value
    .map((session) => ({
      id: session.id,
      agentId: parseSessionAgentId(session),
      title: extractSessionTitle(session.events),
      updatedAt: session.updated_at || session.created_at,
    }))
    .toSorted((left, right) => Date.parse(right.updatedAt || "0") - Date.parse(left.updatedAt || "0"));
});

async function loadSessions(force = false) {
  if (loaded.value && !force) return;
  if (inflightLoad) {
    await inflightLoad;
    if (!force) return;
  }
  loading.value = true;
  inflightLoad = (async () => {
    try {
      const result = await ListSessions({ page: 1, page_size: 100, only_meta: false });
      sessions.value = result.items || [];
      loaded.value = true;
    } finally {
      loading.value = false;
      inflightLoad = null;
    }
  })();
  await inflightLoad;
}

async function removeSession(id: string) {
  if (!id || deletingId.value) return false;
  deletingId.value = id;
  try {
    await DeleteSession(id);
    sessions.value = sessions.value.filter((session) => session.id !== id);
    if (activeSessionId.value === id) activeSessionId.value = "";
    return true;
  } finally {
    deletingId.value = null;
  }
}

export function setActiveSessionId(id: string) {
  activeSessionId.value = id;
}

export function setDefaultAgentId(id: string) {
  if (id) defaultAgentId.value = id;
}

export function useMindcoreSessions() {
  return {
    sessions,
    recentSessions,
    loading,
    loaded,
    deletingId,
    activeSessionId,
    defaultAgentId,
    loadSessions,
    removeSession,
    resolveDefaultAgentId,
    setActiveSessionId,
    setDefaultAgentId,
  };
}
