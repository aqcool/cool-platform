<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useUserStore } from "@/store/modules/user";
import { ChevronsUpDown, AppWindow, LogOut, User } from "lucide-vue-next";

import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from "@/components/ui/sidebar";
import { useLogout } from "@/composables/useLogout";
import ProfileSheet from "@/layout/components/ProfileSheet.vue";

const props = withDefaults(
  defineProps<{
    variant?: "sidebar" | "header";
  }>(),
  {
    variant: "sidebar",
  }
);

const router = useRouter();
const userStore = useUserStore();
const { isMobile } = useSidebar();
const { confirmLogout } = useLogout();

const isHeader = computed(() => props.variant === "header");
const profileOpen = ref(false);

// 用户信息
const user = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || "用户",
  email: userStore.info?.email || "",
  avatar: userStore.info?.avatar || "",
}));

// 头像缩写
const avatarFallback = computed(() => {
  const name = user.value.name;
  return name ? name.charAt(0).toUpperCase() : "U";
});
</script>

<template>
  <!-- Header 模式：Sheet 侧栏 -->
  <template v-if="isHeader">
    <Button
      variant="ghost"
      class="h-10 max-sm:h-9 max-sm:w-9 max-sm:px-0 gap-2 rounded-xl px-2 hover:bg-muted/50"
      @click="profileOpen = true"
    >
      <Avatar class="h-8 w-8 shrink-0 rounded-lg max-sm:h-8 max-sm:w-8">
        <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
        <AvatarFallback class="rounded-lg text-xs">
          {{ avatarFallback }}
        </AvatarFallback>
      </Avatar>
      <div class="hidden min-w-0 text-left leading-tight sm:block">
        <span class="block truncate text-sm font-semibold">{{ user.name }}</span>
        <span class="block truncate text-xs text-muted-foreground">{{
          user.email || "未设置邮箱"
        }}</span>
      </div>
    </Button>

    <ProfileSheet v-model:open="profileOpen" @logout="confirmLogout" />
  </template>

  <!-- Sidebar 模式：原有样式 -->
  <SidebarMenu v-else>
    <SidebarMenuItem>
      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <SidebarMenuButton
            size="lg"
            class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
          >
            <Avatar class="h-8 w-8 rounded-lg">
              <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
              <AvatarFallback class="rounded-lg">
                {{ avatarFallback }}
              </AvatarFallback>
            </Avatar>
            <div class="grid flex-1 text-left text-sm leading-tight">
              <span class="truncate font-medium">{{ user.name }}</span>
              <span class="truncate text-xs">{{ user.email }}</span>
            </div>
            <ChevronsUpDown class="ml-auto size-4" />
          </SidebarMenuButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent
          class="w-(--reka-dropdown-menu-trigger-width) min-w-56 rounded-lg"
          :side="isMobile ? 'bottom' : 'top'"
          align="end"
          :side-offset="4"
        >
          <DropdownMenuLabel class="p-0 font-normal">
            <div class="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
              <Avatar class="h-8 w-8 rounded-lg">
                <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
                <AvatarFallback class="rounded-lg">
                  {{ avatarFallback }}
                </AvatarFallback>
              </Avatar>
              <div class="grid flex-1 text-left text-sm leading-tight">
                <span class="truncate font-semibold">{{ user.name }}</span>
                <span class="truncate text-xs">{{ user.email }}</span>
              </div>
            </div>
          </DropdownMenuLabel>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem @click="router.push('/workspace')">
              <AppWindow />
              <span>工作空间</span>
            </DropdownMenuItem>
            <DropdownMenuItem @click="router.push({ name: 'home_account' })">
              <User />
              <span>个人设置</span>
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator />
          <DropdownMenuGroup>
            <DropdownMenuItem @click="confirmLogout" class="text-red-600 focus:text-red-600">
              <LogOut />
              <span>退出登录</span>
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </SidebarMenuItem>
  </SidebarMenu>
</template>
