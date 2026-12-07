<script lang="ts" setup>
import {
  CheckCircle2,
  ChevronLeft,
  ChevronRight,
  ChevronsLeft,
  ChevronsRight,
  Copy,
  EllipsisVertical,
  ExternalLink,
  Fingerprint,
  FlaskConical,
  Plus,
  Search,
} from 'lucide-vue-next';

import { computed, onMounted, ref, watch } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { toast } from 'vue-sonner';
import { useClipboard, useOffsetPagination } from '@vueuse/core';
import {
  deleteOAuthProvider,
  listOAuthProviderConfigs,
  testOAuthProvider,
  updateOAuthProvider,
  type OAuthProviderConfig,
  type TestOAuthProviderResponse,
} from '@cool/api/polaris/v1/oauth-provider';
import { Badge } from '@cool/ui/components/ui/badge';
import { Button } from '@cool/ui/components/ui/button';
import { Card, CardContent, CardFooter, CardHeader } from '@cool/ui/components/ui/card';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@cool/ui/components/ui/empty';
import { Input } from '@cool/ui/components/ui/input';
import {
  Item,
  ItemActions,
  ItemContent,
  ItemDescription,
  ItemGroup,
  ItemMedia,
  ItemSeparator,
  ItemTitle,
} from '@cool/ui/components/ui/item';
import { Label } from '@cool/ui/components/ui/label';
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@cool/ui/components/ui/select';
import { Spinner } from '@cool/ui/components/ui/spinner';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import { useConfirm } from '@cool/shared/composables/useConfirm';
import {
  categoryLabels,
  getCategoryProviderTypes,
  getFeaturedCategoryProviderTypes,
  getProviderLoginModeMeta,
  parseProviderExtraConfig,
  providerTypeByValue,
  providerTypes,
  resolveProviderCategory,
  type ProviderCategory,
  type ProviderTypeMeta,
} from './catalog';

function formatProviderSubtitle(record: OAuthProviderConfig, type?: ProviderTypeMeta): string {
  const mode = getProviderLoginModeMeta(
    record.provider_type,
    parseProviderExtraConfig(record.extra_config || '').login_mode
  );
  if (mode) {
    return `${mode.name}（${mode.scene}） · ${record.name}`;
  }
  return `${type?.description ?? record.provider_type} · ${record.name}`;
}
import EditOAuthProvider from './edit.vue';
import ProviderCatalogGrid from './ProviderCatalogGrid.vue';

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const { copy } = useClipboard();

const loading = ref(true);
const loadFailed = ref(false);
const list = ref<OAuthProviderConfig[]>([]);
const activeCategory = ref<ProviderCategory>(resolveProviderCategory(route.query.category));
const keyword = ref('');
const query = computed(() => keyword.value.trim().toLowerCase());
const editRef = ref<InstanceType<typeof EditOAuthProvider> | null>(null);

const testDialogOpen = ref(false);
const testTarget = ref<OAuthProviderConfig | null>(null);
const testResult = ref<TestOAuthProviderResponse | null>(null);
const testingId = ref<string | number | null>(null);

const callbackUrl = computed(() => `${window.location.origin}/auth/callback`);

const categoryTypes = computed(() => getCategoryProviderTypes(activeCategory.value));
const featuredCategoryTypes = computed(() => getFeaturedCategoryProviderTypes(activeCategory.value));

const hasConfiguredInCategory = computed(() =>
  list.value.some(
    (record) => (providerTypeByValue.get(record.provider_type)?.category ?? 'social') === activeCategory.value
  )
);

const filteredList = computed(() =>
  list.value
    .map((record) => ({ record, type: providerTypeByValue.get(record.provider_type) }))
    .filter(({ record, type }) => {
      // 未归类的历史配置保留在社交认证源中，避免切换布局后无法管理。
      if ((type?.category ?? 'social') !== activeCategory.value) return false;
      return (
        !query.value ||
        [record.display_name, record.name, record.provider_type, record.client_id, type?.name].some(
          (value) => value?.toLowerCase().includes(query.value)
        )
      );
    })
);
const showEmptyCatalog = computed(
  () => !loading.value && !loadFailed.value && !hasConfiguredInCategory.value
);
const emptyCatalogMaxWidthClass = computed(() => {
  const count = featuredCategoryTypes.value.length + 1;
  if (count <= 2) return 'max-w-2xl';
  if (count === 3) return 'max-w-4xl';
  return 'max-w-5xl';
});
const {
  currentPage: page,
  currentPageSize: pageSize,
  pageCount,
  isFirstPage,
  isLastPage,
  prev,
  next,
} = useOffsetPagination({ total: () => filteredList.value.length, pageSize: 10 });
const pageItems = computed(() => {
  const start = (page.value - 1) * pageSize.value;
  return filteredList.value.slice(start, start + pageSize.value);
});

watch(
  () => route.query.category,
  (nextQuery) => {
    const resolved = resolveProviderCategory(nextQuery);
    if (resolved !== activeCategory.value) {
      activeCategory.value = resolved;
    }
  }
);

watch(activeCategory, (nextCategory) => {
  if (!hasConfiguredInCategory.value) {
    keyword.value = '';
  }
  if (route.query.category !== nextCategory) {
    void router.replace({ query: { ...route.query, category: nextCategory } });
  }
});

watch([activeCategory, query, pageSize], () => {
  page.value = 1;
});

async function handleCopyText(value: string, label: string) {
  if (!value) return;
  await copy(value);
  toast.success(`${label}已复制到剪贴板`);
}

async function loadList() {
  loading.value = true;
  loadFailed.value = false;
  try {
    const res = await listOAuthProviderConfigs();
    list.value = res.items || [];
  } catch (error: any) {
    loadFailed.value = true;
    toast.error(error?.message || '加载第三方身份源失败');
  } finally {
    loading.value = false;
  }
}

function handleAdd() {
  void router.push({
    path: '/core/oauth-provider/create',
    query: { category: activeCategory.value },
  });
}

function handleQuickCreate(item: ProviderTypeMeta) {
  void router.push({
    path: `/core/oauth-provider/create/${item.value}`,
    query: { category: activeCategory.value, from: 'list' },
  });
}

function handleEdit(record: OAuthProviderConfig) {
  editRef.value?.openModal(record);
}

async function handleTestProvider(record: OAuthProviderConfig) {
  testingId.value = record.id;
  try {
    const res = await testOAuthProvider(record.id, { redirect_uri: callbackUrl.value });
    testTarget.value = record;
    testResult.value = res;
    testDialogOpen.value = true;
  } catch (error: any) {
    toast.error(error?.message || '配置连通性测试失败');
  } finally {
    testingId.value = null;
  }
}

function handleOpenTestAuthUrl() {
  if (testResult.value?.auth_url) {
    window.open(testResult.value.auth_url, '_blank', 'noopener,noreferrer');
  }
}

async function handleToggleStatus(record: OAuthProviderConfig) {
  const nextStatus = record.status === 1 ? 2 : 1;
  const actionLabel = nextStatus === 1 ? '启用' : '禁用';
  try {
    await updateOAuthProvider(record.id, {
      name: record.name,
      display_name: record.display_name,
      provider_type: record.provider_type,
      client_id: record.client_id,
      client_secret: '',
      extra_config: record.extra_config || '',
      status: nextStatus,
    });
    toast.success(`已${actionLabel} "${record.display_name}"`);
    await loadList();
  } catch (error: any) {
    toast.error(error?.message || `${actionLabel}失败`);
  }
}

async function handleDelete(record: OAuthProviderConfig) {
  const result = await confirm.show({
    title: '确认删除',
    content: `确定要删除身份源 "${record.display_name}" 吗？删除后登录页将不再展示该第三方登录入口。`,
    confirmText: '删除',
    cancelText: '取消',
  });
  if (!result) return;

  try {
    await deleteOAuthProvider(record.id);
    toast.success('删除成功');
    await loadList();
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

onMounted(() => {
  loadList();
});
</script>

<template>
  <div class="flex h-full min-h-0 flex-col">
    <header class="mb-4 shrink-0">
      <h1 class="text-2xl font-semibold tracking-tight text-foreground">身份集成</h1>
      <p class="mt-1 text-[13px] text-muted-foreground">
        配置第三方身份提供商，用户可通过已启用的认证源登录平台。
      </p>
    </header>

    <Tabs v-model="activeCategory" class="min-h-0 flex-1 gap-4">
      <div
        class="flex shrink-0 flex-col gap-3 sm:flex-row sm:items-end sm:justify-between sm:gap-4 sm:border-b sm:border-[var(--hairline)]"
      >
        <div class="shrink-0 border-b border-[var(--hairline)] sm:border-0">
          <TabsList
            aria-label="认证源分类"
            class="-mb-px h-10 gap-6 rounded-none bg-transparent p-0"
          >
            <TabsTrigger
              v-for="(label, category) in categoryLabels"
              :key="category"
              :value="category"
              class="h-full rounded-none border-0 border-b-2 border-transparent px-0 text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
            >
              {{ label }}
            </TabsTrigger>
          </TabsList>
        </div>
        <div
          v-if="hasConfiguredInCategory"
          class="flex min-w-0 items-center gap-2 sm:flex-1 sm:justify-end sm:pb-1.5"
        >
          <div class="relative min-w-0 flex-1 sm:max-w-64">
            <Search
              aria-hidden="true"
              class="pointer-events-none absolute left-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground"
            />
            <Input
              id="oauth-provider-search"
              v-model="keyword"
              type="search"
              aria-label="搜索认证源"
              placeholder="搜索认证源"
              class="pl-8"
            />
          </div>
          <Button type="button" @click="handleAdd">
            <Plus data-icon="inline-start" />
            新增
          </Button>
        </div>
      </div>

      <TabsContent
        v-for="(label, category) in categoryLabels"
        :key="category"
        :value="category"
        class="min-h-0"
      >
        <div v-if="activeCategory === category" class="h-full">
          <div
            v-if="showEmptyCatalog"
            class="flex h-full min-h-0 flex-col overflow-y-auto px-2 py-8"
          >
            <div
              class="mx-auto my-auto flex w-full flex-col items-center pb-12"
              :class="emptyCatalogMaxWidthClass"
            >
              <div class="text-center">
                <h2 class="text-base font-semibold tracking-tight text-foreground">
                  尚未配置{{ label }}
                </h2>
                <p class="mt-1.5 text-[13px] text-muted-foreground">
                  选择下方身份源即可快速接入，启用后用户可通过对应平台登录。
                </p>
              </div>
              <ProviderCatalogGrid
                :items="featuredCategoryTypes"
                layout="adaptive"
                show-more-card
                class="mt-7 w-full"
                @select="handleQuickCreate"
                @more="handleAdd"
              />
            </div>
          </div>

          <Card
            v-else
            class="h-full gap-2 overflow-hidden rounded-2xl border-0 bg-surface py-4 shadow-[var(--card-shadow)]"
          >
            <CardHeader class="shrink-0 px-4 sm:px-5">
              <h2 class="text-base font-semibold">提供商列表</h2>
            </CardHeader>

            <CardContent
              :key="`${page}-${pageSize}-${query}`"
              :aria-busy="loading"
              class="flex min-h-0 flex-1 flex-col overflow-y-auto px-4 sm:px-5"
            >
              <div
                v-if="loading"
                role="status"
                class="flex min-h-40 flex-1 items-center justify-center gap-2 text-sm text-muted-foreground"
              >
                <Spinner aria-hidden="true" />
                加载中…
              </div>
              <Empty v-else-if="loadFailed || !filteredList.length" class="min-h-40 border-0">
                <EmptyHeader>
                  <EmptyMedia variant="icon">
                    <Search v-if="query && !loadFailed" />
                    <Fingerprint v-else />
                  </EmptyMedia>
                  <EmptyTitle>
                    {{
                      loadFailed
                        ? '加载认证源失败'
                        : query
                          ? '未找到匹配的认证源'
                          : `暂无${label}`
                    }}
                  </EmptyTitle>
                  <EmptyDescription v-if="query && !loadFailed">
                    更换关键词，或清空搜索框查看当前分类的全部结果。
                  </EmptyDescription>
                </EmptyHeader>
                <EmptyContent v-if="loadFailed">
                  <Button type="button" variant="outline" size="sm" @click="loadList"
                    >重新加载</Button
                  >
                </EmptyContent>
              </Empty>

              <ItemGroup v-else :aria-label="label">
                <template v-for="{ record, type } in pageItems" :key="record.id">
                  <Item
                    role="listitem"
                    class="grid min-h-[72px] grid-cols-[auto_minmax(0,1fr)_auto] gap-x-3 gap-y-1 rounded-none px-0 py-3 sm:grid-cols-[auto_minmax(0,1fr)_auto_auto] sm:gap-x-5"
                  >
                    <ItemMedia class="size-11 self-center! translate-y-0! rounded-xl bg-muted">
                      <img v-if="type" :src="type.icon" alt="" class="size-7 object-contain" />
                      <Fingerprint v-else aria-hidden="true" class="size-5 text-muted-foreground" />
                    </ItemMedia>
                    <ItemContent class="min-w-0">
                      <ItemTitle class="block min-w-0 wrap-anywhere font-semibold">
                        {{ record.display_name }}
                      </ItemTitle>
                      <ItemDescription class="text-pretty wrap-anywhere">
                        {{ formatProviderSubtitle(record, type) }}
                      </ItemDescription>
                    </ItemContent>

                    <Badge
                      variant="secondary"
                      :class="{
                        'bg-emerald-500/10 text-emerald-700 dark:text-emerald-400':
                          record.status === 1,
                      }"
                    >
                      {{ record.status === 1 ? '已启用' : '已禁用' }}
                    </Badge>

                    <ItemActions class="col-span-full justify-end gap-0.5 sm:col-span-1">
                      <Button
                        type="button"
                        variant="link"
                        size="sm"
                        class="px-2"
                        @click="handleToggleStatus(record)"
                      >
                        {{ record.status === 1 ? '禁用' : '启用' }}
                      </Button>
                      <Button
                        type="button"
                        variant="link"
                        size="sm"
                        class="px-2"
                        @click="handleEdit(record)"
                      >
                        编辑
                      </Button>
                      <Button
                        type="button"
                        variant="link"
                        size="sm"
                        class="px-2 text-destructive"
                        @click="handleDelete(record)"
                      >
                        删除
                      </Button>
                      <DropdownMenu>
                        <DropdownMenuTrigger as-child>
                          <Button
                            type="button"
                            variant="ghost"
                            size="icon-sm"
                            :aria-label="`${record.display_name}的更多操作`"
                            class="text-muted-foreground"
                          >
                            <EllipsisVertical />
                          </Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuGroup>
                            <DropdownMenuItem
                              :disabled="testingId === record.id"
                              @select="handleTestProvider(record)"
                            >
                              <FlaskConical />
                              测试连接
                            </DropdownMenuItem>
                            <DropdownMenuItem
                              @select="handleCopyText(record.client_id, 'Client ID')"
                            >
                              <Copy />
                              复制 Client ID
                            </DropdownMenuItem>
                          </DropdownMenuGroup>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </ItemActions>
                  </Item>
                  <ItemSeparator class="bg-[var(--hairline)]" />
                </template>
              </ItemGroup>
            </CardContent>

            <CardFooter role="navigation" aria-label="认证源分页" class="shrink-0 px-4 sm:px-5">
              <fieldset
                :disabled="loading || loadFailed"
                class="grid w-full min-w-0 grid-cols-[1fr_auto] items-center gap-x-4 gap-y-2 border-t border-[var(--hairline)] pt-3.5 sm:flex sm:gap-x-6 lg:gap-x-8"
              >
                <span class="text-sm text-muted-foreground sm:mr-auto"
                  >共 {{ filteredList.length }} 条</span
                >
                <div class="flex items-center justify-end gap-2">
                  <Label for="provider-page-size">每页行数</Label>
                  <Select v-model="pageSize">
                    <SelectTrigger id="provider-page-size" size="sm" class="w-[70px]">
                      <SelectValue />
                    </SelectTrigger>
                    <SelectContent side="top">
                      <SelectGroup>
                        <SelectItem v-for="size in [10, 20, 30, 40, 50]" :key="size" :value="size">
                          {{ size }}
                        </SelectItem>
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                </div>
                <span class="whitespace-nowrap text-sm font-medium tabular-nums"
                  >第 {{ page }} / {{ pageCount }} 页</span
                >
                <div class="flex items-center justify-end gap-2">
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-sm"
                    aria-label="首页"
                    class="hidden lg:inline-flex"
                    :disabled="isFirstPage"
                    @click="page = 1"
                  >
                    <ChevronsLeft />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-sm"
                    aria-label="上一页"
                    :disabled="isFirstPage"
                    @click="prev"
                  >
                    <ChevronLeft />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-sm"
                    aria-label="下一页"
                    :disabled="isLastPage"
                    @click="next"
                  >
                    <ChevronRight />
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    size="icon-sm"
                    aria-label="末页"
                    class="hidden lg:inline-flex"
                    :disabled="isLastPage"
                    @click="page = pageCount"
                  >
                    <ChevronsRight />
                  </Button>
                </div>
              </fieldset>
            </CardFooter>
          </Card>
        </div>
      </TabsContent>
    </Tabs>

    <EditOAuthProvider
      ref="editRef"
      :category-label="categoryLabels[activeCategory]"
      :provider-types="providerTypes"
      :category-types="categoryTypes"
      @reload-table="loadList"
    />

    <!-- 身份源测试结果弹窗 -->
    <Dialog v-model:open="testDialogOpen">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle class="flex items-center gap-2">
            <CheckCircle2 class="h-5 w-5 text-emerald-600" />
            连接测试通过 — {{ testTarget?.display_name }}
          </DialogTitle>
          <DialogDescription>
            {{ testResult?.message || '配置校验通过，已成功生成第三方授权链接。' }}
          </DialogDescription>
        </DialogHeader>

        <div v-if="testResult?.auth_url" class="space-y-2 py-2">
          <Label>生成的授权链接</Label>
          <div class="flex gap-2">
            <Input :model-value="testResult.auth_url" readonly class="font-mono text-xs" />
            <Button
              type="button"
              variant="outline"
              size="sm"
              @click="handleCopyText(testResult.auth_url, '授权链接')"
            >
              复制
            </Button>
          </div>
        </div>

        <DialogFooter>
          <Button
            v-if="testResult?.auth_url"
            type="button"
            variant="outline"
            @click="handleOpenTestAuthUrl"
          >
            <ExternalLink class="mr-1.5 h-4 w-4" />
            在新窗口验证跳转
          </Button>
          <Button type="button" @click="testDialogOpen = false">完成</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>
