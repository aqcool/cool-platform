<script setup lang="ts">
import { ref, inject, type ComputedRef } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Spinner } from '@/components/ui/spinner';
import { CreateWorkflow } from '@/api/mindcore/v1/workflow';
import { RegisterPluginMeta } from '@/api/mindcore/v1/plugin';
import { CreateDatabase } from '@/api/mindcore/v1/database';
import { CreateKnowledge } from '@/api/mindcore/v1/knowledge';
import { useUserStore } from '@/store/modules/user';
import { storeToRefs } from 'pinia';

const appId = inject<ComputedRef<string>>('appId');
const appResourceTick = inject<{ value: number } | undefined>('appResourceTick');
const userStore = useUserStore();
const { currentTenantId, info } = storeToRefs(userStore);

const emit = defineEmits<{ created: [] }>();

function bumpResourceLists() {
  if (appResourceTick) {
    appResourceTick.value += 1;
  }
  emit('created');
}

const createWorkflowOpen = ref(false);
const workflowForm = ref({ name: '', description: '' });
const creatingWorkflow = ref(false);

const createPluginOpen = ref(false);
const pluginForm = ref({ name: '', type: 'api', description: '' });
const creatingPlugin = ref(false);

const createDatabaseOpen = ref(false);
const databaseForm = ref({ name: '', description: '' });
const creatingDatabase = ref(false);

const createKnowledgeOpen = ref(false);
const knowledgeForm = ref({ name: '', type: 'text', description: '' });
const creatingKnowledge = ref(false);

function openCreateWorkflow() {
  createWorkflowOpen.value = true;
  workflowForm.value = { name: '', description: '' };
}

function openCreatePlugin() {
  createPluginOpen.value = true;
  pluginForm.value = { name: '', type: 'api', description: '' };
}

function openCreateDatabase() {
  createDatabaseOpen.value = true;
  databaseForm.value = { name: '', description: '' };
}

function openCreateKnowledge() {
  createKnowledgeOpen.value = true;
  knowledgeForm.value = { name: '', type: 'text', description: '' };
}

async function submitCreateWorkflow() {
  if (!workflowForm.value.name.trim()) {
    toast.error('请输入工作流名称');
    return;
  }
  creatingWorkflow.value = true;
  try {
    const wf = await CreateWorkflow({
      name: workflowForm.value.name.trim(),
      description: workflowForm.value.description.trim() || undefined,
      app_id: appId?.value ? Number(appId.value) : undefined,
      draft_definition: JSON.stringify({ nodes: [], edges: [] }),
    });
    toast.success('工作流已创建');
    createWorkflowOpen.value = false;
    bumpResourceLists();
    if (wf?.id) {
      // 可选：跳转编辑
    }
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '创建工作流失败');
  } finally {
    creatingWorkflow.value = false;
  }
}

async function submitCreatePlugin() {
  if (!pluginForm.value.name.trim()) {
    toast.error('请输入插件名称');
    return;
  }
  const tenantId = currentTenantId.value || info.value?.tenantId;
  if (!tenantId) {
    toast.error('缺少租户信息，请重新登录');
    return;
  }
  creatingPlugin.value = true;
  try {
    await RegisterPluginMeta({
      tenant_id: Number(tenantId),
      name: pluginForm.value.name.trim(),
      desc: pluginForm.value.description.trim() || pluginForm.value.name.trim(),
      project_id: appId?.value ? Number(appId.value) : undefined,
    });
    toast.success('插件已创建');
    createPluginOpen.value = false;
    bumpResourceLists();
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '创建插件失败');
  } finally {
    creatingPlugin.value = false;
  }
}

async function submitCreateDatabase() {
  if (!databaseForm.value.name.trim()) {
    toast.error('请输入数据库名称');
    return;
  }
  creatingDatabase.value = true;
  try {
    await CreateDatabase({
      name: databaseForm.value.name.trim(),
      table_desc: databaseForm.value.description.trim() || undefined,
      type: 'internal',
    });
    toast.success('数据库已创建');
    createDatabaseOpen.value = false;
    bumpResourceLists();
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '创建数据库失败');
  } finally {
    creatingDatabase.value = false;
  }
}

async function submitCreateKnowledge() {
  if (!knowledgeForm.value.name.trim()) {
    toast.error('请输入知识库名称');
    return;
  }
  creatingKnowledge.value = true;
  try {
    await CreateKnowledge({
      name: knowledgeForm.value.name.trim(),
      description: knowledgeForm.value.description.trim() || undefined,
    });
    toast.success('知识库已创建');
    createKnowledgeOpen.value = false;
    bumpResourceLists();
  } catch (e: unknown) {
    toast.error(e instanceof Error ? e.message : '创建知识库失败');
  } finally {
    creatingKnowledge.value = false;
  }
}

defineExpose({
  openCreateWorkflow,
  openCreatePlugin,
  openCreateDatabase,
  openCreateKnowledge,
});
</script>

<template>
  <Dialog v-model:open="createWorkflowOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>新建工作流</DialogTitle>
        <DialogDescription>创建一个新的工作流来定义应用的执行逻辑</DialogDescription>
      </DialogHeader>
      <div class="space-y-4 py-4">
        <div class="space-y-2">
          <Label>名称</Label>
          <Input v-model="workflowForm.name" placeholder="输入工作流名称" @keyup.enter="submitCreateWorkflow" />
        </div>
        <div class="space-y-2">
          <Label>描述</Label>
          <Input v-model="workflowForm.description" placeholder="输入描述（可选）" />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="createWorkflowOpen = false">取消</Button>
        <Button :disabled="creatingWorkflow" @click="submitCreateWorkflow">
          <Spinner v-if="creatingWorkflow" class="mr-1 h-4 w-4" />
          创建
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog v-model:open="createPluginOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>新建插件</DialogTitle>
        <DialogDescription>创建一个插件来扩展应用功能</DialogDescription>
      </DialogHeader>
      <div class="space-y-4 py-4">
        <div class="space-y-2">
          <Label>名称</Label>
          <Input v-model="pluginForm.name" placeholder="输入插件名称" />
        </div>
        <div class="space-y-2">
          <Label>类型</Label>
          <select
            v-model="pluginForm.type"
            class="flex h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm"
          >
            <option value="api">API 插件</option>
            <option value="function">函数插件</option>
          </select>
        </div>
        <div class="space-y-2">
          <Label>描述</Label>
          <Input v-model="pluginForm.description" placeholder="输入描述（可选）" />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="createPluginOpen = false">取消</Button>
        <Button :disabled="creatingPlugin" @click="submitCreatePlugin">
          <Spinner v-if="creatingPlugin" class="mr-1 h-4 w-4" />
          创建
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog v-model:open="createDatabaseOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>新建数据库</DialogTitle>
        <DialogDescription>创建一个数据库来存储应用数据</DialogDescription>
      </DialogHeader>
      <div class="space-y-4 py-4">
        <div class="space-y-2">
          <Label>名称</Label>
          <Input v-model="databaseForm.name" placeholder="输入数据库名称" />
        </div>
        <div class="space-y-2">
          <Label>描述</Label>
          <Input v-model="databaseForm.description" placeholder="输入描述（可选）" />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="createDatabaseOpen = false">取消</Button>
        <Button :disabled="creatingDatabase" @click="submitCreateDatabase">
          <Spinner v-if="creatingDatabase" class="mr-1 h-4 w-4" />
          创建
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>

  <Dialog v-model:open="createKnowledgeOpen">
    <DialogContent class="sm:max-w-md">
      <DialogHeader>
        <DialogTitle>新建知识库</DialogTitle>
        <DialogDescription>创建一个知识库来增强 AI 的知识范围</DialogDescription>
      </DialogHeader>
      <div class="space-y-4 py-4">
        <div class="space-y-2">
          <Label>名称</Label>
          <Input v-model="knowledgeForm.name" placeholder="输入知识库名称" />
        </div>
        <div class="space-y-2">
          <Label>类型</Label>
          <select
            v-model="knowledgeForm.type"
            class="flex h-10 w-full rounded-md border border-gray-200 bg-white px-3 text-sm"
          >
            <option value="text">文本</option>
            <option value="table">表格</option>
            <option value="image">图片</option>
          </select>
        </div>
        <div class="space-y-2">
          <Label>描述</Label>
          <Input v-model="knowledgeForm.description" placeholder="输入描述（可选）" />
        </div>
      </div>
      <DialogFooter>
        <Button variant="outline" @click="createKnowledgeOpen = false">取消</Button>
        <Button :disabled="creatingKnowledge" @click="submitCreateKnowledge">
          <Spinner v-if="creatingKnowledge" class="mr-1 h-4 w-4" />
          创建
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
