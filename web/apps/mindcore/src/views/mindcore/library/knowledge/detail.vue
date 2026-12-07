<template>
  <main
    class="flex h-full min-h-0 w-full flex-col gap-5 overflow-y-auto"
  >
    <header class="flex flex-wrap items-start justify-between gap-4">
      <div class="flex min-w-0 items-start gap-3">
        <Button variant="ghost" size="icon" class="mt-0.5 size-8 rounded-xl" @click="goBack">
          <ArrowLeft class="size-4" />
        </Button>
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
          <component :is="kindIcon" class="size-5" />
        </div>
        <div class="min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">{{ item?.title || '知识内容' }}</h1>
            <Badge variant="outline">{{ kindLabel }}</Badge>
            <Badge :class="statusClass" variant="secondary">{{ statusLabel }}</Badge>
          </div>
          <p class="mt-1 text-[13px] text-muted-foreground">
            {{ knowledge?.name || '知识库' }} · {{ item?.chunk_count || 0 }} 个分块
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <Button variant="outline" class="rounded-xl border-border/50 bg-surface/85" :disabled="saving" @click="loadAll">
          <RefreshCw class="mr-2 size-4" />刷新
        </Button>
        <Button class="rounded-xl shadow-sm" :disabled="saving || !dirty" @click="saveItem">保存</Button>
      </div>
    </header>

    <div v-if="loading" class="flex min-h-72 items-center justify-center">
      <Spinner class="size-5" />
    </div>

    <Tabs v-else v-model="activeTab" class="min-w-0">
      <div class="border-b border-[var(--hairline)]">
        <TabsList class="-mb-px h-10 justify-start gap-6 rounded-none bg-transparent p-0">
          <TabsTrigger
            v-if="parsedFile"
            value="parsed"
            class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
          >
            解析内容
          </TabsTrigger>
          <TabsTrigger
            value="content"
            class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
          >
            内容
          </TabsTrigger>
          <TabsTrigger
            value="chunks"
            class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
          >
            分块 {{ chunkTotal }}
          </TabsTrigger>
          <TabsTrigger
            value="metadata"
            class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
          >
            元数据
          </TabsTrigger>
        </TabsList>
      </div>

      <TabsContent v-if="parsedFile && item" value="parsed" class="mt-4">
        <ParsedContentPanel :item="item" :chunks="chunks" />
      </TabsContent>

      <TabsContent value="content" class="mt-4">
        <section class="space-y-4 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
          <div class="grid gap-4 sm:grid-cols-[minmax(0,1fr)_180px]">
            <div class="space-y-2">
              <Label for="item-title">标题</Label>
              <Input id="item-title" v-model="draft.title" class="rounded-xl" />
            </div>
            <div class="space-y-2">
              <Label for="item-status">状态</Label>
              <Select v-model="draft.status">
                <SelectTrigger id="item-status" class="rounded-xl"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="pending">待处理</SelectItem>
                  <SelectItem value="processing">处理中</SelectItem>
                  <SelectItem value="ready">就绪</SelectItem>
                  <SelectItem value="failed">失败</SelectItem>
                  <SelectItem value="disabled">停用</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>

          <div class="space-y-2">
            <div class="flex items-center justify-between">
              <Label>正文</Label>
              <span class="text-xs text-muted-foreground">Markdown</span>
            </div>
            <PromptEditor
              v-model="draft.content"
              class="h-[28rem]"
              aria-label="知识内容"
              placeholder="输入内容"
            />
          </div>
        </section>
      </TabsContent>

      <TabsContent value="chunks" class="mt-4">
        <section>
          <div class="flex items-center justify-between pb-3">
            <div>
              <h2 class="text-sm font-medium">内容分块</h2>
            </div>
            <Button size="sm" class="rounded-xl shadow-sm" @click="openChunkEditor()"><Plus class="mr-2 size-4" />添加</Button>
          </div>
          <div v-if="chunksLoading" class="flex min-h-48 items-center justify-center"><Spinner class="size-5" /></div>
          <div
            v-else-if="chunks.length === 0"
            class="flex min-h-48 items-center justify-center rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/55 text-sm text-muted-foreground"
          >暂无分块</div>
          <div v-else class="space-y-2.5">
            <article
              v-for="chunk in orderedChunks"
              :key="chunk.id"
              class="group flex gap-3 rounded-2xl bg-surface px-4 py-3.5 shadow-[var(--card-shadow)] transition-shadow hover:shadow-[var(--card-shadow-hover)]"
              :style="{ paddingLeft: chunk.parent_id ? '2.5rem' : '1rem' }"
            >
              <div class="mt-0.5 text-muted-foreground">
                <CornerDownRight v-if="chunk.parent_id" class="size-4" />
                <Hash v-else class="size-4" />
              </div>
              <div class="min-w-0 flex-1">
                <div class="flex flex-wrap items-center gap-2 text-xs text-muted-foreground">
                  <span>#{{ chunk.sequence }}</span>
                  <Badge variant="outline" class="h-5 px-1.5 text-[10px]">{{ chunkKindLabel(chunk.kind) }}</Badge>
                  <span>{{ chunk.token_count || 0 }} tokens</span>
                  <span v-if="!chunk.enabled">停用</span>
                </div>
                <p class="mt-2 line-clamp-3 whitespace-pre-wrap text-sm leading-6">{{ chunk.content }}</p>
              </div>
              <div class="flex shrink-0 items-start gap-1 opacity-0 group-hover:opacity-100">
                <Button variant="ghost" size="icon" class="size-8 rounded-lg" @click="openChunkEditor(chunk)"><Pencil class="size-4" /></Button>
                <Button variant="ghost" size="icon" class="size-8 rounded-lg hover:text-destructive" @click="removeChunk(chunk)"><Trash2 class="size-4" /></Button>
              </div>
            </article>
          </div>
        </section>
      </TabsContent>

      <TabsContent value="metadata" class="mt-4">
        <section class="grid gap-5 lg:grid-cols-2">
          <div class="space-y-2 rounded-2xl bg-surface p-5 shadow-[var(--card-shadow)]">
            <Label>自定义元数据</Label>
            <Textarea v-model="metadataText" class="min-h-72 rounded-xl font-mono text-xs" spellcheck="false" />
          </div>
          <dl class="grid content-start grid-cols-[120px_minmax(0,1fr)] gap-x-4 gap-y-3 rounded-2xl bg-surface p-5 text-sm shadow-[var(--card-shadow)]">
            <dt class="text-muted-foreground">内容 ID</dt><dd class="break-all">{{ item?.id }}</dd>
            <dt class="text-muted-foreground">来源</dt><dd class="break-all">{{ item?.source_uri || '—' }}</dd>
            <dt class="text-muted-foreground">MIME</dt><dd>{{ item?.mime_type || '—' }}</dd>
            <dt class="text-muted-foreground">文件大小</dt><dd>{{ formatSize(item?.size_bytes) }}</dd>
            <dt class="text-muted-foreground">Hatchet Run</dt><dd class="break-all">{{ item?.hatchet_run_id || '—' }}</dd>
            <dt class="text-muted-foreground">失败原因</dt><dd class="break-all">{{ item?.fail_reason || '—' }}</dd>
          </dl>
        </section>
      </TabsContent>
    </Tabs>

    <Dialog v-model:open="chunkEditorOpen">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader><DialogTitle>{{ editingChunk ? '编辑分块' : '添加分块' }}</DialogTitle></DialogHeader>
        <div class="space-y-4 py-2">
          <div class="grid gap-4 sm:grid-cols-3">
            <div class="space-y-2">
              <Label>类型</Label>
              <Select v-model="chunkDraft.kind">
                <SelectTrigger><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="option in chunkKindOptions" :key="option.value" :value="option.value">{{ option.label }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="space-y-2">
              <Label>序号</Label>
              <NumberField v-model="chunkDraft.sequence" :min="0"><NumberFieldInput class="px-3 text-left tabular-nums" /></NumberField>
            </div>
            <div class="space-y-2">
              <Label>父分块</Label>
              <Select v-model="chunkDraft.parentId">
                <SelectTrigger><SelectValue placeholder="无" /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">无</SelectItem>
                  <SelectItem v-for="chunk in parentChunkOptions" :key="chunk.id" :value="chunk.id">#{{ chunk.sequence }} {{ chunk.content.slice(0, 24) }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
          </div>
          <div class="space-y-2"><Label>内容</Label><Textarea v-model="chunkDraft.content" class="min-h-56" /></div>
          <div class="flex items-center justify-between rounded-xl border border-[var(--hairline)] bg-canvas/45 px-3.5 py-2.5">
            <Label for="chunk-enabled">启用</Label><Switch id="chunk-enabled" v-model="chunkDraft.enabled" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" class="rounded-xl border-[var(--hairline)]" @click="chunkEditorOpen = false">取消</Button>
          <Button class="rounded-xl" :disabled="chunkSaving" @click="saveChunk">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </main>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  CreateKnowledgeChunk,
  DeleteKnowledgeChunk,
  GetKnowledge,
  GetKnowledgeItem,
  ListKnowledgeChunks,
  UpdateKnowledgeChunk,
  UpdateKnowledgeItem,
  type Knowledge,
  type KnowledgeChunk,
  type KnowledgeChunkKind,
  type KnowledgeItem,
  type KnowledgeItemStatus,
} from '@cool/api/mindcore/v1/knowledge';
import PromptEditor from '@/components/mindcore/PromptEditor.vue';
import ParsedContentPanel from './parsed-content/ParsedContentPanel.vue';
import { isParsedFileItem } from './parsed-content/buildParsedContentView';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { NumberField, NumberFieldInput } from '@cool/ui/components/ui/number-field';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { Switch } from '@cool/ui/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { ArrowLeft, BookOpen, CornerDownRight, FileAudio, FileImage, FileText, Film, Hash, Pencil, Plus, RefreshCw, Trash2 } from 'lucide-vue-next';

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const knowledgeId = computed(() => String(route.query.knowledge_id || ''));
const itemId = computed(() => String(route.query.item_id || ''));
const knowledge = ref<Knowledge | null>(null);
const item = ref<KnowledgeItem | null>(null);
const chunks = ref<KnowledgeChunk[]>([]);
const chunkTotal = ref(0);
const loading = ref(false);
const chunksLoading = ref(false);
const saving = ref(false);
const activeTab = ref('content');
const metadataText = ref('{}');
const originalSnapshot = ref('');
const draft = reactive<{ title: string; content: string; status: KnowledgeItemStatus }>({ title: '', content: '', status: 'pending' });

const chunkEditorOpen = ref(false);
const editingChunk = ref<KnowledgeChunk | null>(null);
const chunkSaving = ref(false);
const chunkDraft = reactive<{ kind: KnowledgeChunkKind; sequence: number; parentId: string; content: string; enabled: boolean }>({ kind: 'text', sequence: 0, parentId: 'none', content: '', enabled: true });
const chunkKindOptions: Array<{ value: KnowledgeChunkKind; label: string }> = [
  { value: 'text', label: '文本' }, { value: 'parent', label: '父分块' }, { value: 'table', label: '表格' },
  { value: 'image', label: '图片' }, { value: 'image_region', label: '图片区域' }, { value: 'audio_segment', label: '音频片段' },
  { value: 'video_scene', label: '视频场景' }, { value: 'keyframe', label: '关键帧' }, { value: 'faq_canonical', label: 'FAQ 标准问' },
  { value: 'faq_similar', label: 'FAQ 相似问' }, { value: 'faq_negative', label: 'FAQ 反例' }, { value: 'wiki', label: 'Wiki' },
];

const dirty = computed(() => originalSnapshot.value !== currentSnapshot());
const parsedFile = computed(() => isParsedFileItem(item.value));
const kindIcon = computed(() => ({ image: FileImage, audio: FileAudio, video: Film, wiki: BookOpen } as Record<string, typeof FileText>)[item.value?.kind || ''] || FileText);
const kindLabel = computed(() => ({ document: '文档', web: '网页', manual: '手工内容', faq: 'FAQ', wiki: 'Wiki', image: '图片', audio: '音频', video: '视频' } as Record<string, string>)[item.value?.kind || ''] || '内容');
const statusLabel = computed(() => ({ pending: '待处理', processing: '处理中', ready: '就绪', failed: '失败', disabled: '停用' } as Record<string, string>)[draft.status]);
const statusClass = computed(() => draft.status === 'ready' ? 'bg-emerald-50 text-emerald-700 hover:bg-emerald-50' : draft.status === 'failed' ? 'bg-destructive/10 text-destructive hover:bg-destructive/10' : 'text-muted-foreground');
const parentChunkOptions = computed(() => chunks.value.filter((chunk) => chunk.id !== editingChunk.value?.id));
const orderedChunks = computed(() => chunks.value.toSorted((a, b) => {
  if (!a.parent_id && b.parent_id) return -1;
  if (a.parent_id && !b.parent_id) return 1;
  return a.sequence - b.sequence;
}));

function currentSnapshot() { return JSON.stringify({ title: draft.title, content: draft.content, status: draft.status, metadata: metadataText.value }); }
function syncDraft(next: KnowledgeItem) {
  draft.title = next.title; draft.content = next.content || ''; draft.status = next.status;
  metadataText.value = JSON.stringify(next.custom_metadata || {}, null, 2);
  originalSnapshot.value = currentSnapshot();
}
function goBack() { router.push({ path: '/mindcore/library/knowledge', query: { id: knowledgeId.value } }); }
function chunkKindLabel(kind: string) { return chunkKindOptions.find((option) => option.value === kind)?.label || kind; }
function formatSize(value?: string | number) {
  const size = Number(value || 0); if (!size) return '—';
  if (size < 1024) return `${size} B`; if (size < 1024 ** 2) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 ** 2).toFixed(1)} MB`;
}

async function loadChunks() {
  if (!knowledgeId.value || !itemId.value) return;
  chunksLoading.value = true;
  try {
    const pageSize = 200;
    const firstPage = await ListKnowledgeChunks(knowledgeId.value, itemId.value, { page: 1, page_size: pageSize, order_by: 'sequence' });
    const total = Number(firstPage.total || 0);
    const remainingPages = Math.max(0, Math.ceil(total / pageSize) - 1);
    const remainingResults = await Promise.all(
      Array.from({ length: remainingPages }, (_, index) =>
        ListKnowledgeChunks(knowledgeId.value, itemId.value, { page: index + 2, page_size: pageSize, order_by: 'sequence' })
      )
    );
    const loaded = [firstPage, ...remainingResults].flatMap((result) => result.items || []);
    chunks.value = loaded; chunkTotal.value = total;
  } finally { chunksLoading.value = false; }
}
async function loadAll() {
  if (!knowledgeId.value || !itemId.value) { goBack(); return; }
  loading.value = true;
  try {
    const [knowledgeResult, itemResult] = await Promise.all([GetKnowledge(knowledgeId.value), GetKnowledgeItem(knowledgeId.value, itemId.value)]);
    knowledge.value = knowledgeResult; item.value = itemResult; syncDraft(itemResult); await loadChunks();
    activeTab.value = isParsedFileItem(itemResult) ? 'parsed' : 'content';
  } finally { loading.value = false; }
}
async function saveItem() {
  if (!item.value || !draft.title.trim()) { toast.error('请输入标题'); return; }
  let metadata: Record<string, unknown>;
  try { metadata = JSON.parse(metadataText.value || '{}'); } catch { toast.error('元数据不是有效 JSON'); activeTab.value = 'metadata'; return; }
  saving.value = true;
  try {
    const result = await UpdateKnowledgeItem(knowledgeId.value, item.value.id, { title: draft.title.trim(), content: draft.content, status: draft.status, custom_metadata: metadata });
    item.value = result; syncDraft(result); toast.success('已保存');
  } finally { saving.value = false; }
}
function openChunkEditor(chunk?: KnowledgeChunk) {
  editingChunk.value = chunk || null;
  chunkDraft.kind = chunk?.kind || 'text'; chunkDraft.sequence = chunk?.sequence ?? chunks.value.length;
  chunkDraft.parentId = chunk?.parent_id || 'none'; chunkDraft.content = chunk?.content || ''; chunkDraft.enabled = chunk?.enabled ?? true;
  chunkEditorOpen.value = true;
}
async function saveChunk() {
  if (!chunkDraft.content.trim()) { toast.error('请输入分块内容'); return; }
  chunkSaving.value = true;
  try {
    const payload = { kind: chunkDraft.kind, sequence: chunkDraft.sequence, content: chunkDraft.content, embedding_content: chunkDraft.content, enabled: chunkDraft.enabled, ...(chunkDraft.parentId !== 'none' ? { parent_id: chunkDraft.parentId } : {}) };
    if (editingChunk.value) await UpdateKnowledgeChunk(knowledgeId.value, editingChunk.value.id, { ...payload, clear_parent: chunkDraft.parentId === 'none' });
    else await CreateKnowledgeChunk(knowledgeId.value, itemId.value, payload);
    chunkEditorOpen.value = false; toast.success('已保存'); await loadChunks();
  } finally { chunkSaving.value = false; }
}
async function removeChunk(chunk: KnowledgeChunk) {
  const approved = await confirm.show({ title: '删除分块', content: '确定删除这个分块？', confirmText: '删除', confirmVariant: 'destructive' });
  if (!approved) return;
  await DeleteKnowledgeChunk(knowledgeId.value, chunk.id); toast.success('已删除'); await loadChunks();
}

watch(() => route.query.item_id, loadAll);
onMounted(loadAll);
</script>
