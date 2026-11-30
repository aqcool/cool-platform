<script setup lang="ts">
import { AlertTriangle, RefreshCw } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';

const props = defineProps<{
  error?: Error;
  onRetry?: () => void;
}>();

function handleRetry() {
  if (props.onRetry) {
    props.onRetry();
  } else {
    window.location.reload();
  }
}
</script>

<template>
  <div class="flex h-full flex-col items-center justify-center p-8">
    <div class="mb-4 rounded-full bg-red-100 p-4">
      <AlertTriangle class="size-8 text-red-500" />
    </div>
    <h3 class="mb-2 text-lg font-semibold text-gray-900">出错了</h3>
    <p v-if="error" class="mb-4 max-w-md text-center text-sm text-gray-500">
      {{ error.message || '发生了一个错误' }}
    </p>
    <p v-else class="mb-4 text-sm text-gray-500">发生了一个错误</p>
    <Button variant="outline" class="gap-2" @click="handleRetry">
      <RefreshCw class="size-4" />
      重试
    </Button>
  </div>
</template>
