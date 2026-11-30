<script setup lang="ts">
import { computed } from 'vue';
import { Circle, MessageSquare, Users } from 'lucide-vue-next';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { ScrollArea } from '@/components/ui/scroll-area';
import { Separator } from '@/components/ui/separator';
import { useImStore } from '@/store/modules/im';
import { getDisplayName, getInitials } from './utils';

const imStore = useImStore();

const meta = computed(() => imStore.currentConversationMeta);
const participants = computed(() => imStore.currentConversationParticipants);

function getPresenceStatus(userId: string) {
  const presence = Array.from(imStore.presence.values()).find(
    (item) => String(item.user_id) === userId
  );
  return presence?.status === 'online' ? '在线' : '离线';
}
</script>

<template>
  <aside class="flex h-full min-h-0 flex-col bg-background">
    <template v-if="imStore.currentConversation && meta">
      <div class="px-5 py-5">
        <div class="flex items-center gap-3">
          <Avatar class="h-12 w-12 rounded-md">
            <AvatarImage v-if="meta.avatar" :src="meta.avatar" :alt="meta.title" />
            <AvatarFallback class="rounded-md">{{ getInitials(meta.title) }}</AvatarFallback>
          </Avatar>

          <div class="min-w-0">
            <div class="truncate text-sm font-semibold text-foreground">{{ meta.title }}</div>
            <div class="mt-1 flex items-center gap-2 text-xs text-muted-foreground">
              <Badge variant="secondary" class="h-5 rounded-md px-1.5 text-[11px]">
                {{ meta.type === 1 ? '单聊' : '群聊' }}
              </Badge>
              <span>{{ meta.memberCount }} 位成员</span>
            </div>
          </div>
        </div>
      </div>

      <Separator />

      <div class="grid grid-cols-2 gap-2 px-5 py-4">
        <div class="rounded-md border bg-muted/20 p-3">
          <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <MessageSquare class="h-3.5 w-3.5" />
            未读
          </div>
          <div class="mt-1 text-lg font-semibold text-foreground">{{ meta.unreadCount }}</div>
        </div>
        <div class="rounded-md border bg-muted/20 p-3">
          <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
            <Users class="h-3.5 w-3.5" />
            成员
          </div>
          <div class="mt-1 text-lg font-semibold text-foreground">{{ meta.memberCount }}</div>
        </div>
      </div>

      <Separator />

      <div class="px-5 py-3">
        <div class="text-xs font-medium text-muted-foreground">成员</div>
      </div>

      <ScrollArea class="min-h-0 flex-1">
        <div class="space-y-1 px-3 pb-4">
          <div
            v-for="member in participants"
            :key="member.id"
            class="flex items-center gap-3 rounded-md px-2 py-2 hover:bg-muted/60"
          >
            <Avatar class="h-8 w-8">
              <AvatarImage
                v-if="member.avatar"
                :src="member.avatar"
                :alt="getDisplayName(member)"
              />
              <AvatarFallback>{{ getInitials(getDisplayName(member)) }}</AvatarFallback>
            </Avatar>
            <div class="min-w-0 flex-1">
              <div class="truncate text-sm font-medium text-foreground">
                {{ getDisplayName(member) }}
              </div>
              <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
                <Circle
                  class="h-2 w-2 fill-current"
                  :class="
                    getPresenceStatus(member.id) === '在线'
                      ? 'text-emerald-500'
                      : 'text-muted-foreground/50'
                  "
                />
                {{ getPresenceStatus(member.id) }}
              </div>
            </div>
          </div>

          <div
            v-if="participants.length === 0"
            class="px-2 py-8 text-center text-xs text-muted-foreground"
          >
            成员信息加载中
          </div>
        </div>
      </ScrollArea>
    </template>

    <div
      v-else
      class="flex flex-1 items-center justify-center px-6 text-center text-sm text-muted-foreground"
    >
      选择会话后查看成员与状态
    </div>
  </aside>
</template>
