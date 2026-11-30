<script setup lang="ts">
import { computed, ref } from "vue";
import { RouterLink, RouterView, useRoute, useRouter } from "vue-router";
import { AppWindow, FolderOpen, Home, LayoutDashboard, LogOut, Menu } from "lucide-vue-next";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Sheet,
  SheetContent,
  SheetDescription,
  SheetHeader,
  SheetTitle,
} from "@/components/ui/sheet";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useLogout } from "@/composables/useLogout";
import { useUserStore } from "@/store/modules/user";
import logoUrl from "@/assets/images/logo.png";

const route = useRoute();
const router = useRouter();
const userStore = useUserStore();
const { confirmLogout } = useLogout();
const mobileMenuOpen = ref(false);

const navigation = [
  { label: "首页", to: "/workspace", icon: Home, exact: true },
  { label: "应用中心", to: "/workspace/apps", icon: AppWindow, exact: false },
  { label: "我的空间", to: "/workspace/space", icon: FolderOpen, exact: false },
];

const user = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || "用户",
  avatar: userStore.info?.avatar || "",
}));
const avatarFallback = computed(() => user.value.name.charAt(0).toUpperCase() || "U");
const canOpenAdmin = computed(
  () => userStore.isMasterTenant || userStore.getPermissions.length > 0
);

function isActive(item: (typeof navigation)[number]) {
  return item.exact ? route.path === item.to : route.path.startsWith(item.to);
}

function openAdmin() {
  void router.push("/dashboard/workplace");
}

function closeMobileMenu() {
  mobileMenuOpen.value = false;
}
</script>

<template>
  <div class="flex h-dvh min-h-0 overflow-hidden bg-background text-foreground">
    <aside class="hidden w-16 shrink-0 flex-col items-center bg-muted/20 py-3 md:flex">
      <RouterLink to="/workspace" class="mb-4 flex size-10 items-center justify-center rounded-xl">
        <img :src="logoUrl" alt="Cool Platform" class="size-8 object-contain" />
      </RouterLink>

      <nav class="flex flex-1 flex-col items-center gap-2" aria-label="工作空间导航">
        <Tooltip v-for="item in navigation" :key="item.to">
          <TooltipTrigger as-child>
            <Button
              as-child
              size="icon"
              :variant="isActive(item) ? 'secondary' : 'ghost'"
              :aria-label="item.label"
            >
              <RouterLink :to="item.to">
                <component :is="item.icon" />
              </RouterLink>
            </Button>
          </TooltipTrigger>
          <TooltipContent side="right">{{ item.label }}</TooltipContent>
        </Tooltip>
      </nav>

      <DropdownMenu>
        <DropdownMenuTrigger as-child>
          <Button variant="ghost" size="icon" aria-label="用户菜单">
            <Avatar class="size-8 rounded-lg">
              <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
              <AvatarFallback class="rounded-lg text-xs">{{ avatarFallback }}</AvatarFallback>
            </Avatar>
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent side="right" align="end" class="w-44">
          <DropdownMenuGroup v-if="canOpenAdmin">
            <DropdownMenuItem @click="openAdmin">
              <LayoutDashboard />
              管理后台
            </DropdownMenuItem>
          </DropdownMenuGroup>
          <DropdownMenuSeparator v-if="canOpenAdmin" />
          <DropdownMenuGroup>
            <DropdownMenuItem variant="destructive" @click="confirmLogout">
              <LogOut />
              退出登录
            </DropdownMenuItem>
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </aside>

    <div class="flex min-w-0 flex-1 flex-col">
      <header
        class="flex h-12 shrink-0 items-center justify-between bg-background/95 px-3 backdrop-blur md:hidden"
      >
        <Button variant="ghost" size="icon-sm" aria-label="打开导航" @click="mobileMenuOpen = true">
          <Menu />
        </Button>
        <img :src="logoUrl" alt="Cool Platform" class="size-7 object-contain" />
        <DropdownMenu>
          <DropdownMenuTrigger as-child>
            <Button variant="ghost" size="icon-sm" aria-label="用户菜单">
              <Avatar class="size-7 rounded-lg">
                <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
                <AvatarFallback class="rounded-lg text-xs">{{ avatarFallback }}</AvatarFallback>
              </Avatar>
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" class="w-44">
            <DropdownMenuGroup v-if="canOpenAdmin">
              <DropdownMenuItem @click="openAdmin">
                <LayoutDashboard />
                管理后台
              </DropdownMenuItem>
            </DropdownMenuGroup>
            <DropdownMenuSeparator v-if="canOpenAdmin" />
            <DropdownMenuGroup>
              <DropdownMenuItem variant="destructive" @click="confirmLogout">
                <LogOut />
                退出登录
              </DropdownMenuItem>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </header>

      <main class="min-h-0 flex-1 overflow-hidden">
        <RouterView />
      </main>
    </div>

    <Sheet v-model:open="mobileMenuOpen">
      <SheetContent side="left" class="flex w-72 flex-col p-3">
        <SheetHeader class="px-2 py-2 text-left">
          <SheetTitle>工作空间</SheetTitle>
          <SheetDescription class="sr-only">工作空间导航与账户操作</SheetDescription>
        </SheetHeader>
        <nav class="mt-3 flex flex-col gap-1" aria-label="工作空间导航">
          <Button
            v-for="item in navigation"
            :key="item.to"
            as-child
            :variant="isActive(item) ? 'secondary' : 'ghost'"
            class="justify-start"
            @click="closeMobileMenu"
          >
            <RouterLink :to="item.to">
              <component :is="item.icon" data-icon="inline-start" />
              {{ item.label }}
            </RouterLink>
          </Button>
        </nav>
        <div class="mt-auto flex flex-col gap-1 pt-4">
          <Button v-if="canOpenAdmin" variant="ghost" class="justify-start" @click="openAdmin">
            <LayoutDashboard data-icon="inline-start" />
            管理后台
          </Button>
          <Button variant="ghost" class="justify-start" @click="confirmLogout">
            <LogOut data-icon="inline-start" />
            退出登录
          </Button>
        </div>
      </SheetContent>
    </Sheet>
  </div>
</template>
