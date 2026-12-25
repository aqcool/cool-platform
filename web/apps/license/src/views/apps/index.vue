<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { Boxes, ChevronRight, Monitor, Plus, Trash2, Upload } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { uploadAsset } from '@cool/api/polaris/v1';
import {
  adminDeactivateMachine,
  createPlan,
  createProduct,
  deletePlan,
  importProductKey,
  listMachines,
  listPlans,
  listProducts,
  updatePlan,
  updateProduct,
  type Machine,
  type Plan,
  type Product,
} from '@cool/api/license/v1';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card, CardContent } from '@cool/ui/components/ui/card';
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
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import PaginationBar from '@/components/PaginationBar.vue';

const route = useRoute();
const router = useRouter();

const loading = ref(false);
const products = ref<Product[]>([]);
const selectedId = ref<string>('');
const activeTab = ref<'settings' | 'machines' | 'plans' | 'releases'>('settings');

const appMachines = ref<Machine[]>([]);
const machPage = ref(1);
const machPageSize = ref(10);
const machTotal = ref(0);

const appPlans = ref<Plan[]>([]);

// 新建应用弹窗
const createAppOpen = ref(false);
const creatingApp = ref(false);
const uploadingAppIcon = ref(false);
const createIconInput = ref<HTMLInputElement | null>(null);
const appForm = reactive({
  name: '',
  slug: '',
  icon: '',
  private_key: '',
  legacy_account_id: '',
  legacy_product_id: '',
});

// 基本设置表单
const editingApp = ref(false);
const uploadingEditIcon = ref(false);
const editIconInput = ref<HTMLInputElement | null>(null);
const editAppForm = reactive({
  name: '',
  icon: '',
  legacy_account_id: '',
  legacy_product_id: '',
});

// 导入私钥弹窗
const importKeyOpen = ref(false);
const importingKey = ref(false);
const keyForm = reactive({
  private_key: '',
  legacy_account_id: '',
});

// 授权方案弹窗（新建 / 编辑）
const createPlanOpen = ref(false);
const creatingPlan = ref(false);
const editingPlanId = ref('');
const planForm = reactive({
  name: '',
  duration_days: 365,
  max_machines: 1,
  max_uses: 0,
  features_text: '',
  price_cents: 0,
});

const selectedApp = computed(() => products.value.find((p) => p.id === selectedId.value) || null);

async function fetchProducts() {
  loading.value = true;
  try {
    const res = await listProducts({});
    products.value = res.items || [];
  } catch (err: any) {
    toast.error(err?.message || '加载应用列表失败');
  } finally {
    loading.value = false;
  }
}

async function fetchAppMachines(productId: string) {
  if (!productId) return;
  try {
    const machRes = await listMachines({
      product_id: productId,
      page: machPage.value,
      page_size: machPageSize.value,
    });
    appMachines.value = machRes.items || [];
    machTotal.value = Number(machRes.total || 0);
  } catch (err: any) {
    toast.error(err?.message || '加载在线设备失败');
  }
}

async function fetchAppDetails(productId: string) {
  if (!productId) return;
  try {
    const [planRes, machRes] = await Promise.all([
      listPlans({ product_id: productId }),
      listMachines({ product_id: productId, page: machPage.value, page_size: machPageSize.value }),
    ]);
    appPlans.value = planRes.items || [];
    appMachines.value = machRes.items || [];
    machTotal.value = Number(machRes.total || 0);
  } catch (err: any) {
    toast.error(err?.message || '加载应用详情失败');
  }
}

watch([machPage, machPageSize], () => {
  if (selectedId.value) {
    void fetchAppMachines(selectedId.value);
  }
});

onMounted(async () => {
  await fetchProducts();
  const qid = String(route.query.id || '');
  if (qid && products.value.some((p) => p.id === qid)) {
    selectedId.value = qid;
    await fetchAppDetails(qid);
  }
});

watch(selectedId, (val) => {
  if (val) {
    void fetchAppDetails(val);
  }
});

function openDetail(id: string) {
  machPage.value = 1;
  selectedId.value = id;
  activeTab.value = 'settings';
  void router.replace({ query: { id } });
}

function closeDetail() {
  selectedId.value = '';
  void router.replace({ query: {} });
}

function openCreatePlan() {
  editingPlanId.value = '';
  Object.assign(planForm, {
    name: '',
    duration_days: 365,
    max_machines: 1,
    max_uses: 0,
    features_text: '',
    price_cents: 0,
  });
  createPlanOpen.value = true;
}

function openEditPlan(pl: Plan) {
  editingPlanId.value = pl.id;
  Object.assign(planForm, {
    name: pl.name,
    duration_days: pl.duration_days || 0,
    max_machines: pl.max_machines || 0,
    max_uses: pl.max_uses || 0,
    features_text: (pl.features || []).join(', '),
    price_cents: pl.price_cents || 0,
  });
  createPlanOpen.value = true;
}

async function handleUploadIcon(event: Event, target: 'create' | 'edit') {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  input.value = '';
  if (!file) return;
  const flag = target === 'create' ? uploadingAppIcon : uploadingEditIcon;
  flag.value = true;
  try {
    const oldUrl = target === 'edit' ? editAppForm.icon : appForm.icon;
    const res = await uploadAsset(file, 'logo', oldUrl || undefined);
    if (target === 'create') {
      appForm.icon = res.url;
    } else {
      editAppForm.icon = res.url;
    }
    toast.success('图标已上传');
  } catch (err: any) {
    toast.error(err?.message || '上传图标失败');
  } finally {
    flag.value = false;
  }
}

watch(
  selectedApp,
  (app) => {
    if (!app) return;
    editAppForm.name = app.name;
    editAppForm.icon = app.icon || '';
    editAppForm.legacy_account_id = app.legacy_account_id || '';
    editAppForm.legacy_product_id = app.legacy_product_id || '';
  },
  { immediate: true },
);

async function handleEditApp() {
  if (!selectedApp.value || !editAppForm.name.trim()) {
    toast.error('请填写应用名称');
    return;
  }
  editingApp.value = true;
  try {
    await updateProduct(selectedApp.value.id, {
      name: editAppForm.name.trim(),
      icon: editAppForm.icon.trim(),
      legacy_account_id: editAppForm.legacy_account_id.trim(),
      legacy_product_id: editAppForm.legacy_product_id.trim(),
    });
    toast.success('已保存');
    await fetchProducts();
  } catch (err: any) {
    toast.error(err?.message || '保存失败');
  } finally {
    editingApp.value = false;
  }
}

async function handleCreateApp() {
  if (!appForm.name.trim() || !appForm.slug.trim()) {
    toast.error('请填写应用名称和标识');
    return;
  }
  creatingApp.value = true;
  try {
    const created = await createProduct({
      name: appForm.name.trim(),
      slug: appForm.slug.trim(),
      icon: appForm.icon.trim() || undefined,
      signing_alg: 'ed25519',
      private_key: appForm.private_key.trim() || undefined,
      legacy_account_id: appForm.legacy_account_id.trim() || undefined,
      legacy_product_id: appForm.legacy_product_id.trim() || undefined,
    });
    toast.success('应用已创建');
    createAppOpen.value = false;
    Object.assign(appForm, {
      name: '',
      slug: '',
      icon: '',
      private_key: '',
      legacy_account_id: '',
      legacy_product_id: '',
    });
    await fetchProducts();
    openDetail(created.id);
  } catch (err: any) {
    toast.error(err?.message || '创建应用失败');
  } finally {
    creatingApp.value = false;
  }
}

async function handleImportKey() {
  if (!selectedApp.value || !keyForm.private_key.trim()) {
    toast.error('请输入私钥');
    return;
  }
  importingKey.value = true;
  try {
    await importProductKey(selectedApp.value.id, {
      signing_alg: 'ed25519',
      private_key: keyForm.private_key.trim(),
      legacy_account_id: keyForm.legacy_account_id.trim() || undefined,
    });
    toast.success('私钥已更新');
    importKeyOpen.value = false;
    keyForm.private_key = '';
    await fetchProducts();
  } catch (err: any) {
    toast.error(err?.message || '导入密钥失败');
  } finally {
    importingKey.value = false;
  }
}

async function handleSavePlan() {
  if (!selectedApp.value || !planForm.name.trim()) {
    toast.error('请填写方案名称');
    return;
  }
  const features = planForm.features_text
    .split(/[,，\s]+/)
    .map((s) => s.trim())
    .filter(Boolean);
  creatingPlan.value = true;
  try {
    const durationDays = Number(planForm.duration_days) || 0;
    const maxMachines = Number(planForm.max_machines) || 0;
    const maxUses = Number(planForm.max_uses) || 0;
    const derivedKind = maxUses > 0 ? 'usage' : durationDays > 0 ? 'subscription' : 'perpetual';
    const payload = {
      name: planForm.name.trim(),
      kind: derivedKind,
      duration_days: durationDays,
      max_machines: maxMachines,
      max_uses: maxUses,
      features,
      price_cents: Number(planForm.price_cents) || 0,
      status: 1,
    };
    if (editingPlanId.value) {
      await updatePlan(editingPlanId.value, payload);
      toast.success('已保存');
    } else {
      await createPlan({ product_id: selectedApp.value.id, ...payload });
      toast.success('方案已创建');
    }
    createPlanOpen.value = false;
    await Promise.all([fetchProducts(), fetchAppDetails(selectedApp.value.id)]);
  } catch (err: any) {
    toast.error(err?.message || (editingPlanId.value ? '保存失败' : '创建失败'));
  } finally {
    creatingPlan.value = false;
  }
}

async function handleDeletePlan(planId: string) {
  if (!selectedApp.value) return;
  try {
    await deletePlan(planId);
    toast.success('已删除');
    await Promise.all([fetchProducts(), fetchAppDetails(selectedApp.value.id)]);
  } catch (err: any) {
    toast.error(err?.message || '删除失败');
  }
}

async function copyText(text: string) {
  await navigator.clipboard.writeText(text);
  toast.success('已复制');
}

async function handleDeactivateMachine(m: Machine) {
  if (!selectedApp.value) return;
  try {
    await adminDeactivateMachine(m.id);
    toast.success('设备已解绑');
    await fetchAppDetails(selectedApp.value.id);
  } catch (err: any) {
    toast.error(err?.message || '解绑失败');
  }
}

function pad2(n: number) {
  return String(n).padStart(2, '0');
}

function formatDateTime(iso?: string) {
  if (!iso) return '-';
  const d = new Date(iso);
  if (Number.isNaN(d.getTime())) return iso.replace('T', ' ').slice(0, 19);
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())} ${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

function formatKey(key: string) {
  if (!key || key.length <= 32) return key;
  return `${key.slice(0, 18)}…${key.slice(-10)}`;
}
</script>

<template>
  <div class="flex h-full min-h-0 flex-col overflow-y-auto pr-0.5 pb-6 space-y-5">
    <!-- 列表视图 -->
    <template v-if="!selectedApp">
      <div>
        <h1 class="text-2xl font-semibold tracking-tight text-foreground">应用管理</h1>
        <p class="mt-1 text-sm text-muted-foreground">配置产品密钥、套餐与授权</p>
      </div>

      <div v-if="loading" class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <Skeleton v-for="i in 4" :key="i" class="h-28 rounded-2xl" />
      </div>
      <div v-else class="grid grid-cols-1 gap-3.5 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
        <button
          type="button"
          class="group flex min-h-[108px] flex-col items-center justify-center gap-1.5 rounded-2xl border border-[var(--hairline)] bg-surface p-4 text-muted-foreground shadow-[var(--card-shadow)] transition-all hover:border-foreground/15 hover:text-foreground hover:shadow-md cursor-pointer"
          @click="createAppOpen = true"
        >
          <div class="flex h-9 w-9 items-center justify-center rounded-xl bg-muted/70 text-muted-foreground transition-colors group-hover:bg-primary/10 group-hover:text-primary">
            <Plus class="h-4 w-4" />
          </div>
          <span class="text-xs font-medium">新建</span>
        </button>

        <Card
          v-for="p in products"
          :key="p.id"
          class="group rounded-2xl border-[var(--hairline)] bg-surface shadow-[var(--card-shadow)] transition-all hover:border-foreground/15 hover:shadow-md cursor-pointer"
          @click="openDetail(p.id)"
        >
          <CardContent class="flex h-full min-h-[108px] flex-col justify-between p-4">
            <div class="flex items-start justify-between gap-2.5">
              <div class="flex min-w-0 items-center gap-3">
                <img
                  v-if="p.icon"
                  :src="p.icon"
                  :alt="p.name"
                  class="h-9 w-9 shrink-0 rounded-xl object-contain"
                />
                <div
                  v-else
                  class="flex h-9 w-9 shrink-0 items-center justify-center rounded-xl bg-primary/10 text-primary"
                >
                  <Boxes class="h-4 w-4" />
                </div>
                <div class="min-w-0">
                  <div class="truncate text-sm font-semibold leading-snug text-foreground">{{ p.name }}</div>
                  <div class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground">{{ p.slug }}</div>
                </div>
              </div>
              <Badge variant="secondary" class="shrink-0 px-2 py-0.5 text-[11px] bg-emerald-500/10 text-emerald-700 dark:text-emerald-400">
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />启用
              </Badge>
            </div>

            <div class="mt-3.5 flex items-center justify-between border-t border-[var(--hairline)] pt-2.5">
              <div class="flex items-center gap-4 text-xs text-muted-foreground">
                <span>
                  <strong class="mr-1 font-semibold tabular-nums text-foreground">{{ p.license_count || 0 }}</strong>许可
                </span>
                <span>
                  <strong class="mr-1 font-semibold tabular-nums text-foreground">{{ p.plan_count || 0 }}</strong>套餐
                </span>
              </div>
              <ChevronRight class="h-3.5 w-3.5 text-muted-foreground/50 transition-transform group-hover:translate-x-0.5 group-hover:text-foreground" />
            </div>
          </CardContent>
        </Card>
      </div>
    </template>

    <!-- 详情视图 -->
    <template v-else>
      <nav class="flex shrink-0 items-center gap-1.5 text-xs text-muted-foreground" aria-label="面包屑">
        <button
          type="button"
          class="transition-colors hover:text-foreground cursor-pointer"
          @click="closeDetail"
        >
          应用管理
        </button>
        <ChevronRight class="size-3.5" />
        <span class="text-foreground">应用详情</span>
      </nav>

      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex items-center gap-3.5">
          <img
            v-if="selectedApp.icon"
            :src="selectedApp.icon"
            :alt="selectedApp.name"
            class="h-11 w-11 rounded-2xl object-contain"
          />
          <div
            v-else
            class="flex h-11 w-11 items-center justify-center rounded-2xl bg-primary/10 text-primary"
          >
            <Boxes class="h-5 w-5" />
          </div>
          <div>
            <div class="flex items-center gap-2">
              <h1 class="text-xl font-semibold tracking-tight text-foreground">{{ selectedApp.name }}</h1>
              <span class="inline-flex items-center gap-1.5 text-xs text-emerald-700 dark:text-emerald-400">
                <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />启用
              </span>
            </div>
            <div class="mt-0.5 font-mono text-xs text-muted-foreground">{{ selectedApp.slug }}</div>
          </div>
        </div>
      </div>

      <Tabs v-model="activeTab" class="w-full">
        <div class="border-b border-[var(--hairline)]">
          <TabsList class="h-auto gap-7 rounded-none bg-transparent p-0">
              <TabsTrigger
                value="settings"
                class="rounded-none border-0 border-b-2 border-b-transparent bg-transparent px-0 py-3.5 text-sm font-medium text-muted-foreground shadow-none focus-visible:ring-0 data-[state=active]:border-b-pill-active-icon data-[state=active]:bg-transparent data-[state=active]:text-pill-active-icon data-[state=active]:shadow-none"
              >
                基本设置
              </TabsTrigger>
              <TabsTrigger
                value="machines"
                class="rounded-none border-0 border-b-2 border-b-transparent bg-transparent px-0 py-3.5 text-sm font-medium text-muted-foreground shadow-none focus-visible:ring-0 data-[state=active]:border-b-pill-active-icon data-[state=active]:bg-transparent data-[state=active]:text-pill-active-icon data-[state=active]:shadow-none"
              >
                在线设备
              </TabsTrigger>
              <TabsTrigger
                value="plans"
                class="rounded-none border-0 border-b-2 border-b-transparent bg-transparent px-0 py-3.5 text-sm font-medium text-muted-foreground shadow-none focus-visible:ring-0 data-[state=active]:border-b-pill-active-icon data-[state=active]:bg-transparent data-[state=active]:text-pill-active-icon data-[state=active]:shadow-none"
              >
                授权方案
              </TabsTrigger>
              <TabsTrigger
                value="releases"
                class="rounded-none border-0 border-b-2 border-b-transparent bg-transparent px-0 py-3.5 text-sm font-medium text-muted-foreground shadow-none focus-visible:ring-0 data-[state=active]:border-b-pill-active-icon data-[state=active]:bg-transparent data-[state=active]:text-pill-active-icon data-[state=active]:shadow-none"
              >
                版本分发
              </TabsTrigger>
            </TabsList>
          </div>

        <!-- Tab: 在线设备 -->
        <TabsContent value="machines" class="mt-5">
          <div
            v-if="!appMachines.length"
            class="rounded-2xl border border-[var(--hairline)] bg-surface py-14 text-center text-sm text-muted-foreground shadow-[var(--card-shadow)]"
          >
            暂无在线设备
          </div>
          <div v-else class="flex flex-col gap-2.5">
            <Card
              v-for="m in appMachines"
              :key="m.id"
              class="rounded-2xl border-[var(--hairline)] bg-surface shadow-[var(--card-shadow)] transition-all duration-150 hover:border-foreground/15 hover:shadow-md"
            >
              <CardContent class="grid grid-cols-1 items-center gap-3 px-5 py-3.5 sm:grid-cols-[minmax(0,1.4fr)_minmax(0,1fr)_minmax(0,0.9fr)_auto_auto] sm:gap-5">
                <div class="flex min-w-0 items-center gap-3.5">
                  <div class="flex h-9 w-9 shrink-0 items-center justify-center rounded-[11px] bg-primary/10 text-primary">
                    <Monitor class="h-4 w-4" />
                  </div>
                  <div class="min-w-0">
                    <div class="truncate text-sm font-semibold text-foreground">{{ m.name || '未命名设备' }}</div>
                    <div class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground">{{ m.fingerprint }}</div>
                  </div>
                </div>

                <div class="min-w-0">
                  <div class="truncate text-sm text-foreground">{{ m.license_name || formatKey(m.license_key) }}</div>
                  <div class="mt-0.5 truncate text-xs text-muted-foreground">
                    {{ [m.platform, m.arch].filter(Boolean).join(' / ') || '-' }}
                    <span v-if="m.ip" class="ml-1.5 font-mono">{{ m.ip }}</span>
                  </div>
                </div>

                <div class="text-xs tabular-nums text-muted-foreground">
                  {{ formatDateTime(m.last_heartbeat_at) }}
                </div>

                <div>
                  <Badge
                    v-if="m.status === 1"
                    variant="secondary"
                    class="bg-emerald-500/10 text-emerald-700 dark:text-emerald-400"
                  >
                    <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />已激活
                  </Badge>
                  <Badge v-else variant="secondary" class="text-muted-foreground">
                    <span class="h-1.5 w-1.5 rounded-full bg-muted-foreground/50" />已解绑
                  </Badge>
                </div>

                <div class="flex items-center justify-end whitespace-nowrap">
                  <Button
                    v-if="m.status === 1"
                    variant="ghost"
                    size="sm"
                    class="h-7 px-2 text-xs text-muted-foreground"
                    @click="handleDeactivateMachine(m)"
                  >
                    解绑
                  </Button>
                </div>
              </CardContent>
            </Card>
          </div>
          <PaginationBar
            v-model:page="machPage"
            v-model:page-size="machPageSize"
            :total="machTotal"
            :page-size-options="[10, 20, 50]"
          />
        </TabsContent>

        <!-- Tab 2: 授权方案 -->
        <TabsContent value="plans" class="mt-4">
          <div class="grid grid-cols-1 gap-3 sm:grid-cols-2 lg:grid-cols-3 xl:grid-cols-4">
            <button
              type="button"
              class="group flex min-h-[122px] flex-col items-center justify-center gap-1.5 rounded-2xl border border-[var(--hairline)] bg-surface p-4 text-muted-foreground shadow-[var(--card-shadow)] transition-all hover:border-foreground/15 hover:text-foreground hover:shadow-md cursor-pointer"
              @click="openCreatePlan"
            >
              <div class="flex h-8 w-8 items-center justify-center rounded-xl bg-muted/70 text-muted-foreground transition-colors group-hover:bg-primary/10 group-hover:text-primary">
                <Plus class="h-4 w-4" />
              </div>
              <span class="text-xs font-medium">新建方案</span>
            </button>

            <Card
              v-for="pl in appPlans"
              :key="pl.id"
              class="group rounded-2xl border-[var(--hairline)] bg-surface shadow-[var(--card-shadow)] transition-all duration-150 hover:border-foreground/15 hover:shadow-md cursor-pointer"
              @click="openEditPlan(pl)"
            >
              <CardContent class="flex h-full min-h-[122px] flex-col justify-between gap-3 p-4">
                <div class="flex items-start justify-between gap-2">
                  <div class="min-w-0">
                    <div class="truncate text-sm font-semibold leading-snug text-foreground">{{ pl.name }}</div>
                    <div
                      v-if="pl.features?.length"
                      class="mt-0.5 truncate font-mono text-[11px] text-muted-foreground/80"
                    >
                      {{ pl.features.join(' · ') }}
                    </div>
                  </div>
                  <Button
                    size="icon"
                    variant="ghost"
                    class="h-6 w-6 shrink-0 rounded-lg text-muted-foreground/60 opacity-0 transition-opacity hover:bg-destructive/10 hover:text-destructive group-hover:opacity-100"
                    title="删除"
                    @click.stop="handleDeletePlan(pl.id)"
                  >
                    <Trash2 class="h-3.5 w-3.5" />
                  </Button>
                </div>

                <div class="grid grid-cols-3 gap-2 rounded-xl bg-canvas/70 px-3 py-2 text-left">
                  <div class="min-w-0">
                    <div class="text-[10px] text-muted-foreground">有效期</div>
                    <div class="mt-0.5 truncate text-xs font-semibold tabular-nums text-foreground">
                      {{ (pl.duration_days || 0) > 0 ? `${pl.duration_days} 天` : '永久' }}
                    </div>
                  </div>
                  <div class="min-w-0">
                    <div class="text-[10px] text-muted-foreground">设备</div>
                    <div class="mt-0.5 truncate text-xs font-semibold tabular-nums text-foreground">
                      {{ !pl.max_machines ? '不限' : `${pl.max_machines} 台` }}
                    </div>
                  </div>
                  <div class="min-w-0">
                    <div class="text-[10px] text-muted-foreground">件数</div>
                    <div class="mt-0.5 truncate text-xs font-semibold tabular-nums text-foreground">
                      {{ !pl.max_uses ? '不限' : pl.max_uses.toLocaleString() }}
                    </div>
                  </div>
                </div>
              </CardContent>
            </Card>
          </div>
        </TabsContent>

        <!-- Tab 4: 版本分发 -->
        <TabsContent value="releases" class="mt-5">
          <Card class="rounded-2xl border-0 bg-surface p-10 text-center text-sm text-muted-foreground shadow-[var(--card-shadow)]">
            暂无发布版本
          </Card>
        </TabsContent>

        <!-- Tab 5: 基本设置 -->
        <TabsContent value="settings" class="mt-5 space-y-4">
          <Card class="rounded-2xl border-0 bg-surface p-6 shadow-[var(--card-shadow)]">
            <form class="max-w-xl space-y-4" @submit.prevent="handleEditApp">
              <div class="space-y-1.5">
                <Label class="text-xs text-muted-foreground">应用图标</Label>
                <div class="flex items-center gap-3.5">
                  <button
                    type="button"
                    class="group relative flex h-14 w-14 shrink-0 items-center justify-center overflow-hidden rounded-2xl border border-[var(--hairline)] bg-muted/40 transition-colors hover:border-foreground/20 cursor-pointer"
                    :disabled="uploadingEditIcon"
                    @click="editIconInput?.click()"
                  >
                    <img
                      v-if="editAppForm.icon"
                      :src="editAppForm.icon"
                      alt="应用图标"
                      class="h-full w-full object-contain p-1"
                    />
                    <Boxes v-else class="h-5 w-5 text-muted-foreground" />
                  </button>
                  <input
                    ref="editIconInput"
                    type="file"
                    accept="image/png,image/jpeg,image/webp,image/svg+xml"
                    class="hidden"
                    @change="handleUploadIcon($event, 'edit')"
                  />
                  <div class="flex flex-col gap-1.5">
                    <div class="flex items-center gap-2">
                      <Button
                        type="button"
                        variant="outline"
                        size="sm"
                        class="h-8 rounded-xl text-xs"
                        :disabled="uploadingEditIcon"
                        @click="editIconInput?.click()"
                      >
                        <Upload class="mr-1.5 h-3.5 w-3.5" />
                        {{ uploadingEditIcon ? '上传中...' : editAppForm.icon ? '更换图标' : '上传图标' }}
                      </Button>
                      <Button
                        v-if="editAppForm.icon"
                        type="button"
                        variant="ghost"
                        size="sm"
                        class="h-8 rounded-xl text-xs text-muted-foreground"
                        @click="editAppForm.icon = ''"
                      >
                        移除
                      </Button>
                    </div>
                    <span class="text-xs text-muted-foreground">支持 PNG、SVG、WebP，建议正方形图标</span>
                  </div>
                </div>
              </div>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">应用名称</Label>
                  <Input v-model="editAppForm.name" required />
                </div>
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">应用标识</Label>
                  <Input :model-value="selectedApp.slug" class="font-mono" disabled />
                </div>
              </div>

              <div class="grid grid-cols-1 gap-4 sm:grid-cols-2">
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">外部账户标识（可选）</Label>
                  <Input v-model="editAppForm.legacy_account_id" class="font-mono" />
                </div>
                <div class="space-y-1.5">
                  <Label class="text-xs text-muted-foreground">外部应用标识（可选）</Label>
                  <Input v-model="editAppForm.legacy_product_id" class="font-mono" />
                </div>
              </div>

              <div class="pt-1">
                <Button type="submit" class="rounded-xl px-5" :disabled="editingApp">
                  {{ editingApp ? '保存中...' : '保存' }}
                </Button>
              </div>
            </form>
          </Card>

          <Card class="rounded-2xl border-0 bg-surface p-6 shadow-[var(--card-shadow)] space-y-4">
            <div class="flex items-center justify-between gap-2">
              <div class="text-sm font-semibold text-foreground">签名密钥</div>
              <Button size="sm" variant="outline" class="h-8 rounded-xl text-xs" @click="importKeyOpen = true">
                更换私钥
              </Button>
            </div>
            <div class="rounded-xl border border-[var(--hairline)] bg-canvas/40 p-4 space-y-2">
              <div class="flex items-center justify-between">
                <Label class="text-xs text-muted-foreground">签名公钥（{{ selectedApp.signing_alg.toUpperCase() }}）</Label>
                <Button variant="link" size="sm" class="h-auto p-0 text-xs" @click="copyText(selectedApp.public_key)">
                  复制
                </Button>
              </div>
              <div class="break-all font-mono text-xs">{{ selectedApp.public_key }}</div>
            </div>
            <p class="text-xs text-muted-foreground">私钥已加密托管，仅用于离线证书签名</p>
          </Card>
        </TabsContent>
      </Tabs>
    </template>

    <!-- 新建应用弹窗 -->
    <Dialog v-model:open="createAppOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>新建应用</DialogTitle>
        </DialogHeader>
        <form class="space-y-3.5 py-1" @submit.prevent="handleCreateApp">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">应用名称</Label>
            <Input v-model="appForm.name" placeholder="如：Cool Studio" required />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">应用标识</Label>
            <Input v-model="appForm.slug" class="font-mono" placeholder="如：cool-studio" required />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">应用图标（可选）</Label>
            <div class="flex items-center gap-3">
              <button
                type="button"
                class="flex h-12 w-12 shrink-0 items-center justify-center overflow-hidden rounded-xl border border-[var(--hairline)] bg-muted/40 transition-colors hover:border-foreground/20 cursor-pointer"
                :disabled="uploadingAppIcon"
                @click="createIconInput?.click()"
              >
                <img
                  v-if="appForm.icon"
                  :src="appForm.icon"
                  alt="应用图标"
                  class="h-full w-full object-contain p-1"
                />
                <Boxes v-else class="h-4 w-4 text-muted-foreground" />
              </button>
              <input
                ref="createIconInput"
                type="file"
                accept="image/png,image/jpeg,image/webp,image/svg+xml"
                class="hidden"
                @change="handleUploadIcon($event, 'create')"
              />
              <div class="flex items-center gap-2">
                <Button
                  type="button"
                  variant="outline"
                  size="sm"
                  class="h-8 rounded-xl text-xs"
                  :disabled="uploadingAppIcon"
                  @click="createIconInput?.click()"
                >
                  <Upload class="mr-1.5 h-3.5 w-3.5" />
                  {{ uploadingAppIcon ? '上传中...' : appForm.icon ? '更换图标' : '上传图标' }}
                </Button>
                <Button
                  v-if="appForm.icon"
                  type="button"
                  variant="ghost"
                  size="sm"
                  class="h-8 rounded-xl text-xs text-muted-foreground"
                  @click="appForm.icon = ''"
                >
                  移除
                </Button>
              </div>
            </div>
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">签名私钥（可选，留空自动生成）</Label>
            <Input v-model="appForm.private_key" class="font-mono" placeholder="粘贴已有私钥以保持兼容" />
          </div>
          <div class="grid grid-cols-2 gap-3">
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">外部账户标识（可选）</Label>
              <Input v-model="appForm.legacy_account_id" class="font-mono" />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">外部应用标识（可选）</Label>
              <Input v-model="appForm.legacy_product_id" class="font-mono" />
            </div>
          </div>
          <DialogFooter class="pt-2">
            <Button type="button" variant="outline" @click="createAppOpen = false">取消</Button>
            <Button type="submit" :disabled="creatingApp">{{ creatingApp ? '提交中...' : '确定' }}</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 导入私钥弹窗 -->
    <Dialog v-model:open="importKeyOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>更换签名私钥</DialogTitle>
        </DialogHeader>
        <form class="space-y-3.5 py-1" @submit.prevent="handleImportKey">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">签名私钥</Label>
            <Input v-model="keyForm.private_key" class="font-mono" placeholder="粘贴新的签名私钥" required />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">外部账户标识（可选）</Label>
            <Input v-model="keyForm.legacy_account_id" class="font-mono" />
          </div>
          <DialogFooter class="pt-2">
            <Button type="button" variant="outline" @click="importKeyOpen = false">取消</Button>
            <Button type="submit" :disabled="importingKey">确定</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>

    <!-- 授权方案弹窗 -->
    <Dialog v-model:open="createPlanOpen">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>{{ editingPlanId ? '编辑方案' : '新建方案' }}</DialogTitle>
        </DialogHeader>
        <form class="space-y-3.5 py-1" @submit.prevent="handleSavePlan">
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">方案名称</Label>
            <Input v-model="planForm.name" placeholder="如：年度版、3000件按件版" required />
          </div>
          <div class="grid grid-cols-3 gap-3">
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">有效天数（0为永久）</Label>
              <Input v-model.number="planForm.duration_days" type="number" min="0" />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">设备上限（0不限）</Label>
              <Input v-model.number="planForm.max_machines" type="number" min="0" />
            </div>
            <div class="space-y-1.5">
              <Label class="text-xs text-muted-foreground">按件配额（0不限）</Label>
              <Input v-model.number="planForm.max_uses" type="number" min="0" />
            </div>
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-muted-foreground">默认功能权益（可选，逗号分隔）</Label>
            <Input v-model="planForm.features_text" class="font-mono text-xs" placeholder="如：export, ai" />
          </div>
          <DialogFooter class="pt-2">
            <Button type="button" variant="outline" @click="createPlanOpen = false">取消</Button>
            <Button type="submit" :disabled="creatingPlan">确定</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </div>
</template>
