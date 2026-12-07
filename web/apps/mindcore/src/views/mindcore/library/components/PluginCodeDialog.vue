<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogContent class="!w-[860px] !max-w-[calc(100vw-32px)] gap-0 overflow-hidden border-[var(--hairline)] p-0" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex h-[600px] flex-col">
        <!-- Header -->
        <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12">
          <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">
            代码维护工具契约
          </DialogTitle>
        </DialogHeader>

        <Tabs v-model="activeTab" class="flex min-h-0 flex-1 flex-col">
          <div class="border-b border-[var(--hairline)] px-6">
            <TabsList class="-mb-px h-10 w-full justify-start gap-6 rounded-none bg-transparent p-0">
              <TabsTrigger
                value="openapi"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                OpenAPI YAML
              </TabsTrigger>
              <TabsTrigger
                value="ai_plugin"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                Manifest JSON（可选）
              </TabsTrigger>
            </TabsList>
          </div>

          <TabsContent value="ai_plugin" class="mt-0 min-h-0 flex-1">
            <Textarea
              v-model="jsonContent"
              placeholder="可选：请输入 Manifest JSON 元信息"
              class="h-full w-full resize-none rounded-none border-0 bg-canvas/35 px-6 py-4 font-mono text-sm shadow-none focus-visible:ring-0"
            />
          </TabsContent>
          <TabsContent value="openapi" class="mt-0 min-h-0 flex-1">
            <Textarea
              v-model="yamlContent"
              placeholder="请输入 OpenAPI YAML"
              class="h-full w-full resize-none rounded-none border-0 bg-canvas/35 px-6 py-4 font-mono text-sm shadow-none focus-visible:ring-0"
            />
          </TabsContent>
        </Tabs>

        <!-- Footer -->
        <DialogFooter class="shrink-0 flex-row justify-end gap-2 border-t border-[var(--hairline)] bg-surface px-6 py-4">
          <Button type="button" variant="outline" class="h-9 rounded-xl border-[var(--hairline)]" @click="closeForm">
            取消
          </Button>
          <LoadingButton type="button" :loading="formBtnLoading" class="h-9 rounded-xl shadow-sm" @click="handleConfirm">
            保存契约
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
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import LoadingButton from '@cool/ui/components/ui/button/LoadingButton.vue';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import { useUserStore } from '@cool/shared/store/modules/user';
import { RegisterPlugin } from '@cool/api/mindcore/v1/plugin';

const router = useRouter();
const emit = defineEmits(['success']);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

const showModal = ref(false);
const activeTab = ref<'ai_plugin' | 'openapi'>('openapi');
const jsonContent = ref('');
const yamlContent = ref('');
const formBtnLoading = ref(false);

const defaultJsonTemplate = `{
  "schema": 1,
  "name_for_model": "business_tool",
  "name_for_human": "业务工具",
  "description_for_model": "供 Agent 和工作流调用的业务能力",
  "description_for_human": "用于运行时调用的业务工具契约",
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

function openModal() {
  showModal.value = true;
  activeTab.value = 'openapi';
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
  const aiPlugin = jsonContent.value.trim();
  const openapi = yamlContent.value.trim();

  if (!openapi) {
    toast.error('请输入 OpenAPI YAML 契约');
    activeTab.value = 'openapi';
    return;
  }

  if (aiPlugin) {
    try {
      JSON.parse(aiPlugin);
    } catch {
      toast.error('JSON 格式不正确');
      activeTab.value = 'ai_plugin';
      return;
    }
  }

  formBtnLoading.value = true;

  try {
    const res = await RegisterPlugin({
      ai_plugin: aiPlugin,
      openapi: openapi,
      tenant_id: currentTenantId.value || 0,
    });

    toast.success('工具契约已创建');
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
