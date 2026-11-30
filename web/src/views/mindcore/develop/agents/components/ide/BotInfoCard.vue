<script setup lang="ts">
import { ref } from 'vue';
import { Pencil, Bot, CheckCircle2, Users } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AvatarUpload from './AvatarUpload.vue';
import BotPublishStatus from './BotPublishStatus.vue';

const props = defineProps<{
  name: string;
  avatarUri?: string;
  description?: string;
  isReadonly?: boolean;
  hasPublished?: boolean;
  createdAt?: string;
}>();

const emit = defineEmits<{
  edit: [{ name: string; avatarUri: string }];
}>();

const editOpen = ref(false);
const editForm = ref({
  name: '',
  avatarUri: '',
});

function handleOpenEdit() {
  editForm.value = {
    name: props.name,
    avatarUri: props.avatarUri || '',
  };
  editOpen.value = true;
}

function handleSave() {
  emit('edit', editForm.value);
  editOpen.value = false;
}

function handleCancel() {
  editOpen.value = false;
}

function formatDate(dateStr?: string) {
  if (!dateStr) return '';
  const date = new Date(dateStr);
  return date.toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
  });
}
</script>

<template>
  <div class="flex items-center gap-2">
    <!-- Avatar with Publish Badge -->
    <Popover trigger="hover" position="bottom">
      <PopoverTrigger as-child>
        <div class="relative cursor-pointer">
          <div class="flex h-8 w-8 items-center justify-center rounded-lg bg-linear-to-br from-orange-400 to-amber-500 text-white">
            <Bot v-if="!avatarUri" class="size-4" />
            <img
              v-else
              :src="avatarUri"
              :alt="name"
              class="h-full w-full rounded-lg object-cover"
            />
          </div>
          <!-- Published Badge -->
          <div
            v-if="hasPublished"
            class="absolute -bottom-0.5 -right-0.5 flex h-3 w-3 items-center justify-center rounded-full border-2 border-white bg-white"
          >
            <CheckCircle2 class="size-2.5 text-green-500" />
          </div>
        </div>
      </PopoverTrigger>

      <!-- Hover Card (260px width) -->
      <PopoverContent class="w-65 p-4" align="start">
        <!-- Centered Avatar (48px) -->
        <div class="mb-6 flex items-center justify-center">
          <div class="flex h-12 w-12 items-center justify-center rounded-xl bg-linear-to-br from-orange-400 to-amber-500 text-white">
            <Bot v-if="!avatarUri" class="size-6" />
            <img
              v-else
              :src="avatarUri"
              :alt="name"
              class="h-full w-full rounded-xl object-cover"
            />
          </div>
        </div>
        
        <!-- Info Section -->
        <div class="flex flex-col items-center gap-2">
          <!-- Name -->
          <h3 class="text-lg font-medium text-gray-900">
            {{ name || '未命名智能体' }}
          </h3>
          
          <!-- Space Tag + Publish Status -->
          <div class="flex items-center gap-1">
            <div class="flex items-center gap-1 rounded bg-gray-100 px-1.5 py-0.5 text-xs text-gray-500">
              <Users class="size-3" />
              <span>个人空间</span>
            </div>
            <BotPublishStatus :has-published="hasPublished" />
          </div>
          
          <!-- Description (max 2 lines) -->
          <p
            v-if="description"
            class="line-clamp-2 text-center text-sm text-gray-600"
          >
            {{ description }}
          </p>
          
          <!-- Create Time -->
          <div v-if="createdAt" class="text-xs text-gray-400">
            创建时间：{{ formatDate(createdAt) }}
          </div>
        </div>
      </PopoverContent>
    </Popover>

    <!-- Name -->
    <h2 class="text-base font-medium leading-6 text-gray-900">
      {{ name || '未命名智能体' }}
    </h2>

    <!-- Edit Button -->
    <Button
      v-if="!isReadonly"
      variant="ghost"
      size="icon"
      class="size-7 text-gray-500 hover:bg-gray-100"
      @click="handleOpenEdit"
    >
      <Pencil class="size-3.5" />
    </Button>

    <!-- Edit Popover -->
    <Popover v-model:open="editOpen">
      <PopoverContent class="w-80" align="start">
        <div class="space-y-4">
          <div class="space-y-2">
            <Label class="text-xs text-gray-500">头像</Label>
            <AvatarUpload v-model="editForm.avatarUri" />
          </div>
          <div class="space-y-2">
            <Label class="text-xs text-gray-500">名称</Label>
            <Input v-model="editForm.name" placeholder="智能体名称" class="h-9" />
          </div>
          <div class="flex gap-2">
            <Button size="sm" class="flex-1" @click="handleSave">保存</Button>
            <Button size="sm" variant="outline" class="flex-1" @click="handleCancel">取消</Button>
          </div>
        </div>
      </PopoverContent>
    </Popover>
  </div>
</template>