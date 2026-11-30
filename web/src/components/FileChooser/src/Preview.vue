<template>
  <Dialog v-model:open="showModal">
    <DialogContent class="max-w-[90vw] w-[90vw] h-[90vh] flex flex-col p-0 overflow-hidden">
      <div class="flex-1 flex items-center justify-center bg-black/90">
        <img :src="previewUrl" alt="预览" class="max-w-full max-h-full object-contain" />
      </div>
    </DialogContent>
  </Dialog>
</template>

<script setup lang="ts">
import { ref } from 'vue';
import { Dialog, DialogContent } from '@/components/ui/dialog';

const showModal = ref(false);
const previewUrl = ref('');

function openPreview(url: string) {
  showModal.value = true;
  previewUrl.value = url;
}

defineExpose({
  openPreview,
});
</script>

<style scoped lang="less"></style>
