<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogContent class="!w-[800px] !max-w-[800px] p-0 overflow-hidden" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex flex-col h-[600px]">
        <!-- Header -->
        <DialogHeader class="shrink-0 px-6 py-4 border-b border-gray-100">
          <DialogTitle class="text-lg font-semibold">
            创建插件
          </DialogTitle>
        </DialogHeader>

        <!-- Tabs -->
        <div class="flex border-b border-gray-100">
          <button
            type="button"
            class="px-6 py-3 text-sm font-medium transition-colors"
            :class="activeTab === 'ai_plugin' ? 'text-primary border-b-2 border-primary' : 'text-muted-foreground hover:text-foreground'"
            @click="activeTab = 'ai_plugin'"
          >
            ai_plugin (填写 json)
          </button>
          <button
            type="button"
            class="px-6 py-3 text-sm font-medium transition-colors"
            :class="activeTab === 'openapi' ? 'text-primary border-b-2 border-primary' : 'text-muted-foreground hover:text-foreground'"
            @click="activeTab = 'openapi'"
          >
            openapi (填写 yaml)
          </button>
        </div>

        <!-- Editor -->
        <div class="flex-1 overflow-hidden">
          <div v-show="activeTab === 'ai_plugin'" class="h-full">
            <Textarea
              v-model="jsonContent"
              placeholder="请输入 ai_plugin JSON 配置"
              class="h-full w-full resize-none border-0 rounded-none text-sm font-mono focus-visible:ring-0"
            />
          </div>
          <div v-show="activeTab === 'openapi'" class="h-full">
            <Textarea
              v-model="yamlContent"
              placeholder="请输入 openapi YAML 配置"
              class="h-full w-full resize-none border-0 rounded-none text-sm font-mono focus-visible:ring-0"
            />
          </div>
        </div>

        <!-- Footer -->
        <DialogFooter class="shrink-0 px-6 py-4 border-t border-gray-100 flex-row justify-end gap-2">
          <Button type="button" variant="outline" @click="closeForm">
            取消
          </Button>
          <LoadingButton type="button" :loading="formBtnLoading" class="bg-primary hover:bg-primary/90" @click="handleConfirm">
            确认
          </LoadingButton>
        </DialogFooter>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import LoadingButton from '@/components/ui/button/LoadingButton.vue';
import { Textarea } from '@/components/ui/textarea';
import { useUserStore } from '@/store/modules/user';
import { RegisterPlugin } from '@/api/mindcore/v1/plugin';

const router = useRouter();
const emit = defineEmits(['success']);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

const showModal = ref(false);
const bindProjectId = ref('');
const activeTab = ref<'ai_plugin' | 'openapi'>('ai_plugin');
const jsonContent = ref('');
const yamlContent = ref('');
const formBtnLoading = ref(false);

const defaultJsonTemplate = `{
  "schema": 1,
  "name_for_model": "plugin_name",
  "name_for_human": "Plugin Name",
  "description_for_model": "Plugin description for model",
  "description_for_human": "Plugin description for human",
  "api": {
    "type": "openapi",
    "url": "https://example.com/openapi.yaml",
    "has_user_authentication": false
  }
}`;

const defaultYamlTemplate = `openapi: 3.0.1
info:
  title: Plugin API
  description: API description
  version: 1.0.0
servers:
  - url: https://example.com
paths:
  /api:
    get:
      operationId: getApi
      summary: Get API
      responses:
        '200':
          description: Success`;

function openModal(projectId?: string) {
  bindProjectId.value = projectId ?? '';
  showModal.value = true;
  activeTab.value = 'ai_plugin';
  jsonContent.value = defaultJsonTemplate;
  yamlContent.value = defaultYamlTemplate;
}

function closeForm() {
  showModal.value = false;
  jsonContent.value = '';
  yamlContent.value = '';
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeForm();
  }
}

async function handleConfirm() {
  const aiPlugin = activeTab.value === 'ai_plugin' ? jsonContent.value : '';
  const openapi = activeTab.value === 'openapi' ? yamlContent.value : '';

  if (activeTab.value === 'ai_plugin') {
    if (!jsonContent.value.trim()) {
      toast.error('请输入 ai_plugin JSON 配置');
      return;
    }
    try {
      JSON.parse(jsonContent.value);
    } catch {
      toast.error('JSON 格式不正确');
      return;
    }
  }

  if (activeTab.value === 'openapi') {
    if (!yamlContent.value.trim()) {
      toast.error('请输入 openapi YAML 配置');
      return;
    }
  }

  formBtnLoading.value = true;

  try {
    const res = await RegisterPlugin({
      ai_plugin: aiPlugin,
      openapi: openapi,
      tenant_id: currentTenantId.value || 0,
      project_id: bindProjectId.value ? Number(bindProjectId.value) : undefined,
    });

    toast.success('插件创建成功');
    closeForm();
    emit('success');

    if (res?.plugin_id) {
      router.push({
        path: '/mindcore/library/plugin',
        query: { id: String(res.plugin_id) },
      });
    }
  } catch (error: any) {
    toast.error(error?.message || '创建失败');
  } finally {
    formBtnLoading.value = false;
  }
}

defineExpose({
  openModal,
});
</script>
