<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogContent class="!w-[560px] !max-w-[560px] p-0 overflow-hidden" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex flex-col h-[580px]">
        <!-- Header -->
        <DialogHeader class="shrink-0 px-6 py-4 border-b border-gray-100">
          <DialogTitle class="text-lg font-semibold">
            导入插件
          </DialogTitle>
        </DialogHeader>

        <!-- Tabs -->
        <div class="flex justify-center py-6">
          <Tabs v-model="activeTab" class="w-full max-w-[400px]">
            <TabsList class="w-full">
              <TabsTrigger value="file" class="flex-1">本地文件</TabsTrigger>
              <TabsTrigger value="url" class="flex-1">URL 和原始数据</TabsTrigger>
            </TabsList>
          </Tabs>
        </div>

        <!-- Content -->
        <div class="flex-1 px-6 pb-6 overflow-hidden">
          <!-- 本地文件上传 -->
          <div v-show="activeTab === 'file'" class="h-full">
            <div
              class="flex flex-col items-center justify-center h-full min-h-[380px] border-2 border-dashed border-gray-200 rounded-lg hover:border-primary/50 hover:bg-muted/30 transition-colors cursor-pointer"
              @click="triggerFileInput"
              @dragover.prevent="handleDragOver"
              @dragleave="handleDragLeave"
              @drop.prevent="handleDrop"
              :class="{ 'border-primary bg-primary/5': isDragging }"
            >
              <Upload class="h-12 w-12 text-muted-foreground mb-4" />
              <p class="text-sm font-medium text-foreground mb-2">点击或拖动文件到此处上传</p>
              <p class="text-xs text-muted-foreground text-center px-8">
                支持上传使用 OpenAPI，Swagger 或 Postman 集合协议的 JSON 或 YAML 文件。
                <a href="/open/docs/guides/import" target="_blank" class="text-primary hover:underline">查看详细信息</a>
              </p>
              <input
                ref="fileInputRef"
                type="file"
                accept=".json,.yaml,.yml"
                class="hidden"
                @change="handleFileSelect"
              />
            </div>
          </div>

          <!-- URL 和原始数据 -->
          <div v-show="activeTab === 'url'" class="h-full">
            <Textarea
              v-model="rawContent"
              placeholder="输入 cURL，command Swagger，openAPI 的原始内容，或指向它们的 URL"
              class="h-full min-h-[380px] resize-none text-sm"
              rows="17"
            />
          </div>
        </div>

        <!-- Footer -->
        <DialogFooter class="shrink-0 px-6 py-4 border-t border-gray-100 flex-row justify-end">
          <Button
            type="button"
            class="min-w-[100px]"
            :disabled="!canProceed"
            @click="handleNext"
          >
            下一步
          </Button>
        </DialogFooter>
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { storeToRefs } from 'pinia';
import { Dialog, DialogContent, DialogHeader, DialogTitle, DialogFooter } from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Upload } from 'lucide-vue-next';
import { useUserStore } from '@/store/modules/user';
import { Convert2OpenAPI, RegisterPlugin } from '@/api/mindcore/v1/plugin';

const router = useRouter();
const emit = defineEmits(['success']);
const userStore = useUserStore();
const { currentTenantId } = storeToRefs(userStore);

const showModal = ref(false);
const activeTab = ref<'file' | 'url'>('file');
const fileInputRef = ref<HTMLInputElement | null>(null);
const rawContent = ref('');
const selectedFile = ref<File | null>(null);
const isDragging = ref(false);

const canProceed = computed(() => {
  if (activeTab.value === 'file') {
    return selectedFile.value !== null;
  }
  return rawContent.value.trim().length > 0;
});

const bindProjectId = ref('');

function openModal(projectId?: string) {
  bindProjectId.value = projectId ?? '';
  showModal.value = true;
  activeTab.value = 'file';
  rawContent.value = '';
  selectedFile.value = null;
}

function closeForm() {
  showModal.value = false;
  rawContent.value = '';
  selectedFile.value = null;
}

function handleModalOpenChange(open: boolean) {
  if (!open) {
    closeForm();
  }
}

function triggerFileInput() {
  fileInputRef.value?.click();
}

function handleDragOver(event: DragEvent) {
  isDragging.value = true;
}

function handleDragLeave(event: DragEvent) {
  isDragging.value = false;
}

function handleDrop(event: DragEvent) {
  isDragging.value = false;
  const files = event.dataTransfer?.files;
  if (files && files.length > 0) {
    validateAndSetFile(files[0]);
  }
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement;
  const files = input.files;
  if (files && files.length > 0) {
    validateAndSetFile(files[0]);
  }
}

function validateAndSetFile(file: File) {
  const validExtensions = ['.json', '.yaml', '.yml'];
  const fileName = file.name.toLowerCase();
  const isValid = validExtensions.some(ext => fileName.endsWith(ext));

  if (!isValid) {
    toast.error('请上传 JSON 或 YAML 文件');
    return;
  }

  selectedFile.value = file;
  toast.success(`已选择文件: ${file.name}`);
}

async function handleNext() {
  if (!canProceed.value) return;

  let openapiContent = '';

  if (activeTab.value === 'file' && selectedFile.value) {
    // 读取文件内容
    try {
      openapiContent = await readFileContent(selectedFile.value);
    } catch (error) {
      toast.error('文件读取失败');
      return;
    }
  } else {
    openapiContent = rawContent.value.trim();
  }

  if (!openapiContent) {
    toast.error('请提供 OpenAPI 内容');
    return;
  }

  try {
    const converted = await Convert2OpenAPI({
      data: openapiContent,
      tenant_id: currentTenantId.value || 0,
    });
    const res = await RegisterPlugin({
      ai_plugin: converted.ai_plugin || '',
      openapi: converted.openapi || openapiContent,
      tenant_id: currentTenantId.value || 0,
      project_id: bindProjectId.value ? Number(bindProjectId.value) : undefined,
    });

    toast.success('插件导入成功');
    closeForm();
    emit('success');

    // 跳转到插件详情页
    if (res?.plugin_id) {
      router.push({
        path: '/mindcore/library/plugin',
        query: { id: String(res.plugin_id) },
      });
    }
  } catch (error: any) {
    console.error(error);
    toast.error(error?.message || '导入失败');
  }
}

function readFileContent(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader();
    reader.onload = (e) => resolve(e.target?.result as string);
    reader.onerror = () => reject(new Error('读取失败'));
    reader.readAsText(file);
  });
}

defineExpose({
  openModal,
});
</script>