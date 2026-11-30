<template>
  <div class="h-full flex flex-col bg-white">
    <!-- 顶部固定区域：标题和搜索 -->
    <div class="flex-none px-6 py-4 flex flex-wrap items-center justify-between gap-4 border-b">
      <div>
        <div class="text-[22px] font-bold">集成管理</div>
      </div>
      <div class="flex items-center gap-3">
        <div class="relative w-72">
          <Search class="absolute left-3 top-1/2 -translate-y-1/2 h-4 w-4 text-gray-400" />
          <Input v-model="keyword" placeholder="搜索" class="pl-9 bg-gray-50 border-gray-200" @keyup.enter="loadData" />
        </div>
      </div>
    </div>

    <!-- 顶部固定区域：Tabs和Banner -->
    <div class="flex-none px-6 pt-4 z-10 bg-white">
      <Tabs v-model="activeTab" class="mb-4">
        <TabsList>
          <TabsTrigger value="all">全部</TabsTrigger>
          <TabsTrigger value="internal">内置集成</TabsTrigger>
          <TabsTrigger value="external">外部集成</TabsTrigger>
          <TabsTrigger value="git">Git 服务</TabsTrigger>
        </TabsList>
      </Tabs>
    </div>

    <!-- 可滚动的内容区域 -->
    <div class="flex-1 overflow-auto px-6 pb-6 mt-2">
      <!-- 加载状态 -->
      <div v-if="loading" class="py-20 text-center">
        <div class="text-sm text-muted-foreground">加载中...</div>
      </div>

      <!-- 折叠面板分组 -->
        <section
          v-for="group in visibleGroups"
          :key="group.name"
          class="group border-b last:border-b-0"
        >
          <!-- 分组头部行 -->
          <div
            class="flex items-center justify-between py-3.5 cursor-pointer hover:bg-muted/30 px-2 transition-colors"
            @click="toggleGroup(group.name)"
          >
            <!-- 左侧：箭头 + 名称 + 描述 + 标签 -->
            <div class="flex items-center gap-2 min-w-0 flex-1">
              <ChevronRight
                class="h-4 w-4 text-muted-foreground transition-transform duration-200 shrink-0"
                :class="{ 'rotate-90': expandedGroups.has(group.name) }"
              />
              <span class="font-bold text-[14px] whitespace-nowrap">{{ group.name }}</span>
              <Badge v-if="group.badges && group.badges.length > 0" v-for="badge in group.badges" :key="badge.text" variant="outline" :class="badge.class">
                {{ badge.text }}
              </Badge>
              <span class="text-xs text-muted-foreground truncate">{{ group.description }}</span>
            </div>

            <!-- 右侧：新增按钮 -->
            <Button
              variant="ghost"
              size="sm"
              class="h-7 text-xs"
              @click.stop="handleAddOrConfig(group.integration_type)"
            >
              <Plus class="h-3 w-3 mr-1" />
              新增
            </Button>
          </div>

          <!-- 展开内容：实例卡片网格 -->
          <div
            class="overflow-hidden transition-all duration-300"
            :class="expandedGroups.has(group.name) ? 'max-h-[2000px] pb-5' : 'max-h-0'"
          >
            <!-- 模型服务类型：Provider 卡片展示 -->
            <template v-if="group.isModelIntegration">
              <div v-if="group.providers?.length" class="px-6 space-y-3">
                <div
                  v-for="provider in group.providers"
                  :key="provider.name"
                  class="border rounded-lg bg-white"
                >
                  <!-- Provider 头部 -->
                  <div class="flex items-center justify-between gap-3 px-4 py-3 border-b bg-gray-50/50">
                    <div class="flex items-center gap-3 min-w-0">
                      <div
                        class="flex h-9 w-9 shrink-0 items-center justify-center rounded-lg"
                        :class="getModelIconBg()"
                      >
                        <img
                          v-if="isSvgIcon(getIcon('model', provider.name))"
                          :src="getIcon('model', provider.name) as string"
                          class="h-5 w-5 object-contain"
                          :class="getModelIconFilter(provider.name)"
                          :alt="provider.displayName"
                        />
                        <component
                          :is="getIcon('model', provider.name)"
                          v-else
                          class="h-5 w-5"
                          :class="getIconColor('model')"
                        />
                      </div>
                      <div class="min-w-0">
                        <div class="flex items-center gap-2">
                          <span class="font-medium text-sm truncate">{{ provider.displayName }}</span>
                          <Badge :variant="provider.status === 1 ? 'default' : 'secondary'" class="text-xs">
                            {{ provider.models.length }} 个模型
                          </Badge>
                        </div>
                        <div class="mt-1 text-xs text-muted-foreground">
                          Provider: {{ provider.name }}
                        </div>
                      </div>
                    </div>
                    <div class="flex items-center gap-1">
                      <Button variant="ghost" size="sm" class="h-7 text-xs" @click="handleAddModelItem(provider.integration)">
                        <Plus class="h-3 w-3 mr-1" />
                        添加模型
                      </Button>
                      <Button variant="ghost" size="icon" class="h-7 w-7" @click="handleEdit(provider.integration)">
                        <Pencil class="h-3.5 w-3.5" />
                      </Button>
                      <Button variant="ghost" size="icon" class="h-7 w-7" @click="handleToggleStatus(provider.integration)">
                        <Ban v-if="provider.integration.status === 1" class="h-3.5 w-3.5" />
                        <Check v-else class="h-3.5 w-3.5" />
                      </Button>
                      <Button variant="ghost" size="icon" class="h-7 w-7 text-destructive hover:text-destructive" @click="handleDelete(provider.integration)">
                        <Trash2 class="h-3.5 w-3.5" />
                      </Button>
                    </div>
                  </div>
                  <!-- 模型列表 -->
                  <div class="p-4">
                    <div v-if="provider.models.length === 0" class="text-center py-4 text-sm text-muted-foreground">
                      暂无模型，点击「添加模型」开始配置
                    </div>
                    <div v-else class="space-y-2">
                      <div class="grid grid-cols-[minmax(180px,1fr)_96px_120px_150px_80px_96px] items-center gap-3 px-3 text-xs text-muted-foreground">
                        <span>模型</span>
                        <span>类型</span>
                        <span>上下文</span>
                        <span>能力</span>
                        <span>状态</span>
                        <span class="text-right">操作</span>
                      </div>
                      <div
                        v-for="model in provider.models"
                        :key="model.id"
                        class="grid grid-cols-[minmax(180px,1fr)_96px_120px_150px_80px_96px] items-center gap-3 rounded-lg border border-gray-100 bg-white px-3 py-2.5 hover:border-primary/30 hover:bg-gray-50/60 transition-colors"
                      >
                        <div class="flex min-w-0 items-center gap-2">
                          <div
                            class="flex h-7 w-7 shrink-0 items-center justify-center rounded-md"
                            :class="getModelIconBg()"
                          >
                            <img
                              v-if="isSvgIcon(getModelRowIcon(model, provider.name))"
                              :src="getModelRowIcon(model, provider.name) as string"
                              class="h-4 w-4 object-contain"
                              :class="getModelIconFilter(model.name, provider.name)"
                              :alt="model.name"
                            />
                            <component
                              :is="getModelRowIcon(model, provider.name)"
                              v-else
                              class="h-4 w-4"
                              :class="getIconColor('model')"
                            />
                          </div>
                          <span class="min-w-0 truncate text-sm font-medium">{{ model.name }}</span>
                        </div>
                        <Badge variant="outline" class="w-fit text-[10px] h-5 px-1.5">
                          {{ getModelTypeLabel(model) }}
                        </Badge>
                        <Badge variant="outline" class="w-fit text-[10px] h-5 px-1.5">
                          {{ formatModelMaxTokens(model) }}
                        </Badge>
                        <div class="flex items-center gap-1.5">
                          <template v-if="hasModelCapabilities(model)">
                            <CapabilityBadge type="thinking" :value="getModelCapability(model, 'thinking')" />
                            <CapabilityBadge type="image" :value="getModelCapability(model, 'image')" />
                            <CapabilityBadge type="tool" :value="getModelCapability(model, 'tool')" />
                          </template>
                          <span v-else class="text-xs text-muted-foreground">-</span>
                        </div>
                        <CapabilityBadge type="status" :status-value="model.status" />
                        <div class="flex items-center justify-end gap-1 shrink-0">
                          <Button variant="ghost" size="icon" class="h-7 w-7" @click="handleEdit(model)">
                            <Pencil class="h-3 w-3" />
                          </Button>
                          <Button variant="ghost" size="icon" class="h-7 w-7" @click="handleToggleStatus(model)">
                            <Ban v-if="model.status === 1" class="h-3 w-3" />
                            <Check v-else class="h-3 w-3" />
                          </Button>
                          <Button variant="ghost" size="icon" class="h-7 w-7 text-destructive hover:text-destructive" @click="handleDelete(model)">
                            <Trash2 class="h-3 w-3" />
                          </Button>
                        </div>
                      </div>
                    </div>
                  </div>
                </div>
              </div>
              <div v-else class="px-6 pb-2">
                <div class="rounded-lg border border-dashed border-gray-200 bg-gray-50/50 py-8 text-center">
                  <div class="text-sm font-medium text-muted-foreground">暂无模型供应商</div>
                  <Button variant="ghost" size="sm" class="mt-2 h-7 text-xs" @click="handleAddOrConfig('model')">
                    <Plus class="h-3 w-3 mr-1" />
                    新增模型供应商
                  </Button>
                </div>
              </div>
            </template>

            <!-- 非 模型服务类型：保持原有逻辑 -->
            <template v-else>
              <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 px-8 pt-1">
                <!-- 实例卡片 -->
                <IntegrationCard
                  v-for="item in getGroupDisplayInfo(group).items"
                  :key="item.id"
                  :item="item"
                  :catalog-name="catalogName(item.integration_type)"
                  @edit="handleEdit"
                  @toggle-status="handleToggleStatus"
                  @delete="handleDelete"
                />

                <!-- 查看全部卡片 -->
                <div
                  v-if="getGroupDisplayInfo(group).showViewAll"
                  class="flex flex-col items-center justify-center gap-1 rounded-xl border bg-gray-50/60 hover:bg-gray-100 cursor-pointer p-4 transition-colors min-h-[104px] h-full"
                  @click="toggleViewAll(group.name)"
                >
                  <span class="text-sm font-medium text-muted-foreground">查看全部</span>
                  <span class="text-xs text-muted-foreground">还剩 {{ getGroupDisplayInfo(group).remainingCount }} 个</span>
                </div>

                <!-- 收起按钮 (如果已展开且原本需要折叠) -->
                <div
                  v-if="expandedViewAll.has(group.name) && group.items.length > gridCols"
                  class="flex flex-col items-center justify-center gap-1 rounded-xl border bg-gray-50/60 hover:bg-gray-100 cursor-pointer p-4 transition-colors min-h-[104px] h-full"
                  @click="toggleViewAll(group.name)"
                >
                  <ChevronUp class="h-5 w-5 text-muted-foreground" />
                  <span class="text-xs font-medium text-muted-foreground">收起</span>
                </div>
              </div>
            </template>
          </div>
        </section>

      <div v-if="visibleGroups.length === 0 && !loading" class="py-20 text-center text-sm text-muted-foreground">
        暂无已配置的集成，点击「新增集成」开始
      </div>
    </div>

    <!-- 选择集成类型弹窗（创建时） -->
    <TypeSelectDialog
      v-model:open="showTypeSelectDialog"
      :items="selectableCatalogItems"
      @select="handleSelectType"
    />

    <!-- 配置弹窗 -->
    <ConfigDialog
      v-model:open="showConfigDialog"
      v-model="formData"
      :title="dialogTitle"
      :description="dialogDescription"
      :name-placeholder="namePlaceholder"
      :form-fields="visibleFormFields"
      :provider-catalog-items="modelCatalogItems"
      :saving="saving"
      :testing="testing"
      @save="handleSave"
      @test="handleTestConnection"
      @select-provider="handleSelectProvider"
    />

    <!-- 删除确认弹窗 -->
    <Dialog v-model:open="showDeleteDialog">
      <DialogContent class="sm:max-w-[420px]">
        <DialogHeader>
          <DialogTitle>确认删除</DialogTitle>
          <DialogDescription>
            确定要删除「{{ deleteTarget?.name }}」吗？此操作不可撤销。
          </DialogDescription>
        </DialogHeader>
        <DialogFooter>
          <Button variant="outline" @click="showDeleteDialog = false">取消</Button>
          <Button variant="destructive" @click="confirmDelete" :disabled="deleting">
            {{ deleting ? '删除中...' : '删除' }}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { useWindowSize } from '@vueuse/core';
import {
  ChevronRight,
  ChevronUp,
  Plus,
  Search,
  Pencil,
  Ban,
  Check,
  Trash2,
} from 'lucide-vue-next';

import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';

import { useMindcoreRequest } from '@/views/mindcore/shared/composables';

import {
  ListIntegrationCatalog,
  ListIntegrations,
  GetIntegration,
  CreateIntegration,
  UpdateIntegration,
  DeleteIntegration,
  CreateIntegrationItem,
  UpdateIntegrationItem,
  DeleteIntegrationItem,
  TestIntegrationConnection,
  type IntegrationCatalogItem,
  type Integration,
  type IntegrationItem
} from '@/api/mindcore/v1/integration';

import IntegrationCard from './components/IntegrationCard.vue';
import CapabilityBadge from './components/CapabilityBadge.vue';
import TypeSelectDialog from './components/TypeSelectDialog.vue';
import ConfigDialog, { type ConfigFormData } from './components/ConfigDialog.vue';
import type { FormField, FormFieldGroup } from './formConfig';
import { getNamePlaceholder } from './formConfig';
import { getIcon, getIconColor, isSvgIcon } from './utils';

type IntegrationGroupType = 'internal' | 'external' | 'git';
type DialogMode = 'integration' | 'item';
type IntegrationDisplayItem = Integration & {
  __kind?: 'integration' | 'item';
  __parent?: Integration;
  __item?: IntegrationItem;
};

// ==================== 状态 ====================

const activeTab = shallowRef<'all' | IntegrationGroupType>('all');
const keyword = shallowRef('');

const {
  loading: catalogLoading,
  data: catalogRes,
  send: fetchCatalog,
} = useMindcoreRequest(
  () =>
    ListIntegrationCatalog({
      category: activeTab.value === 'all' ? undefined : activeTab.value,
    }),
  { initialData: { items: [] } }
);

const {
  loading: instancesLoading,
  data: instancesRes,
  send: fetchInstances,
} = useMindcoreRequest(
  () =>
    ListIntegrations({
      category: activeTab.value === 'all' ? undefined : activeTab.value,
      keyword: keyword.value.trim() || undefined,
    }),
  { initialData: { items: [] } }
);

const loading = computed(() => catalogLoading.value || instancesLoading.value);
const catalogItems = computed(() => catalogRes.value?.items ?? []);
const instances = computed(() => instancesRes.value?.items ?? []);
const selectableCatalogItems = computed(() => catalogItems.value);

// 折叠状态
const expandedGroups = ref<Set<string>>(new Set());
const expandedViewAll = ref<Set<string>>(new Set());

// 动态列数计算
const { width } = useWindowSize();
const gridCols = computed(() => {
  if (width.value >= 1024) return 3; // lg
  if (width.value >= 640) return 2;  // sm
  return 1;
});

// ==================== 帮助方法 ====================

function catalogName(integrationType: string) {
  const item = catalogItems.value.find(c => c.integration_type === integrationType);
  return item ? item.integration_name : integrationType;
}

function getCatalogBadges(catalog: IntegrationCatalogItem) {
  const badges: { text: string; class: string }[] = [];
  const type = catalog.integration_type;
  if (type === 'database') {
    badges.push({ text: '限时免费', class: 'text-emerald-600 bg-emerald-50 border-emerald-200 rounded-sm px-1.5 py-0 h-5 text-[10px]' });
  }
  return badges;
}

const getGroupDisplayInfo = (group: any) => {
  const isExpanded = expandedViewAll.value.has(group.name);
  const totalCards = group.items.length;
  const cols = gridCols.value;
  
  if (isExpanded || totalCards <= cols) {
    return {
      items: group.items,
      showViewAll: false,
      remainingCount: 0,
    };
  }
  
  const itemsCount = Math.max(0, cols - 1);
  return {
    items: group.items.slice(0, itemsCount),
    showViewAll: true,
    remainingCount: group.items.length - itemsCount,
  };
};

const visibleGroups = computed(() => {
  const normalizedKeyword = keyword.value.trim().toLowerCase();
  const tabFilter = activeTab.value;

  return groupCatalogItems.value
    .filter((catalog) => {
      if (tabFilter !== 'all' && catalog.category !== tabFilter) return false;
      if (normalizedKeyword) {
        const nameMatch = `${catalog.integration_name} ${catalog.integration_description} ${catalog.provider_name} ${catalog.provider_description}`.toLowerCase().includes(normalizedKeyword);
        const hasMatchingItems = instances.value.some(
          (inst) => inst.integration_type === catalog.integration_type &&
            `${inst.name} ${inst.description} ${inst.items?.map(item => item.name).join(' ') || ''}`.toLowerCase().includes(normalizedKeyword)
        );
        return nameMatch || hasMatchingItems;
      }
      return true;
    })
    .map((catalog) => {
      const catType = catalog.integration_type;
      
      // 模型服务类型按 provider 分组
      if (catType === 'model') {
        // 从 instances 中筛选 模型服务类型的集成
        const modelInstances = instances.value.filter((inst) => {
          return inst.integration_type === 'model';
        });

        // 按 provider 分组
        const providerMap = new Map<string, Integration[]>();
        modelInstances.forEach((inst) => {
          const provider = inst.provider_type || '_default';
          if (!providerMap.has(provider)) {
            providerMap.set(provider, []);
          }
          providerMap.get(provider)!.push(inst);
        });

        return {
          integration_type: catType,
          name: catalog.integration_name,
          description: catalog.integration_description,
          category: catalog.category,
          badges: getCatalogBadges(catalog),
          isModelIntegration: true,
          items: [], // 模型服务类型不使用 items，但保持字段存在以避免类型错误
          providers: Array.from(providerMap.entries()).map(([provider, integrations]) => ({
            name: provider,
            displayName: integrations[0].name || getProviderDisplayName(provider),
            status: integrations.length > 0 ? integrations[0].status : 0,
            integration: integrations[0],
            models: integrations.flatMap(toModelDisplayItems),
          })),
        };
      }
      
      // 其他类型保持原样
      return {
        integration_type: catType,
        name: catalog.integration_name,
        description: catalog.integration_description,
        category: catalog.category,
        badges: getCatalogBadges(catalog),
        isModelIntegration: false,
        items: instances.value.filter((inst) => {
          if (inst.integration_type !== catType) return false;
          if (!normalizedKeyword) return true;
          return `${inst.name} ${inst.description}`.toLowerCase().includes(normalizedKeyword);
        }),
      };
    });
});

const groupCatalogItems = computed(() => {
  const seen = new Set<string>();
  return catalogItems.value.filter((item) => {
    const type = item.integration_type;
    if (seen.has(type)) return false;
    seen.add(type);
    return true;
  });
});

// 提供商显示名称
function getProviderDisplayName(provider: string) {
  const names: Record<string, string> = {
    'google': 'Google',
    'openai': 'OpenAI',
    'anthropic': 'Anthropic',
    'azure': 'Azure',
    'deepseek': 'DeepSeek',
    'zhipu': '智谱 AI',
    'minimax': 'MiniMax',
    'moonshot': '月之暗面',
    'baidu': '百度',
    'ali': '阿里',
  };
  return names[provider] || provider;
}

// ==================== 数据加载 ====================

async function loadData() {
  try {
    await Promise.all([fetchCatalog(), fetchInstances()]);
    if (expandedGroups.value.size === 0 && visibleGroups.value.length > 0) {
      expandedGroups.value.add(visibleGroups.value[0].name);
    }
  } catch (error: any) {
    toast.error('加载集成列表失败: ' + (error.message || '未知错误'));
  }
}

// ==================== 交互操作 ====================

function toggleGroup(type: string) {
  const set = new Set(expandedGroups.value);
  if (set.has(type)) set.delete(type);
  else set.add(type);
  expandedGroups.value = set;
}

function toggleViewAll(name: string) {
  const set = new Set(expandedViewAll.value);
  if (set.has(name)) set.delete(name);
  else set.add(name);
  expandedViewAll.value = set;
}

// ==================== 弹窗与配置流程 ====================

const showTypeSelectDialog = ref(false);
const showConfigDialog = ref(false);
const showDeleteDialog = ref(false);

const currentConfigItem = ref<IntegrationCatalogItem | null>(null);
const currentInstance = ref<Integration | null>(null);
const currentItem = ref<IntegrationItem | null>(null);
const currentParentIntegration = ref<Integration | null>(null);
const dialogMode = ref<DialogMode>('integration');
const deleteTarget = ref<IntegrationDisplayItem | null>(null);

// 模型服务的所有 Provider catalogItems（用于 ConfigDialog 内的 Provider 下拉选择）
const modelCatalogItems = ref<IntegrationCatalogItem[]>([]);

const saving = ref(false);
const testing = ref(false);
const deleting = ref(false);

const formData = ref<ConfigFormData>({
  name: '',
  description: '',
  extra: {},
});

const visibleFormFields = computed(() => {
  if (!currentConfigItem.value) return [];
  const groups = dialogMode.value === 'item'
    ? itemSchemaToFormFields(currentConfigItem.value)
    : schemaToFormFields(currentConfigItem.value);
  return filterVisibleFormGroups(groups);
});

const namePlaceholder = computed(() => {
  if (!currentConfigItem.value) return '例如：我的集成';
  return getNamePlaceholder(currentConfigItem.value.integration_type);
});

const dialogTitle = computed(() => {
  if (!currentConfigItem.value) return '配置集成';
  if (dialogMode.value === 'item') return currentItem.value ? '编辑模型' : '添加模型';
  if (currentInstance.value) return '编辑集成配置';
  if (modelCatalogItems.value.length > 1 && !currentInstance.value) {
    return `配置${currentConfigItem.value.integration_name}`;
  }
  return `配置 ${currentConfigItem.value.provider_name}`;
});

const dialogDescription = computed(() => {
  if (!currentConfigItem.value) return '';
  if (dialogMode.value === 'item') return currentParentIntegration.value ? `配置 ${currentParentIntegration.value.name} 下的模型` : '配置模型子项';
  if (currentInstance.value) return '修改集成配置信息';
  if (modelCatalogItems.value.length > 1 && !currentInstance.value) {
    return '选择服务商并配置连接参数';
  }
  return `配置 ${currentConfigItem.value.provider_name || currentConfigItem.value.integration_name}`;
});

function handleAddOrConfig(integrationType: string) {
  const candidates = catalogItems.value.filter(
    (c) => c.integration_type === integrationType
  );
  if (candidates.length === 0) return;

  if (candidates.length > 1) {
    modelCatalogItems.value = candidates;
    currentConfigItem.value = candidates[0];
    currentInstance.value = null;
    currentItem.value = null;
    currentParentIntegration.value = null;
    dialogMode.value = 'integration';
    formData.value = {
      name: '',
      description: '',
      extra: {
        provider_type: '',
        ...defaultsFromCatalog(candidates[0]),
      },
    };
    showConfigDialog.value = true;
    return;
  }
  modelCatalogItems.value = [];
  handleSelectType(candidates[0]);
}

function handleSelectType(catalogItem: IntegrationCatalogItem) {
  showTypeSelectDialog.value = false;
  modelCatalogItems.value = [];
  currentConfigItem.value = catalogItem;
  currentInstance.value = null;
  currentItem.value = null;
  currentParentIntegration.value = null;
  dialogMode.value = 'integration';
  formData.value = {
    name: catalogItem.provider_name || catalogItem.integration_name,
    description: '',
    extra: defaultsFromCatalog(catalogItem),
  };
  showConfigDialog.value = true;
}

// ConfigDialog 内选择 Provider 时更新 schema 和默认值
function handleSelectProvider(providerType: string) {
  const catalogItem = modelCatalogItems.value.find(c => c.provider_type === providerType);
  if (!catalogItem) return;

  // 更新 currentConfigItem 以更新 formFields
  currentConfigItem.value = catalogItem;

  // 更新默认值，保留用户已填写的值
  const defaults = defaultsFromCatalog(catalogItem);
  formData.value = {
    ...formData.value,
    extra: {
      ...defaults,
      ...formData.value.extra,
      provider_type: providerType,
    },
  };
}

// 模型服务新增/编辑模型
function handleAddModelItem(parent: Integration) {
  const catalogItem = catalogItems.value.find(
    (c) => c.integration_type === 'model'
  );
  if (!catalogItem) return;

  showTypeSelectDialog.value = false;
  currentConfigItem.value = catalogItem;
  currentInstance.value = null;
  currentItem.value = null;
  currentParentIntegration.value = parent;
  dialogMode.value = 'item';
  formData.value = {
    name: '',
    description: '',
    extra: defaultsFromItemSchema(catalogItem),
  };
  showConfigDialog.value = true;
}

async function handleEdit(item: IntegrationDisplayItem) {
  if (item.__kind === 'item' && item.__item && item.__parent) {
    currentItem.value = item.__item;
    currentParentIntegration.value = item.__parent;
    currentInstance.value = null;
    dialogMode.value = 'item';
    currentConfigItem.value = catalogItems.value.find(c => c.integration_type === 'model') || null;
    const data = parseJSON<Record<string, any>>(item.__item.data, {});
    formData.value = {
      name: item.__item.name,
      description: item.__item.description,
      extra: {
        type: data.type || 'chat_model',
        max_tokens: String(data.config?.max_tokens || ''),
        dimensions: String(data.config?.dimensions || ''),
        capabilities: JSON.stringify({
          thinking: Boolean(data.capabilities?.thinking),
          image: Boolean(data.capabilities?.image_support),
          tool: Boolean(data.capabilities?.tool_calling),
        }),
      },
    };
    showConfigDialog.value = true;
    return;
  }

  currentInstance.value = item;
  currentItem.value = null;
  currentParentIntegration.value = null;
  dialogMode.value = 'integration';
  const instType = item.integration_type;

  const catalogItem = catalogItems.value.find(c => c.integration_type === instType);
  currentConfigItem.value = catalogItem || null;

  try {
    const instance = await GetIntegration(item.id);
    const connection = JSON.parse(instance.config || '{}') as Record<string, any>;
    const secret = JSON.parse(instance.secret || '{}') as Record<string, string>;

    formData.value.name = instance.name;
    formData.value.description = instance.description;

    const fields = schemaToFormFields(catalogItem || currentConfigItem.value).flatMap(group => group.fields);
    const extra: Record<string, string> = {};

    for (const field of fields) {
      if (field.secret) {
        extra[field.key] = secret[field.key] || '';
      } else {
        extra[field.key] = typeof connection[field.key] === 'object' ? JSON.stringify(connection[field.key]) : String(connection[field.key] || '');
      }
    }
    formData.value.extra = extra;
  } catch (error: any) {
    toast.error('加载配置失败: ' + (error.message || '未知错误'));
    return;
  }

  showConfigDialog.value = true;
}

async function handleSave() {
  if (!formData.value.name.trim()) {
    toast.error(dialogMode.value === 'item' ? '请输入模型名称' : '请输入名称');
    return;
  }

  if (!currentConfigItem.value) return;

  saving.value = true;
  try {
    const integrationType = currentConfigItem.value.integration_type;
    if (dialogMode.value === 'item') {
      await saveCurrentItem();
      toast.success(currentItem.value ? '模型已更新' : '模型已创建');
      showConfigDialog.value = false;
      loadData();
      return;
    }

    const fields = schemaToFormFields(currentConfigItem.value).flatMap(group => group.fields);

    const connection: Record<string, any> = {};
    const secret: Record<string, string> = {};

    for (const field of fields) {
      const value = formData.value.extra[field.key] || '';

      if (field.type === 'model-list-editor') {
        try {
          connection[field.key] = JSON.parse(value);
        } catch {
          connection[field.key] = [];
        }
      } else if (field.type === 'number') {
        // 数字类型：转换为数字
        const num = Number(value);
        connection[field.key] = isNaN(num) ? 0 : num;
      } else if (field.secret) {
        secret[field.key] = value;
      } else {
        connection[field.key] = value;
      }
    }

    const connectionJson = JSON.stringify(connection);
    const hasSecret = Object.values(secret).some(value => String(value || '').trim() !== '');
    const secretJson = hasSecret ? JSON.stringify(secret) : undefined;

    if (currentInstance.value) {
      await UpdateIntegration(currentInstance.value.id, {
        name: formData.value.name,
        description: formData.value.description,
        config: connectionJson,
        secret: secretJson,
      });
      toast.success('配置已更新');
    } else {
      await CreateIntegration({
        integration_type: integrationType,
        name: formData.value.name,
        description: formData.value.description,
        provider_type: currentConfigItem.value.provider_type,
        provider_key: formData.value.extra['provider_key'] || currentConfigItem.value.provider_key || '',
        config: connectionJson,
        secret: secretJson || '{}',
      });
      toast.success('集成配置已创建');
    }

    showConfigDialog.value = false;
    loadData();
  } catch (error: any) {
    toast.error('保存失败: ' + (error.message || '未知错误'));
  } finally {
    saving.value = false;
  }
}

async function handleTestConnection() {
  if (!currentInstance.value) {
    toast.error('请先保存配置后再测试连接');
    return;
  }

  testing.value = true;
  try {
    const result = await TestIntegrationConnection(currentInstance.value.id);
    if (result.success) {
      toast.success('连接测试成功');
    } else {
      toast.error('连接测试失败: ' + result.message);
    }
  } catch (error: any) {
    toast.error('连接测试失败: ' + (error.message || '未知错误'));
  } finally {
    testing.value = false;
  }
}

function handleDelete(item: IntegrationDisplayItem) {
  deleteTarget.value = item;
  showDeleteDialog.value = true;
}

async function confirmDelete() {
  if (!deleteTarget.value) return;

  deleting.value = true;
  try {
    if (deleteTarget.value.__kind === 'item' && deleteTarget.value.__item) {
      await DeleteIntegrationItem(deleteTarget.value.__item.id);
    } else {
      await DeleteIntegration(deleteTarget.value.id);
    }
    toast.success('删除成功');
    showDeleteDialog.value = false;
    loadData();
  } catch (error: any) {
    toast.error('删除失败: ' + (error.message || '未知错误'));
  } finally {
    deleting.value = false;
  }
}

async function handleToggleStatus(item: IntegrationDisplayItem) {
  const newStatus = item.status === 2 ? 1 : 2;
  try {
    if (item.__kind === 'item' && item.__item) {
      await UpdateIntegrationItem(item.__item.id, { status: newStatus });
    } else {
      await UpdateIntegration(item.id, { status: newStatus });
    }
    toast.success(newStatus === 2 ? '已禁用' : '已启用');
    loadData();
  } catch (error: any) {
    toast.error('操作失败: ' + (error.message || '未知错误'));
  }
}

onMounted(() => {
  loadData();
});

function toModelDisplayItems(integration: Integration): IntegrationDisplayItem[] {
  return (integration.items || []).map((item) => {
    const data = parseJSON<Record<string, any>>(item.data, {});
    return {
      id: item.id,
      tenant_id: item.tenant_id,
      category: integration.category,
      integration_type: integration.integration_type,
      provider_type: integration.provider_type,
      provider_key: integration.provider_key,
      name: item.name,
      description: item.description || '',
      config: JSON.stringify(data.config || {}),
      secret: '',
      status: item.status,
      last_test_status: integration.last_test_status,
      last_test_message: integration.last_test_message,
      last_test_at: integration.last_test_at,
      last_error_code: integration.last_error_code,
      metadata: '',
      created_at: item.created_at,
      updated_at: item.updated_at,
      __kind: 'item',
      __parent: integration,
      __item: item,
    };
  });
}

function getModelCapability(model: IntegrationDisplayItem, capability: 'thinking' | 'image' | 'tool') {
  const data = parseJSON<Record<string, any>>(model.__item?.data, {});
  const capabilities = data.capabilities || {};
  if (capability === 'thinking') return Boolean(capabilities.thinking);
  if (capability === 'image') return Boolean(capabilities.image_support);
  return Boolean(capabilities.tool_calling);
}

function getModelRowIcon(model: IntegrationDisplayItem, providerName: string) {
  const modelIcon = getIcon('model', model.name);
  if (isSvgIcon(modelIcon)) return modelIcon;
  return getIcon('model', providerName);
}

function getModelIconBg() {
  return 'bg-blue-50';
}

function getModelIconFilter(value: string, fallback?: string) {
  const key = value.toLowerCase();
  const fallbackKey = fallback?.toLowerCase() || '';
  if (key.includes('openai') || fallbackKey.includes('openai')) {
    return 'brightness-50 contrast-150';
  }
  return '';
}

function hasModelCapabilities(model: IntegrationDisplayItem) {
  const data = parseJSON<Record<string, any>>(model.__item?.data, {});
  return data.type === 'chat_model' || data.type === 'vision_model';
}

function getModelTypeLabel(model: IntegrationDisplayItem) {
  const data = parseJSON<Record<string, any>>(model.__item?.data, {});
  const labels: Record<string, string> = {
    chat_model: '对话',
    embedding_model: 'Embedding',
    rerank_model: 'Rerank',
    vision_model: '视觉',
  };
  return labels[data.type] || '模型';
}

function formatModelMaxTokens(model: IntegrationDisplayItem) {
  const data = parseJSON<Record<string, any>>(model.__item?.data, {});
  const maxTokens = Number(data.config?.max_tokens || 0);
  const dimensions = Number(data.config?.dimensions || 0);
  if (data.type === 'embedding_model' && dimensions) {
    return `${dimensions} 维`;
  }
  if (!maxTokens) return data.type === 'embedding_model' ? '维度未设置' : '上下文未设置';
  if (maxTokens >= 1000) {
    return `${Math.round(maxTokens / 1000)}K context`;
  }
  return `${maxTokens} context`;
}

function schemaToFormFields(catalog: IntegrationCatalogItem | null): FormFieldGroup[] {
  if (!catalog) return [];
  const configFields = parseSchemaFields(catalog.config_schema, false)
    .filter(field => field.key !== 'models');
  const secretFields = parseSchemaFields(catalog.secret_schema, true);
  return [
    { section: '连接配置', fields: configFields },
    { section: '密钥配置', fields: secretFields },
  ].filter(group => group.fields.length > 0);
}

function parseSchemaFields(schemaJSON: string, secret: boolean): FormField[] {
  const schema = parseJSON<{ fields?: any[] }>(schemaJSON, {});
  return (schema.fields || []).map((field) => ({
    key: field.name,
    label: field.label || field.name,
    type: mapSchemaFieldType(field),
    placeholder: field.placeholder,
    secret: secret || Boolean(field.secret),
    options: field.options,
    suffix: field.suffix,
    default: field.default,
    visible_when: field.visible_when,
  }));
}

function mapSchemaFieldType(field: any): FormField['type'] {
  if (field.name === 'models' && field.type === 'array') return 'model-list-editor';
  if (field.type === 'capability_editor') return 'capability-editor';
  if (field.type === 'url') return 'url';
  if (field.type === 'number') return 'number';
  if (field.type === 'select') return 'select';
  if (field.type === 'password') return 'password';
  return 'text';
}

function itemSchemaToFormFields(catalog: IntegrationCatalogItem): FormFieldGroup[] {
  return [
    {
      section: '模型配置',
      fields: parseSchemaFields(catalog.item_schema, false),
    },
  ];
}

function filterVisibleFormGroups(groups: FormFieldGroup[]): FormFieldGroup[] {
  return groups
    .map(group => ({
      ...group,
      fields: group.fields.filter(isFieldVisible),
    }))
    .filter(group => group.fields.length > 0);
}

function isFieldVisible(field: FormField) {
  if (!field.visible_when) return true;
  const value = formData.value.extra[field.visible_when.field];
  return field.visible_when.in.includes(value);
}

function defaultsFromCatalog(catalog: IntegrationCatalogItem): Record<string, string> {
  const defaults: Record<string, string> = {
    provider_type: catalog.provider_type,
  };
  for (const field of schemaToFormFields(catalog).flatMap(group => group.fields)) {
    if (field.default !== undefined && field.default !== null && field.default !== '') {
      defaults[field.key] = typeof field.default === 'string' ? field.default : JSON.stringify(field.default);
    }
  }
  return defaults;
}

function defaultsFromItemSchema(catalog: IntegrationCatalogItem): Record<string, string> {
  const defaults: Record<string, string> = {};
  for (const field of itemSchemaToFormFields(catalog).flatMap(group => group.fields)) {
    if (field.default !== undefined && field.default !== null && field.default !== '') {
      defaults[field.key] = typeof field.default === 'string' ? field.default : JSON.stringify(field.default);
    }
  }
  return defaults;
}

async function saveCurrentItem() {
  const parent = currentParentIntegration.value;
  if (!parent) throw new Error('missing parent integration');
  const modelType = formData.value.extra.type || 'chat_model';
  const capabilities = parseJSON<Record<string, boolean>>(formData.value.extra.capabilities, {});
  const config: Record<string, number> = {
    max_tokens: Number(formData.value.extra.max_tokens || 0),
  };
  if (modelType === 'embedding_model') {
    config.dimensions = Number(formData.value.extra.dimensions || 0);
  }
  const data: Record<string, any> = {
    type: modelType,
    config,
  };
  if (modelType === 'chat_model' || modelType === 'vision_model') {
    data.capabilities = {
      thinking: Boolean(capabilities.thinking),
      image_support: modelType === 'vision_model' ? true : Boolean(capabilities.image),
      tool_calling: Boolean(capabilities.tool),
    };
  }
  const payload = {
    item_key: formData.value.name,
    name: formData.value.name,
    description: formData.value.description,
    data: JSON.stringify(data),
  };
  if (currentItem.value) {
    await UpdateIntegrationItem(currentItem.value.id, payload);
  } else {
    await CreateIntegrationItem({
      integration_id: parent.id,
      status: 1,
      is_default: (parent.items || []).length === 0,
      priority: parent.items?.length || 0,
      ...payload,
    });
  }
}

function parseJSON<T>(raw: string | undefined, fallback: T): T {
  if (!raw) return fallback;
  try {
    return JSON.parse(raw) as T;
  } catch {
    return fallback;
  }
}
</script>
