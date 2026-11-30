<template>
  <div class="flex h-full min-h-0 flex-col overflow-hidden bg-slate-100/70">
    <header
      class="flex h-16 shrink-0 items-center justify-between border-b border-slate-200 bg-white px-6"
    >
      <div class="flex min-w-0 items-center gap-3">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="size-8 shrink-0 text-slate-500 hover:bg-slate-100 hover:text-slate-950"
              @click="goBack"
            >
              <ArrowLeft class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>返回</TooltipContent>
        </Tooltip>

        <div v-if="loading" class="h-6 w-40 animate-pulse rounded bg-muted" />
        <div v-else class="flex min-w-0 items-center gap-3">
          <div
            class="flex size-9 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700"
          >
            <component
              v-if="pluginData.icon?.uri && getLucideIconComponent(pluginData.icon.uri)"
              :is="getLucideIconComponent(pluginData.icon?.uri)"
              class="h-4 w-4"
            />
            <Plug v-else class="h-4 w-4" />
          </div>
          <div class="flex min-w-0 flex-col">
            <div class="flex items-center gap-1.5">
              <h1 class="truncate text-base font-semibold text-slate-950">
                {{ pluginData.name || "未命名插件" }}
              </h1>
              <Badge
                variant="outline"
                class="rounded-md"
                :class="isPluginRuntimeAvailable() && tools.length > 0
                  ? 'border-emerald-200 bg-emerald-50 text-emerald-700'
                  : 'border-amber-200 bg-amber-50 text-amber-700'"
              >
                {{ pluginRuntimeStatus }}
              </Badge>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="size-7 shrink-0 text-slate-400 hover:bg-slate-100 hover:text-slate-950"
                    @click="openEditDialog"
                  >
                    <Edit3 class="h-3.5 w-3.5" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>编辑信息</TooltipContent>
              </Tooltip>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-slate-500">
              <span v-if="pluginData.description" class="truncate">{{
                pluginData.description
              }}</span>
              <span v-else class="text-muted-foreground/60">暂无描述</span>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-1">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button
              variant="ghost"
              size="icon"
              class="size-8 text-slate-400 hover:bg-red-50 hover:text-red-600"
              @click="handleDeletePlugin"
            >
              <Trash2 class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>删除插件</TooltipContent>
        </Tooltip>
      </div>
    </header>

    <!-- 加载状态 -->
    <div v-if="loading" class="flex flex-1 items-center justify-center bg-white">
      <Spinner class="h-8 w-8" />
    </div>

    <div v-else class="relative flex min-h-0 flex-1 overflow-hidden p-5">
      <div
        class="flex min-h-0 w-full overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
      >
        <aside class="flex w-[340px] shrink-0 flex-col border-r border-slate-200 bg-slate-50/60">
          <div class="border-b border-slate-200 bg-white px-4 py-4">
            <div class="flex items-center justify-between gap-3">
              <div>
                <h2 class="text-sm font-semibold text-slate-950">运行工具</h2>
              </div>
              <div class="flex items-center gap-1.5">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      variant="outline"
                      size="sm"
                      class="gap-1 border-slate-200 bg-white"
                      @click="showBatchImportDialog = true"
                    >
                      <Upload class="h-3.5 w-3.5" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>批量同步工具契约</TooltipContent>
                </Tooltip>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <Button
                      size="sm"
                      class="gap-1 bg-slate-950 text-white hover:bg-slate-800"
                      @click="openAddToolDialog"
                    >
                      <Plus class="h-3.5 w-3.5" />
                    </Button>
                  </TooltipTrigger>
                  <TooltipContent>添加工具</TooltipContent>
                </Tooltip>
              </div>
            </div>
          </div>

          <div class="flex-1 overflow-y-auto p-3">
            <div
              v-if="tools.length === 0"
              class="flex flex-col items-center justify-center py-16 text-muted-foreground"
            >
              <Wrench class="mb-2 h-8 w-8" />
              <p class="text-sm">暂无工具</p>
              <p class="mt-1 text-xs">添加单个工具，或从 OpenAPI 契约批量同步。</p>
            </div>

            <div v-else class="space-y-2">
              <div
                v-for="tool in tools"
                :key="tool.id"
                class="group cursor-pointer rounded-lg border p-3 transition"
                :class="
                  selectedToolId === tool.id
                    ? 'border-slate-300 bg-white shadow-sm'
                    : 'border-slate-200 bg-white/70 hover:border-slate-300 hover:bg-white'
                "
                @click="selectTool(tool)"
              >
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0 flex-1">
                    <div class="flex items-center gap-2">
                      <div
                        class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md"
                        :class="
                          selectedToolId === tool.id
                            ? 'bg-slate-950 text-white'
                            : 'bg-slate-100 text-slate-600'
                        "
                      >
                        <Wrench class="h-3.5 w-3.5" />
                      </div>
                      <span class="truncate text-sm font-medium text-slate-950">{{
                        tool.name
                      }}</span>
                    </div>
                    <p v-if="tool.desc" class="mt-1.5 line-clamp-2 pl-8 text-xs text-slate-500">
                      {{ tool.desc }}
                    </p>
                    <p class="mt-2 truncate pl-8 font-mono text-[11px] text-slate-400">
                      {{ tool.function_name || tool.path || tool.id }}
                    </p>
                    <div class="mt-2 flex flex-wrap gap-1.5 pl-8">
                      <span
                        class="rounded-md px-1.5 py-0.5 text-[10px] font-medium"
                        :class="
                          isToolRuntimeEnabled(tool)
                            ? 'bg-emerald-50 text-emerald-700'
                            : 'bg-amber-50 text-amber-700'
                        "
                      >
                        {{ isToolRuntimeEnabled(tool) ? "可调用" : "不可调用" }}
                      </span>
                      <span
                        class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[10px] font-medium text-slate-600"
                      >
                        {{ toolParameterCount(tool) }} 参数
                      </span>
                    </div>
                  </div>
                  <Button
                    variant="ghost"
                    size="icon-sm"
                    class="shrink-0 opacity-0 group-hover:opacity-100 text-muted-foreground hover:text-destructive"
                    @click.stop="handleDeleteTool(tool)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </Button>
                </div>
              </div>
            </div>
          </div>
        </aside>

        <!-- 右侧详情面板 -->
        <main class="flex min-w-0 flex-1 flex-col overflow-hidden bg-white">
          <!-- 未选中工具 -->
          <div v-if="!selectedTool" class="flex flex-1 items-center justify-center text-slate-500">
            <div class="flex flex-col items-center">
              <Wrench class="mb-2 h-10 w-10" />
              <p class="text-sm">选择一个工具</p>
            </div>
          </div>

          <!-- 工具详情 -->
          <div v-else class="flex flex-1 flex-col overflow-hidden">
            <div class="border-b border-slate-200 px-6 py-5">
              <div class="flex flex-wrap items-start justify-between gap-4">
                <div class="flex min-w-0 items-center gap-3">
                  <div
                    class="flex h-10 w-10 shrink-0 items-center justify-center rounded-lg bg-slate-100 text-slate-700"
                  >
                    <Wrench class="h-5 w-5" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <h2 class="truncate text-lg font-semibold text-slate-950">
                      {{ selectedTool.name }}
                    </h2>
                    <p v-if="selectedTool.desc" class="mt-1 text-sm text-slate-500">
                      {{ selectedTool.desc }}
                    </p>
                    <p class="mt-1 truncate font-mono text-xs text-slate-400">
                      {{ toolInvocationLabel(selectedTool) }}
                    </p>
                  </div>
                </div>
                <div class="flex gap-2">
                  <Badge
                    variant="outline"
                    class="rounded-md border-slate-200 bg-white text-slate-600"
                  >
                    {{ methodName(selectedTool.method).toUpperCase() }}
                  </Badge>
                  <Badge
                    variant="outline"
                    class="rounded-md border-slate-200 bg-white"
                    :class="
                      isToolRuntimeEnabled(selectedTool) ? 'text-emerald-700' : 'text-amber-700'
                    "
                  >
                    {{ isToolRuntimeEnabled(selectedTool) ? "运行可用" : "运行关闭" }}
                  </Badge>
                </div>
              </div>
            </div>

            <div class="flex min-h-0 flex-1 flex-col overflow-hidden">
              <Tabs v-model="activeToolTab" class="mx-6 mt-4 w-fit">
                <TabsList>
                <TabsTrigger value="validate">
                  运行验证
                </TabsTrigger>
                <TabsTrigger value="edit">
                  配置
                </TabsTrigger>
                </TabsList>
              </Tabs>

              <div v-if="activeToolTab === 'validate'" class="min-h-0 flex-1 overflow-hidden">
                <ScrollArea class="h-full">
                  <div class="grid gap-4 p-6 xl:grid-cols-[minmax(0,1fr)_340px]">
                    <div class="min-w-0">
                      <PluginToolRunValidationPanel
                        :tool="selectedTool"
                        :plugin-id="pluginId"
                        :api-schema="toolSchemaJSON(selectedTool)"
                        :runtime-available="isPluginRuntimeAvailable()"
                        :runtime-unavailable-reason="pluginRuntimeStatus"
                        @parsed="loadPlugin"
                      />
                    </div>

                    <aside class="min-w-0 space-y-4">
                      <div
                        class="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
                      >
                        <div class="border-b border-slate-200 bg-slate-50 px-4 py-3">
                          <div class="text-sm font-semibold text-slate-950">工具信息</div>
                        </div>
                        <div class="space-y-3 p-4 text-sm">
                          <div class="flex justify-between gap-3">
                            <span class="text-slate-500">插件</span>
                            <span
                              class="max-w-44 truncate font-medium text-slate-900"
                              :title="pluginData.name || '-'"
                              >{{ pluginData.name || "-" }}</span
                            >
                          </div>
                          <div class="flex justify-between gap-3">
                            <span class="text-slate-500">工具</span>
                            <span
                              class="max-w-44 truncate font-medium text-slate-900"
                              :title="selectedTool.name"
                              >{{ selectedTool.name }}</span
                            >
                          </div>
                          <div class="flex justify-between gap-3">
                            <span class="text-slate-500">调用名</span>
                            <span
                              class="max-w-44 truncate font-mono text-xs text-slate-900"
                              :title="toolRuntimeName(selectedTool)"
                              >{{ toolRuntimeName(selectedTool) }}</span
                            >
                          </div>
                          <div class="flex justify-between gap-3">
                            <span class="text-slate-500">验证</span>
                            <span class="max-w-44 truncate text-xs font-medium text-slate-900">HTTP</span>
                          </div>
                          <div class="flex justify-between gap-3">
                            <span class="text-slate-500">参数</span>
                            <span class="font-mono text-xs text-slate-900">{{
                              toolParameterCount(selectedTool)
                            }}</span>
                          </div>
                        </div>
                      </div>

                    </aside>
                  </div>
                </ScrollArea>
              </div>

              <div v-else class="min-h-0 flex-1 overflow-hidden">
                <ScrollArea class="h-full">
                  <div class="space-y-6 p-6">
                    <!-- 基本信息 -->
                    <div
                      class="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
                    >
                      <div class="border-b border-slate-200 bg-slate-50 px-4 py-3">
                        <div class="text-base font-semibold tracking-tight text-slate-950">
                          基本信息
                        </div>
                      </div>
                      <div class="space-y-4 px-4 py-4">
                        <div class="space-y-2">
                          <Label class="text-sm font-medium">名称</Label>
                          <Input v-model="toolEditForm.name" placeholder="工具名称" class="h-10" />
                        </div>
                        <Separator />
                        <div class="space-y-2">
                          <Label class="text-sm font-medium">描述</Label>
                          <Textarea
                            v-model="toolEditForm.description"
                            placeholder="工具描述"
                            class="min-h-[80px]"
                          />
                        </div>
                      </div>
                    </div>

                    <!-- 调用契约 -->
                    <div
                      class="overflow-hidden rounded-lg border border-slate-200 bg-white shadow-sm"
                    >
                      <div class="border-b border-slate-200 bg-slate-50 px-4 py-3">
                        <div class="text-base font-semibold tracking-tight text-slate-950">
                          调用契约
                        </div>
                      </div>
                      <div class="px-4 py-4">
                        <ToolParamEditor v-model="toolEditForm.api_schema_json" />
                      </div>
                    </div>

                    <!-- 保存按钮 -->
                    <div class="flex justify-end">
                      <LoadingButton :loading="savingTool" @click="saveTool">
                        保存工具
                      </LoadingButton>
                    </div>
                  </div>
                </ScrollArea>
              </div>
            </div>
          </div>
        </main>
      </div>
    </div>

    <!-- 编辑插件信息弹窗 -->
    <Dialog v-model:open="showEditDialog">
      <DialogContent class="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>编辑插件信息</DialogTitle>
          <DialogDescription>修改插件的图标、名称和描述信息</DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-4">
          <div class="grid grid-cols-4 items-center gap-4">
            <Label class="text-right">图标</Label>
            <div class="col-span-3">
              <IconPicker v-model="editFormData.icon_uri" />
            </div>
          </div>
          <div class="grid grid-cols-4 items-center gap-4">
            <Label class="text-right">名称</Label>
            <Input v-model="editFormData.name" class="col-span-3" placeholder="请输入插件名称" />
          </div>
          <div class="grid grid-cols-4 items-start gap-4">
            <Label class="pt-2 text-right">描述</Label>
            <Textarea
              v-model="editFormData.description"
              class="col-span-3"
              placeholder="请输入插件描述"
              rows="3"
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showEditDialog = false">取消</Button>
          <Button @click="handleSaveEdit">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 添加工具弹窗 -->
    <Dialog v-model:open="showAddToolDialog">
      <DialogContent class="sm:max-w-[450px]">
        <DialogHeader>
          <DialogTitle>添加工具</DialogTitle>
          <DialogDescription>为插件添加工具。</DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-4">
          <div class="space-y-2">
            <Label>名称 <span class="text-destructive">*</span></Label>
            <Input v-model="addToolForm.name" placeholder="请输入工具名称" />
            <p v-if="addToolErrors.name" class="text-sm text-destructive">
              {{ addToolErrors.name }}
            </p>
          </div>
          <div class="space-y-2">
            <Label>描述</Label>
            <Textarea v-model="addToolForm.description" placeholder="请输入工具描述" rows="3" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showAddToolDialog = false">取消</Button>
          <LoadingButton :loading="addingTool" @click="handleAddTool">确认添加</LoadingButton>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 批量同步工具契约弹窗 -->
    <BatchImportDialog
      v-model:open="showBatchImportDialog"
      :plugin-id="pluginId"
      @success="handleBatchImportSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from "vue";
import { useRoute, useRouter } from "vue-router";
import { toast } from "vue-sonner";
import {
  ArrowLeft,
  Edit3,
  Plus,
  Plug,
  Trash2,
  Upload,
  Wrench,
} from "lucide-vue-next";
import {
  GetPlugin,
  UpdatePlugin,
  DeletePlugin,
  type Plugin,
  ListTools,
  CreateAPI,
  UpdateTool,
  DeleteTool,
  isPluginRuntimeEnabled,
  isToolRuntimeEnabled,
  APIMethod,
  PluginParamLocation,
  PluginParamType,
  type Tool,
  type PluginAPIParameter,
} from "@/api/mindcore/v1/plugin";
import { useMindcoreRequest } from "@/views/mindcore/shared/composables";
import { useConfirm } from "@/composables/useConfirm";
import { getLucideIconComponent } from "@/utils/icons";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import LoadingButton from "@/components/ui/button/LoadingButton.vue";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { Label } from "@/components/ui/label";
import { ScrollArea } from "@/components/ui/scroll-area";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { Tabs, TabsList, TabsTrigger } from "@/components/ui/tabs";
import IconPicker from "@/components/icon-picker/index.vue";
import ToolParamEditor from "../components/ToolParamEditor.vue";
import PluginToolRunValidationPanel from "../components/ToolRunValidationPanel.vue";
import BatchImportDialog from "../components/BatchImportDialog.vue";

const route = useRoute();
const router = useRouter();
const confirmDialog = useConfirm();

const savingTool = ref(false);
const addingTool = ref(false);
const showEditDialog = ref(false);
const showAddToolDialog = ref(false);
const showBatchImportDialog = ref(false);

const pluginId = ref("");
const pluginData = reactive<Partial<Plugin>>({
  name: "",
  description: "",
  icon: { uri: "", url: "" },
});

const {
  loading: pluginLoading,
  data: pluginRes,
  send: fetchPlugin,
} = useMindcoreRequest(() => GetPlugin(pluginId.value), { immediate: false });

const {
  loading: toolsLoading,
  data: toolsRes,
  send: fetchTools,
} = useMindcoreRequest(() => ListTools(pluginId.value, { page: 1, page_size: 100 }), {
  immediate: false,
  initialData: { items: [] as Tool[] },
});

const loading = computed(() => pluginLoading.value || toolsLoading.value);

const editFormData = reactive({
  name: "",
  description: "",
  icon_uri: "",
});

const tools = ref<Tool[]>([]);
const selectedToolId = ref<string>("");

const activeToolTab = ref<"validate" | "edit">("validate");

const toolEditForm = reactive({
  name: "",
  description: "",
  api_schema_json: "",
});

const addToolForm = reactive({
  name: "",
  description: "",
});

const addToolErrors = reactive<Record<string, string>>({});

const selectedTool = computed(() => tools.value.find((t) => t.id === selectedToolId.value) || null);

const pluginRuntimeStatus = computed(() => {
  if (toolsLoading.value) return "加载中";
  if (!isPluginRuntimeAvailable()) return "插件未启用";
  if (tools.value.length === 0) return "待配置工具";
  return "运行可用";
});

function isPluginRuntimeAvailable() {
  return isPluginRuntimeEnabled(pluginData);
}

function goBack() {
  router.push({ path: "/mindcore/library", query: { tab: "plugin" } });
}

async function loadPlugin() {
  pluginId.value = (route.query.id as string) || "";
  if (!pluginId.value) {
    toast.error("缺少插件 ID");
    goBack();
    return;
  }

  try {
    await Promise.all([fetchPlugin(), fetchTools()]);
    const pluginResData = pluginRes.value;
    if (pluginResData) {
      pluginData.name = pluginResData.name;
      pluginData.description = pluginResData.description;
      pluginData.icon = pluginResData.icon;
      pluginData.status = pluginResData.status;
      pluginData.updated_at = pluginResData.updated_at;
    }

    tools.value = toolsRes.value?.items || [];

    if (tools.value.length > 0 && !selectedToolId.value) {
      selectTool(tools.value[0]);
    }
  } catch (error) {
    toast.error("加载插件失败");
  }
}

async function selectTool(tool: Tool) {
  selectedToolId.value = tool.id;
  activeToolTab.value = "validate";
  toolEditForm.name = tool.name;
  toolEditForm.description = tool.desc;
  toolEditForm.api_schema_json = toolSchemaJSON(tool);
}

function toolInvocationLabel(tool: Tool | null): string {
  if (!tool) return "-";
  const operation = toolRuntimeName(tool);
  const path = tool.path || "/default";
  return `${operation} -> ${methodName(tool.method).toUpperCase()} ${path}`;
}

function toolRuntimeName(tool: Tool | null): string {
  if (!tool) return "-";
  return tool.function_name || tool.name || String(tool.id || "-");
}

function toolParameterCount(tool: Tool | null): number {
  if (!tool) return 0;
  if (tool.request_params?.length) return tool.request_params.length;
  return extractToolSchemaParameters(tool).length;
}

function toolSchemaJSON(tool: Tool | null): string {
  if (!tool) return "";
  if (tool.api_schema_json?.trim()) {
    return prettySchemaJSON(tool.api_schema_json);
  }
  const parameters = (tool.request_params || []).map(pluginParamToOpenAPI);
  const responseParams = (tool.response_params || []).map(pluginParamToOpenAPI);
  return JSON.stringify(
    {
      openapi: "3.0.0",
      paths: {
        [tool.path || "/default"]: {
          [methodName(tool.method)]: {
            operationId: tool.function_name || tool.name || "tool",
            parameters,
            "x-response-params": responseParams,
          },
        },
      },
      request_params: tool.request_params || [],
      response_params: tool.response_params || [],
    },
    null,
    2
  );
}

type ToolSchemaContract = {
  path: string;
  method: APIMethod;
  operationId: string;
};

function createDefaultToolSchema(name: string, description?: string): string {
  const operationId = normalizeOperationId(name);
  return JSON.stringify(
    {
      openapi: "3.0.0",
      paths: {
        [`/${operationId}`]: {
          post: {
            operationId,
            summary: name.trim(),
            description: description?.trim() || "",
            parameters: [],
            responses: {
              "200": {
                description: "ok",
              },
            },
          },
        },
      },
    },
    null,
    2
  );
}

function normalizeOperationId(value: string): string {
  const normalized = value
    .trim()
    .replace(/[^a-zA-Z0-9_]+/g, "_")
    .replace(/^_+|_+$/g, "")
    .toLowerCase();
  if (normalized) return normalized;
  return `tool_${Date.now().toString(36)}`;
}

function readToolSchemaContract(raw: string): { contract?: ToolSchemaContract; error?: string } {
  if (!raw.trim()) {
    return { error: "请先配置工具调用契约" };
  }
  let parsed: any;
  try {
    parsed = JSON.parse(raw);
  } catch (e: any) {
    return { error: `调用契约 JSON 格式错误：${e?.message || "无法解析"}` };
  }
  const paths = parsed?.paths;
  if (!paths || typeof paths !== "object") {
    return { error: "调用契约缺少 paths" };
  }
  for (const [path, methods] of Object.entries(paths)) {
    if (!path.startsWith("/")) {
      return { error: "工具路径必须以 / 开头" };
    }
    if (!methods || typeof methods !== "object") continue;
    const methodMap = methods as Record<string, any>;
    for (const method of ["post", "get", "put", "patch", "delete"]) {
      const operation = methodMap[method];
      if (!operation || typeof operation !== "object") continue;
      const operationId = String(operation.operationId || "").trim();
      if (!operationId) {
        return { error: "调用配置缺少 operationId" };
      }
      return { contract: { path, method: apiMethodFromName(method), operationId } };
    }
  }
  return { error: "调用契约缺少可运行的 HTTP operation" };
}

function apiMethodFromName(method: string): APIMethod {
  switch (method) {
    case "get":
      return APIMethod.API_METHOD_GET;
    case "put":
      return APIMethod.API_METHOD_PUT;
    case "delete":
      return APIMethod.API_METHOD_DELETE;
    case "patch":
      return APIMethod.API_METHOD_PATCH;
    default:
      return APIMethod.API_METHOD_POST;
  }
}

function extractToolSchemaParameters(tool: Tool | null): unknown[] {
  if (!tool?.api_schema_json?.trim()) return [];
  try {
    const parsed = JSON.parse(tool.api_schema_json);
    if (Array.isArray(parsed)) return parsed;
    if (Array.isArray(parsed?.request_params)) return parsed.request_params;
    if (Array.isArray(parsed?.parameters)) return parsed.parameters;
    const paths = parsed?.paths;
    if (!paths || typeof paths !== "object") return [];
    for (const pathSpec of Object.values(paths)) {
      if (!pathSpec || typeof pathSpec !== "object") continue;
      const methods = pathSpec as Record<string, any>;
      for (const method of ["post", "get", "put", "patch", "delete"]) {
        if (Array.isArray(methods[method]?.parameters)) {
          return methods[method].parameters;
        }
      }
    }
  } catch {
    return [];
  }
  return [];
}

function prettySchemaJSON(value: string): string {
  try {
    return JSON.stringify(JSON.parse(value), null, 2);
  } catch {
    return value;
  }
}

function pluginParamToOpenAPI(param: PluginAPIParameter) {
  return {
    name: param.name,
    in: paramLocationName(param.location),
    required: !!param.is_required,
    description: param.desc || "",
    schema: { type: paramTypeName(param.type) },
  };
}

function methodName(method?: number) {
  switch (method) {
    case 2:
      return "post";
    case 3:
      return "put";
    case 4:
      return "delete";
    case 5:
      return "patch";
    default:
      return "get";
  }
}

function paramLocationName(location?: PluginParamLocation) {
  switch (location) {
    case PluginParamLocation.PLUGIN_PARAM_LOCATION_PATH:
      return "path";
    case PluginParamLocation.PLUGIN_PARAM_LOCATION_BODY:
      return "body";
    case PluginParamLocation.PLUGIN_PARAM_LOCATION_HEADER:
      return "header";
    default:
      return "query";
  }
}

function paramTypeName(type?: PluginParamType) {
  switch (type) {
    case PluginParamType.PLUGIN_PARAM_TYPE_INTEGER:
      return "integer";
    case PluginParamType.PLUGIN_PARAM_TYPE_NUMBER:
      return "number";
    case PluginParamType.PLUGIN_PARAM_TYPE_OBJECT:
      return "object";
    case PluginParamType.PLUGIN_PARAM_TYPE_ARRAY:
      return "array";
    case PluginParamType.PLUGIN_PARAM_TYPE_BOOL:
      return "boolean";
    default:
      return "string";
  }
}

function openEditDialog() {
  editFormData.name = pluginData.name || "";
  editFormData.description = pluginData.description || "";
  editFormData.icon_uri = pluginData.icon?.uri || "";
  showEditDialog.value = true;
}

async function handleSaveEdit() {
  if (!editFormData.name.trim()) {
    toast.error("请输入插件名称");
    return;
  }

  try {
    const res = await UpdatePlugin(pluginId.value, {
      name: editFormData.name,
      description: editFormData.description,
      icon: { uri: editFormData.icon_uri, url: "" },
    });
    pluginData.name = res.name;
    pluginData.description = res.description;
    if (res.icon) {
      pluginData.icon = res.icon;
    }
    toast.success("更新成功");
    showEditDialog.value = false;
  } catch (error) {
    toast.error("更新失败");
  }
}

function openAddToolDialog() {
  addToolForm.name = "";
  addToolForm.description = "";
  Object.keys(addToolErrors).forEach((k) => delete addToolErrors[k]);
  showAddToolDialog.value = true;
}

async function handleAddTool() {
  Object.keys(addToolErrors).forEach((k) => delete addToolErrors[k]);
  if (!addToolForm.name.trim()) {
    addToolErrors.name = "请输入工具名称";
    return;
  }

  addingTool.value = true;
  try {
    const apiSchemaJson = createDefaultToolSchema(addToolForm.name, addToolForm.description);
    const { contract, error } = readToolSchemaContract(apiSchemaJson);
    if (!contract) {
      toast.error(error || "工具契约无效");
      return;
    }
    const res = await CreateAPI({
      plugin_id: pluginId.value,
      name: addToolForm.name,
      desc: addToolForm.description || "",
      path: contract.path,
      method: contract.method,
    });
    if (res?.api_id) {
      await UpdateTool(res.api_id, {
        name: addToolForm.name,
        description: addToolForm.description || "",
        api_schema_json: apiSchemaJson,
      });
      const newTool: Tool = {
        id: res.api_id,
        plugin_id: pluginId.value,
        name: addToolForm.name,
        desc: addToolForm.description || "",
        path: contract.path,
        method: contract.method,
        function_name: contract.operationId,
        api_schema_json: apiSchemaJson,
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      tools.value.push(newTool);
      selectTool(newTool);
      toast.success("工具添加成功");
    }
    showAddToolDialog.value = false;
  } catch (error) {
    toast.error("添加工具失败");
  } finally {
    addingTool.value = false;
  }
}

function handleBatchImportSuccess(createdTools: Tool[]) {
  for (const tool of createdTools) {
    tools.value.push(tool);
  }
  if (createdTools.length > 0 && !selectedToolId.value) {
    selectTool(createdTools[0]);
  }
}

async function handleDeleteTool(tool: Tool) {
  const confirmed = await confirmDialog.show({
    title: "删除工具",
    content: `确定要删除工具「${tool.name}」吗？此操作无法撤销。`,
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!confirmed) return;

  try {
    await DeleteTool(tool.id);
    tools.value = tools.value.filter((t) => t.id !== tool.id);
    if (selectedToolId.value === tool.id) {
      selectedToolId.value = "";
    }
    toast.success("工具已删除");
  } catch (error) {
    toast.error("删除工具失败");
  }
}

async function saveTool() {
  if (!selectedTool.value) return;
  if (!toolEditForm.name.trim()) {
    toast.error("请输入工具名称");
    return;
  }

  savingTool.value = true;
  try {
    const { error } = readToolSchemaContract(toolEditForm.api_schema_json);
    if (error) {
      toast.error(error);
      return;
    }
    const toolId = selectedTool.value.id;
    await UpdateTool(toolId, {
      name: toolEditForm.name,
      description: toolEditForm.description,
      api_schema_json: toolEditForm.api_schema_json,
    });
    await loadPlugin();
    const refreshed = tools.value.find((t) => t.id === toolId);
    if (refreshed) {
      selectTool(refreshed);
    }
    toast.success("工具保存成功");
  } catch (error) {
    toast.error("保存工具失败");
  } finally {
    savingTool.value = false;
  }
}

async function handleDeletePlugin() {
  const confirmed = await confirmDialog.show({
    title: "删除插件",
    content: "确定要删除此插件吗？删除后无法恢复。",
    confirmText: "删除",
    confirmVariant: "destructive",
  });
  if (!confirmed) return;
  try {
    await DeletePlugin(pluginId.value);
    toast.success("插件已删除");
    router.push({ path: "/mindcore/library", query: { tab: "plugin" } });
  } catch (error) {
    toast.error("删除失败");
  }
}

onMounted(() => {
  loadPlugin();
});
</script>
