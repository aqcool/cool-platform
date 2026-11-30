<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { Check, Search, Users } from 'lucide-vue-next';
import { Button } from '@/components/ui/button';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { ScrollArea } from '@/components/ui/scroll-area';
import { cn } from '@/lib/utils';
import { useImStore } from '@/store/modules/im';
import { useUserStore } from '@/store/modules/user';
import type { Account } from '@/api/types/core/v1/account';

const props = defineProps<{
  open: boolean;
}>();

const emit = defineEmits<{
  'update:open': [value: boolean];
  created: [];
}>();

const imStore = useImStore();
const userStore = useUserStore();
const searchQuery = ref('');
const selectedIds = ref<string[]>([]);
const groupName = ref('');
const isSubmitting = ref(false);

const accounts = computed(() => {
  return Array.from(imStore.accountDirectory.values());
});

const availableAccounts = computed(() => {
  const currentUserId = userStore.info?.id;
  return accounts.value.filter((account) => account.id !== currentUserId);
});

const filteredAccounts = computed(() => {
  if (!searchQuery.value.trim()) {
    return availableAccounts.value;
  }

  const keyword = searchQuery.value.toLowerCase();
  return availableAccounts.value.filter((account) => {
    return [account.real_name, account.username, account.email, account.mobile]
      .filter(Boolean)
      .some((item) => item.toLowerCase().includes(keyword));
  });
});

const selectedAccounts = computed(() => {
  return selectedIds.value
    .map((id) => availableAccounts.value.find((account) => account.id === id))
    .filter((account): account is Account => Boolean(account));
});

const isGroupConversation = computed(() => selectedIds.value.length > 1);

const canSubmit = computed(() => {
  if (selectedIds.value.length === 0 || isSubmitting.value) {
    return false;
  }

  if (!isGroupConversation.value) {
    return true;
  }

  return groupName.value.trim().length > 0;
});

watch(
  () => props.open,
  async (open) => {
    if (open) {
      await imStore.ensureAccountDirectory(true);
      return;
    }

    searchQuery.value = '';
    selectedIds.value = [];
    groupName.value = '';
    isSubmitting.value = false;
  }
);

function updateOpen(value: boolean) {
  emit('update:open', value);
}

function getAccountLabel(account: Account) {
  return account.real_name || account.name || account.username || `用户 ${account.id}`;
}

function getAccountMeta(account: Account) {
  return account.email || account.mobile || account.username;
}

function toggleAccount(accountId: string) {
  if (selectedIds.value.includes(accountId)) {
    selectedIds.value = selectedIds.value.filter((id) => id !== accountId);
    return;
  }

  selectedIds.value = [...selectedIds.value, accountId];
}

async function handleCreateConversation() {
  if (!canSubmit.value) {
    return;
  }

  isSubmitting.value = true;
  try {
    const conversation = await imStore.createNewConversation(
      isGroupConversation.value ? 2 : 1,
      groupName.value.trim(),
      selectedIds.value
    );
    await imStore.selectConversation(conversation);
    emit('created');
    emit('update:open', false);
  } finally {
    isSubmitting.value = false;
  }
}
</script>

<template>
  <Dialog :open="open" @update:open="updateOpen">
    <DialogContent class="gap-0 overflow-hidden p-0 sm:max-w-[560px]">
      <DialogHeader class="border-b bg-muted/30 px-6 py-5">
        <DialogTitle class="flex items-center gap-2 text-base">
          <Users class="h-4 w-4 text-primary" />
          新建会话
        </DialogTitle>
        <DialogDescription
          >选择联系人，单聊会直接建立，多人会话需要填写群聊名称。</DialogDescription
        >
      </DialogHeader>

      <div class="space-y-4 px-6 py-5">
        <div class="relative">
          <Search class="absolute left-3 top-1/2 h-4 w-4 -translate-y-1/2 text-muted-foreground" />
          <Input v-model="searchQuery" class="pl-9" placeholder="搜索姓名、用户名、邮箱或手机号" />
        </div>

        <div v-if="isGroupConversation" class="space-y-2">
          <label class="text-sm font-medium text-foreground">群聊名称</label>
          <Input v-model="groupName" placeholder="例如：产品交付小组" />
        </div>

        <div class="space-y-2">
          <div class="flex items-center justify-between text-xs text-muted-foreground">
            <span>已选 {{ selectedAccounts.length }} 人</span>
            <span v-if="selectedAccounts.length">再次点击可取消选择</span>
          </div>

          <ScrollArea class="h-[280px] rounded-lg border bg-background">
            <div class="p-2">
              <Button
                v-for="account in filteredAccounts"
                :key="account.id"
                variant="ghost"
                :class="
                  cn(
                    'h-auto w-full justify-start gap-3 px-3 py-2 text-left',
                    selectedIds.includes(account.id) ? 'bg-primary/10 text-primary' : ''
                  )
                "
                @click="toggleAccount(account.id)"
              >
                <div
                  class="flex h-10 w-10 items-center justify-center overflow-hidden rounded-full bg-muted"
                >
                  <img
                    v-if="account.avatar"
                    :src="account.avatar"
                    :alt="getAccountLabel(account)"
                    class="h-full w-full object-cover"
                  />
                  <span v-else class="text-sm font-semibold text-muted-foreground">
                    {{ getAccountLabel(account).slice(0, 1) }}
                  </span>
                </div>

                <div class="min-w-0 flex-1">
                  <div class="truncate text-sm font-medium text-foreground">
                    {{ getAccountLabel(account) }}
                  </div>
                  <div class="truncate text-xs text-muted-foreground">
                    {{ getAccountMeta(account) }}
                  </div>
                </div>

                <div
                  :class="
                    cn(
                      'flex h-5 w-5 items-center justify-center rounded-full border',
                      selectedIds.includes(account.id)
                        ? 'border-primary bg-primary text-primary-foreground'
                        : 'border-border bg-background'
                    )
                  "
                >
                  <Check v-if="selectedIds.includes(account.id)" class="h-3.5 w-3.5" />
                </div>
              </Button>

              <div
                v-if="filteredAccounts.length === 0"
                class="flex h-[220px] items-center justify-center text-sm text-muted-foreground"
              >
                没有找到匹配的联系人
              </div>
            </div>
          </ScrollArea>
        </div>
      </div>

      <DialogFooter class="border-t bg-muted/20 px-6 py-4">
        <Button variant="outline" @click="updateOpen(false)">取消</Button>
        <Button :disabled="!canSubmit" @click="handleCreateConversation">
          {{ isSubmitting ? '创建中...' : '创建并进入会话' }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
