<script setup lang="ts">
import { ref } from 'vue';
import { Layout, Plus, Trash2, Move, Settings } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';

interface UIComponent {
  id: string;
  type: 'input' | 'output' | 'button' | 'text' | 'image';
  name: string;
  props: Record<string, any>;
}

const components = ref<UIComponent[]>([]);
const selectedComponent = ref<string | null>(null);
const previewMode = ref(false);

function addComponent(type: UIComponent['type']) {
  const id = Date.now().toString();
  components.value.push({
    id,
    type,
    name: `${type}_${id}`,
    props: {},
  });
  selectedComponent.value = id;
}

function deleteComponent(id: string) {
  components.value = components.value.filter(c => c.id !== id);
  if (selectedComponent.value === id) {
    selectedComponent.value = null;
  }
}

function selectComponent(id: string) {
  selectedComponent.value = id;
}

const componentTypes: UIComponent['type'][] = ['input', 'output', 'button', 'text', 'image'];
</script>

<template>
  <div class="flex h-full">
    <!-- Left Panel: Component Library -->
    <div class="w-48 shrink-0 border-r bg-gray-50 p-3">
      <div class="mb-3 text-xs font-semibold text-gray-700">组件库</div>
      <div class="space-y-1">
        <Button
          v-for="type in componentTypes"
          :key="type"
          variant="ghost"
          size="sm"
          class="w-full justify-start gap-2 text-xs"
          @click="addComponent(type)"
        >
          <Plus class="size-3" />
          {{ type }}
        </Button>
      </div>
    </div>

    <!-- Center: Canvas -->
    <div class="flex-1 overflow-auto p-4">
      <div class="mb-3 flex items-center justify-between">
        <span class="text-xs font-semibold text-gray-700">画布</span>
        <Button
          variant="outline"
          size="sm"
          class="gap-1.5 text-xs"
          @click="previewMode = !previewMode"
        >
          <Layout class="size-3" />
          {{ previewMode ? '编辑' : '预览' }}
        </Button>
      </div>

      <!-- Canvas Area -->
      <div class="min-h-96 rounded-lg border bg-white p-4">
        <div v-if="components.length === 0" class="py-8 text-center text-xs text-gray-400">
          从左侧添加组件
        </div>
        <div v-else class="space-y-2">
          <div
            v-for="component in components"
            :key="component.id"
            :class="[
              'group relative rounded-lg border p-3 transition-colors',
              selectedComponent === component.id
                ? 'border-blue-500 bg-blue-50'
                : 'border-gray-200 hover:border-gray-300'
            ]"
            @click="selectComponent(component.id)"
          >
            <!-- Component Preview -->
            <div v-if="component.type === 'input'" class="text-xs text-gray-600">
              输入框: {{ component.name }}
            </div>
            <div v-else-if="component.type === 'output'" class="text-xs text-gray-600">
              输出框: {{ component.name }}
            </div>
            <div v-else-if="component.type === 'button'" class="text-xs text-gray-600">
              按钮: {{ component.name }}
            </div>
            <div v-else-if="component.type === 'text'" class="text-xs text-gray-600">
              文本: {{ component.name }}
            </div>
            <div v-else-if="component.type === 'image'" class="text-xs text-gray-600">
              图片: {{ component.name }}
            </div>

            <!-- Actions -->
            <div
              v-if="!previewMode"
              class="absolute right-2 top-2 flex gap-1 opacity-0 group-hover:opacity-100"
            >
              <Button variant="ghost" size="icon" class="size-5">
                <Move class="size-3" />
              </Button>
              <Button
                variant="ghost"
                size="icon"
                class="size-5 text-red-500"
                @click.stop="deleteComponent(component.id)"
              >
                <Trash2 class="size-3" />
              </Button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Right Panel: Properties -->
    <div v-if="selectedComponent && !previewMode" class="w-48 shrink-0 border-l bg-gray-50 p-3">
      <div class="mb-3 text-xs font-semibold text-gray-700">属性</div>
      <div class="space-y-2">
        <div class="space-y-1">
          <label class="text-xs text-gray-500">名称</label>
          <input
            type="text"
            class="w-full rounded border border-gray-200 px-2 py-1 text-xs"
            :value="components.find(c => c.id === selectedComponent)?.name"
          />
        </div>
        <div class="space-y-1">
          <label class="text-xs text-gray-500">类型</label>
          <input
            type="text"
            class="w-full rounded border border-gray-200 px-2 py-1 text-xs"
            :value="components.find(c => c.id === selectedComponent)?.type"
            disabled
          />
        </div>
      </div>
    </div>
  </div>
</template>