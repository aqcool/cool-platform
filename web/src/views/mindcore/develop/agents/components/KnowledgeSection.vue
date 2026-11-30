<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue';
import { useRouter } from 'vue-router';
import { AlertTriangle, BookOpen, ExternalLink, Search, Settings2, X } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { NumberField, NumberFieldInput } from '@/components/ui/number-field';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Slider } from '@/components/ui/slider';
import { Switch } from '@/components/ui/switch';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import type {
  AgentKnowledgeBinding,
  AgentKnowledgeConfig,
  AgentKnowledgeQueryMode,
} from '@/api/mindcore/v1/agent';
import { isKnowledgeRuntimeEnabled, ListKnowledges, type KnowledgeStatus } from '@/api/mindcore/v1/knowledge';
import { useMindcoreRequest } from '@/views/mindcore/shared/composables';
import ModelSelector from './ModelSelector.vue';

const props = defineProps<{ modelValue: AgentKnowledgeConfig }>();
const emit = defineEmits<{ 'update:modelValue': [value: AgentKnowledgeConfig] }>();

const showDialog = ref(false);
const searchQuery = ref('');
const pickerSearchQuery = ref('');
const router = useRouter();
const { loading, data: knowledgeRes, send: loadKnowledges } = useMindcoreRequest(
  () => ListKnowledges({ page_size: 100 }),
  { initialData: { items: [], total: 0 } },
);

const allKnowledges = computed(() => knowledgeRes.value?.items ?? []);
const availableKnowledges = computed(() => allKnowledges.value.filter(isKnowledgeRuntimeEnabled));
const bindings = computed(() => props.modelValue?.bindings ?? []);
const knowledgeNameMap = computed(() => {
  const map = new Map<string, string>();
  for (const item of allKnowledges.value) map.set(String(item.id), item.name || `知识库 #${item.id}`);
  return map;
});
const knowledgeStatusMap = computed(() => new Map<string, KnowledgeStatus>(allKnowledges.value.map((item) => [String(item.id), item.status])));

const boundKnowledges = computed(() => bindings.value.map((binding) => ({
  binding,
  id: String(binding.knowledge_id),
  name: knowledgeNameMap.value.get(String(binding.knowledge_id)) || `知识库 #${binding.knowledge_id}`,
})));
const filteredKnowledges = computed(() => {
  const query = searchQuery.value.trim().toLowerCase();
  return query ? boundKnowledges.value.filter((item) => item.name.toLowerCase().includes(query)) : boundKnowledges.value;
});
const pickerKnowledges = computed(() => {
  const query = pickerSearchQuery.value.trim().toLowerCase();
  const selected = new Set(bindings.value.map((item) => String(item.knowledge_id)));
  return availableKnowledges.value.filter((item) => {
    if (selected.has(String(item.id))) return false;
    return !query || item.name.toLowerCase().includes(query);
  });
});

function defaultBinding(knowledgeId: string | number): AgentKnowledgeBinding {
  return {
    knowledge_id: String(knowledgeId),
    query_mode: 'hybrid',
    vector_top_k: 20,
    entity_top_k: 60,
    relation_top_k: 60,
    chunk_top_k: 20,
    score_threshold: 0,
    rerank_enabled: false,
    rerank_model_ref: '',
    visual_verification_enabled: false,
    visual_verification_top_k: 5,
    graph_hops: 2,
    metadata_filter: {},
    max_entity_tokens: 6000,
    max_relation_tokens: 8000,
    max_chunk_tokens: 16000,
    max_total_tokens: 30000,
  };
}

function queryModeLabel(mode: AgentKnowledgeQueryMode) {
  if (mode === 'vector') return '向量';
  if (mode === 'graph') return '图谱';
  return '混合';
}

function updateBindings(next: AgentKnowledgeBinding[]) {
  emit('update:modelValue', { bindings: next });
}

function patchBinding(knowledgeId: string, patch: Partial<AgentKnowledgeBinding>) {
  updateBindings(bindings.value.map((item) => String(item.knowledge_id) === knowledgeId ? { ...item, ...patch } : item));
}

function addKnowledge(knowledge: { id: string | number }) {
  updateBindings([...bindings.value, defaultBinding(knowledge.id)]);
  showDialog.value = false;
}

function removeKnowledge(knowledgeId: string) {
  updateBindings(bindings.value.filter((item) => String(item.knowledge_id) !== knowledgeId));
}

function isUnavailable(knowledgeId: string) {
  const status = knowledgeStatusMap.value.get(knowledgeId);
  return status == null || !isKnowledgeRuntimeEnabled({ status });
}

function updateMetadataFilter(knowledgeId: string, event: Event) {
  const raw = (event.target as HTMLInputElement).value.trim();
  if (!raw) {
    patchBinding(knowledgeId, { metadata_filter: {} });
    return;
  }
  try {
    const value = JSON.parse(raw);
    if (value && typeof value === 'object' && !Array.isArray(value)) {
      patchBinding(knowledgeId, { metadata_filter: value as Record<string, unknown> });
    }
  } catch {
    // 保留最后一次有效过滤条件。
  }
}

watch(showDialog, (open) => {
  if (open) {
    pickerSearchQuery.value = '';
    void loadKnowledges();
  }
});
onMounted(() => {
  if (bindings.value.length > 0) void loadKnowledges();
});
defineExpose({ openDialog: () => { showDialog.value = true; } });
</script>

<template>
  <div class="space-y-2">
    <div v-if="bindings.length > 3" class="relative">
      <Search class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
      <Input v-model="searchQuery" placeholder="搜索" class="h-8 pl-8 text-xs" />
    </div>

    <div v-if="bindings.length === 0" class="rounded-md bg-muted/40 px-3 py-5 text-center text-xs text-muted-foreground">
      未绑定
    </div>

    <div v-else class="divide-y rounded-md border">
      <div v-for="item in filteredKnowledges" :key="item.id" class="group flex items-center gap-2 px-3 py-2">
        <BookOpen class="size-4 shrink-0 text-muted-foreground" />
        <span class="min-w-0 flex-1 truncate text-sm font-medium">{{ item.name }}</span>
        <AlertTriangle v-if="isUnavailable(item.id)" class="size-3.5 text-amber-500" />
        <span class="text-xs text-muted-foreground">
          {{ queryModeLabel(item.binding.query_mode) }} · {{ item.binding.chunk_top_k }}
        </span>

        <Popover>
          <PopoverTrigger as-child>
            <Button variant="ghost" size="icon" class="size-7" aria-label="召回设置">
              <Settings2 class="size-3.5" />
            </Button>
          </PopoverTrigger>
          <PopoverContent align="end" class="w-96 p-3">
            <div class="mb-3 px-1 text-sm font-semibold">召回设置</div>
            <Tabs default-value="retrieval">
              <TabsList class="grid w-full grid-cols-2">
                <TabsTrigger value="retrieval">检索</TabsTrigger>
                <TabsTrigger value="budget">预算</TabsTrigger>
              </TabsList>

              <TabsContent value="retrieval" class="mt-3 space-y-3">
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">查询方式</Label>
                  <Select
                    :model-value="item.binding.query_mode"
                    @update:model-value="patchBinding(item.id, { query_mode: $event as AgentKnowledgeQueryMode })"
                  >
                    <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                    <SelectContent>
                      <SelectItem value="hybrid">混合检索</SelectItem>
                      <SelectItem value="vector">向量检索</SelectItem>
                      <SelectItem value="graph">图谱检索</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                <div class="grid grid-cols-2 gap-3">
                  <div v-if="item.binding.query_mode !== 'graph'" class="space-y-1.5">
                    <Label class="text-xs text-muted-foreground">向量候选</Label>
                    <NumberField
                      :model-value="item.binding.vector_top_k"
                      :min="1"
                      :max="200"
                      @update:model-value="patchBinding(item.id, { vector_top_k: Number($event || 20) })"
                    ><NumberFieldInput /></NumberField>
                  </div>
                  <div v-if="item.binding.query_mode !== 'vector'" class="space-y-1.5">
                    <Label class="text-xs text-muted-foreground">实体候选</Label>
                    <NumberField
                      :model-value="item.binding.entity_top_k"
                      :min="1"
                      :max="200"
                      @update:model-value="patchBinding(item.id, { entity_top_k: Number($event || 60) })"
                    ><NumberFieldInput /></NumberField>
                  </div>
                  <div v-if="item.binding.query_mode !== 'vector'" class="space-y-1.5">
                    <Label class="text-xs text-muted-foreground">关系候选</Label>
                    <NumberField
                      :model-value="item.binding.relation_top_k"
                      :min="1"
                      :max="200"
                      @update:model-value="patchBinding(item.id, { relation_top_k: Number($event || 60) })"
                    ><NumberFieldInput /></NumberField>
                  </div>
                  <div class="space-y-1.5">
                    <Label class="text-xs text-muted-foreground">最终分块</Label>
                    <NumberField
                      :model-value="item.binding.chunk_top_k"
                      :min="1"
                      :max="200"
                      @update:model-value="patchBinding(item.id, { chunk_top_k: Number($event || 20) })"
                    ><NumberFieldInput /></NumberField>
                  </div>
                </div>

                <div class="space-y-1.5">
                  <div class="flex items-center justify-between">
                    <Label class="text-xs text-muted-foreground">最低分数</Label>
                    <span class="font-mono text-xs">{{ item.binding.score_threshold.toFixed(2) }}</span>
                  </div>
                  <Slider
                    :model-value="[item.binding.score_threshold]"
                    :min="0"
                    :max="1"
                    :step="0.05"
                    @update:model-value="patchBinding(item.id, { score_threshold: $event?.[0] ?? 0 })"
                  />
                </div>

                <div v-if="item.binding.query_mode !== 'vector'" class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">图谱跳数</Label>
                  <NumberField
                    :model-value="item.binding.graph_hops"
                    :min="1"
                    :max="5"
                    @update:model-value="patchBinding(item.id, { graph_hops: Number($event || 2) })"
                  ><NumberFieldInput /></NumberField>
                </div>

                <div class="flex items-center justify-between py-1">
                  <Label class="text-xs text-muted-foreground">重排</Label>
                  <Switch
                    :model-value="item.binding.rerank_enabled"
                    @update:model-value="patchBinding(item.id, { rerank_enabled: $event })"
                  />
                </div>

                <div v-if="item.binding.rerank_enabled" class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">重排模型</Label>
                  <ModelSelector
                    :model-value="item.binding.rerank_model_ref"
                    model-type="rerank"
                    variant="input"
                    @update:model-value="patchBinding(item.id, { rerank_model_ref: $event })"
                  />
                </div>

                <div class="rounded-md border px-3 py-2.5">
                  <div class="flex items-center justify-between">
                    <div>
                      <Label class="text-xs">画面复核</Label>
                      <p class="mt-0.5 text-[11px] text-muted-foreground">用视觉模型检查最相关的视频画面</p>
                    </div>
                    <Switch
                      :model-value="item.binding.visual_verification_enabled ?? false"
                      @update:model-value="patchBinding(item.id, { visual_verification_enabled: $event })"
                    />
                  </div>
                  <div v-if="item.binding.visual_verification_enabled" class="mt-2 space-y-1.5">
                    <Label class="text-xs text-muted-foreground">复核画面数</Label>
                    <NumberField
                      :model-value="item.binding.visual_verification_top_k || 5"
                      :min="1"
                      :max="20"
                      @update:model-value="patchBinding(item.id, { visual_verification_top_k: Number($event || 5) })"
                    ><NumberFieldInput /></NumberField>
                  </div>
                </div>

                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">元数据过滤</Label>
                  <Input
                    :model-value="JSON.stringify(item.binding.metadata_filter || {})"
                    placeholder="{}"
                    @change="updateMetadataFilter(item.id, $event)"
                  />
                </div>
              </TabsContent>

              <TabsContent value="budget" class="mt-3 grid grid-cols-2 gap-3">
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">实体 Token</Label>
                  <NumberField
                    :model-value="item.binding.max_entity_tokens"
                    :min="1"
                    @update:model-value="patchBinding(item.id, { max_entity_tokens: Number($event || 6000) })"
                  ><NumberFieldInput /></NumberField>
                </div>
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">关系 Token</Label>
                  <NumberField
                    :model-value="item.binding.max_relation_tokens"
                    :min="1"
                    @update:model-value="patchBinding(item.id, { max_relation_tokens: Number($event || 8000) })"
                  ><NumberFieldInput /></NumberField>
                </div>
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">分块 Token</Label>
                  <NumberField
                    :model-value="item.binding.max_chunk_tokens"
                    :min="1"
                    @update:model-value="patchBinding(item.id, { max_chunk_tokens: Number($event || 16000) })"
                  ><NumberFieldInput /></NumberField>
                </div>
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">总 Token</Label>
                  <NumberField
                    :model-value="item.binding.max_total_tokens"
                    :min="1"
                    @update:model-value="patchBinding(item.id, { max_total_tokens: Number($event || 30000) })"
                  ><NumberFieldInput /></NumberField>
                </div>
              </TabsContent>
            </Tabs>
          </PopoverContent>
        </Popover>

        <Button variant="ghost" size="icon" class="size-7" aria-label="打开知识库" @click="router.push({ path: '/mindcore/library/knowledge', query: { id: item.id } })">
          <ExternalLink class="size-3.5" />
        </Button>
        <Button variant="ghost" size="icon" class="size-7 hover:text-destructive" aria-label="移除绑定" @click="removeKnowledge(item.id)">
          <X class="size-3.5" />
        </Button>
      </div>
    </div>

    <Dialog v-model:open="showDialog">
      <DialogContent class="sm:max-w-md">
        <DialogHeader><DialogTitle>绑定知识库</DialogTitle></DialogHeader>
        <div class="relative">
          <Search class="absolute left-2.5 top-1/2 size-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input v-model="pickerSearchQuery" placeholder="搜索" class="pl-8" />
        </div>
        <div class="max-h-80 divide-y overflow-y-auto rounded-md border">
          <div v-if="loading" class="py-8 text-center text-sm text-muted-foreground">加载中...</div>
          <button
            v-for="knowledge in pickerKnowledges"
            :key="knowledge.id"
            type="button"
            class="flex w-full items-center gap-3 px-3 py-2.5 text-left hover:bg-muted/50"
            @click="addKnowledge(knowledge)"
          >
            <BookOpen class="size-4 text-muted-foreground" />
            <span class="min-w-0 flex-1 truncate text-sm font-medium">{{ knowledge.name }}</span>
          </button>
          <div v-if="!loading && pickerKnowledges.length === 0" class="py-8 text-center text-sm text-muted-foreground">暂无可用知识库</div>
        </div>
      </DialogContent>
    </Dialog>
  </div>
</template>
