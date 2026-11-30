<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useDebounceFn } from '@vueuse/core';
import {
  Box,
  Bookmark,
  BookOpen,
  Download,
  History,
  Trash2,
  ArrowUpRight,
  RefreshCw,
  AlertCircle,
} from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import {
  ListArtifacts,
  ListArtifactVersions,
  DeleteArtifact,
  BackfillArtifacts,
  DownloadArtifact,
  type Artifact,
} from '@/api/mindcore/v1/artifact';
import {
  ListFavorites,
  type Favorite,
  type FavoriteResourceType,
} from '@/api/mindcore/v1/favorite';
import { ListKnowledges, type Knowledge } from '@/api/mindcore/v1/knowledge';
import FavoriteButton from '@/components/mindcore/FavoriteButton.vue';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import {
  Card,
  CardHeader,
  CardTitle,
  CardDescription,
  CardContent,
  CardFooter,
} from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert';
import {
  Empty,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
  EmptyDescription,
} from '@/components/ui/empty';
import { Skeleton } from '@/components/ui/skeleton';
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';
import { useConfirm } from '@/composables/useConfirm';

type Section = 'artifacts' | 'favorites' | 'knowledge';
const route = useRoute();
const router = useRouter();
const sections = [
  { value: 'artifacts', label: '制品', icon: Box },
  { value: 'favorites', label: '收藏', icon: Bookmark },
  { value: 'knowledge', label: '知识库', icon: BookOpen },
] as const;
const active = ref<Section>(
  sections.some((s) => s.value === route.query.tab) ? (route.query.tab as Section) : 'artifacts'
);
interface PageState {
  page: number;
  keyword: string;
  filter: string;
  total?: number;
  loading: boolean;
  error: string;
  loaded: boolean;
  generation: number;
}
const states = reactive<Record<Section, PageState>>({
  artifacts: {
    page: 1,
    keyword: '',
    filter: 'all',
    loading: false,
    error: '',
    loaded: false,
    generation: 0,
  },
  favorites: {
    page: 1,
    keyword: '',
    filter: 'all',
    loading: false,
    error: '',
    loaded: false,
    generation: 0,
  },
  knowledge: {
    page: 1,
    keyword: '',
    filter: 'all',
    loading: false,
    error: '',
    loaded: false,
    generation: 0,
  },
});
const artifacts = ref<Artifact[]>([]);
const favorites = ref<Favorite[]>([]);
const knowledges = ref<Knowledge[]>([]);
const current = computed(() => states[active.value]);
const pageSize = 18;
const itemCount = computed(() =>
  active.value === 'artifacts'
    ? artifacts.value.length
    : active.value === 'favorites'
      ? favorites.value.length
      : knowledges.value.length
);
const synchronizing = ref(false);
const downloading = reactive(new Set<string>());
const confirm = useConfirm();
const deleting = reactive(new Set<string>());
const historyOpen = ref(false);
const historyArtifact = ref<Artifact | null>(null);
const versions = ref<Artifact[]>([]);
const historyPage = ref(1);
const historyTotal = ref(0);
const historyLoading = ref(false);
const historyError = ref('');
const historyPageSize = 10;
let historyGeneration = 0;
async function loadVersions() {
  if (!historyArtifact.value) return;
  const generation = ++historyGeneration;
  historyLoading.value = true;
  historyError.value = '';
  try {
    const result = await ListArtifactVersions({
      id: historyArtifact.value.id,
      page: historyPage.value,
      page_size: historyPageSize,
    });
    if (generation !== historyGeneration) return;
    versions.value = result.items || [];
    historyTotal.value = result.total ?? 0;
  } catch (error) {
    if (generation === historyGeneration) historyError.value = message(error);
  } finally {
    if (generation === historyGeneration) historyLoading.value = false;
  }
}
function browseVersions(item: Artifact) {
  historyArtifact.value = item;
  versions.value = [];
  historyPage.value = 1;
  historyTotal.value = 0;
  historyOpen.value = true;
  void loadVersions();
}
function paginateVersions(direction: number) {
  historyPage.value += direction;
  void loadVersions();
}
watch(historyOpen, (open) => {
  if (!open) historyGeneration++;
});
async function removeArtifact(item: Artifact, allVersions = false) {
  const accepted = await confirm.show({
    title: allVersions ? '删除制品' : `删除版本 v${item.version ?? 0}`,
    content: `确定删除「${item.name.replace(/^user:/, '')}」${allVersions ? '的所有版本' : `的版本 v${item.version ?? 0}`}吗？删除后将无法从空间或对话中下载。底层文件仍保留。`,
    confirmText: '删除',
    cancelText: '取消',
    confirmVariant: 'destructive',
  });
  if (!accepted) return;
  deleting.add(item.id);
  try {
    await DeleteArtifact({ id: item.id, all_versions: allVersions });
    toast.success(allVersions ? '制品已删除' : '版本已删除');
    await load('artifacts');
    if (historyOpen.value) await loadVersions();
  } catch (error) {
    toast.error(message(error));
  } finally {
    deleting.delete(item.id);
  }
}
const kindLabels: Record<string, string> = {
  document: '文档',
  spreadsheet: '表格',
  presentation: '演示文稿',
  image: '图片',
  audio: '音频',
  video: '视频',
  other: '其他',
};
const resourceLabels: Record<FavoriteResourceType, string> = {
  agent: 'Agent',
  prompt_template: '提示词',
  skill: '技能',
  knowledge: '知识库',
};
function message(error: unknown) {
  return error instanceof Error ? error.message : '加载失败，请重试';
}
async function load(section = active.value) {
  const state = states[section];
  const generation = ++state.generation;
  state.loading = true;
  state.error = '';
  try {
    const params = {
      page: state.page,
      page_size: pageSize,
      keyword: state.keyword.trim() || undefined,
    };
    let total = 0;
    if (section === 'artifacts') {
      const result = await ListArtifacts({
        ...params,
        kind: state.filter === 'all' ? undefined : state.filter,
      });
      if (state.generation !== generation) return;
      artifacts.value = result.items || [];
      total = result.total ?? 0;
    } else if (section === 'favorites') {
      const result = await ListFavorites({
        ...params,
        resource_type: state.filter === 'all' ? undefined : (state.filter as FavoriteResourceType),
      });
      if (state.generation !== generation) return;
      favorites.value = result.items || [];
      total = result.total ?? 0;
    } else {
      const result = await ListKnowledges({ ...params, mine_only: true });
      if (state.generation !== generation) return;
      knowledges.value = result.items || [];
      total = result.total ?? 0;
    }
    state.total = total;
    state.loaded = true;
    if (state.page > 1 && total <= (state.page - 1) * pageSize) {
      state.page = Math.max(1, Math.ceil(total / pageSize));
      await load(section);
    }
  } catch (error) {
    if (state.generation === generation) state.error = message(error);
  } finally {
    if (state.generation === generation) state.loading = false;
  }
}
for (const section of sections) {
  const search = useDebounceFn(() => {
    states[section.value].page = 1;
    void load(section.value);
  }, 300);
  watch(
    () => states[section.value].keyword,
    () => {
      states[section.value].generation++;
      search();
    }
  );
  watch(
    () => states[section.value].filter,
    () => {
      states[section.value].page = 1;
      void load(section.value);
    }
  );
}
watch(
  () => route.query.tab,
  (tab) => {
    if (sections.some((section) => section.value === tab)) active.value = tab as Section;
  }
);
watch(
  active,
  () => {
    void router.replace({ query: { ...route.query, tab: active.value } });
    void load();
  },
  { immediate: true }
);
function paginate(direction: number) {
  current.value.page += direction;
  void load();
}
function openResource(type: FavoriteResourceType, id: string) {
  if (type === 'agent') void router.push({ name: 'WorkspaceAgentChat', params: { agentId: id } });
  else
    void router.push({
      name: 'WorkspaceResourceDetail',
      params: { resourceType: type, resourceId: id },
    });
}
async function download(item: Artifact) {
  downloading.add(item.id);
  try {
    await DownloadArtifact({ id: item.id });
  } catch (error) {
    toast.error(message(error));
  } finally {
    downloading.delete(item.id);
  }
}
async function synchronize() {
  synchronizing.value = true;
  try {
    const result = await BackfillArtifacts();
    toast.success(`已同步 ${result.indexed ?? 0} 个历史制品`);
    await load('artifacts');
  } catch (error) {
    toast.error(message(error));
  } finally {
    synchronizing.value = false;
  }
}
function size(value: string) {
  const bytes = Number(value ?? 0);
  return bytes < 1024
    ? `${bytes} B`
    : bytes < 1048576
      ? `${(bytes / 1024).toFixed(1)} KB`
      : `${(bytes / 1048576).toFixed(1)} MB`;
}
function date(value: string) {
  return new Date(value).toLocaleString('zh-CN', { dateStyle: 'medium', timeStyle: 'short' });
}
function fileType(mime: string) {
  if (mime.includes('spreadsheet') || mime.includes('excel') || mime === 'text/csv') return '表格';
  if (mime.includes('presentation') || mime.includes('powerpoint')) return '演示文稿';
  if (mime.startsWith('image/')) return '图片';
  if (mime.startsWith('audio/')) return '音频';
  if (mime.startsWith('video/')) return '视频';
  if (
    mime.startsWith('text/') ||
    mime.includes('pdf') ||
    mime.includes('word') ||
    mime.includes('document')
  )
    return '文档';
  return '文件';
}
</script>
<template>
  <main class="mx-auto flex h-full min-h-0 w-full max-w-6xl flex-col gap-5 px-4 py-5 sm:px-6">
    <header class="flex shrink-0 flex-wrap items-center justify-between gap-3">
      <h1 class="text-xl font-semibold tracking-tight">我的空间</h1>
      <div class="flex items-center gap-2">
        <Button
          v-if="active === 'artifacts'"
          variant="outline"
          size="sm"
          :disabled="synchronizing"
          @click="synchronize"
          ><RefreshCw data-icon="inline-start" />{{
            synchronizing ? '同步中' : '同步历史制品'
          }}</Button
        >
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="刷新列表"
          :disabled="current.loading"
          @click="load()"
          ><RefreshCw
        /></Button>
      </div>
    </header>
    <Tabs v-model="active">
      <TabsList
        ><TabsTrigger v-for="section in sections" :key="section.value" :value="section.value"
          ><component :is="section.icon" />{{ section.label
          }}<span v-if="states[section.value].total !== undefined">{{
            states[section.value].total
          }}</span></TabsTrigger
        ></TabsList
      >
    </Tabs>
    <div class="flex shrink-0 flex-wrap gap-3">
      <Input
        v-model="current.keyword"
        class="max-w-72"
        :placeholder="`搜索${sections.find((s) => s.value === active)?.label}`"
        aria-label="搜索当前栏目"
      />
      <Select v-if="active !== 'knowledge'" v-model="current.filter">
        <SelectTrigger class="w-40" aria-label="类型筛选"><SelectValue /></SelectTrigger>
        <SelectContent
          ><SelectGroup
            ><SelectItem value="all">全部类型</SelectItem
            ><template v-if="active === 'artifacts'"
              ><SelectItem v-for="(label, kind) in kindLabels" :key="kind" :value="kind">{{
                label
              }}</SelectItem></template
            ><template v-else
              ><SelectItem v-for="(label, kind) in resourceLabels" :key="kind" :value="kind">{{
                label
              }}</SelectItem></template
            ></SelectGroup
          ></SelectContent
        >
      </Select>
    </div>
    <section class="min-h-0 flex-1 overflow-y-auto" :aria-busy="current.loading">
      <div v-if="current.loading" class="grid gap-3 md:grid-cols-2 xl:grid-cols-3">
        <Skeleton v-for="n in 6" :key="n" class="h-44 w-full" />
      </div>
      <Alert v-else-if="current.error" variant="destructive"
        ><AlertCircle /><AlertTitle>加载失败</AlertTitle
        ><AlertDescription
          >{{ current.error
          }}<Button variant="outline" size="sm" @click="load()">重试</Button></AlertDescription
        ></Alert
      >
      <Empty v-else-if="!itemCount"
        ><EmptyHeader
          ><EmptyMedia variant="icon"
            ><component :is="sections.find((s) => s.value === active)?.icon" /></EmptyMedia
          ><EmptyTitle>{{
            current.keyword || current.filter !== 'all' ? '没有找到相关内容' : '这里还没有内容'
          }}</EmptyTitle
          ><EmptyDescription>{{
            active === 'artifacts'
              ? '对话生成的文件会出现在这里。已有文件可通过同步历史制品找回。'
              : active === 'favorites'
                ? '在应用中心或资源详情中收藏，之后即可在这里找到。'
                : '这里展示当前租户中由你维护的知识库。'
          }}</EmptyDescription></EmptyHeader
        ></Empty
      >
      <div v-else class="grid gap-3 pb-4 md:grid-cols-2 xl:grid-cols-3">
        <template v-if="active === 'artifacts'">
          <Card v-for="item in artifacts" :key="item.id">
            <CardHeader
              ><CardTitle class="truncate" :title="item.name">{{
                item.name.replace(/^user:/, '')
              }}</CardTitle
              ><CardDescription
                >{{ item.agent_name || '运行产物' }} · {{ date(item.created_at) }}</CardDescription
              ></CardHeader
            >
            <CardContent class="flex flex-wrap gap-2"
              ><Badge variant="secondary">{{ fileType(item.mime_type) }}</Badge
              ><Badge variant="outline">{{ size(item.size_bytes) }}</Badge
              ><Badge variant="outline">v{{ item.version ?? 0 }}</Badge
              ><Badge v-if="item.storage_status === 'missing'" variant="destructive"
                >文件已失效</Badge
              ></CardContent
            >
            <CardFooter class="flex flex-wrap gap-2"
              ><Button
                size="sm"
                :disabled="item.storage_status !== 'available' || downloading.has(item.id)"
                @click="download(item)"
                ><Download data-icon="inline-start" />{{
                  downloading.has(item.id) ? '下载中' : '下载'
                }}</Button
              ><Button
                v-if="item.agent_name && item.source_session_id"
                variant="outline"
                size="sm"
                @click="
                  router.push({
                    name: 'WorkspaceAgentChat',
                    params: { agentId: item.agent_id },
                    query: { session_id: item.source_session_id },
                  })
                "
                >来源对话<ArrowUpRight data-icon="inline-end"
              /></Button>
              <Button
                variant="outline"
                size="sm"
                :disabled="deleting.has(item.id)"
                @click="browseVersions(item)"
              >
                <History data-icon="inline-start" />版本
              </Button>
              <Button
                variant="ghost"
                size="icon-sm"
                class="text-destructive"
                :aria-label="`删除制品 ${item.name}`"
                :disabled="deleting.has(item.id)"
                @click="removeArtifact(item, true)"
              >
                <Trash2 />
              </Button>
            </CardFooter>
          </Card>
        </template>
        <template v-else-if="active === 'favorites'">
          <Card v-for="item in favorites" :key="`${item.resource_type}:${item.resource_id}`"
            ><CardHeader
              ><CardTitle class="truncate">{{ item.name }}</CardTitle
              ><CardDescription>{{
                item.description || date(item.created_at)
              }}</CardDescription></CardHeader
            ><CardContent
              ><Badge :variant="item.available ? 'secondary' : 'destructive'">{{
                item.available ? resourceLabels[item.resource_type] : '已失效'
              }}</Badge></CardContent
            ><CardFooter class="gap-2"
              ><Button
                variant="outline"
                size="sm"
                :disabled="!item.available"
                @click="openResource(item.resource_type, item.resource_id)"
                >打开<ArrowUpRight data-icon="inline-end" /></Button
              ><FavoriteButton
                :resource-type="item.resource_type"
                :resource-id="item.resource_id"
                :initial-favorited="true"
                @changed="load('favorites')" /></CardFooter
          ></Card>
        </template>
        <template v-else>
          <Card v-for="item in knowledges" :key="item.id"
            ><CardHeader
              ><CardTitle class="truncate">{{ item.name }}</CardTitle
              ><CardDescription
                >{{ item.item_count ?? 0 }} 项内容 ·
                {{ item.chunk_count ?? 0 }} 个分块</CardDescription
              ></CardHeader
            ><CardContent
              ><Badge variant="secondary">{{
                item.status === 'active' ? '启用' : '停用'
              }}</Badge></CardContent
            ><CardFooter class="gap-2"
              ><Button variant="outline" size="sm" @click="openResource('knowledge', item.id)"
                >查看详情<ArrowUpRight data-icon="inline-end" /></Button
              ><FavoriteButton
                v-if="item.status === 'active'"
                resource-type="knowledge"
                :resource-id="item.id" /></CardFooter
          ></Card>
        </template>
      </div>
    </section>
    <footer
      v-if="!current.error && current.total"
      class="flex shrink-0 items-center justify-between gap-3"
    >
      <span class="text-sm text-muted-foreground"
        >共 {{ current.total }} 项 · 第 {{ current.page }} /
        {{ Math.ceil(current.total / pageSize) }} 页</span
      >
      <div class="flex gap-2">
        <Button
          variant="outline"
          size="sm"
          :disabled="current.loading || current.page === 1"
          @click="paginate(-1)"
          >上一页</Button
        ><Button
          variant="outline"
          size="sm"
          :disabled="current.loading || current.page * pageSize >= current.total"
          @click="paginate(1)"
          >下一页</Button
        >
      </div>
    </footer>
    <Dialog v-model:open="historyOpen">
      <DialogContent class="sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>版本历史</DialogTitle>
          <DialogDescription class="break-all">{{
            historyArtifact?.name.replace(/^user:/, '')
          }}</DialogDescription>
        </DialogHeader>
        <div class="max-h-[60vh] overflow-y-auto" :aria-busy="historyLoading">
          <div v-if="historyLoading" class="flex flex-col gap-3">
            <Skeleton v-for="n in 3" :key="n" class="h-20 w-full" />
          </div>
          <Alert v-else-if="historyError" variant="destructive"
            ><AlertCircle /><AlertTitle>加载失败</AlertTitle
            ><AlertDescription
              >{{ historyError
              }}<Button variant="outline" size="sm" @click="loadVersions"
                >重试</Button
              ></AlertDescription
            ></Alert
          >
          <p v-else-if="!versions.length" class="py-8 text-center text-sm text-muted-foreground">
            没有版本记录
          </p>
          <ul v-else class="divide-y">
            <li
              v-for="version in versions"
              :key="version.id"
              class="flex flex-wrap items-center justify-between gap-3 py-4"
            >
              <div class="flex min-w-0 flex-col gap-2">
                <div class="flex items-center gap-2">
                  <span class="font-medium">v{{ version.version ?? 0 }}</span
                  ><Badge v-if="version.storage_status !== 'available'" variant="destructive">{{
                    version.storage_status === 'deleted' ? '已删除' : '文件已失效'
                  }}</Badge>
                </div>
                <p class="text-xs text-muted-foreground">
                  {{ date(version.created_at) }} · {{ size(version.size_bytes) }} ·
                  {{ fileType(version.mime_type) }}
                </p>
              </div>
              <div class="flex gap-2">
                <Button
                  size="sm"
                  variant="outline"
                  :disabled="
                    version.storage_status !== 'available' ||
                    downloading.has(version.id) ||
                    deleting.has(version.id)
                  "
                  @click="download(version)"
                  ><Download data-icon="inline-start" />{{
                    downloading.has(version.id) ? '下载中' : '下载'
                  }}</Button
                >
                <Button
                  size="icon-sm"
                  variant="ghost"
                  class="text-destructive"
                  :aria-label="`删除版本 v${version.version ?? 0}`"
                  :disabled="version.storage_status === 'deleted' || deleting.has(version.id)"
                  @click="removeArtifact(version)"
                  ><Trash2
                /></Button>
              </div>
            </li>
          </ul>
        </div>
        <div
          v-if="historyTotal"
          class="flex flex-wrap items-center justify-between gap-3 border-t pt-4"
        >
          <span class="text-sm text-muted-foreground"
            >共 {{ historyTotal }} 个版本 · 第 {{ historyPage }} /
            {{ Math.ceil(historyTotal / historyPageSize) }} 页</span
          >
          <div class="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              :disabled="historyLoading || historyPage === 1"
              @click="paginateVersions(-1)"
              >上一页</Button
            ><Button
              variant="outline"
              size="sm"
              :disabled="historyLoading || historyPage * historyPageSize >= historyTotal"
              @click="paginateVersions(1)"
              >下一页</Button
            >
          </div>
        </div>
      </DialogContent>
    </Dialog>
  </main>
</template>
