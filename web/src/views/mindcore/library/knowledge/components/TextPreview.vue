<template>
  <div class="w-full h-full bg-white p-6 overflow-auto">
    <Spinner v-if="loading" class="flex justify-center items-center h-full" />
    <div v-else-if="error" class="flex justify-center items-center h-full text-red-500">
      {{ error }}
    </div>
    <div v-else class="prose max-w-none whitespace-pre-wrap font-mono text-sm">
      {{ content }}
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue';
import axios from 'axios';
import { Spinner } from '@/components/ui/spinner';

const props = defineProps<{
  url: string;
}>();

const content = ref('');
const loading = ref(false);
const error = ref('');

const fetchContent = async () => {
  if (!props.url) return;
  loading.value = true;
  error.value = '';
  try {
    const res = await axios.get(props.url, { responseType: 'text' });
    content.value = res.data;
  } catch (e) {
    error.value = 'Failed to load text content.';
    console.error(e);
  } finally {
    loading.value = false;
  }
};

onMounted(fetchContent);

watch(() => props.url, fetchContent);
</script>
