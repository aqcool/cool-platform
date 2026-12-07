<script setup lang="ts">
import { ref, watch } from 'vue';
import { Upload, X, Bot } from 'lucide-vue-next';
import { Button } from '@cool/ui/components/ui/button';
import { toast } from 'vue-sonner';

const props = defineProps<{
  modelValue?: string;
}>();

const emit = defineEmits<{
  'update:modelValue': [value: string];
}>();

const fileInput = ref<HTMLInputElement | null>(null);
const previewUrl = ref(props.modelValue || '');

watch(
  () => props.modelValue,
  (value) => {
    previewUrl.value = value || '';
  }
);

function handleClick() {
  fileInput.value?.click();
}

function handleFileChange(event: Event) {
  const target = event.target as HTMLInputElement;
  const file = target.files?.[0];
  
  if (!file) return;

  // 检查文件类型
  if (!file.type.startsWith('image/')) {
    toast.error('请选择图片文件');
    return;
  }

  // 检查文件大小（限制 2MB）
  if (file.size > 2 * 1024 * 1024) {
    toast.error('图片大小不能超过 2MB');
    return;
  }

  // 创建预览 URL
  const reader = new FileReader();
  reader.onload = (e) => {
    const url = e.target?.result as string;
    previewUrl.value = url;
    emit('update:modelValue', url);
  };
  reader.readAsDataURL(file);
}

function handleRemove() {
  previewUrl.value = '';
  emit('update:modelValue', '');
  if (fileInput.value) {
    fileInput.value.value = '';
  }
}
</script>

<template>
  <div class="flex items-center gap-3">
    <!-- Preview -->
    <div class="relative">
      <div class="flex h-16 w-16 items-center justify-center rounded-xl bg-accent-soft text-pill-active-icon">
        <Bot v-if="!previewUrl" class="size-7" />
        <img
          v-else
          :src="previewUrl"
          alt="Avatar preview"
          class="h-full w-full rounded-xl object-cover"
        />
      </div>
      <Button
        v-if="previewUrl"
        variant="secondary"
        size="icon"
        class="absolute -bottom-1 -right-1 size-5 rounded-full"
        @click="handleRemove"
      >
        <X class="size-2.5" />
      </Button>
    </div>

    <!-- Upload Button -->
    <div class="flex-1">
      <input
        ref="fileInput"
        type="file"
        accept="image/*"
        class="hidden"
        @change="handleFileChange"
      />
      <Button
        variant="outline"
        size="sm"
        class="h-9 w-full gap-1.5 rounded-xl border-[var(--hairline)] bg-surface shadow-none hover:bg-surface-hover"
        @click="handleClick"
      >
        <Upload class="size-3.5" />
        上传头像
      </Button>
      <p class="mt-1 text-xs text-muted-foreground">支持 JPG、PNG，不超过 2MB</p>
    </div>
  </div>
</template>