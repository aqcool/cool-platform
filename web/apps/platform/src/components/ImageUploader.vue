<script setup lang="ts">
import { ref } from 'vue';
import { toast } from 'vue-sonner';
import { uploadAsset, type AssetCategory } from '@cool/api/polaris/v1/asset';

const ALLOWED_MIME_TYPES = new Set([
  'image/png',
  'image/jpeg',
  'image/webp',
  'image/gif',
  'image/x-icon',
  'image/vnd.microsoft.icon',
]);

const props = withDefaults(
  defineProps<{
    modelValue?: string;
    category?: AssetCategory;
    maxSizeMb?: number;
    accept?: string;
    disabled?: boolean;
  }>(),
  {
    modelValue: '',
    category: 'logo',
    maxSizeMb: undefined,
    accept: 'image/png,image/jpeg,image/webp,image/gif,image/x-icon,.ico',
    disabled: false,
  }
);

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void;
  (e: 'uploaded', value: { key: string; url: string }): void;
}>();

const inputRef = ref<HTMLInputElement | null>(null);
const uploading = ref(false);

function triggerPick() {
  if (props.disabled || uploading.value) return;
  inputRef.value?.click();
}

async function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  target.value = '';
  if (!file) return;

  const limitMB = props.maxSizeMb ?? (props.category === 'avatar' ? 2 : 5);
  if (file.size > limitMB * 1024 * 1024) {
    toast.error(`图片大小不能超过 ${limitMB} MB`);
    return;
  }

  const ext = file.name.split('.').pop()?.toLowerCase() ?? '';
  if (file.type && !ALLOWED_MIME_TYPES.has(file.type) && ext !== 'ico') {
    toast.error('仅支持 PNG、JPG、WEBP、GIF、ICO 格式的图片');
    return;
  }

  uploading.value = true;
  try {
    const result = await uploadAsset(file, props.category, props.modelValue);
    emit('update:modelValue', result.url);
    emit('uploaded', result);
  } catch (error: any) {
    toast.error(error?.message || '图片上传失败');
  } finally {
    uploading.value = false;
  }
}
</script>

<template>
  <div class="inline-flex items-center" @click="triggerPick">
    <input
      ref="inputRef"
      type="file"
      :accept="accept"
      class="hidden"
      @change="handleFileChange"
    />
    <slot :uploading="uploading" :trigger="triggerPick" />
  </div>
</template>
