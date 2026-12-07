<template>
  <Dialog :open="open" @update:open="$emit('update:open', $event)">
    <DialogContent class="sm:max-w-[640px]">
      <DialogHeader>
        <DialogTitle>批量同步工具契约</DialogTitle>
        <DialogDescription>从 OpenAPI 3.0 JSON 导入工具。</DialogDescription>
      </DialogHeader>

      <div class="grid gap-4 py-2">
        <!-- 输入方式切换 -->
        <div class="flex items-center gap-2">
          <Button
            variant="outline"
            size="sm"
            class="gap-1"
            @click="triggerFileUpload"
          >
            <Upload class="h-3.5 w-3.5" />
            上传文件
          </Button>
          <input
            ref="fileInput"
            type="file"
            accept=".json,application/json"
            class="hidden"
            @change="handleFileChange"
          />
          <span class="text-xs text-muted-foreground">或直接在下方粘贴 OpenAPI JSON 契约</span>
        </div>

        <!-- JSON 输入区域 -->
        <Textarea
          v-model="jsonText"
          placeholder="请粘贴 OpenAPI 3.0 JSON 契约..."
          rows="8"
          class="font-mono text-xs"
        />

        <!-- 解析错误 -->
        <div v-if="parseError" class="flex items-center gap-1.5 text-sm text-destructive">
          <AlertCircle class="h-4 w-4" />
          <span>{{ parseError }}</span>
        </div>

        <!-- 预览区域 -->
        <div v-if="previewTools.length > 0" class="space-y-2">
          <div class="flex items-center justify-between">
            <Label class="text-sm font-medium">
              待创建工具（{{ previewTools.length }} 个）
            </Label>
            <Button variant="ghost" size="sm" @click="clearPreview">
              清除
            </Button>
          </div>
          <ScrollArea class="h-48 rounded-md border">
            <div class="divide-y">
              <div
                v-for="(tool, index) in previewTools"
                :key="index"
                class="flex items-start gap-3 px-3 py-2"
              >
                <div class="flex h-6 w-6 shrink-0 items-center justify-center rounded-md bg-slate-100 text-slate-600">
                  <Wrench class="h-3 w-3" />
                </div>
                <div class="min-w-0 flex-1">
                  <div class="flex items-center gap-2">
                    <span class="truncate text-sm font-medium">{{ tool.name }}</span>
                    <Badge variant="outline" class="text-[10px]">{{ tool.method.toUpperCase() }}</Badge>
                  </div>
                  <p class="truncate text-xs text-muted-foreground">{{ tool.path }}</p>
                  <p v-if="tool.desc" class="mt-0.5 line-clamp-1 text-xs text-muted-foreground">
                    {{ tool.desc }}
                  </p>
                </div>
              </div>
            </div>
          </ScrollArea>
        </div>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="handleClose">取消</Button>
        <Button
          variant="secondary"
          :disabled="!jsonText.trim() || parsing"
          @click="handleParse"
        >
          <span v-if="parsing" class="mr-1.5 inline-block h-3.5 w-3.5 animate-spin rounded-full border-2 border-current border-t-transparent" />
          解析预览
        </Button>
        <LoadingButton
          :loading="importing"
          :disabled="previewTools.length === 0"
          @click="handleImport"
        >
          创建工具
        </LoadingButton>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, nextTick } from 'vue';
import { storeToRefs } from 'pinia';
import { toast } from 'vue-sonner';
import {
  AlertCircle,
  Upload,
  Wrench,
} from 'lucide-vue-next';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import LoadingButton from '@cool/ui/components/ui/button/LoadingButton.vue';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Label } from '@cool/ui/components/ui/label';
import { Badge } from '@cool/ui/components/ui/badge';
import { ScrollArea } from '@cool/ui/components/ui/scroll-area';
import { BatchCreateAPI, type Tool } from '@cool/api/mindcore/v1/plugin';
import { useUserStore } from '@cool/shared/store/modules/user';

interface PreviewTool {
  name: string;
  desc: string;
  path: string;
  method: string;
}

const props = defineProps<{
  open: boolean;
  pluginId: string;
}>();

const emit = defineEmits<{
  (e: 'update:open', value: boolean): void;
  (e: 'success', tools: Tool[]): void;
}>();

const jsonText = ref('');
const parseError = ref('');
const previewTools = ref<PreviewTool[]>([]);
const parsing = ref(false);
const importing = ref(false);
const fileInput = ref<HTMLInputElement | null>(null);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

function triggerFileUpload() {
  fileInput.value?.click();
}

function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  if (!file) return;

  const reader = new FileReader();
  reader.onload = (e) => {
    jsonText.value = (e.target?.result as string) || '';
    parseError.value = '';
  };
  reader.onerror = () => {
    toast.error('文件读取失败');
  };
  reader.readAsText(file);

  // 重置 input 以便可以再次选择同一文件
  target.value = '';
}

function handleClose() {
  emit('update:open', false);
  resetState();
}

function resetState() {
  jsonText.value = '';
  parseError.value = '';
  previewTools.value = [];
  parsing.value = false;
  importing.value = false;
}

function clearPreview() {
  previewTools.value = [];
  parseError.value = '';
}

async function handleParse() {
  parseError.value = '';
  previewTools.value = [];

  const text = jsonText.value.trim();
  if (!text) {
    parseError.value = '请输入 JSON 内容';
    return;
  }

  parsing.value = true;
  // 使用 nextTick 让 loading 状态渲染
  await nextTick();

  try {
    const parsed = JSON.parse(text);

    if (!parsed.paths || typeof parsed.paths !== 'object') {
      parseError.value = '无效的 OpenAPI JSON：缺少 paths 字段';
      parsing.value = false;
      return;
    }

    const tools: PreviewTool[] = [];

    for (const [path, pathObj] of Object.entries(parsed.paths)) {
      if (!pathObj || typeof pathObj !== 'object') continue;

      for (const [method, operation] of Object.entries(pathObj as Record<string, unknown>)) {
        if (!operation || typeof operation !== 'object') continue;
        const op = operation as Record<string, unknown>;

        const name = (op.operationId as string) || (op.summary as string) || `${method} ${path}`;
        const desc = (op.description as string) || (op.summary as string) || '';

        tools.push({
          name,
          desc,
          path,
          method,
        });
      }
    }

    if (tools.length === 0) {
      parseError.value = '未找到有效的 API 路径';
      parsing.value = false;
      return;
    }

    previewTools.value = tools;
  } catch (err) {
    parseError.value = 'JSON 解析失败：' + (err instanceof Error ? err.message : String(err));
  } finally {
    parsing.value = false;
  }
}

async function handleImport() {
  if (previewTools.value.length === 0) return;

  importing.value = true;

  try {
    const res = await BatchCreateAPI({
      plugin_id: props.pluginId,
      ai_plugin: '{}',
      openapi: jsonText.value.trim(),
      tenant_id: currentTenantId.value || 0,
      replace_same_paths: false,
    });

    const createdTools = res?.paths_created || [];
    const duplicatedTools = res?.paths_duplicated || [];

    if (createdTools.length > 0) {
      if (duplicatedTools.length > 0) {
        toast.success(`已创建 ${createdTools.length} 个工具，${duplicatedTools.length} 个路径已存在`);
      } else {
        toast.success(`已创建 ${createdTools.length} 个工具`);
      }
      emit('success', createdTools);
      handleClose();
      return;
    }

    if (duplicatedTools.length > 0) {
      toast.error(`未创建：${duplicatedTools.length} 个路径已存在`);
      return;
    }

    toast.error('未创建任何工具，请检查 OpenAPI paths');
  } catch (error) {
    toast.error(error instanceof Error ? error.message : '创建工具过程中发生错误');
  } finally {
    importing.value = false;
  }
}
</script>
