<template>
  <div class="h-screen w-full flex bg-slate-50 dark:bg-slate-900 overflow-hidden">
    <!-- 侧边栏 -->
    <aside
      class="w-65 h-full flex flex-col bg-white dark:bg-slate-800 border-r border-slate-200 dark:border-slate-700 relative"
    >
      <!-- Logo 区域 -->
      <div class="h-16 flex items-center px-6 border-b border-slate-100 dark:border-slate-700">
        <div class="flex items-center gap-3 overflow-hidden">
          <div class="h-9 w-9 rounded-xl bg-blue-600 flex items-center justify-center">
            <span class="text-white font-bold text-sm">A</span>
          </div>
          <h1 class="text-base font-semibold text-slate-800 dark:text-white tracking-tight"
            >ARC-GPT</h1
          >
        </div>
      </div>

      <!-- 新对话按钮 -->
      <div class="px-4 py-4">
        <Button
          class="w-full h-11 rounded-xl bg-blue-600 hover:bg-blue-700 text-white font-medium transition-all duration-200 hover:scale-[1.02] active:scale-[0.98]"
          @click="router.push('/mindcore/develop')"
        >
          <MessageSquare class="w-5 h-5 mr-2" />
          <span>项目开发</span>
        </Button>
      </div>

      <!-- 导航菜单 -->
      <nav class="flex-1 overflow-y-auto px-3" role="navigation" aria-label="主导航">
        <div class="flex flex-col gap-1">
          <!-- 我的记录（可展开） -->
          <div class="py-1">
            <button
              class="w-full flex items-center justify-between px-3 py-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700/50 cursor-pointer text-slate-600 dark:text-slate-300 transition-colors duration-150"
              @click="handleRecordsClick"
              :aria-expanded="isRecordsExpanded"
            >
              <div class="flex items-center gap-3">
                <FileText class="w-5 h-5" />
                <span class="font-medium">我的记录</span>
              </div>
              <ChevronUp
                class="w-4 h-4 transition-transform duration-200"
                :class="{ 'rotate-180': isRecordsExpanded }"
              />
            </button>

            <Transition
              enter-active-class="transition-all duration-200 ease-out"
              enter-from-class="opacity-0 -translate-y-1"
              enter-to-class="opacity-100 translate-y-0"
              leave-active-class="transition-all duration-150 ease-in"
              leave-from-class="opacity-100 translate-y-0"
              leave-to-class="opacity-0 -translate-y-1"
            >
              <div v-show="isRecordsExpanded" class="pl-4 mt-1" role="group">
                <button
                  class="w-full flex items-center gap-3 pl-3 pr-3 py-2.5 rounded-xl cursor-pointer font-medium transition-all duration-150"
                  :class="
                    currentView === 'records'
                      ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400'
                      : 'text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-700/50'
                  "
                  @click="currentView = 'records'"
                >
                  <Folder class="w-4 h-4" />
                  <span>默认文件夹</span>
                </button>
              </div>
            </Transition>
          </div>

          <!-- 其他菜单项 -->
          <button
            v-for="item in menuItems"
            :key="item.id"
            class="w-full flex items-center gap-3 px-3 py-2.5 rounded-xl cursor-pointer transition-all duration-150"
            :class="
              currentView === item.id
                ? 'bg-blue-50 dark:bg-blue-900/30 text-blue-600 dark:text-blue-400 font-medium'
                : 'text-slate-500 dark:text-slate-400 hover:bg-slate-100 dark:hover:bg-slate-700/50'
            "
            @click="currentView = item.id"
          >
            <component :is="item.icon" class="w-5 h-5" />
            <span>{{ item.label }}</span>
          </button>
        </div>
      </nav>

      <!-- 底部用户信息区域 -->
      <div class="p-4 border-t border-slate-100 dark:border-slate-700">
        <Popover>
          <PopoverTrigger as-child>
            <button
              class="w-full flex items-center gap-3 p-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700/50 cursor-pointer transition-colors duration-150"
            >
              <Avatar class="h-9 w-9 border-2 border-slate-200 dark:border-slate-600">
                <AvatarImage
                  :src="
                    userStore.info?.avatar ||
                    'https://07akioni.oss-cn-beijing.aliyuncs.com/07akioni.jpeg'
                  "
                  alt="用户头像"
                />
                <AvatarFallback class="bg-blue-100 text-blue-600 font-medium">U</AvatarFallback>
              </Avatar>
              <div class="flex-1 min-w-0 text-left">
                <div class="text-sm font-medium text-slate-700 dark:text-slate-200 truncate">
                  {{ userStore.info?.realName || userStore.info?.username || '用户' }}
                </div>
                <div class="text-xs text-slate-400 dark:text-slate-500">个人空间</div>
              </div>
              <ChevronDown class="w-4 h-4 text-slate-400" />
            </button>
          </PopoverTrigger>
          <PopoverContent
            class="w-60 p-2 rounded-xl border-slate-200 dark:border-slate-700 shadow-lg"
            align="start"
            :side="'top'"
          >
            <div class="flex flex-col gap-1">
              <button
                v-for="action in userActions"
                :key="action.label"
                class="flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-slate-100 dark:hover:bg-slate-700/50 cursor-pointer text-slate-700 dark:text-slate-200 transition-colors duration-150"
                @click="handleUserAction(action.action)"
              >
                <component :is="action.icon" class="w-[18px] h-[18px]" />
                <span>{{ action.label }}</span>
              </button>

              <Separator class="my-1" />

              <button
                class="flex items-center gap-3 px-3 py-2.5 rounded-xl hover:bg-red-50 dark:hover:bg-red-900/20 cursor-pointer text-red-600 dark:text-red-400 transition-colors duration-150"
                @click="handleLogout"
              >
                <LogOut class="w-[18px] h-[18px]" />
                <span>退出登录</span>
              </button>
            </div>
          </PopoverContent>
        </Popover>
      </div>
    </aside>

    <!-- 主要内容 -->
    <main class="flex-1 overflow-hidden">
      <DocumentList v-if="currentView === 'records'" />
      <EmptyState v-else :type="currentView" />
    </main>
  </div>
</template>

<script setup lang="ts">
import {
  Box,
  ChevronDown,
  ChevronUp,
  CirclePlus,
  FileText,
  Folder,
  LogOut,
  MessageSquare,
  Settings,
  Share2,
  Sparkles,
  Star,
  User,
} from 'lucide-vue-next';

import { ref, markRaw } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import { Button } from '@/components/ui/button';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Separator } from '@/components/ui/separator';
import { useConfirm } from '@/composables/useConfirm';
import { useUserStore } from '@/store/modules/user';
import DocumentList from './components/DocumentList.vue';
import EmptyState from './components/EmptyState.vue';

const router = useRouter();
const confirm = useConfirm();
const userStore = useUserStore();

const isRecordsExpanded = ref(true);
const currentView = ref('records');

const menuItems = [
  { id: 'agents', label: '我的智能体', icon: markRaw(Sparkles) },
  { id: 'favorites', label: '我的收藏', icon: markRaw(Star) },
  { id: 'shares', label: '我的分享', icon: markRaw(Share2) },
];

const userActions = [
  {
    label: '个人中心',
    icon: markRaw(User),
    action: '/apply/home/account',
  },
  {
    label: '后台管理',
    icon: markRaw(Settings),
    action: '/dashboard/console',
  },
  {
    label: '我的空间',
    icon: markRaw(CirclePlus),
    action: { name: 'MySpace' },
  },
];

const handleRecordsClick = () => {
  isRecordsExpanded.value = !isRecordsExpanded.value;
  if (currentView.value !== 'records') {
    currentView.value = 'records';
    isRecordsExpanded.value = true;
  }
};

const handleUserAction = (action: string | { name: string }) => {
  router.push(action);
};

async function handleLogout() {
  const result = await confirm.show({
    title: '退出确认',
    content: '您确定要退出登录吗？',
    confirmText: '确定退出',
    cancelText: '取消',
  });
  if (result) {
    userStore.logout().then(() => {
      toast.success('已成功退出登录');
      router.replace({ name: 'Login' });
    });
  }
}
</script>

<style scoped>
  /* 平滑滚动 */
  nav {
    scroll-behavior: smooth;
  }

  /* 自定义滚动条 */
  nav::-webkit-scrollbar {
    width: 4px;
  }
  nav::-webkit-scrollbar-track {
    background: transparent;
  }
  nav::-webkit-scrollbar-thumb {
    background-color: rgba(148, 163, 184, 0.3);
    border-radius: 2px;
  }
  nav::-webkit-scrollbar-thumb:hover {
    background-color: rgba(148, 163, 184, 0.5);
  }
</style>
