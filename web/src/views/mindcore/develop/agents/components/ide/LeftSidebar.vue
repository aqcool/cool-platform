<script setup lang="ts">
import { ref, inject, type ComputedRef } from 'vue';
import { ChevronLeft, Settings, Database, MessageSquare, Lightbulb, Puzzle, GitBranch, BookOpen } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Separator } from '@/components/ui/separator';
import { Label } from '@/components/ui/label';
import { Input } from '@/components/ui/input';
import { Textarea } from '@/components/ui/textarea';
import PluginSection from '../PluginSection.vue';
import WorkflowSection from '../WorkflowSection.vue';
import KnowledgeSection from '../KnowledgeSection.vue';
import DatabaseSection from '../DatabaseSection.vue';

const agentId = inject<ComputedRef<string>>('agentId');
const leftSidebarVisible = inject<ref<boolean>>('leftSidebarVisible');

const props = defineProps<{
  form: {
    name: string;
    description: string;
    system_prompt: string;
    plugin_config: string;
    database_config: string;
    knowledge_config: string;
    workflow_id: string;
  };
}>();

const emit = defineEmits<{
  'update:form': [value: typeof props.form];
}>();

const pluginSectionRef = ref<InstanceType<typeof PluginSection> | null>(null);
const workflowSectionRef = ref<InstanceType<typeof WorkflowSection> | null>(null);
const databaseSectionRef = ref<InstanceType<typeof DatabaseSection> | null>(null);
const knowledgeSectionRef = ref<InstanceType<typeof KnowledgeSection> | null>(null);

function toggleSidebar() {
  if (leftSidebarVisible) {
    leftSidebarVisible.value = !leftSidebarVisible.value;
  }
}
</script>

<template>
  <div class="flex h-full flex-col">
    <!-- Header (56px) -->
    <div class="flex h-14 shrink-0 items-center justify-between border-b border-gray-200 px-4">
      <span class="text-sm font-semibold text-gray-800">配置</span>
      <Button variant="ghost" size="icon" class="size-7 text-gray-400 hover:text-gray-600" @click="toggleSidebar">
        <ChevronLeft class="size-4" />
      </Button>
    </div>

    <!-- Content -->
    <div class="flex-1 overflow-y-auto p-4">
      <!-- 人设与提示词 -->
      <div class="mb-6">
        <h3 class="mb-3 text-sm font-semibold text-gray-800">人设与提示词</h3>
        <div class="space-y-3">
          <div class="space-y-1.5">
            <Label class="text-xs text-gray-500">名称</Label>
            <Input
              :value="form.name"
              placeholder="智能体名称"
              class="h-9"
              @input="emit('update:form', { ...form, name: ($event.target as HTMLInputElement).value })"
            />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-gray-500">描述</Label>
            <Input
              :value="form.description"
              placeholder="一句话描述智能体的功能"
              class="h-9"
              @input="emit('update:form', { ...form, description: ($event.target as HTMLInputElement).value })"
            />
          </div>
          <div class="space-y-1.5">
            <Label class="text-xs text-gray-500">系统提示词</Label>
            <Textarea
              :value="form.system_prompt"
              placeholder="定义智能体的角色、能力和行为约束..."
              class="min-h-32 resize-y text-xs"
              @input="emit('update:form', { ...form, system_prompt: ($event.target as HTMLTextAreaElement).value })"
            />
          </div>
        </div>
      </div>

      <Separator class="my-4" />

      <!-- 插件 -->
      <div class="mb-6">
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Puzzle class="size-4 text-purple-500" />
            <span class="text-sm font-semibold text-gray-800">插件</span>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 text-xs"
            @click="pluginSectionRef?.openDialog()"
          >
            添加
          </Button>
        </div>
        <PluginSection ref="pluginSectionRef" v-model="form.plugin_config" />
      </div>

      <!-- 数据库 -->
      <div class="mb-6">
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <Database class="size-4 text-amber-600" />
            <span class="text-sm font-semibold text-gray-800">数据库</span>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 text-xs"
            @click="databaseSectionRef?.openDialog()"
          >
            添加
          </Button>
        </div>
        <DatabaseSection ref="databaseSectionRef" v-model="form.database_config" />
      </div>

      <!-- 工作流 -->
      <div class="mb-6">
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <GitBranch class="size-4 text-blue-500" />
            <span class="text-sm font-semibold text-gray-800">工作流</span>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 text-xs"
            @click="workflowSectionRef?.openDialog()"
          >
            添加
          </Button>
        </div>
        <WorkflowSection
          ref="workflowSectionRef"
          :workflow-id="form.workflow_id"
          @select="(id) => emit('update:form', { ...form, workflow_id: id })"
          @clear="() => emit('update:form', { ...form, workflow_id: '' })"
        />
      </div>

      <!-- 知识库 -->
      <div class="mb-6">
        <div class="mb-3 flex items-center justify-between">
          <div class="flex items-center gap-2">
            <BookOpen class="size-4 text-green-500" />
            <span class="text-sm font-semibold text-gray-800">知识库</span>
          </div>
          <Button
            variant="outline"
            size="sm"
            class="h-7 gap-1 text-xs"
            @click="knowledgeSectionRef?.openDialog()"
          >
            添加
          </Button>
        </div>
        <KnowledgeSection ref="knowledgeSectionRef" v-model="form.knowledge_config" />
      </div>
    </div>
  </div>
</template>