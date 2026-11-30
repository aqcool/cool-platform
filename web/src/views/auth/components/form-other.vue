<template>
  <div class="w-full">
    <div
      v-if="userStore.loginConfig?.register_enable === 1"
      class="mt-4 flex justify-end text-sm lg:hidden"
    >
      <a
        class="text-blue-600 cursor-pointer hover:underline"
        @click="updateActiveModule(moduleKey)"
      >
        {{ tag }}
      </a>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { useUserStore } from '@/store/modules/user';

const userStore = useUserStore();

interface Props {
  moduleKey: string;
  tag: string;
}

withDefaults(defineProps<Props>(), {
  moduleKey: 'register',
  tag: '注册账号',
});

const emit = defineEmits(['updateActiveModule']);

function updateActiveModule(key: string) {
  emit('updateActiveModule', key);
}
</script>
