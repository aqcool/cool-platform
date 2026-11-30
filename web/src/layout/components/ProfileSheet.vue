<script setup lang="ts">
import { computed } from "vue";
import { useRouter } from "vue-router";
import {
  HelpCircle,
  Home,
  AppWindow,
  LogOut,
  Pencil,
  Plus,
  Settings,
  User,
  X,
} from "lucide-vue-next";
import { Avatar, AvatarFallback, AvatarImage } from "@/components/ui/avatar";
import { Sheet, SheetClose, SheetContent, SheetHeader, SheetTitle } from "@/components/ui/sheet";
import { Button } from "@/components/ui/button";
import { useUserStore } from "@/store/modules/user";

const open = defineModel<boolean>("open", { default: false });

const emit = defineEmits<{
  logout: [];
}>();

const router = useRouter();
const userStore = useUserStore();

const user = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || "用户",
  email: userStore.info?.email || "user@company.com",
  avatar: userStore.info?.avatar || "",
  role: userStore.info?.roleName || "团队",
}));

const avatarFallback = computed(() => {
  const name = user.value.name;
  return name ? name.charAt(0).toUpperCase() : "U";
});

const teamMembers = [
  { name: "A", class: "bg-sky-200 text-sky-700" },
  { name: "B", class: "bg-violet-200 text-violet-700" },
  { name: "C", class: "bg-emerald-200 text-emerald-700" },
];

interface ProfileMenuItem {
  label: string;
  icon: typeof User;
  action: () => void;
  class?: string;
}

const accountItems: ProfileMenuItem[] = [
  {
    label: "工作空间",
    icon: AppWindow,
    action: () => {
      closeSheet();
      router.push("/workspace");
    },
  },
  {
    label: "查看资料",
    icon: User,
    action: () => navigate("account_settings"),
  },
  {
    label: "资源库",
    icon: Home,
    action: () => router.push("/mindcore/library"),
  },
];

const platformItems: ProfileMenuItem[] = [
  {
    label: "系统设置",
    icon: Settings,
    action: () => navigate("account_settings"),
  },
  {
    label: "帮助中心",
    icon: HelpCircle,
    action: () => closeSheet(),
  },
];

function closeSheet() {
  open.value = false;
}

function navigate(name: string) {
  closeSheet();
  router.push({ name });
}

function handleLogout() {
  closeSheet();
  emit("logout");
}
</script>

<template>
  <Sheet v-model:open="open">
    <SheetContent
      side="right"
      class="flex w-80 flex-col gap-0 border-border/60 p-0 sm:w-[336px] sm:max-w-[336px] [&>button.absolute]:hidden"
    >
      <SheetHeader class="sr-only">
        <SheetTitle>个人资料</SheetTitle>
      </SheetHeader>
      <SheetClose as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          class="absolute left-4 top-4 z-10 text-muted-foreground"
          aria-label="关闭个人资料"
        >
          <X />
        </Button>
      </SheetClose>

      <div class="flex h-full flex-col pt-8 sm:pt-10">
        <!-- Profile header -->
        <div class="flex flex-col items-center px-6 pb-6 text-center">
          <div class="relative mb-4">
            <Avatar class="h-24 w-24 border-4 border-background shadow-sm">
              <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
              <AvatarFallback class="text-2xl">{{ avatarFallback }}</AvatarFallback>
            </Avatar>
            <Button
              variant="secondary"
              size="icon-sm"
              class="absolute bottom-0 right-0 size-7 rounded-full border-2 border-background"
              aria-label="编辑头像"
              @click="navigate('account_settings')"
            >
              <Pencil />
            </Button>
          </div>

          <h2 class="text-lg font-bold tracking-tight">{{ user.name }}</h2>
          <p class="mt-0.5 text-sm text-muted-foreground">{{ user.email }}</p>

          <div class="mt-4 flex items-center gap-2">
            <Avatar
              v-for="member in teamMembers"
              :key="member.name"
              class="h-8 w-8 border-2 border-background"
            >
              <AvatarFallback :class="member.class" class="text-xs font-semibold">
                {{ member.name }}
              </AvatarFallback>
            </Avatar>
            <Button
              variant="outline"
              size="icon-sm"
              class="rounded-full border-dashed text-muted-foreground"
              aria-label="添加成员"
            >
              <Plus />
            </Button>
          </div>
        </div>

        <div class="mx-6 border-t border-dotted border-border" />

        <!-- Navigation -->
        <div class="flex-1 overflow-y-auto px-3 py-4 text-center">
          <div class="mb-5">
            <p class="mb-2 text-xs font-semibold text-muted-foreground">账户</p>
            <div class="space-y-1">
              <Button
                v-for="item in accountItems"
                :key="item.label"
                variant="ghost"
                class="w-full justify-center"
                @click="item.action"
              >
                <component :is="item.icon" class="text-muted-foreground" />
                <span>{{ item.label }}</span>
              </Button>
            </div>
          </div>

          <div>
            <p class="mb-2 text-xs font-semibold text-muted-foreground">平台</p>
            <div class="space-y-1">
              <Button
                v-for="item in platformItems"
                :key="item.label"
                variant="ghost"
                class="w-full justify-center"
                @click="item.action"
              >
                <component :is="item.icon" class="text-muted-foreground" />
                <span>{{ item.label }}</span>
              </Button>
            </div>
          </div>

          <div class="mt-2 space-y-1">
            <Button
              variant="ghost"
              class="w-full justify-center text-destructive hover:text-destructive"
              @click="handleLogout"
            >
              <LogOut />
              <span>退出登录</span>
            </Button>
          </div>
        </div>
      </div>
    </SheetContent>
  </Sheet>
</template>
