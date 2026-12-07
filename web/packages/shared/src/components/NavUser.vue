<script setup lang="ts">
import { computed, inject, ref } from 'vue';
import { useI18n } from 'vue-i18n';
import { ArrowUpRight } from 'lucide-vue-next';
import { Avatar, AvatarFallback, AvatarImage } from '@cool/ui/components/ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@cool/ui/components/ui/dropdown-menu';
import { Popover, PopoverContent, PopoverTrigger } from '@cool/ui/components/ui/popover';
import { useUserStore } from '../store/modules/user';
import { useLogout } from '../composables/useLogout';
import { APP_LAYOUT_CONFIG_KEY, type LayoutMenuLink } from '../settings/appConfig';
import { KubaiMenuIcon } from './kubai-icons';

const props = withDefaults(
  defineProps<{
    variant?: 'sidebar' | 'header';
  }>(),
  {
    variant: 'header',
  }
);

const { t } = useI18n();
const userStore = useUserStore();
const { confirmLogout } = useLogout();
const layoutConfig = inject(APP_LAYOUT_CONFIG_KEY, {});

const profileOpen = ref(false);
const accountItems = computed(() => layoutConfig.accountMenuItems || []);
const platformItems = computed(() => layoutConfig.platformMenuItems || []);
const dropdownItems = computed(() => layoutConfig.userDropdownItems || []);

const user = computed(() => ({
  name: userStore.info?.realName || userStore.info?.username || t('common.userFallback'),
  subtitle: userStore.info?.email || userStore.info?.username || '',
  avatar: userStore.info?.avatar || '',
}));

const avatarFallback = computed(() => {
  const name = user.value.name;
  return name ? name.charAt(0).toUpperCase() : 'U';
});

function handleMenuAction(item: LayoutMenuLink) {
  profileOpen.value = false;
  item.action();
}

function handleLogout() {
  profileOpen.value = false;
  confirmLogout();
}
</script>

<template>
  <!-- Header 模式：紧凑圆头像 + 轻量弹出层 -->
  <Popover v-if="props.variant === 'header'" v-model:open="profileOpen">
    <PopoverTrigger as-child>
      <button
        type="button"
        class="flex h-8 w-8 shrink-0 items-center justify-center rounded-full p-0 transition-shadow hover:ring-2 hover:ring-[var(--hairline)]"
        :title="user.name"
        :aria-label="t('layout.header.openAccountMenu')"
      >
        <Avatar class="h-7 w-7 rounded-full">
          <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
          <AvatarFallback class="rounded-full bg-brand text-[11px] font-semibold text-brand-foreground">
            {{ avatarFallback }}
          </AvatarFallback>
        </Avatar>
      </button>
    </PopoverTrigger>

    <PopoverContent
      align="end"
      :side-offset="8"
      class="w-60 rounded-2xl border border-[var(--hairline)] bg-surface p-2 shadow-[var(--popover-shadow)]"
    >
      <div class="flex items-center gap-2.5 px-2 py-2">
        <Avatar class="h-9 w-9 shrink-0 rounded-full">
          <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
          <AvatarFallback class="rounded-full bg-brand text-xs font-semibold text-brand-foreground">
            {{ avatarFallback }}
          </AvatarFallback>
        </Avatar>
        <div class="min-w-0 flex-1 leading-tight">
          <div class="truncate text-[13px] font-semibold text-foreground">{{ user.name }}</div>
          <div v-if="user.subtitle" class="mt-0.5 truncate text-[11px] text-muted-foreground">
            {{ user.subtitle }}
          </div>
        </div>
      </div>

      <template v-if="accountItems.length > 0">
        <div class="my-1.5 border-t border-[var(--hairline)]" />
        <div v-if="platformItems.length > 0" class="px-2.5 py-1 text-[11px] font-medium text-eyebrow">
          {{ t('layout.header.accountGroup') }}
        </div>
        <div class="space-y-0.5">
          <button
            v-for="item in accountItems"
            :key="item.label"
            type="button"
            data-kubai-trigger
            class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs text-foreground transition-colors hover:bg-surface-hover"
            @click="handleMenuAction(item)"
          >
            <div class="flex min-w-0 items-center gap-2">
              <component
                :is="item.icon"
                :size="15"
                surface="surface"
                class="h-[15px] w-[15px] shrink-0 text-muted-foreground"
              />
              <span class="truncate">{{ item.label }}</span>
            </div>
            <ArrowUpRight v-if="item.external" class="h-3 w-3 shrink-0 text-eyebrow" />
          </button>
        </div>
      </template>

      <template v-if="platformItems.length > 0">
        <div class="my-1.5 border-t border-[var(--hairline)]" />
        <div class="px-2.5 py-1 text-[11px] font-medium text-eyebrow">{{ t('layout.header.platformGroup') }}</div>
        <div class="space-y-0.5">
          <button
            v-for="item in platformItems"
            :key="item.label"
            type="button"
            data-kubai-trigger
            class="flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs text-foreground transition-colors hover:bg-surface-hover"
            @click="handleMenuAction(item)"
          >
            <div class="flex min-w-0 items-center gap-2">
              <component
                :is="item.icon"
                :size="15"
                surface="surface"
                class="h-[15px] w-[15px] shrink-0 text-muted-foreground"
              />
              <span class="truncate">{{ item.label }}</span>
            </div>
            <ArrowUpRight v-if="item.external" class="h-3 w-3 shrink-0 text-eyebrow" />
          </button>
        </div>
      </template>

      <div class="my-1.5 border-t border-[var(--hairline)]" />
      <button
        type="button"
        data-kubai-trigger
        class="flex w-full items-center gap-2 rounded-xl px-2.5 py-2 text-left text-xs text-destructive transition-colors hover:bg-destructive/10"
        @click="handleLogout"
      >
        <KubaiMenuIcon name="log-out" :size="15" surface="surface" />
        <span>{{ t('layout.header.logout') }}</span>
      </button>
    </PopoverContent>
  </Popover>

  <!-- 兼容保留非 header 菜单形式 -->
  <DropdownMenu v-else>
    <DropdownMenuTrigger as-child>
      <button
        type="button"
        class="flex w-full items-center gap-2 rounded-xl px-2 py-1.5 text-left transition-colors hover:bg-surface-hover"
      >
        <Avatar class="h-8 w-8 rounded-full">
          <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
          <AvatarFallback class="rounded-full bg-brand text-xs font-semibold text-brand-foreground">
            {{ avatarFallback }}
          </AvatarFallback>
        </Avatar>
        <div class="grid min-w-0 flex-1 text-left text-sm leading-tight">
          <span class="truncate font-medium">{{ user.name }}</span>
          <span class="truncate text-xs text-muted-foreground">{{ user.subtitle }}</span>
        </div>
      </button>
    </DropdownMenuTrigger>
    <DropdownMenuContent class="min-w-56 rounded-xl" align="end" :side-offset="4">
      <DropdownMenuLabel class="p-0 font-normal">
        <div class="flex items-center gap-2 px-1 py-1.5 text-left text-sm">
          <Avatar class="h-8 w-8 rounded-full">
            <AvatarImage v-if="user.avatar" :src="user.avatar" :alt="user.name" />
            <AvatarFallback class="rounded-full bg-brand text-xs font-semibold text-brand-foreground">
              {{ avatarFallback }}
            </AvatarFallback>
          </Avatar>
          <div class="grid flex-1 text-left text-sm leading-tight">
            <span class="truncate font-semibold">{{ user.name }}</span>
            <span class="truncate text-xs text-muted-foreground">{{ user.subtitle }}</span>
          </div>
        </div>
      </DropdownMenuLabel>
      <template v-if="dropdownItems.length > 0">
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuItem
            v-for="item in dropdownItems"
            :key="item.label"
            data-kubai-trigger
            @click="item.action"
          >
            <component :is="item.icon" :size="15" surface="surface" />
            <span>{{ item.label }}</span>
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </template>
      <DropdownMenuSeparator />
      <DropdownMenuGroup>
        <DropdownMenuItem data-kubai-trigger class="text-red-600 focus:text-red-600" @click="confirmLogout">
          <KubaiMenuIcon name="log-out" :size="15" surface="surface" />
          <span>{{ t('layout.header.logout') }}</span>
        </DropdownMenuItem>
      </DropdownMenuGroup>
    </DropdownMenuContent>
  </DropdownMenu>
</template>
