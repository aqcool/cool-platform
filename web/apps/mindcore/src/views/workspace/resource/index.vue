<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useDebounceFn } from '@vueuse/core';
import { ArrowLeft, ArrowUpRight, AlertCircle, BookOpen } from 'lucide-vue-next';
import { GetPromptTemplate } from '@cool/api/mindcore/v1/prompt-template';
import { GetSkill } from '@cool/api/mindcore/v1/skill';
import {
  GetKnowledge,
  GetKnowledgeItem,
  ListKnowledgeItems,
  type KnowledgeItem,
} from '@cool/api/mindcore/v1/knowledge';
import type { FavoriteResourceType } from '@cool/api/mindcore/v1/favorite';
import FavoriteButton from '@/components/mindcore/FavoriteButton.vue';
import { MessageResponse } from '@/components/ai-elements/message';
import { Button } from '@cool/ui/components/ui/button';
import { Badge } from '@cool/ui/components/ui/badge';
import { Input } from '@cool/ui/components/ui/input';
import { Skeleton } from '@cool/ui/components/ui/skeleton';
import { Alert, AlertTitle, AlertDescription } from '@cool/ui/components/ui/alert';
import { Empty, EmptyHeader, EmptyTitle, EmptyDescription } from '@cool/ui/components/ui/empty';
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@cool/ui/components/ui/card';
const route = useRoute();
const router = useRouter();
const id = computed(() => String(route.params.resourceId));
const type = computed(() => String(route.params.resourceType) as FavoriteResourceType);
const loading = ref(false);
const error = ref('');
const name = ref('');
const description = ref('');
const available = ref(false);
const content = ref('');
const files = ref<Array<{ path: string; content: string }>>([]);
const selectedFile = ref('SKILL.md');
const knowledgeItems = ref<KnowledgeItem[]>([]);
const selectedItem = ref<KnowledgeItem | null>(null);
const itemsLoading = ref(false);
const itemsError = ref('');
const itemLoading = ref(false);
const itemError = ref('');
const keyword = ref('');
const page = ref(1);
const total = ref(0);
let generation = 0;
let itemsGeneration = 0;
let itemGeneration = 0;
const resourceLabel = computed(
  () =>
    ({ knowledge: '知识库', skill: '技能', prompt_template: '提示词', agent: 'Agent' })[type.value]
);
const displayContent = computed(() =>
  selectedFile.value === 'SKILL.md'
    ? content.value
    : files.value.find((f) => f.path === selectedFile.value)?.content || ''
);
function errorText(err: unknown) {
  return err instanceof Error ? err.message : '加载失败';
}
async function load() {
  const current = ++generation;
  itemsGeneration++;
  itemGeneration++;
  error.value = '';
  loading.value = true;
  selectedItem.value = null;
  itemLoading.value = false;
  itemError.value = '';
  itemsLoading.value = false;
  available.value = false;
  knowledgeItems.value = [];
  files.value = [];
  content.value = '';
  name.value = '';
  description.value = '';
  try {
    if (type.value === 'knowledge') {
      const result = await GetKnowledge(id.value);
      if (generation !== current) return;
      name.value = result.name;
      available.value = result.status === 'active';
      description.value = `${result.item_count ?? 0} 项内容 · ${result.chunk_count ?? 0} 个分块`;
      page.value = 1;
      keyword.value = '';
      await loadItems();
    } else if (type.value === 'prompt_template') {
      const result = await GetPromptTemplate(id.value);
      if (generation !== current) return;
      name.value = result.name;
      available.value = Number(result.status) === 1;
      content.value = result.content;
    } else if (type.value === 'skill') {
      const result = await GetSkill(id.value);
      if (generation !== current) return;
      name.value = result.name;
      description.value = result.description;
      available.value = Number(result.status) === 1;
      content.value = result.content;
      const docs: unknown = JSON.parse(result.docs_json || '[]');
      if (
        !Array.isArray(docs) ||
        docs.some((f) => typeof f.path !== 'string' || typeof f.content !== 'string')
      )
        throw new Error('技能附加文件格式无效');
      files.value = docs;
      selectedFile.value = 'SKILL.md';
    } else throw new Error('不支持的资源类型');
  } catch (err) {
    if (generation === current) error.value = errorText(err);
  } finally {
    if (generation === current) loading.value = false;
  }
}
async function loadItems() {
  if (type.value !== 'knowledge') return;
  const current = ++itemsGeneration;
  itemsLoading.value = true;
  itemsError.value = '';
  try {
    const result = await ListKnowledgeItems(id.value, {
      page: page.value,
      page_size: 20,
      keyword: keyword.value.trim(),
    });
    if (itemsGeneration === current) {
      knowledgeItems.value = result.items || [];
      total.value = result.total ?? 0;
    }
  } catch (err) {
    if (itemsGeneration === current) itemsError.value = errorText(err);
  } finally {
    if (itemsGeneration === current) itemsLoading.value = false;
  }
}
async function openItem(item: KnowledgeItem) {
  const current = ++itemGeneration;
  selectedItem.value = null;
  itemLoading.value = true;
  itemError.value = '';
  try {
    const result = await GetKnowledgeItem(id.value, item.id);
    if (itemGeneration === current) selectedItem.value = result;
  } catch (err) {
    if (itemGeneration === current) itemError.value = errorText(err);
  } finally {
    if (itemGeneration === current) itemLoading.value = false;
  }
}
const search = useDebounceFn(() => {
  page.value = 1;
  void loadItems();
}, 300);
watch(keyword, () => {
  itemsGeneration++;
  search();
});
watch(() => [type.value, id.value], load, { immediate: true });
function paginate(direction: number) {
  page.value += direction;
  void loadItems();
}
function openInLibrary() {
  const path =
    type.value === 'knowledge'
      ? '/mindcore/library/knowledge'
      : type.value === 'skill'
        ? '/mindcore/library/skill'
        : '/mindcore/library/prompt-template';
  void router.push({ path, query: { id: id.value } });
}
</script>
<template>
  <main
    class="flex h-full min-h-0 w-full flex-col gap-5 overflow-y-auto"
  >
    <header class="flex flex-wrap items-center gap-3">
      <Button
        variant="ghost"
        size="icon"
        class="rounded-xl"
        aria-label="返回我的空间"
        @click="
          router.push({
            name: 'WorkspaceMySpace',
            query: { tab: type === 'knowledge' ? 'knowledge' : 'favorites' },
          })
        "
        ><ArrowLeft
      /></Button>
      <div class="min-w-0 flex-1">
        <h1 class="truncate text-2xl font-semibold tracking-tight text-foreground">{{ name || resourceLabel }}</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">{{ description }}</p>
      </div>
      <template v-if="!loading && !error"
        ><Badge variant="secondary">{{ resourceLabel }} · {{ available ? '启用' : '停用' }}</Badge
        ><FavoriteButton v-if="available" :resource-type="type" :resource-id="id" /><Button
          variant="outline"
          size="sm"
          class="rounded-xl border-border/50 bg-surface/85"
          @click="openInLibrary"
          >在资源库中打开<ArrowUpRight data-icon="inline-end" /></Button
      ></template>
    </header>
    <Skeleton v-if="loading" class="h-72 w-full rounded-2xl" />
    <Alert v-else-if="error" variant="destructive" class="rounded-2xl"
      ><AlertCircle /><AlertTitle>资源无法访问</AlertTitle
      ><AlertDescription
        >{{ error
        }}<Button variant="outline" size="sm" class="rounded-xl" @click="load">重试</Button></AlertDescription
      ></Alert
    >
    <template v-else-if="type === 'knowledge'">
      <div class="grid min-h-0 gap-5 lg:grid-cols-[320px_minmax(0,1fr)]">
        <section class="flex flex-col gap-2.5">
          <Input
            v-model="keyword"
            class="h-9 rounded-xl border-border/50 bg-surface shadow-[var(--mc-elev-pill)]"
            placeholder="搜索知识内容"
            aria-label="搜索知识内容"
          />
          <Skeleton v-if="itemsLoading" class="h-48 w-full rounded-2xl" />
          <Alert v-else-if="itemsError" variant="destructive" class="rounded-2xl"
            ><AlertTitle>内容列表加载失败</AlertTitle
            ><AlertDescription
              >{{ itemsError
              }}<Button variant="outline" size="sm" class="rounded-xl" @click="loadItems"
                >重试</Button
              ></AlertDescription
            ></Alert
          >
          <Empty
            v-else-if="!knowledgeItems.length"
            class="rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/55 py-10"
            ><EmptyHeader
              ><EmptyTitle>没有找到内容</EmptyTitle
              ><EmptyDescription>调整搜索条件或稍后再来。</EmptyDescription></EmptyHeader
            ></Empty
          >
          <template v-else
            ><Button
              v-for="item in knowledgeItems"
              :key="item.id"
              variant="ghost"
              class="h-auto justify-start gap-2 rounded-xl border-0 px-3 py-2.5 shadow-[var(--card-shadow)] transition-colors"
              :class="
                selectedItem?.id === item.id
                  ? 'bg-pill-active text-foreground ring-1 ring-primary/30'
                  : 'bg-surface hover:bg-surface-hover'
              "
              @click="openItem(item)"
              ><BookOpen data-icon="inline-start" class="shrink-0 text-pill-active-icon" /><span
                class="min-w-0 flex-1 truncate text-left"
                >{{ item.title }}</span
              ><Badge variant="secondary" class="shrink-0">{{ item.status }}</Badge></Button
            ></template
          >
          <div v-if="total > 20" class="flex items-center justify-between gap-2 pt-1">
            <Button
              variant="outline"
              size="sm"
              class="rounded-xl border-border/50 bg-surface"
              :disabled="page === 1 || itemsLoading"
              @click="paginate(-1)"
              >上一页</Button
            ><span class="text-xs text-muted-foreground">{{ page }} / {{ Math.ceil(total / 20) }}</span
            ><Button
              variant="outline"
              size="sm"
              class="rounded-xl border-border/50 bg-surface"
              :disabled="page * 20 >= total || itemsLoading"
              @click="paginate(1)"
              >下一页</Button
            >
          </div>
        </section>
        <section>
          <Skeleton v-if="itemLoading" class="h-64 w-full rounded-2xl" />
          <Alert v-else-if="itemError" variant="destructive" class="rounded-2xl"
            ><AlertTitle>内容加载失败</AlertTitle
            ><AlertDescription>{{ itemError }}</AlertDescription></Alert
          >
          <Card
            v-else-if="selectedItem"
            class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]"
            ><CardHeader
              ><CardTitle>{{ selectedItem.title }}</CardTitle
              ><CardDescription
                >{{ selectedItem.mime_type || selectedItem.kind }} ·
                {{ selectedItem.chunk_count ?? 0 }} 个分块</CardDescription
              ></CardHeader
            ><CardContent
              ><MessageResponse v-if="selectedItem.content" :content="selectedItem.content" />
              <p v-else class="text-sm text-muted-foreground">
                此内容暂时没有可展示的正文。
              </p></CardContent
            ></Card
          >
          <Empty
            v-else
            class="rounded-2xl border border-dashed border-[var(--hairline)] bg-surface/55 py-14"
            ><EmptyHeader
              ><EmptyTitle>选择一项知识内容</EmptyTitle
              ><EmptyDescription
                >在这里只读查看正文，管理操作在资源库中完成。</EmptyDescription
              ></EmptyHeader
            ></Empty
          >
        </section>
      </div>
    </template>
    <template v-else>
      <div v-if="type === 'skill'" class="flex flex-wrap gap-2">
        <Button
          variant="outline"
          size="sm"
          class="rounded-xl"
          :class="
            selectedFile === 'SKILL.md'
              ? 'border-transparent bg-pill-active text-foreground shadow-[var(--mc-elev-pill)]'
              : 'border-border/50 bg-surface/80 text-muted-foreground'
          "
          @click="selectedFile = 'SKILL.md'"
          >SKILL.md</Button
        ><Button
          v-for="file in files"
          :key="file.path"
          variant="outline"
          size="sm"
          class="rounded-xl"
          :class="
            selectedFile === file.path
              ? 'border-transparent bg-pill-active text-foreground shadow-[var(--mc-elev-pill)]'
              : 'border-border/50 bg-surface/80 text-muted-foreground'
          "
          @click="selectedFile = file.path"
          >{{ file.path }}</Button
        >
      </div>
      <Card class="rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]"
        ><CardHeader
          ><CardTitle>{{ type === 'skill' ? selectedFile : '提示词内容' }}</CardTitle></CardHeader
        ><CardContent>
          <pre class="whitespace-pre-wrap break-words font-mono text-sm leading-6">{{
            type === 'skill' ? displayContent : content
          }}</pre>
        </CardContent></Card
      >
    </template>
  </main>
</template>
