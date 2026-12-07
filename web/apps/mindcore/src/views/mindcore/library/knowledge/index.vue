<template>
  <main class="flex h-full min-h-0 w-full flex-col gap-5 overflow-y-auto">
    <header class="flex flex-wrap items-start justify-between gap-4">
      <div class="flex min-w-0 items-start gap-3">
        <Button variant="ghost" size="icon" class="mt-0.5 size-8 rounded-xl" @click="goBack">
          <ArrowLeft class="size-4" />
        </Button>
        <div class="flex size-10 shrink-0 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
          <BookOpen class="size-5" />
        </div>
        <div class="min-w-0">
          <div class="flex items-center gap-2">
            <FavoriteButton v-if="knowledge" resource-type="knowledge" :resource-id="knowledgeId" />
            <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">{{ knowledge?.name || '知识库' }}</h1>
            <Badge variant="secondary">{{ typeLabel(knowledge?.type) }}</Badge>
            <Badge :variant="knowledge?.status === 'active' ? 'outline' : 'secondary'">
              {{ knowledge?.status === 'active' ? '启用' : '停用' }}
            </Badge>
          </div>
          <p class="mt-1 text-[13px] text-muted-foreground">
            {{ knowledge?.item_count || 0 }} 项 · {{ knowledge?.chunk_count || 0 }} 个分块
          </p>
        </div>
      </div>

      <div class="flex items-center gap-2">
        <Button variant="outline" class="rounded-xl border-border/50 bg-surface/85" @click="manualOpen = true">
          <FilePlus2 class="mr-2 size-4" />新建内容
        </Button>
        <Button class="rounded-xl shadow-sm" @click="fileInput?.click()">
          <Upload class="mr-2 size-4" />上传
        </Button>
      </div>
    </header>

    <section class="flex flex-wrap items-center gap-2">
      <div class="relative min-w-64 flex-1 sm:max-w-sm">
        <Search class="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" />
        <Input
          v-model="keyword"
          class="h-9 rounded-xl border-border/50 bg-surface pl-9 shadow-[var(--mc-elev-pill)]"
          placeholder="搜索内容"
          @keyup.enter="loadItems"
        />
      </div>
      <Select v-model="kindFilter">
        <SelectTrigger class="h-9 w-36 rounded-xl border-border/50 bg-surface">
          <SelectValue placeholder="全部类型" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部类型</SelectItem>
          <SelectItem v-for="option in kindOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </SelectItem>
        </SelectContent>
      </Select>
      <Button variant="ghost" size="icon" class="rounded-xl" :disabled="loading" @click="loadItems">
        <RefreshCw :class="['size-4', loading && 'animate-spin']" />
      </Button>
    </section>

    <section class="space-y-2.5">
      <div v-if="loading" class="flex min-h-64 items-center justify-center">
        <Spinner class="size-5" />
      </div>
      <div
        v-else-if="items.length === 0"
        class="flex min-h-64 flex-col items-center justify-center rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/55 py-16 text-center"
      >
        <div class="flex size-12 items-center justify-center rounded-2xl bg-surface text-muted-foreground shadow-[var(--card-shadow)]">
          <Files class="size-5" />
        </div>
        <p class="mt-3 text-sm font-medium text-foreground">暂无内容</p>
      </div>
      <div v-else class="space-y-2.5">
        <article
          v-for="item in items"
          :key="item.id"
          class="group flex cursor-pointer items-center gap-4 rounded-2xl bg-surface px-4 py-3.5 shadow-[var(--card-shadow)] transition-all hover:-translate-y-0.5 hover:shadow-[var(--card-shadow-hover)]"
          @click="openItem(item)"
        >
          <div class="flex size-9 shrink-0 items-center justify-center rounded-xl bg-surface-hover text-muted-foreground">
            <component :is="kindIcon(item.kind)" class="size-4" />
          </div>
          <div class="min-w-0 flex-1">
            <div class="flex items-center gap-2">
              <h2 class="truncate text-sm font-medium">{{ item.title }}</h2>
              <Badge variant="outline" class="h-5 px-1.5 text-[10px]">{{ kindLabel(item.kind) }}</Badge>
            </div>
            <p class="mt-1 truncate text-xs text-muted-foreground">
              {{ item.source_uri || item.content || '—' }}
            </p>
          </div>
          <div class="hidden shrink-0 items-center gap-6 text-xs text-muted-foreground sm:flex">
            <span>{{ item.chunk_count }} 分块</span>
            <span>{{ formatSize(item.size_bytes) }}</span>
            <span>{{ formatDate(item.updated_at) }}</span>
          </div>
          <Badge :class="statusClass(item.status)" variant="secondary">{{ statusLabel(item.status) }}</Badge>
          <Button
            variant="ghost"
            size="icon"
            class="size-8 opacity-0 group-hover:opacity-100"
            @click.stop="removeItem(item)"
          >
            <Trash2 class="size-4" />
          </Button>
        </article>
      </div>
      <footer v-if="total > pageSize" class="flex items-center justify-between px-1 pt-2">
        <span class="text-xs text-muted-foreground">共 {{ total }} 项</span>
        <div class="flex items-center gap-1">
          <Button variant="outline" size="sm" :disabled="page <= 1" @click="changePage(page - 1)">上一页</Button>
          <span class="px-2 text-xs text-muted-foreground">{{ page }} / {{ pageCount }}</span>
          <Button variant="outline" size="sm" :disabled="page >= pageCount" @click="changePage(page + 1)">下一页</Button>
        </div>
      </footer>
    </section>

    <input ref="fileInput" class="hidden" type="file" multiple @change="uploadFiles" />

    <Dialog v-model:open="manualOpen">
      <DialogContent class="sm:max-w-xl">
        <DialogHeader><DialogTitle>新建内容</DialogTitle></DialogHeader>
        <div class="space-y-4 py-2">
          <div class="space-y-2">
            <Label>标题</Label>
            <Input v-model="manualForm.title" />
          </div>
          <div class="space-y-2">
            <Label>内容</Label>
            <Textarea v-model="manualForm.content" class="min-h-52 resize-none" />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" @click="manualOpen = false">取消</Button>
          <Button :disabled="savingManual" @click="createManual">保存</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </main>
</template>

<script setup lang="ts">
import FavoriteButton from "@/components/mindcore/FavoriteButton.vue";
import { computed, onMounted, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import {
  CreateKnowledgeItem,
  DeleteKnowledgeItem,
  GetKnowledge,
  ListKnowledgeItems,
  UploadKnowledgeItem,
  type Knowledge,
  type KnowledgeItem,
  type KnowledgeItemKind,
  type KnowledgeItemStatus,
} from '@cool/api/mindcore/v1/knowledge';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { Textarea } from '@cool/ui/components/ui/textarea';
import {
  ArrowLeft,
  BookOpen,
  FileAudio,
  FileImage,
  FilePlus2,
  FileText,
  Files,
  Film,
  Globe2,
  HelpCircle,
  RefreshCw,
  Trash2,
  Upload,
} from 'lucide-vue-next';

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const knowledgeId = computed(() => String(route.query.id || ''));
const knowledge = ref<Knowledge | null>(null);
const items = ref<KnowledgeItem[]>([]);
const loading = ref(false);
const keyword = ref('');
const kindFilter = ref('all');
const page = ref(1);
const pageSize = 20;
const total = ref(0);
const pageCount = computed(() => Math.max(1, Math.ceil(total.value / pageSize)));
const fileInput = ref<HTMLInputElement | null>(null);
const manualOpen = ref(false);
const savingManual = ref(false);
const manualForm = reactive({ title: '', content: '' });

const kindOptions: Array<{ value: KnowledgeItemKind; label: string }> = [
  { value: 'document', label: '文档' }, { value: 'web', label: '网页' },
  { value: 'manual', label: '手工内容' }, { value: 'faq', label: 'FAQ' },
  { value: 'wiki', label: 'Wiki' }, { value: 'image', label: '图片' },
  { value: 'audio', label: '音频' }, { value: 'video', label: '视频' },
];

function typeLabel(type?: string) { return ({ corpus: '通用', faq: 'FAQ', wiki: 'Wiki' } as Record<string, string>)[type || ''] || '通用'; }
function kindLabel(kind: string) { return kindOptions.find((item) => item.value === kind)?.label || kind; }
function kindIcon(kind: KnowledgeItemKind) {
  return ({ document: FileText, web: Globe2, manual: FileText, faq: HelpCircle, wiki: BookOpen, image: FileImage, audio: FileAudio, video: Film })[kind] || FileText;
}
function statusLabel(status: KnowledgeItemStatus) { return ({ pending: '待处理', processing: '处理中', ready: '就绪', failed: '失败', disabled: '停用' })[status]; }
function statusClass(status: KnowledgeItemStatus) {
  if (status === 'ready') return 'bg-emerald-50 text-emerald-700 hover:bg-emerald-50';
  if (status === 'failed') return 'bg-destructive/10 text-destructive hover:bg-destructive/10';
  return 'text-muted-foreground';
}
function formatDate(value?: string) { return value ? new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit' }).format(new Date(value)) : '—'; }
function formatSize(value: string | number) {
  const size = Number(value || 0); if (!size) return '—';
  if (size < 1024) return `${size} B`; if (size < 1024 ** 2) return `${(size / 1024).toFixed(1)} KB`;
  return `${(size / 1024 ** 2).toFixed(1)} MB`;
}

async function loadKnowledge() { if (knowledgeId.value) knowledge.value = await GetKnowledge(knowledgeId.value); }
async function loadItems() {
  if (!knowledgeId.value) return;
  loading.value = true;
  try {
    const result = await ListKnowledgeItems(knowledgeId.value, {
      page: page.value, page_size: pageSize, keyword: keyword.value || undefined,
      kind: kindFilter.value === 'all' ? undefined : kindFilter.value as KnowledgeItemKind,
    });
    items.value = result.items || []; total.value = Number(result.total || 0);
  } finally { loading.value = false; }
}
async function changePage(value: number) { page.value = value; await loadItems(); }
function goBack() { router.push({ path: '/mindcore/knowledge' }); }
function openItem(item: KnowledgeItem) {
  router.push({ path: '/mindcore/library/knowledge/detail', query: { knowledge_id: knowledgeId.value, item_id: item.id } });
}
async function createManual() {
  if (!manualForm.title.trim() || !manualForm.content.trim()) { toast.error('请填写标题和内容'); return; }
  savingManual.value = true;
  try {
    await CreateKnowledgeItem(knowledgeId.value, { kind: knowledge.value?.type === 'faq' ? 'faq' : knowledge.value?.type === 'wiki' ? 'wiki' : 'manual', title: manualForm.title.trim(), content: manualForm.content });
    manualOpen.value = false; manualForm.title = ''; manualForm.content = ''; toast.success('已保存');
    await Promise.all([loadKnowledge(), loadItems()]);
  } finally { savingManual.value = false; }
}
function inferKind(file: File): KnowledgeItemKind {
  if (file.type.startsWith('image/')) return 'image';
  if (file.type.startsWith('audio/')) return 'audio';
  if (file.type.startsWith('video/')) return 'video';
  return 'document';
}
async function uploadFiles(event: Event) {
  const input = event.target as HTMLInputElement; const files = Array.from(input.files || []); if (!files.length) return;
  try {
    await Promise.all(files.map((file) => UploadKnowledgeItem(knowledgeId.value, file, { kind: inferKind(file) })));
    toast.success(`已提交 ${files.length} 个文件`); await Promise.all([loadKnowledge(), loadItems()]);
  } finally { input.value = ''; }
}
async function removeItem(item: KnowledgeItem) {
  const approved = await confirm.show({ title: '删除内容', content: `确定删除“${item.title}”及其全部分块？`, confirmText: '删除', confirmVariant: 'destructive' });
  if (!approved) return;
  await DeleteKnowledgeItem(knowledgeId.value, item.id); toast.success('已删除'); await Promise.all([loadKnowledge(), loadItems()]);
}

onMounted(async () => {
  if (!knowledgeId.value) { goBack(); return; }
  await Promise.all([loadKnowledge(), loadItems()]);
});
</script>
