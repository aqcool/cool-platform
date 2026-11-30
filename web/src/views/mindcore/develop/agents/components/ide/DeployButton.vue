<script setup lang="ts">
import { Rocket, CheckCircle2 } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';

const props = defineProps<{
  loading?: boolean;
  hasPublished?: boolean;
}>();

const emit = defineEmits<{
  deploy: [];
}>();

function handleDeploy() {
  emit('deploy');
}
</script>

<template>
  <Button
    size="sm"
    :variant="hasPublished ? 'outline' : 'default'"
    :disabled="loading"
    class="gap-1.5"
    @click="handleDeploy"
  >
    <CheckCircle2 v-if="hasPublished" class="size-3 text-green-500" />
    <span>{{ hasPublished ? '更新发布' : '发布' }}</span>
  </Button>
</template>
