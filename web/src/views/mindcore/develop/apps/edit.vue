<script setup lang="ts">
import { ref, reactive, onMounted, onBeforeUnmount, provide, watch } from 'vue';
import { useRoute, useRouter, onBeforeRouteLeave } from 'vue-router';
import { toast } from 'vue-sonner';
import { AppWindow, Settings, Code, Palette } from 'lucide-vue-next';
import {
  CheckDraftProjectVersionNumber,
  CreateDraftProject,
  UpdateDraftProject,
  DeleteDraftProject,
  CopyDraftProject,
  PublishDraftProject,
  GetDraftProjectInfo,
} from '@/api/mindcore/v1/draft-project';
import AppTopBar from './components/AppTopBar.vue';
import {
  AppIDELayout,
  PrimarySidebar,
  SecondarySidebar,
  WidgetEditor,
  GlobalModals,
  GlobalLoading,
  UIBuilder,
} from './components/ide';

const route = useRoute();
const router = useRouter();

const appResourceTick = ref(0);
provide('appResourceTick', appResourceTick);

// 状态
const loading = ref(false);
const saving = ref(false);
const publishing = ref(false);
const appId = ref('');
const hasUnsavedChanges = ref(false);
const globalLoadingRef = ref<InstanceType<typeof GlobalLoading> | null>(null);
const globalModalsRef = ref<InstanceType<typeof GlobalModals> | null>(null);

// 编辑模式
const editMode = ref<'workflow' | 'ui' | 'settings'>('workflow');

// 表单数据
const form = reactive({
  name: '',
  description: '',
  icon_uri: '',
  default_workflow_id: '',
  status: 1,
  published_version: 0,
});

// 原始数据（用于检测变更）
const originalForm = reactive({ ...form });

// 提供全局上下文
provide('appForm', form);

// 检测表单变更
function checkFormChanges() {
  hasUnsavedChanges.value =
    form.name !== originalForm.name ||
    form.description !== originalForm.description ||
    form.icon_uri !== originalForm.icon_uri ||
    form.default_workflow_id !== originalForm.default_workflow_id;
}

// 监听表单变化
watch(form, checkFormChanges, { deep: true });

// 加载应用
async function loadApp() {
  if (!appId.value) return;
  loading.value = true;
  try {
    const res = await GetDraftProjectInfo(appId.value);
    const basic = res?.basic_info;
    if (basic) {
      form.name = basic.name || '';
      form.description = basic.description || '';
      form.icon_uri = basic.icon_uri || '';
      form.default_workflow_id = String(basic.default_workflow_id || '');
      form.status = basic.status || 1;
      form.published_version = basic.published_version || (res.publish_info?.has_published ? 1 : 0);
    }
  } catch (error) {
    toast.error('加载应用失败');
  } finally {
    loading.value = false;
  }
}

// 保存应用
async function handleSave() {
  if (!form.name.trim()) {
    toast.error('请输入应用名称');
    return;
  }
  saving.value = true;
  try {
    const params = {
      name: form.name,
      description: form.description,
      icon_uri: form.icon_uri,
      default_workflow_id: form.default_workflow_id ? Number(form.default_workflow_id) : undefined,
    };

    const folderId = route.query.folder_id ? Number(route.query.folder_id) : undefined;
    if (folderId) {
      (params as any).folder_id = folderId;
    }

    if (appId.value) {
      await UpdateDraftProject({
        project_id: Number(appId.value),
        ...params,
      });
      toast.success('保存成功');
    } else {
      const res = await CreateDraftProject(params);
      if (res?.project_id) {
        toast.success('创建成功');
        router.replace({ path: '/mindcore/apps/edit', query: { id: String(res.project_id) } });
      }
    }
  } catch (error: any) {
    toast.error(error?.message || '保存失败');
  } finally {
    saving.value = false;
  }
}

// 发布应用
async function handlePublish() {
  if (!appId.value) {
    toast.error('请先保存应用');
    return;
  }
  publishing.value = true;
  try {
    const version = String(form.published_version + 1);
    const verCheck = await CheckDraftProjectVersionNumber(appId.value, version);
    if (verCheck && verCheck.valid === false) {
      toast.error(verCheck.message || '版本号无效');
      return;
    }
    await PublishDraftProject(appId.value, {
      version_number: version,
      description: '手动发布',
    });
    toast.success('发布成功');
    form.status = 2;
    form.published_version += 1;
  } catch (error: any) {
    toast.error(error?.message || '发布失败');
  } finally {
    publishing.value = false;
  }
}

// 复制应用
async function handleCopy() {
  if (!appId.value) {
    toast.error('请先保存应用');
    return;
  }
  try {
    const res = await CopyDraftProject(
      appId.value,
      `${form.name} (副本)`,
      form.description,
    );
    if (res?.project_id) {
      toast.success('复制成功');
      router.push({ path: '/mindcore/apps/edit', query: { id: String(res.project_id) } });
    }
  } catch (error: any) {
    toast.error(error?.message || '复制失败');
  }
}

// 删除应用
async function handleDelete() {
  if (!appId.value) return;
  if (!confirm(`确定要删除应用「${form.name}」吗？此操作不可恢复。`)) return;
  try {
    await DeleteDraftProject(appId.value);
    toast.success('删除成功');
    router.push('/mindcore/develop');
  } catch (error: any) {
    toast.error(error?.message || '删除失败');
  }
}

// 返回
function handleBack() {
  if (hasUnsavedChanges.value) {
    if (!confirm('有未保存的更改，确定要离开吗？')) {
      return;
    }
  }
  router.push('/mindcore/develop');
}

// 离开页面提示
onBeforeRouteLeave((to, from, next) => {
  if (hasUnsavedChanges.value) {
    if (confirm('有未保存的更改，确定要离开吗？')) {
      next();
    } else {
      next(false);
    }
  } else {
    next();
  }
});

// 浏览器关闭提示
onBeforeUnmount(() => {
  if (hasUnsavedChanges.value) {
    // 这里可以添加额外的清理逻辑
  }
});

onMounted(async () => {
  appId.value = (route.query.id as string) || '';
  if (appId.value) {
    await loadApp();
    // 更新原始数据
    Object.assign(originalForm, form);
  }
});
</script>

<template>
  <div class="flex h-screen flex-col bg-muted">
    <!-- Top Bar -->
    <AppTopBar
      :app-id="appId"
      :name="form.name"
      :status="form.status"
      :saving="saving"
      :publishing="publishing"
      :published-version="form.published_version"
      @back="handleBack"
      @save="handleSave"
      @publish="handlePublish"
      @copy="handleCopy"
      @delete="handleDelete"
    />

    <!-- Loading -->
    <div v-if="loading" class="flex flex-1 items-center justify-center">
      <div class="text-sm text-gray-400">加载中...</div>
    </div>

    <!-- Main IDE Layout -->
    <AppIDELayout v-else :app-id="appId">
      <!-- Left Sidebar: Resources -->
      <template #primary-sidebar>
        <PrimarySidebar />
      </template>

      <!-- Main Content -->
      <template #main>
        <div class="flex h-full flex-col">
          <!-- Mode Tabs -->
          <div class="flex shrink-0 border-b bg-white">
            <button
              :class="[
                'flex items-center gap-1.5 border-b-2 px-4 py-2.5 text-xs font-medium transition-colors',
                editMode === 'workflow'
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700'
              ]"
              @click="editMode = 'workflow'"
            >
              <Code class="size-3.5" />
              工作流
            </button>
            <button
              :class="[
                'flex items-center gap-1.5 border-b-2 px-4 py-2.5 text-xs font-medium transition-colors',
                editMode === 'ui'
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700'
              ]"
              @click="editMode = 'ui'"
            >
              <Palette class="size-3.5" />
              界面
            </button>
            <button
              :class="[
                'flex items-center gap-1.5 border-b-2 px-4 py-2.5 text-xs font-medium transition-colors',
                editMode === 'settings'
                  ? 'border-blue-500 text-blue-600'
                  : 'border-transparent text-gray-500 hover:text-gray-700'
              ]"
              @click="editMode = 'settings'"
            >
              <Settings class="size-3.5" />
              设置
            </button>
          </div>

          <!-- Editor Content -->
          <div class="flex-1 overflow-hidden">
            <!-- Workflow Editor -->
            <WidgetEditor v-if="editMode === 'workflow'" :app-id="appId" />

            <!-- UI Builder -->
            <UIBuilder v-else-if="editMode === 'ui'" />

            <!-- Settings -->
            <div v-else-if="editMode === 'settings'" class="h-full overflow-y-auto p-6">
              <div class="mx-auto max-w-2xl">
                <!-- App Header -->
                <div class="mb-6 flex items-center gap-4">
                  <div class="flex h-14 w-14 shrink-0 items-center justify-center rounded-2xl bg-linear-to-br from-blue-400 to-indigo-500 text-white">
                    <AppWindow class="h-7 w-7" />
                  </div>
                  <div class="min-w-0 flex-1">
                    <h2 class="truncate text-lg font-semibold text-gray-900">
                      {{ form.name || '未命名应用' }}
                    </h2>
                    <p v-if="form.description" class="truncate text-sm text-gray-400">
                      {{ form.description }}
                    </p>
                  </div>
                </div>

                <!-- Basic Settings -->
                <div class="rounded-xl border border-gray-200 bg-white p-4">
                  <h3 class="mb-4 text-sm font-semibold text-gray-800">基本设置</h3>
                  <div class="space-y-3">
                    <div class="space-y-1.5">
                      <label class="text-xs text-gray-500">名称</label>
                      <input
                        v-model="form.name"
                        type="text"
                        placeholder="应用名称"
                        class="w-full rounded-md border border-gray-200 px-3 py-2 text-sm"
                      />
                    </div>
                    <div class="space-y-1.5">
                      <label class="text-xs text-gray-500">描述</label>
                      <input
                        v-model="form.description"
                        type="text"
                        placeholder="一句话描述应用的功能"
                        class="w-full rounded-md border border-gray-200 px-3 py-2 text-sm"
                      />
                    </div>
                    <div class="space-y-1.5">
                      <label class="text-xs text-gray-500">图标 URL</label>
                      <input
                        v-model="form.icon_uri"
                        type="text"
                        placeholder="应用图标地址"
                        class="w-full rounded-md border border-gray-200 px-3 py-2 text-sm"
                      />
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- Right Sidebar: Configuration -->
      <template #secondary-sidebar>
        <SecondarySidebar />
      </template>
    </AppIDELayout>

    <!-- Global Components -->
    <GlobalModals ref="globalModalsRef" />
    <GlobalLoading ref="globalLoadingRef" />
  </div>
</template>
