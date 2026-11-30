<template>
  <div class="flex h-screen min-h-0 flex-col overflow-hidden bg-muted">
    <!-- 顶部工具栏 -->
    <header class="flex h-14 items-center justify-between border-b bg-background px-4">
      <div class="flex min-w-0 items-center gap-3">
        <Tooltip>
          <TooltipTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 shrink-0" @click="goBack">
              <ArrowLeft class="h-4 w-4" />
            </Button>
          </TooltipTrigger>
          <TooltipContent>返回</TooltipContent>
        </Tooltip>

        <div v-if="loading" class="h-6 w-40 animate-pulse rounded bg-muted" />
        <div v-else class="flex min-w-0 items-center gap-3">
          <div class="flex h-8 w-8 shrink-0 items-center justify-center rounded-md bg-purple-600 text-white">
            <component
              v-if="pluginData.icon?.uri && getLucideIconComponent(pluginData.icon.uri)"
              :is="getLucideIconComponent(pluginData.icon?.uri)"
              class="h-4 w-4"
            />
            <Plug v-else class="h-4 w-4" />
          </div>
          <div class="flex min-w-0 flex-col">
            <div class="flex items-center gap-1.5">
              <h1 class="truncate text-sm font-semibold text-foreground">{{ pluginData.name || '未命名插件' }}</h1>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-6 w-6 shrink-0 text-muted-foreground hover:text-foreground" @click="openEditDialog">
                    <Edit3 class="h-3.5 w-3.5" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>编辑信息</TooltipContent>
              </Tooltip>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <span v-if="pluginData.description" class="truncate">{{ pluginData.description }}</span>
              <span v-else class="text-muted-foreground/60">暂无描述</span>
            </div>
          </div>
        </div>
      </div>

      <div class="flex items-center gap-1">
        <!-- 历史 -->
        <Button variant="ghost" size="sm" class="gap-1.5" @click="showHistoryDialog = true">
          <Clock class="h-3.5 w-3.5" />
          历史
        </Button>

        <!-- 发布 -->
        <Popover v-model:open="showPublishPopover">
          <PopoverTrigger as-child>
            <LoadingButton :loading="publishing" size="sm" class="ml-1">
              发布
            </LoadingButton>
          </PopoverTrigger>
          <PopoverContent class="w-80" align="end">
            <div class="space-y-4">
              <div class="space-y-2">
                <Label class="text-sm font-medium">
                  变更日志
                  <span class="text-destructive">*</span>
                </Label>
                <Textarea v-model="publishFormData.change_log" placeholder="请描述本次版本更新内容" rows="3" />
              </div>
              <div class="flex items-center justify-end gap-2">
                <Button variant="outline" size="sm" @click="showPublishPopover = false">取消</Button>
                <Button size="sm" @click="confirmPublish">确认发布</Button>
              </div>
            </div>
          </PopoverContent>
        </Popover>

        <!-- 更多操作 -->
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon" class="h-8 w-8 text-muted-foreground hover:text-foreground">
              <MoreHorizontal class="h-4 w-4" />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            <DropdownMenuItem @click="handleExport">
              <Download class="mr-2 h-4 w-4" />
              导出
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem @click="handleDeletePlugin" class="text-destructive">
              <Trash2 class="mr-2 h-4 w-4" />
              删除插件
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>

    <!-- 加载状态 -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <Spinner class="h-8 w-8" />
    </div>

    <!-- 主内容区 -->
    <div v-else class="relative flex min-h-0 flex-1 overflow-hidden">
      <!-- 左侧工具列表面板 -->
      <aside class="flex w-[320px] shrink-0 flex-col border-r bg-white">
        <div class="flex items-center justify-between border-b px-4 py-3">
          <div>
            <h2 class="text-sm font-semibold text-foreground">工具列表</h2>
            <p class="text-xs text-muted-foreground">管理插件中的工具</p>
          </div>
          <div class="flex items-center gap-1.5">
            <Button variant="outline" size="sm" class="gap-1" @click="showBatchImportDialog = true">
              <Upload class="h-3.5 w-3.5" />
              批量导入
            </Button>
            <Button size="sm" class="gap-1" @click="openAddToolDialog">
              <Plus class="h-3.5 w-3.5" />
              添加
            </Button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto p-3">
          <div v-if="tools.length === 0" class="flex flex-col items-center justify-center py-16 text-muted-foreground">
            <Wrench class="mb-2 h-8 w-8" />
            <p class="text-sm">暂无工具</p>
            <p class="mt-1 text-xs">点击上方"添加"按钮创建第一个工具</p>
          </div>

          <div v-else class="space-y-2">
            <div
              v-for="tool in tools"
              :key="tool.id"
              class="group cursor-pointer rounded-xl border p-3 transition-all duration-200"
              :class="selectedToolId === tool.id
                ? 'border-purple-300 bg-purple-50/60 shadow-sm'
                : 'border-border bg-card hover:border-purple-200 hover:bg-purple-50/30'"
              @click="selectTool(tool)"
            >
              <div class="flex items-start justify-between gap-2">
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md"
                      :class="selectedToolId === tool.id ? 'bg-purple-600 text-white' : 'bg-purple-100 text-purple-600'"
                    >
                      <Wrench class="h-3.5 w-3.5" />
                    </div>
                    <span class="truncate text-sm font-medium text-foreground">{{ tool.name }}</span>
                  </div>
                  <p v-if="tool.desc" class="mt-1.5 line-clamp-2 pl-8 text-xs text-muted-foreground">{{ tool.desc }}</p>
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
      <main class="flex min-w-0 flex-1 flex-col overflow-hidden">
        <!-- 未选中工具 -->
        <div v-if="!selectedTool" class="flex flex-1 items-center justify-center text-muted-foreground">
          <div class="flex flex-col items-center">
            <Wrench class="mb-2 h-10 w-10" />
            <p class="text-sm">选择左侧工具查看详情</p>
          </div>
        </div>

        <!-- 工具详情 -->
        <div v-else class="flex flex-1 flex-col overflow-hidden">
          <div class="border-b px-6 py-4">
            <div class="flex items-center gap-3">
              <div class="flex h-10 w-10 items-center justify-center rounded-xl bg-purple-100 text-purple-600">
                <Wrench class="h-5 w-5" />
              </div>
              <div class="min-w-0 flex-1">
                <h2 class="text-lg font-semibold text-foreground">{{ selectedTool.name }}</h2>
                <p v-if="selectedTool.desc" class="text-sm text-muted-foreground">{{ selectedTool.desc }}</p>
              </div>
            </div>
          </div>

          <Tabs v-model="activeToolTab" class="flex flex-1 flex-col overflow-hidden">
            <TabsList class="mx-6 mt-3 w-fit">
              <TabsTrigger value="edit">编辑</TabsTrigger>
              <TabsTrigger value="debug">调试</TabsTrigger>
            </TabsList>

            <TabsContent value="edit" class="flex-1 overflow-hidden">
              <ScrollArea class="h-full">
                <div class="space-y-6 p-6">
                  <!-- 基本信息 -->
                  <div class="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
                    <div class="border-b border-border bg-muted/30 px-4 py-3">
                      <div class="text-base font-semibold tracking-tight text-foreground">基本信息</div>
                      <div class="text-xs leading-4 text-muted-foreground">工具的名称和描述信息</div>
                    </div>
                    <div class="space-y-4 px-4 py-4">
                      <div class="space-y-2">
                        <Label class="text-sm font-medium">名称</Label>
                        <Input v-model="toolEditForm.name" placeholder="工具名称" class="h-10" />
                      </div>
                      <Separator />
                      <div class="space-y-2">
                        <Label class="text-sm font-medium">描述</Label>
                        <Textarea v-model="toolEditForm.description" placeholder="工具描述" class="min-h-[80px]" />
                      </div>
                    </div>
                  </div>

                  <!-- API Schema -->
                  <div class="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
                    <div class="border-b border-border bg-muted/30 px-4 py-3">
                      <div class="text-base font-semibold tracking-tight text-foreground">API Schema</div>
                      <div class="text-xs leading-4 text-muted-foreground">定义工具的 API 接口规范（OpenAPI JSON 格式）</div>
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

                  <!-- 版本列表 -->
                  <div class="overflow-hidden rounded-lg border border-border bg-card shadow-sm">
                    <div class="border-b border-border bg-muted/30 px-4 py-3">
                      <div class="flex items-center justify-between">
                        <div>
                          <div class="text-base font-semibold tracking-tight text-foreground">工具版本</div>
                          <div class="text-xs leading-4 text-muted-foreground">工具的发布版本历史</div>
                        </div>
                        <Button size="sm" @click="showToolPublishDialog = true">
                          发布版本
                        </Button>
                      </div>
                    </div>
                    <div class="px-4 py-4">
                      <div v-if="toolVersions.length === 0" class="py-6 text-center text-sm text-muted-foreground">
                        暂无版本记录
                      </div>
                      <div v-else class="space-y-2">
                        <div
                          v-for="ver in toolVersions"
                          :key="ver.id"
                          class="flex items-center justify-between rounded-lg border border-border px-3 py-2"
                        >
                          <div class="flex items-center gap-2">
                            <Badge variant="secondary" class="text-xs">v{{ ver.version_number }}</Badge>
                            <span v-if="ver.change_log" class="text-sm text-foreground">{{ ver.change_log }}</span>
                          </div>
                          <span class="text-xs text-muted-foreground">{{ formatDate(ver.published_at || ver.created_at) }}</span>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </ScrollArea>
            </TabsContent>

            <TabsContent value="debug" class="flex-1 overflow-hidden">
              <ScrollArea class="h-full">
                <ToolDebugPanel
                  :tool="selectedTool"
                  :plugin-id="pluginId"
                  :api-schema="JSON.stringify(selectedTool.request_params)"
                  @parsed="loadPlugin"
                />
              </ScrollArea>
            </TabsContent>
          </Tabs>
        </div>
      </main>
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
            <Textarea v-model="editFormData.description" class="col-span-3" placeholder="请输入插件描述" rows="3" />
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
          <DialogDescription>为插件添加一个新的工具</DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-4">
          <div class="space-y-2">
            <Label>名称 <span class="text-destructive">*</span></Label>
            <Input v-model="addToolForm.name" placeholder="请输入工具名称" />
            <p v-if="addToolErrors.name" class="text-sm text-destructive">{{ addToolErrors.name }}</p>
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

    <!-- 发布工具版本弹窗 -->
    <Dialog v-model:open="showToolPublishDialog">
      <DialogContent class="sm:max-w-[450px]">
        <DialogHeader>
          <DialogTitle>发布工具版本</DialogTitle>
          <DialogDescription>发布工具的新版本</DialogDescription>
        </DialogHeader>
        <div class="grid gap-4 py-4">
          <div class="space-y-2">
            <Label>版本号</Label>
            <Input :model-value="'v' + nextToolVersionNumber" disabled />
          </div>
          <div class="space-y-2">
            <Label>变更日志 <span class="text-destructive">*</span></Label>
            <Textarea v-model="toolPublishForm.change_log" placeholder="请描述本次版本更新内容" rows="3" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="showToolPublishDialog = false">取消</Button>
          <LoadingButton :loading="publishingToolVersion" @click="confirmToolPublish">确认发布</LoadingButton>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 发布历史面板 -->
    <PluginHistoryPanel
      v-model:open="showHistoryDialog"
      :plugin-id="pluginId"
    />

    <!-- 批量导入工具弹窗 -->
    <BatchImportDialog
      v-model:open="showBatchImportDialog"
      :plugin-id="pluginId"
      @success="handleBatchImportSuccess"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  ArrowLeft,
  Clock,
  Download,
  Edit3,
  MoreHorizontal,
  Plus,
  Plug,
  Trash2,
  Upload,
  Wrench,
} from 'lucide-vue-next';
import {
  GetPlugin,
  UpdatePlugin,
  DeletePlugin,
  type Plugin,
  ListTools,
  CreateAPI,
  UpdateTool,
  DeleteTool,
  type Tool,
  ListToolVersions,
  type ToolVersion,
  CreateToolVersion,
  CreatePluginVersion,
} from '@/api/mindcore/v1/plugin';
import { getLucideIconComponent } from '@/utils/icons';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import { Label } from '@/components/ui/label';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Separator } from '@/components/ui/separator';
import { Spinner } from '@/components/ui/spinner';
import {
  Tabs,
  TabsContent,
  TabsList,
  TabsTrigger,
} from '@/components/ui/tabs';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Popover,
  PopoverContent,
  PopoverTrigger,
} from '@/components/ui/popover';
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from '@/components/ui/tooltip';
import IconPicker from '@/components/icon-picker/index.vue';
import ToolParamEditor from '../components/ToolParamEditor.vue';
import PluginHistoryPanel from '@/views/mindcore/library/components/PluginHistoryPanel.vue';
import BatchImportDialog from '../components/BatchImportDialog.vue';

const route = useRoute();
const router = useRouter();

const loading = ref(false);
const publishing = ref(false);
const savingTool = ref(false);
const addingTool = ref(false);
const showEditDialog = ref(false);
const showAddToolDialog = ref(false);
const showPublishPopover = ref(false);
const showHistoryDialog = ref(false);
const showBatchImportDialog = ref(false);

const pluginId = ref('');
const pluginData = reactive<Partial<Plugin>>({
  name: '',
  description: '',
  icon: { uri: '', url: '' },
});

const editFormData = reactive({
  name: '',
  description: '',
  icon_uri: '',
});

const publishFormData = reactive({
  change_log: '',
});

const showToolPublishDialog = ref(false);
const publishingToolVersion = ref(false);
const toolPublishForm = reactive({
  change_log: '',
});

const tools = ref<Tool[]>([]);
const selectedToolId = ref<string>('');
const toolVersions = ref<ToolVersion[]>([]);
const activeToolTab = ref('edit');

const toolEditForm = reactive({
  name: '',
  description: '',
  api_schema_json: '',
});

const addToolForm = reactive({
  name: '',
  description: '',
});

const addToolErrors = reactive<Record<string, string>>({});

const selectedTool = computed(() =>
  tools.value.find(t => t.id === selectedToolId.value) || null
);

const nextToolVersionNumber = computed(() => {
  if (toolVersions.value.length === 0) return 1;
  return Math.max(...toolVersions.value.map(v => v.version_number)) + 1;
});

function goBack() {
  router.push('/mindcore/library');
}

function formatDate(dateStr: string): string {
  if (!dateStr) return '';
  const d = new Date(dateStr);
  return d.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
  }).replace(/\//g, '-');
}

async function loadPlugin() {
  pluginId.value = (route.query.id as string) || '';
  if (!pluginId.value) {
    toast.error('缺少插件 ID');
    goBack();
    return;
  }

  loading.value = true;
  try {
    const [pluginRes, toolsRes] = await Promise.all([
      GetPlugin(pluginId.value),
      ListTools(pluginId.value, { page: 1, page_size: 100 }),
    ]);

    if (pluginRes) {
      pluginData.name = pluginRes.name;
      pluginData.description = pluginRes.description;
      pluginData.icon = pluginRes.icon;
      pluginData.version_name = pluginRes.version_name;
      pluginData.updated_at = pluginRes.updated_at;
    }

    tools.value = toolsRes?.items || [];

    if (tools.value.length > 0 && !selectedToolId.value) {
      selectTool(tools.value[0]);
    }
  } catch (error) {
    console.error(error);
    toast.error('加载插件失败');
  } finally {
    loading.value = false;
  }
}

async function selectTool(tool: Tool) {
  selectedToolId.value = tool.id;
  activeToolTab.value = 'edit';
  toolEditForm.name = tool.name;
  toolEditForm.description = tool.desc;
  toolEditForm.api_schema_json = JSON.stringify(tool.request_params) || '';

  try {
    const res = await ListToolVersions(tool.id, { page: 1, page_size: 20 });
    toolVersions.value = res?.items || [];
  } catch (error) {
    console.error(error);
    toolVersions.value = [];
  }
}

function openEditDialog() {
  editFormData.name = pluginData.name || '';
  editFormData.description = pluginData.description || '';
  editFormData.icon_uri = pluginData.icon?.uri || '';
  showEditDialog.value = true;
}

async function handleSaveEdit() {
  if (!editFormData.name.trim()) {
    toast.error('请输入插件名称');
    return;
  }

  try {
    const res = await UpdatePlugin(pluginId.value, {
      name: editFormData.name,
      description: editFormData.description,
      icon: { uri: editFormData.icon_uri, url: '' },
    });
    pluginData.name = res.name;
    pluginData.description = res.description;
    if (res.icon) {
      pluginData.icon = res.icon;
    }
    toast.success('更新成功');
    showEditDialog.value = false;
  } catch (error) {
    console.error(error);
    toast.error('更新失败');
  }
}

function openAddToolDialog() {
  addToolForm.name = '';
  addToolForm.description = '';
  Object.keys(addToolErrors).forEach(k => delete addToolErrors[k]);
  showAddToolDialog.value = true;
}

async function handleAddTool() {
  Object.keys(addToolErrors).forEach(k => delete addToolErrors[k]);
  if (!addToolForm.name.trim()) {
    addToolErrors.name = '请输入工具名称';
    return;
  }

  addingTool.value = true;
  try {
    const res = await CreateAPI({
      plugin_id: pluginId.value,
      name: addToolForm.name,
      desc: addToolForm.description || '',
    });
    if (res?.api_id) {
      const newTool: Tool = {
        id: res.api_id,
        plugin_id: pluginId.value,
        name: addToolForm.name,
        desc: addToolForm.description || '',
        created_at: new Date().toISOString(),
        updated_at: new Date().toISOString(),
      };
      tools.value.push(newTool);
      selectTool(newTool);
      toast.success('工具添加成功');
    }
    showAddToolDialog.value = false;
  } catch (error) {
    console.error(error);
    toast.error('添加工具失败');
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
  if (!confirm(`确定要删除工具「${tool.name}」吗？`)) return;

  try {
    await DeleteTool(tool.id);
    tools.value = tools.value.filter(t => t.id !== tool.id);
    if (selectedToolId.value === tool.id) {
      selectedToolId.value = '';
      toolVersions.value = [];
    }
    toast.success('工具已删除');
  } catch (error) {
    console.error(error);
    toast.error('删除工具失败');
  }
}

async function saveTool() {
  if (!selectedTool.value) return;
  if (!toolEditForm.name.trim()) {
    toast.error('请输入工具名称');
    return;
  }

  savingTool.value = true;
  try {
    const res = await UpdateTool(selectedTool.value.id, {
      name: toolEditForm.name,
      description: toolEditForm.description,
      api_schema_json: toolEditForm.api_schema_json,
    });
    const idx = tools.value.findIndex(t => t.id === selectedTool.value!.id);
    if (idx !== -1) {
      tools.value[idx] = { ...tools.value[idx], ...res };
    }
    toast.success('工具保存成功');
  } catch (error) {
    console.error(error);
    toast.error('保存工具失败');
  } finally {
    savingTool.value = false;
  }
}

async function confirmPublish() {
  if (!publishFormData.change_log.trim()) {
    toast.error('请输入变更日志');
    return;
  }

  publishing.value = true;
  try {
    const res = await CreatePluginVersion(pluginId.value, {
      change_log: publishFormData.change_log,
    });
    toast.success('发布成功');
    showPublishPopover.value = false;
    publishFormData.change_log = '';

    if (res) {
      pluginData.version_name = `v${res.version_number}`;
    }
  } catch (error) {
    console.error(error);
    toast.error('发布失败');
  } finally {
    publishing.value = false;
  }
}

async function confirmToolPublish() {
  if (!toolPublishForm.change_log.trim()) {
    toast.error('请输入变更日志');
    return;
  }
  if (!selectedTool.value) return;

  publishingToolVersion.value = true;
  try {
    const res = await CreateToolVersion(selectedTool.value.id, {
      change_log: toolPublishForm.change_log,
    });
    if (res) {
      toolVersions.value.push(res);
      toast.success('发布成功');
      showToolPublishDialog.value = false;
      toolPublishForm.change_log = '';
    }
  } catch (error) {
    console.error(error);
    toast.error('发布失败');
  } finally {
    publishingToolVersion.value = false;
  }
}

async function handleDeletePlugin() {
  if (!confirm('确定要删除此插件吗？此操作不可撤销。')) return;
  try {
    await DeletePlugin(pluginId.value);
    toast.success('插件已删除');
    router.push('/mindcore/library');
  } catch (error) {
    console.error(error);
    toast.error('删除失败');
  }
}

async function handleExport() {
  try {
    const [pluginRes, toolsRes] = await Promise.all([
      GetPlugin(pluginId.value),
      ListTools(pluginId.value, { page: 1, page_size: 100 }),
    ]);

    const exportData = {
      plugin: {
        name: pluginRes.name,
        description: pluginRes.description,
        icon_uri: pluginRes.icon?.uri,
        version: pluginRes.version_name,
      },
      tools: (toolsRes?.items || []).map(tool => ({
        name: tool.name,
        description: tool.desc,
        api_schema_json: JSON.stringify(tool.request_params),
      })),
    };

    const blob = new Blob([JSON.stringify(exportData, null, 2)], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `${pluginRes.name}.json`;
    a.click();
    URL.revokeObjectURL(url);

    toast.success('导出成功');
  } catch (error) {
    console.error(error);
    toast.error('导出失败');
  }
}

onMounted(() => {
  loadPlugin();
});
</script>
