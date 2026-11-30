<template>
  <div class="h-full flex flex-col w-[260px]">
    <!-- 1. 顶部 Header 区域 -->
    <div class="flex items-center justify-between h-16 px-5 pb-2">
      <div
        class="flex items-center gap-3 overflow-hidden cursor-pointer group"
        @click="$emit('logo-click')"
      >
        <div
          class="relative w-9 h-9 rounded-xl overflow-hidden shadow-sm group-hover:shadow-md transition-shadow duration-300"
        >
          <img src="@/assets/images/logo.png" alt="Logo" class="w-full h-full object-cover" />
        </div>
        <h2
          class="text-lg font-bold text-gray-800 dark:text-white truncate tracking-tight group-hover:text-primary transition-colors"
        >
          {{ projectName }}
        </h2>
      </div>
      <div class="flex items-center gap-1">
        <!-- 搜索按钮 -->
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                :class="[
                  'w-8 h-8 rounded-lg transition-all duration-200 active:scale-95',
                  isSearchMode
                    ? 'bg-blue-100 text-blue-600 dark:bg-blue-900/30 dark:text-blue-400'
                    : 'text-gray-500 hover:text-gray-900 dark:text-gray-400 dark:hover:text-white hover:bg-gray-200/50 dark:hover:bg-gray-700',
                ]"
                aria-label="搜索对话"
                @click="$emit('toggle-search')"
              >
                <Search class="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>搜索对话</p>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
        <!-- 侧边栏收起/展开按钮 -->
        <TooltipProvider>
          <Tooltip>
            <TooltipTrigger as-child>
              <Button
                variant="ghost"
                size="icon"
                class="w-8 h-8 text-gray-400 hover:text-gray-900 dark:hover:text-white hover:bg-gray-200/50 dark:hover:bg-gray-700 transition-colors"
                aria-label="收起侧边栏"
                @click="$emit('toggle-sidebar')"
              >
                <PanelRightClose v-if="!sidebarCollapsed" class="w-5 h-5" />
                <PanelRightOpen v-else class="w-5 h-5" />
              </Button>
            </TooltipTrigger>
            <TooltipContent>
              <p>{{ sidebarCollapsed ? '展开侧边栏' : '收起侧边栏' }}</p>
            </TooltipContent>
          </Tooltip>
        </TooltipProvider>
      </div>
    </div>

    <!-- 2. 新建对话按钮 / 搜索框区域 -->
    <SearchBar
      :is-search-mode="isSearchMode"
      @create-session="$emit('create-session')"
      @search="$emit('search', $event)"
      @close-search="$emit('close-search')"
    />

    <!-- 3. 会话列表标题 -->
    <div
      v-if="sessions.length > 0"
      class="px-6 py-2 flex items-center gap-3 flex-none flex-shrink-0"
    >
      <div class="h-px bg-gray-200 dark:bg-gray-700 flex-1"></div>
      <span
        class="text-[10px] font-bold text-gray-400 dark:text-gray-500 uppercase tracking-wider whitespace-nowrap"
      >
        最近对话
      </span>
      <div class="h-px bg-gray-200 dark:bg-gray-700 flex-1"></div>
    </div>

    <!-- 4. 会话列表 -->
    <SessionList
      :sessions="sessions"
      :current-session-id="currentSessionId"
      @session-click="$emit('session-click', $event)"
      @delete-session="$emit('delete-session', $event)"
    />

    <!-- 5. 底部用户信息区域 -->
    <UserMenu
      :user-info="userInfo"
      @menu-select="$emit('user-menu-select', $event)"
    />
  </div>
</template>

<script setup lang="ts">
import { Button } from '@/components/ui/button';
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip';
import { Search, PanelRightClose, PanelRightOpen } from 'lucide-vue-next';
import SearchBar from './SearchBar.vue';
import SessionList from './SessionList.vue';
import UserMenu from './UserMenu.vue';

interface Session {
  id: string | number;
  title: string;
  updatedAt: string;
}

interface UserInfo {
  avatar?: string;
  realName?: string;
  username?: string;
}

defineProps<{
  projectName?: string;
  sidebarCollapsed: boolean;
  isSearchMode: boolean;
  sessions: Session[];
  currentSessionId: string | number;
  userInfo?: UserInfo;
}>();

defineEmits<{
  'logo-click': [];
  'toggle-search': [];
  'toggle-sidebar': [];
  'create-session': [];
  'search': [keyword: string];
  'close-search': [];
  'session-click': [session: Session];
  'delete-session': [session: Session];
  'user-menu-select': [key: string];
}>();
</script>
