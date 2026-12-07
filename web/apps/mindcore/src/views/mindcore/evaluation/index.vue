<template>
  <div class="flex h-full min-h-0 w-full flex-col gap-5 overflow-y-auto">
    <header class="flex flex-wrap items-center justify-between gap-4">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">评测中心</h1>
        <p class="mt-1 text-[13px] text-muted-foreground">用真实 Agent / Workflow 运行评测集，并保留指标、轨迹与运行记录。</p>
      </div>
      <Button size="sm" data-kubai-trigger class="h-9 gap-2 rounded-xl px-3.5 text-xs font-medium shadow-sm" @click="createSetOpen = true">
        <KubaiIcon name="plus" :size="16" surface="surface" />新建评测集
      </Button>
    </header>

      <div class="grid min-h-0 flex-1 gap-4 xl:grid-cols-[minmax(18rem,0.8fr)_minmax(0,1.8fr)]">
        <Card class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
          <CardHeader class="border-b border-[var(--hairline)] bg-surface-hover/35 px-4 py-3">
            <div class="flex items-center justify-between gap-3">
              <CardTitle class="text-base">评测集</CardTitle>
              <Badge v-if="sets.length > 0" variant="secondary">{{ sets.length }}</Badge>
            </div>
          </CardHeader>
          <CardContent class="p-2">
            <div v-if="loadingSets" class="flex h-40 items-center justify-center">
              <Loader2 class="size-5 animate-spin text-muted-foreground" />
            </div>
            <div v-else-if="sets.length === 0" data-kubai-trigger class="flex h-40 flex-col items-center justify-center gap-2 text-sm text-muted-foreground">
              <KubaiIcon name="clipboard-check" :size="28" variant="solid-tint" surface="surface" class="opacity-65" />
              还没有评测集
            </div>
            <button
              v-for="item in sets"
              :key="item.id"
              type="button"
              class="mb-1 w-full rounded-xl border px-3 py-3 text-left transition-all"
              :class="selectedSet?.id === item.id ? 'border-transparent bg-pill-active shadow-[var(--mc-elev-pill)]' : 'border-transparent hover:bg-surface-hover'"
              @click="selectSet(item.id)"
            >
              <div class="flex items-start justify-between gap-3">
                <span class="truncate font-medium text-foreground">{{ item.name }}</span>
                <Badge variant="outline" class="shrink-0 text-[11px]">{{ item.target_type || '未绑定' }}</Badge>
              </div>
              <p class="mt-1 line-clamp-2 text-xs text-muted-foreground">{{ item.description || '暂无描述' }}</p>
              <div class="mt-2 flex items-center gap-3 text-xs text-muted-foreground">
                <span>{{ item.case_count }} 个用例</span>
                <span v-if="item.target_id">目标 #{{ item.target_id }}</span>
              </div>
            </button>
          </CardContent>
        </Card>

        <div v-if="selectedSet" class="grid min-h-0 gap-4 lg:grid-cols-2">
          <Card class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
            <CardHeader class="border-b border-[var(--hairline)] bg-surface-hover/35 px-4 py-3">
              <div class="flex items-start justify-between gap-3">
                <div class="min-w-0">
                  <CardTitle class="truncate text-base">{{ selectedSet.name }} · 用例</CardTitle>
                  <CardDescription class="mt-1">输入和期望输出以 JSON 保存，运行时复用生产链路。</CardDescription>
                </div>
                <Button size="sm" variant="outline" data-kubai-trigger class="shrink-0 gap-1 rounded-xl border-border/50 bg-surface" @click="caseOpen = true">
                  <KubaiIcon name="plus" :size="15" surface="surface" />添加
                </Button>
              </div>
            </CardHeader>
            <CardContent class="max-h-[32rem] space-y-2.5 overflow-y-auto p-3.5">
              <div v-if="loadingDetail" class="flex h-32 items-center justify-center">
                <Loader2 class="size-5 animate-spin text-muted-foreground" />
              </div>
              <div v-else-if="cases.length === 0" class="flex h-32 items-center justify-center text-sm text-muted-foreground">暂无用例</div>
              <div v-for="item in cases" :key="item.id" class="rounded-xl border border-[var(--hairline)] bg-canvas/50 p-3">
                <div class="flex items-center justify-between gap-3">
                  <span class="font-medium text-foreground">{{ item.name }}</span>
                  <Badge variant="outline" class="text-[11px]">#{{ item.id }}</Badge>
                </div>
                <div class="mt-2 grid gap-2 text-xs text-muted-foreground">
                  <div><span class="font-medium text-foreground">输入：</span><code class="break-all">{{ item.input_json || '{}' }}</code></div>
                  <div><span class="font-medium text-foreground">期望：</span><code class="break-all">{{ item.expected_json || '未设置（仅记录运行）' }}</code></div>
                </div>
              </div>
            </CardContent>
          </Card>

          <Card class="overflow-hidden rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
            <CardHeader class="border-b border-[var(--hairline)] bg-surface-hover/35 px-4 py-3">
              <div class="flex flex-wrap items-start justify-between gap-3">
                <div>
                  <CardTitle class="text-base">运行与指标</CardTitle>
                  <CardDescription class="mt-1">目标：{{ selectedSet.target_type || '未绑定' }} #{{ selectedSet.target_id || '-' }}</CardDescription>
                </div>
                <Button size="sm" data-kubai-trigger class="gap-1 rounded-xl shadow-sm" :disabled="running || !cases.length" @click="runSet">
                  <Loader2 v-if="running" class="size-3.5 animate-spin" />
                  <KubaiIcon v-else name="play" :size="15" surface="surface" />
                  {{ running ? '运行中' : '运行评测' }}
                </Button>
              </div>
            </CardHeader>
            <CardContent class="max-h-[32rem] overflow-y-auto p-3.5">
              <div v-if="runSummary" class="mb-3 grid grid-cols-3 gap-2 rounded-xl border border-[var(--hairline)] bg-canvas/50 p-3 text-xs">
                <div><p class="text-muted-foreground">通过率</p><p class="mt-1 text-lg font-semibold text-emerald-700">{{ Math.round(runSummary.pass_rate * 100) }}%</p></div>
                <div><p class="text-muted-foreground">指标通过</p><p class="mt-1 text-lg font-semibold">{{ runSummary.metric_passed_cases }}/{{ runSummary.total_cases }}</p></div>
                <div><p class="text-muted-foreground">运行失败</p><p class="mt-1 text-lg font-semibold text-destructive">{{ runSummary.failed_cases }}</p></div>
              </div>
              <div v-if="runs.length === 0" class="flex h-32 items-center justify-center text-sm text-muted-foreground">还没有运行记录</div>
              <div v-else class="space-y-2.5">
                <div v-for="run in runs" :key="run.id" class="rounded-xl border border-[var(--hairline)] bg-canvas/50 p-3">
                  <div class="flex items-center justify-between gap-3">
                    <div class="flex items-center gap-2">
                      <Badge :variant="run.status === 2 ? 'default' : run.status === 3 ? 'destructive' : 'secondary'">
                        {{ runStatusLabel(run.status) }}
                      </Badge>
                      <span class="text-xs text-muted-foreground">用例 #{{ run.case_id || '-' }}</span>
                    </div>
                    <span class="text-xs text-muted-foreground">{{ formatDuration(run.duration_ms) }}</span>
                  </div>
                  <div class="mt-2 flex flex-wrap gap-2 text-xs">
                    <Badge v-if="metric(run).passed === true" variant="outline" class="border-emerald-200 text-emerald-700">指标通过</Badge>
                    <Badge v-else-if="metric(run).passed === false" variant="outline" class="border-amber-200 text-amber-700">指标未通过</Badge>
                    <span v-if="metric(run).score != null" class="text-muted-foreground">score {{ metric(run).score }}</span>
                    <span v-if="run.trace_id" class="font-mono text-muted-foreground">trace {{ run.trace_id }}</span>
                  </div>
                  <p v-if="run.error_message" class="mt-2 text-xs text-destructive">{{ run.error_message }}</p>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <Card v-else data-kubai-trigger class="flex min-h-80 items-center justify-center rounded-2xl border-0 bg-surface shadow-[var(--card-shadow)]">
          <div class="text-center text-muted-foreground">
            <KubaiIcon name="clipboard-check" :size="32" variant="solid-tint" surface="surface" class="mx-auto opacity-65" />
            <p class="mt-2 text-sm">选择左侧评测集开始配置</p>
          </div>
        </Card>
      </div>

      <Dialog v-model:open="createSetOpen">
        <DialogContent class="sm:max-w-xl">
          <DialogHeader><DialogTitle>新建评测集</DialogTitle><DialogDescription>绑定一个真实 Agent 或 Workflow 作为评测目标。</DialogDescription></DialogHeader>
          <div class="grid gap-4 py-2">
            <div class="grid gap-2"><Label>名称</Label><Input v-model="setForm.name" placeholder="例如：客服回归集" /></div>
            <div class="grid gap-2"><Label>描述</Label><Textarea v-model="setForm.description" class="min-h-20" placeholder="这组用例验证什么？" /></div>
            <div class="grid gap-3 sm:grid-cols-2">
              <div class="grid gap-2"><Label>目标类型</Label><Input v-model="setForm.target_type" placeholder="agent 或 workflow" /></div>
              <div class="grid gap-2"><Label>目标 ID</Label><Input v-model="setForm.target_id" inputmode="numeric" placeholder="资源 ID" /></div>
            </div>
          </div>
          <DialogFooter><Button variant="outline" @click="createSetOpen = false">取消</Button><Button :disabled="savingSet" @click="createSet">{{ savingSet ? '保存中…' : '创建' }}</Button></DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog v-model:open="caseOpen">
        <DialogContent class="max-h-[calc(100vh-3rem)] overflow-y-auto sm:max-w-2xl">
          <DialogHeader><DialogTitle>添加评测用例</DialogTitle><DialogDescription>所有 JSON 在后端保存时会再次校验。</DialogDescription></DialogHeader>
          <div class="grid gap-4 py-2">
            <div class="grid gap-2"><Label>名称</Label><Input v-model="caseForm.name" placeholder="例如：退款政策问答" /></div>
            <div class="grid gap-2"><Label>输入 JSON</Label><Textarea v-model="caseForm.input_json" class="min-h-28 font-mono text-xs" spellcheck="false" /></div>
            <div class="grid gap-2"><Label>期望输出 JSON（可选）</Label><Textarea v-model="caseForm.expected_json" class="min-h-28 font-mono text-xs" spellcheck="false" /></div>
            <div class="grid gap-2"><Label>Rubrics JSON（可选）</Label><Textarea v-model="caseForm.rubrics_json" class="min-h-24 font-mono text-xs" spellcheck="false" placeholder='{"contains":["退款"]}' /></div>
          </div>
        <DialogFooter><Button variant="outline" @click="caseOpen = false">取消</Button><Button :disabled="savingCase" @click="createCase">{{ savingCase ? '保存中…' : '添加用例' }}</Button></DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { toast } from 'vue-sonner';
import { Loader2 } from 'lucide-vue-next';
import { KubaiIcon } from '@cool/shared/components/kubai-icons';
import {
  AddEvaluationCase,
  CreateEvaluationSet,
  GetEvaluationSet,
  ListEvaluationRuns,
  ListEvaluationSets,
  RunEvaluationSet,
  type EvaluationCase,
  type EvaluationRun,
  type EvaluationSet,
} from '@cool/api/mindcore/v1/evaluation';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@cool/ui/components/ui/card';
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@cool/ui/components/ui/dialog';
import { Input } from '@cool/ui/components/ui/input';
import { Label } from '@cool/ui/components/ui/label';
import { Textarea } from '@cool/ui/components/ui/textarea';

const unwrap = <T,>(value: any): T => (value?.data ?? value) as T;
const sets = ref<EvaluationSet[]>([]);
const selectedSet = ref<EvaluationSet | null>(null);
const cases = ref<EvaluationCase[]>([]);
const runs = ref<EvaluationRun[]>([]);
const loadingSets = ref(false);
const loadingDetail = ref(false);
const running = ref(false);
const savingSet = ref(false);
const savingCase = ref(false);
const runSummary = ref<{ total_cases: number; failed_cases: number; metric_passed_cases: number; pass_rate: number } | null>(null);
const createSetOpen = ref(false);
const caseOpen = ref(false);
const setForm = ref({ name: '', description: '', target_type: 'agent', target_id: '' });
const caseForm = ref({ name: '', input_json: '{}', expected_json: '', rubrics_json: '' });

async function loadSets() {
  loadingSets.value = true;
  try {
    const response = unwrap<{ items: EvaluationSet[] }>(await ListEvaluationSets({ page: 1, page_size: 100, status: 1 }));
    sets.value = response.items || [];
    if (selectedSet.value && sets.value.some((item) => item.id === selectedSet.value?.id)) {
      await selectSet(selectedSet.value.id);
    } else if (sets.value[0]) {
      await selectSet(sets.value[0].id);
    } else {
      selectedSet.value = null;
      cases.value = [];
      runs.value = [];
    }
  } catch (error: any) {
    toast.error(error?.message || '加载评测集失败');
  } finally {
    loadingSets.value = false;
  }
}

async function selectSet(id: string) {
  loadingDetail.value = true;
  try {
    const detail = unwrap<{ set?: EvaluationSet; cases: EvaluationCase[] }>(await GetEvaluationSet(id, true));
    selectedSet.value = detail.set || sets.value.find((item) => item.id === id) || null;
    cases.value = detail.cases || [];
    runSummary.value = null;
    const response = unwrap<{ items: EvaluationRun[] }>(await ListEvaluationRuns({ eval_set_id: id, page: 1, page_size: 100 }));
    runs.value = response.items || [];
  } catch (error: any) {
    toast.error(error?.message || '加载评测详情失败');
  } finally {
    loadingDetail.value = false;
  }
}

async function createSet() {
  if (!setForm.value.name.trim()) return toast.error('请填写评测集名称');
  if (!/^(agent|workflow)$/.test(setForm.value.target_type.trim().toLowerCase())) return toast.error('目标类型只能是 agent 或 workflow');
  if (!setForm.value.target_id.trim() || Number(setForm.value.target_id) <= 0) return toast.error('请填写有效目标 ID');
  savingSet.value = true;
  try {
    await CreateEvaluationSet({ ...setForm.value, target_type: setForm.value.target_type.trim().toLowerCase(), target_id: setForm.value.target_id.trim() });
    toast.success('评测集已创建');
    createSetOpen.value = false;
    setForm.value = { name: '', description: '', target_type: 'agent', target_id: '' };
    await loadSets();
  } catch (error: any) {
    toast.error(error?.message || '创建评测集失败');
  } finally {
    savingSet.value = false;
  }
}

async function createCase() {
  if (!selectedSet.value) return;
  if (!caseForm.value.name.trim()) return toast.error('请填写用例名称');
  for (const [label, value] of [['输入 JSON', caseForm.value.input_json], ['期望 JSON', caseForm.value.expected_json], ['Rubrics JSON', caseForm.value.rubrics_json]] as const) {
    if (value.trim()) {
      try { JSON.parse(value); } catch { return toast.error(`${label} 格式无效`); }
    }
  }
  savingCase.value = true;
  try {
    await AddEvaluationCase({ eval_set_id: selectedSet.value.id, ...caseForm.value });
    toast.success('用例已添加');
    caseOpen.value = false;
    caseForm.value = { name: '', input_json: '{}', expected_json: '', rubrics_json: '' };
    await loadSets();
  } catch (error: any) {
    toast.error(error?.message || '添加用例失败');
  } finally {
    savingCase.value = false;
  }
}

async function runSet() {
  if (!selectedSet.value || !cases.value.length) return;
  running.value = true;
  try {
    const result = unwrap<{ succeeded_cases: number; failed_cases: number; total_cases: number; metric_passed_cases: number; pass_rate: number }>(await RunEvaluationSet({ eval_set_id: selectedSet.value.id, max_cases: 100 }));
    toast[result.failed_cases ? 'warning' : 'success'](`评测完成：${result.succeeded_cases} 成功，${result.failed_cases} 失败`);
    await selectSet(selectedSet.value.id);
    runSummary.value = result;
  } catch (error: any) {
    toast.error(error?.message || '运行评测失败');
  } finally {
    running.value = false;
  }
}

function metric(run: EvaluationRun): Record<string, any> {
  try { return run.metric_results_json ? JSON.parse(run.metric_results_json) : {}; } catch { return {}; }
}

function runStatusLabel(status: number) { return status === 2 ? '完成' : status === 3 ? '失败' : '运行中'; }
function formatDuration(value: string) { return value ? `${value} ms` : '-'; }

onMounted(loadSets);
</script>
