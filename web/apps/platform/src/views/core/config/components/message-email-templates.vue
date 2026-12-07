<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import { Eye, RotateCcw, Settings2 } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { CONFIG_GROUP_EMAIL } from '@cool/api/constants/configuration';
import {
  DEFAULT_EMAIL_TEMPLATES,
  type EmailTemplateItem,
} from '@cool/api/polaris/v1/configuration-schema';
import {
  fetchGroupConfig,
  saveGroupConfig,
} from '@cool/shared/composables/useCoreConfiguration';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Switch } from '@cool/ui/components/ui/switch';
import HtmlCodeEditor, { formatHtml } from './HtmlCodeEditor.vue';

const emit = defineEmits<{
  (e: 'save-state', state: 'idle' | 'saving' | 'saved'): void;
}>();

const SAMPLE_VARIABLES: Record<string, string> = {
  username: '张明',
  user_email: 'user@example.com',
  client_name: 'Cool Platform',
  code: '482910',
  expire_minutes: '5',
  expire_days: '7',
  time: '5',
  now_time: '2026-12-03 09:30:00',
  reset_link: 'https://auth.example.com/reset?token=demo',
};

function parseVariablesList(raw?: string): string[] {
  if (!raw) return [];
  const trimmed = raw.trim().replace(/^\[|\]$/g, '');
  if (!trimmed) return [];
  return trimmed
    .split(',')
    .map((item) => item.trim().replace(/^["']|["']$/g, ''))
    .filter(Boolean);
}

function renderLocalTemplate(text: string, vars: Record<string, string>): string {
  return text.replace(/\{\{\s*\.?([a-zA-Z0-9_]+)\s*\}\}/g, (_, key: string) => vars[key] ?? `{{.${key}}}`);
}

const loading = ref(false);
const templates = ref<EmailTemplateItem[]>([...DEFAULT_EMAIL_TEMPLATES]);

async function loadTemplates() {
  loading.value = true;
  try {
    const cfg = await fetchGroupConfig(CONFIG_GROUP_EMAIL);
    const savedByCode = new Map((cfg.templates || []).map((t) => [t.code, t]));
    templates.value = DEFAULT_EMAIL_TEMPLATES.map((def) => {
      const saved = savedByCode.get(def.code);
      return saved ? { ...def, ...saved } : { ...def };
    });
  } catch (error: any) {
    toast.error(error?.message || '加载邮件模板失败');
    templates.value = [...DEFAULT_EMAIL_TEMPLATES];
  } finally {
    loading.value = false;
  }
}

const editorOpen = ref(false);
const saving = ref(false);
const editingTemplate = ref<EmailTemplateItem | null>(null);
const htmlEditorRef = ref<InstanceType<typeof HtmlCodeEditor> | null>(null);
const draft = reactive({
  code: '',
  name: '',
  subject: '',
  content: '',
  variables: '',
  description: '',
  enabled: true,
});

const variableSuggestions = computed(() => {
  const fromDraft = parseVariablesList(draft.variables);
  const base = ['client_name', 'username', 'code', 'expire_minutes', 'expire_days', 'reset_link'];
  return Array.from(new Set([...fromDraft, ...base]));
});

function openConfigDialog(tpl: EmailTemplateItem) {
  editingTemplate.value = tpl;
  draft.code = tpl.code;
  draft.name = tpl.name;
  draft.subject = tpl.subject || '';
  draft.content = formatHtml(tpl.content || '');
  draft.variables = tpl.variables || '';
  draft.description = tpl.description || '';
  draft.enabled = tpl.enabled !== false;
  editorOpen.value = true;
}

function appendVariable(varName: string) {
  htmlEditorRef.value?.insertText(`{{.${varName}}}`);
}

function resetDraftToDefault() {
  const def = DEFAULT_EMAIL_TEMPLATES.find((item) => item.code === draft.code);
  if (!def) return;
  draft.subject = def.subject;
  draft.content = formatHtml(def.content);
  draft.description = def.description;
  draft.enabled = true;
}

async function saveTemplate() {
  if (!draft.subject.trim()) {
    toast.error('请输入邮件主题');
    return;
  }
  if (!draft.content.trim()) {
    toast.error('请输入邮件内容');
    return;
  }
  if (!editingTemplate.value) return;

  const nextTemplates = templates.value.map((item) =>
    item.code === editingTemplate.value!.code
      ? {
          ...item,
          subject: draft.subject.trim(),
          content: draft.content,
          description: draft.description.trim(),
          enabled: draft.enabled,
        }
      : item
  );

  saving.value = true;
  emit('save-state', 'saving');
  try {
    const latest = await fetchGroupConfig(CONFIG_GROUP_EMAIL);
    await saveGroupConfig(CONFIG_GROUP_EMAIL, {
      ...latest,
      templates: nextTemplates,
    });
    templates.value = nextTemplates;
    emit('save-state', 'saved');
    toast.success('邮件模板已保存');
    editorOpen.value = false;
  } catch (error: any) {
    emit('save-state', 'idle');
    toast.error(error?.message || '保存模板失败');
  } finally {
    saving.value = false;
  }
}

// ===== 预览弹窗 =====
const previewOpen = ref(false);
const previewTitle = ref('');
const previewSubject = ref('');
const previewContent = ref('');

const isHtmlPreview = computed(() => /<[a-z][\s\S]*>/i.test(previewContent.value));
const sandboxedHtmlDoc = computed(
  () =>
    `<!DOCTYPE html><html><head><meta charset="utf-8"><style>body{margin:0;padding:16px;font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Roboto,sans-serif;font-size:14px;line-height:1.65;color:#1e293b;background:#ffffff;}</style></head><body>${previewContent.value}</body></html>`
);

function openPreviewFromList(tpl: EmailTemplateItem) {
  const vars: Record<string, string> = { ...SAMPLE_VARIABLES };
  for (const name of parseVariablesList(tpl.variables)) {
    if (!vars[name]) vars[name] = `[${name}]`;
  }
  previewTitle.value = tpl.name;
  previewSubject.value = renderLocalTemplate(tpl.subject || tpl.name, vars);
  previewContent.value = renderLocalTemplate(tpl.content || '', vars);
  previewOpen.value = true;
}

function openPreviewFromDraft() {
  const vars: Record<string, string> = { ...SAMPLE_VARIABLES };
  for (const name of parseVariablesList(draft.variables)) {
    if (!vars[name]) vars[name] = `[${name}]`;
  }
  previewTitle.value = draft.name || '邮件模板预览';
  previewSubject.value = renderLocalTemplate(draft.subject || draft.name || '邮件主题', vars);
  previewContent.value = renderLocalTemplate(draft.content || '', vars);
  previewOpen.value = true;
}

onMounted(() => {
  void loadTemplates();
});
</script>

<template>
  <section class="overflow-hidden rounded-xl border border-[var(--hairline)] bg-surface">
    <div class="flex items-center justify-between gap-4 border-b border-[var(--hairline)] px-6 py-3.5">
      <div>
        <h2 class="text-sm font-semibold text-foreground">邮件场景模板</h2>
        <p class="mt-0.5 text-xs text-muted-foreground">按固定 IAM 业务场景定制邮件主题与 HTML 内容</p>
      </div>
    </div>

    <div v-if="loading && templates.length === 0" class="space-y-3 p-6">
      <Skeleton v-for="idx in 4" :key="idx" class="h-12 w-full" />
    </div>

    <div v-else class="divide-y divide-[var(--hairline)]">
      <div
        v-for="tpl in templates"
        :key="tpl.code"
        class="flex items-center justify-between gap-4 px-6 py-3.5 transition-colors hover:bg-surface-hover"
      >
        <div class="min-w-0 flex-1 space-y-0.5">
          <div class="flex items-center gap-2">
            <span class="truncate text-sm font-medium text-foreground">{{ tpl.name }}</span>
            <Badge
              v-if="!tpl.enabled"
              variant="secondary"
              class="h-5 px-1.5 text-[11px] font-normal text-muted-foreground"
            >
              已停用
            </Badge>
          </div>
          <p class="truncate text-xs text-muted-foreground">
            {{ tpl.description || tpl.subject || tpl.code }}
          </p>
        </div>

        <div class="flex shrink-0 items-center gap-1">
          <Button
            variant="ghost"
            size="sm"
            class="h-7 px-2.5 text-xs text-pill-active-icon hover:text-pill-active-icon"
            @click="openConfigDialog(tpl)"
          >
            <Settings2 class="mr-1 size-3.5" />
            配置
          </Button>
          <Button
            variant="ghost"
            size="sm"
            class="h-7 px-2.5 text-xs text-muted-foreground hover:text-foreground"
            @click="openPreviewFromList(tpl)"
          >
            <Eye class="mr-1 size-3.5" />
            预览
          </Button>
        </div>
      </div>
    </div>
  </section>

  <!-- 配置弹窗 -->
  <Dialog :open="editorOpen" @update:open="(val) => !val && (editorOpen = false)">
    <DialogContent class="flex max-h-[90vh] flex-col gap-0 overflow-hidden p-0 sm:max-w-4xl">
      <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4">
        <DialogTitle>{{ draft.name }}</DialogTitle>
      </DialogHeader>

      <div class="min-h-0 flex-1 space-y-4 overflow-y-auto px-6 py-4">
        <div class="flex items-center justify-between rounded-lg border border-[var(--hairline)] px-4 py-2.5">
          <div>
            <div class="text-sm font-medium text-foreground">启用模板</div>
            <div class="text-xs text-muted-foreground">关闭后该场景将停用自定义 HTML 模板</div>
          </div>
          <Switch
            :model-value="draft.enabled"
            @update:model-value="(val) => (draft.enabled = Boolean(val))"
          />
        </div>

        <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
          <div class="space-y-1.5">
            <Label for="tpl-subject">主题 *</Label>
            <Input id="tpl-subject" v-model="draft.subject" placeholder="请输入邮件主题" />
          </div>
          <div class="space-y-1.5">
            <Label for="tpl-desc">说明</Label>
            <Input id="tpl-desc" v-model="draft.description" placeholder="描述模板触发场景" />
          </div>
        </div>

        <div class="space-y-2">
          <div class="flex flex-wrap items-center justify-between gap-2">
            <Label>内容 *</Label>
            <div class="flex flex-wrap items-center gap-1">
              <button
                v-for="varName in variableSuggestions"
                :key="varName"
                type="button"
                class="rounded border border-[var(--hairline)] bg-muted/40 px-1.5 py-0.5 font-mono text-[11px] text-muted-foreground transition-colors hover:bg-muted hover:text-foreground"
                @click="appendVariable(varName)"
              >
                &#123;&#123;.{{ varName }}&#125;&#125;
              </button>
            </div>
          </div>
          <HtmlCodeEditor
            ref="htmlEditorRef"
            v-model="draft.content"
            placeholder="请输入 HTML 邮件模板内容，点击上方变量可在光标处插入"
          />
        </div>
      </div>

      <DialogFooter class="shrink-0 flex-row items-center justify-between border-t border-[var(--hairline)] px-6 py-3.5 sm:justify-between">
        <Button
          variant="ghost"
          size="sm"
          class="text-muted-foreground hover:text-foreground"
          :disabled="saving"
          @click="resetDraftToDefault"
        >
          <RotateCcw class="mr-1.5 size-3.5" />
          恢复默认模板
        </Button>
        <div class="flex items-center gap-2">
          <Button variant="outline" size="sm" :disabled="saving" @click="openPreviewFromDraft">
            预览
          </Button>
          <Button variant="outline" size="sm" :disabled="saving" @click="editorOpen = false">
            取消
          </Button>
          <Button size="sm" :disabled="saving" @click="saveTemplate">
            {{ saving ? '保存中...' : '保存' }}
          </Button>
        </div>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <!-- 预览弹窗 -->
  <Dialog :open="previewOpen" @update:open="(val) => !val && (previewOpen = false)">
    <DialogContent class="sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ previewTitle }}</DialogTitle>
      </DialogHeader>

      <div class="overflow-hidden rounded-lg border border-[var(--hairline)] bg-white">
        <div class="bg-slate-800 px-5 py-3.5 text-sm font-semibold text-white">
          {{ previewSubject || previewTitle }}
        </div>
        <iframe
          v-if="isHtmlPreview"
          :srcdoc="sandboxedHtmlDoc"
          sandbox=""
          title="邮件模板预览"
          class="h-60 w-full border-0 bg-white"
        />
        <div
          v-else
          class="min-h-44 whitespace-pre-line px-5 py-4 text-sm leading-relaxed text-slate-700"
        >
          {{ previewContent || '暂无正文内容' }}
        </div>
      </div>

      <DialogFooter>
        <Button size="sm" @click="previewOpen = false">关闭</Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
