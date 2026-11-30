<template>
  <div class="p-4 bg-gray-50 dark:bg-gray-900 mt-auto flex-shrink-0">
    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <div
          class="flex items-center gap-3 p-2 rounded-lg hover:bg-gray-100 dark:hover:bg-gray-700 cursor-pointer transition-colors"
        >
          <Avatar>
            <AvatarImage
              v-if="userInfo?.avatar"
              :src="userInfo.avatar"
              :alt="userInfo?.realName || userInfo?.username || '用户'"
            />
            <AvatarFallback>
              {{
                !userInfo?.avatar && userInfo?.realName
                  ? userInfo.realName.charAt(0)
                  : ''
              }}
            </AvatarFallback>
          </Avatar>
          <div class="flex-1 min-w-0">
            <div class="text-sm font-medium text-gray-700 dark:text-gray-200 truncate">
              {{ userInfo?.realName || userInfo?.username || '用户' }}
            </div>
          </div>
        </div>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="w-48 z-50">
        <DropdownMenuItem @click="$emit('menu-select', 'account')">
          <User class="w-5 h-5 mr-2" />个人中心
        </DropdownMenuItem>
        <DropdownMenuItem @click="$emit('menu-select', 'console')">
          <Settings class="w-5 h-5 mr-2" />后台管理
        </DropdownMenuItem>
        <DropdownMenuItem @click="$emit('menu-select', 'myspace')">
          <CirclePlus class="w-5 h-5 mr-2" />我的空间
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem
          class="text-red-600 focus:text-red-600"
          @click="$emit('menu-select', 'logout')"
        >
          <LogOut class="w-5 h-5 mr-2" />退出登录
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>

<script setup lang="ts">
import {
  CirclePlus,
  LogOut,
  Settings,
  User,
} from 'lucide-vue-next';

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';

interface UserInfo {
  avatar?: string;
  realName?: string;
  username?: string;
}

defineProps<{
  userInfo?: UserInfo;
}>();

defineEmits<{
  'menu-select': [key: string];
}>();
</script>
