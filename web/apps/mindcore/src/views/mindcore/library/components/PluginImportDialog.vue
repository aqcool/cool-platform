<template>
  <Dialog :open="showModal" @update:open="handleModalOpenChange">
    <DialogContent class="!w-[600px] !max-w-[calc(100vw-32px)] gap-0 overflow-hidden border-[var(--hairline)] p-0" @interact-outside.prevent @pointer-down-outside.prevent>
      <div class="flex h-[580px] flex-col">
        <!-- Header -->
        <DialogHeader class="shrink-0 border-b border-[var(--hairline)] px-6 py-4 pr-12">
          <DialogTitle class="text-lg font-semibold tracking-tight text-foreground">
            导入工具契约
          </DialogTitle>
          <DialogDescription>
            上传 JSON 或 YAML 契约文件，或直接粘贴契约内容。
          </DialogDescription>
        </DialogHeader>

        <!-- Tabs -->
        <div class="border-b border-[var(--hairline)] px-6">
          <Tabs v-model="activeTab" class="w-full">
            <TabsList class="-mb-px h-10 w-full justify-start gap-6 rounded-none bg-transparent p-0">
              <TabsTrigger
                value="file"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                上传契约文件
              </TabsTrigger>
              <TabsTrigger
                value="url"
                class="h-full flex-none rounded-none border-0 border-b-2 border-transparent px-0 text-sm font-medium text-muted-foreground hover:text-foreground data-[state=active]:border-pill-active-icon! data-[state=active]:bg-transparent! data-[state=active]:text-pill-active-icon! data-[state=active]:shadow-none"
              >
                粘贴契约内容
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </div>

        <!-- Content -->
        <div class="flex-1 overflow-hidden px-6 py-5">
          <!-- 本地文件上传 -->
          <div v-show="activeTab === 'file'" class="h-full">
            <Button
              type="button"
              variant="outline"
              class="h-full min-h-[360px] w-full flex-col rounded-2xl border border-dashed border-[var(--hairline)] bg-canvas/45 shadow-none hover:border-pill-active-icon/50 hover:bg-surface-hover"
              @click="triggerFileInput"
              @dragover.prevent="handleDragOver"
              @dragleave="handleDragLeave"
              @drop.prevent="handleDrop"
              :class="{ 'border-pill-active-icon bg-accent-soft': isDragging }"
            >
              <Upload class="mb-4 size-10 text-muted-foreground" />
              <p class="mb-1.5 text-sm font-medium text-foreground">点击或拖动文件到此处上传</p>
              <p class="px-8 text-center text-xs text-muted-foreground">
                支持 JSON 或 YAML 文件
              </p>
            </Button>
            <input
              ref="fileInputRef"
              type="file"
              accept=".json,.yaml,.yml"
              class="hidden"
              @change="handleFileSelect"
            />
          </div>

          <!-- URL 和原始数据 -->
          <div v-show="activeTab === 'url'" class="h-full">
            <Textarea
              v-model="rawContent"
              placeholder="粘贴内容或输入契约 URL"
              class="h-full min-h-[360px] resize-none rounded-xl border-[var(--hairline)] bg-canvas/55 text-sm shadow-none focus-visible:bg-surface"
              rows="17"
            />
          </div>
        </div>

        <!-- Footer -->
        <DialogFooter class="shrink-0 flex-row justify-end border-t border-[var(--hairline)] bg-surface px-6 py-4">
          <Button
            type="button"
            class="h-9 min-w-[100px] rounded-xl shadow-sm"
            :disabled="!canProceed"
            @click="handleNext"
          >
            转换并导入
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@cool/ui/components/ui/dialog';
import { Button } from '@cool/ui/components/ui/button';
import { Textarea } from '@cool/ui/components/ui/textarea';
import { Tabs, TabsList, TabsTrigger } from '@cool/ui/components/ui/tabs';
import { Upload } from 'lucide-vue-next';
import { useUserStore } from '@cool/shared/store/modules/user';
import { Convert2OpenAPI, RegisterPlugin } from '@cool/api/mindcore/v1/plugin';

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

function openModal() {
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

function handleDragOver(_event: DragEvent) {
  isDragging.value = true;
}

function handleDragLeave(_event: DragEvent) {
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
    toast.error('请提供工具契约内容');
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
    });

    toast.success('工具契约已导入');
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
