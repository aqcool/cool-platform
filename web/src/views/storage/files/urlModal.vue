<template>
  <Dialog :open="isShowModal" @update:open="isShowModal = $event">
    <DialogContent class="sm:max-w-[600px]">
      <DialogHeader>
        <DialogTitle>链接转图片</DialogTitle>
      </DialogHeader>

      <Alert class="mb-6">
        <Info class="h-4 w-4" />
        <AlertTitle>提示</AlertTitle>
        <AlertDescription> 将外部图片链接下载并转存至平台的存储驱动中 </AlertDescription>
      </Alert>

      <div class="py-2">
        <FormField v-slot="{ componentField: _componentField }" name="url">
          <FormItem>
            <FormLabel>图片链接</FormLabel>
            <FormControl>
              <Textarea
                v-model="formParams.url"
                placeholder="请输入以 http:// 或 https:// 开头的图片链接"
                :rows="2"
                :autosize="{ minRows: 2, maxRows: 4 }"
              />
            </FormControl>
          </FormItem>
        </FormField>

        <FormField v-if="formParams.url" name="preview">
          <FormItem>
            <FormLabel>预览图片</FormLabel>
            <FormControl>
              <div
                class="w-full h-48 bg-muted/50 rounded-xl flex items-center justify-center border border-dashed border-border overflow-hidden relative group"
              >
                <img
                  v-if="formParams.url"
                  :src="formParams.url"
                  class="max-w-full max-h-full object-contain"
                  @error="($event.target as HTMLImageElement).src = fallbackSrc()"
                />
                <div v-else class="text-muted-foreground flex flex-col items-center">
                  <ImageIcon class="w-8 h-8 mb-2" />
                  <span>图片预览区域</span>
                </div>
              </div>
            </FormControl>
          </FormItem>
        </FormField>
      </div>

      <DialogFooter>
        <Button variant="outline" @click="closeForm">取消</Button>
        <Button :loading="formBtnLoading" @click="confirmForm" :disabled="!formParams.url">
          <CloudUpload class="w-4 h-4 mr-2" />
          开始上传
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogFooter,
} from '@/components/ui/dialog';
import { Button } from '@/components/ui/button';
import { Textarea } from '@/components/ui/textarea';
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert';
import { FormField, FormItem, FormLabel, FormControl } from '@/components/ui/form';
import { fallbackSrc } from '@/utils/hotgo';
import { CloudUpload, Image as ImageIcon, Info } from 'lucide-vue-next';
import { useStorageUpload } from '@/composables/useStorageUpload';

const emit = defineEmits(['reloadTable']);

const props = defineProps<{
  pid?: number;
}>();

const isShowModal = ref(false);
const formBtnLoading = ref(false);

const formParams = ref({
  url: '',
});

function reloadTable() {
  emit('reloadTable');
}

async function confirmForm(e?: Event) {
  if (e) e.preventDefault();
  if (!formParams.value.url) {
    toast.warning('请输入图片链接');
    return;
  }

  formBtnLoading.value = true;
  try {
    // 1. 从 URL 下载图片
    const response = await fetch(formParams.value.url);
    if (!response.ok) {
      throw new Error('下载图片失败');
    }

    const blob = await response.blob();
    // 2. 从 URL 提取文件名
    const urlParts = formParams.value.url.split('/');
    const fileName = urlParts[urlParts.length - 1].split('?')[0] || 'image.jpg';

    // 3. 创建 File 对象
    const file = new File([blob], fileName, { type: blob.type || 'image/jpeg' });

    // 4. 使用 Storage 服务上传
    const { uploadFile } = useStorageUpload({
      parentId: () => props.pid || 0,
      onSuccess: () => {
        toast.success('转存成功');
        reloadTable();
        closeForm();
      },
      onError: (_taskId, error) => {
        toast.error(`转存失败: ${error.message}`);
      },
    });

    await uploadFile(file);
  } catch (error) {
    console.error('转存失败:', error);
    toast.error(error instanceof Error ? error.message : '转存失败');
  } finally {
    formBtnLoading.value = false;
  }
}

function closeForm() {
  isShowModal.value = false;
}

function showModal() {
  isShowModal.value = true;
  formParams.value.url = '';
}

defineExpose({ showModal });
</script>
