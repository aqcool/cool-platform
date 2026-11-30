<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useRoute } from 'vue-router';
import { ChevronsUpDown, Check } from 'lucide-vue-next';
import { toast } from 'vue-sonner';
import { useUserStore } from '@/store/modules/user';
import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
import { useGlobSetting } from '@/composables/useGlobSetting';
import { generatorMenu } from '@/utils';
import { listTenants } from '@/api/core/v1/tenant';
import type { Tenant } from '@/api/types/core/v1/tenant';

import NavMain from '@/components/NavMain.vue';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarTrigger,
  useSidebar,
} from '@/components/ui/sidebar';

const props = withDefaults(
  defineProps<{
    variant?: 'sidebar' | 'inset' | 'floating';
    collapsible?: 'offcanvas' | 'icon' | 'none';
  }>(),
  {
    variant: 'inset',
    collapsible: 'offcanvas',
  }
);

const route = useRoute();
const userStore = useUserStore();
const asyncRouteStore = useAsyncRouteStore();
const globSetting = useGlobSetting();
const { currentTenantId } = storeToRefs(userStore);
const { isMobile, state } = useSidebar();

const isIconCollapsed = computed(() => state.value === 'collapsed');

const tenants = ref<Tenant[]>([]);
const loading = ref(false);

const projectName = computed(() => {
  const title = userStore.loginConfig?.projectName || globSetting.title;
  return title === '加载中' ? 'Cool Platform' : title || 'Cool Platform';
});

const currentTenant = computed(() => {
  return tenants.value.find(t => Number(t.id) === currentTenantId.value);
});

const showTenantSelector = computed(() => userStore.isSuperAdmin);

const headerTooltip = computed(() => {
  if (showTenantSelector.value && currentTenant.value?.name) {
    return `${projectName.value} · ${currentTenant.value.name}`;
  }
  return projectName.value;
});

async function loadTenants() {
  if (loading.value) return;
  loading.value = true;
  try {
    const response = await listTenants({ page: 1, page_size: 100 });
    tenants.value = response.items || [];
  } catch {
  } finally {
    loading.value = false;
  }
}

const switchingTenant = ref(false);

async function switchTenant(tenantId: number) {
  if (switchingTenant.value || tenantId === currentTenantId.value) return;
  switchingTenant.value = true;
  try {
    await userStore.switchTenant(tenantId);
    window.location.reload();
  } catch (error: any) {
    toast.error(error?.message || '切换租户失败');
  } finally {
    switchingTenant.value = false;
  }
}

onMounted(() => {
  if (showTenantSelector.value) {
    loadTenants()
  }
})

watch(showTenantSelector, (val) => {
  if (val && tenants.value.length === 0) {
    loadTenants()
  }
})

interface MenuItem {
  title: string;
  url: string;
  icon: any;
  isActive: boolean;
  items: Array<{ title: string; url: string }>;
}

function joinRoutePath(parentPath: string, path: string) {
  if (!parentPath) return path || '';
  if (!path) return parentPath;
  if (path.startsWith('/')) return path;
  return `${parentPath}/${path}`.replace('//', '/');
}

function findRouteByKey(routes: any[], targetKey: string, parentPath = ''): any {
  for (const routeRecord of routes) {
    const fullPath = joinRoutePath(parentPath, routeRecord.path);
    if (routeRecord.name === targetKey) return { ...routeRecord, path: fullPath };
    if (routeRecord.children) {
      const found = findRouteByKey(routeRecord.children, targetKey, fullPath);
      if (found) return found;
    }
  }
  return null;
}

function buildChildMenuItem(child: any): { title: string; url: string } {
  const matchedRoute = findRouteByKey(asyncRouteStore.getMenus, child.key);
  return {
    title: child.title || '未命名',
    url: matchedRoute?.path || child.key || '#',
  };
}

const navMain = computed<MenuItem[]>(() => {
  const menus = generatorMenu(asyncRouteStore.getMenus);

  return menus.map((menu: any) => {
    const matchedRoute = findRouteByKey(asyncRouteStore.getMenus, menu.key);
    const path = matchedRoute?.path || menu.key || '#';

    return {
      title: menu.title || '未命名',
      url: path,
      icon: menu.icon,
      isActive: route.path === path || route.path.startsWith(path + '/'),
      items: menu.children?.map(buildChildMenuItem) || [],
    };
  });
});
</script>

<template>
  <Sidebar v-bind="props">
    <SidebarHeader
      :class="cn(
        'flex h-[var(--header-height,3.25rem)] shrink-0 flex-col justify-center gap-0 !p-0',
        !isIconCollapsed && 'px-2 py-0',
      )"
    >
      <!-- 折叠态：与 NavMain 完全相同的 nav + mx-auto 结构 -->
      <nav v-if="isIconCollapsed" class="flex w-full flex-col px-2 py-1">
        <DropdownMenu v-if="showTenantSelector && tenants.length > 0">
          <DropdownMenuTrigger as-child>
            <Button
              variant="ghost"
              size="icon-lg"
              class="mx-auto hover:bg-sidebar-accent"
              :title="headerTooltip"
            >
              <img
                src="@/assets/images/logo.png"
                alt="App Logo"
                class="size-7 rounded-lg object-contain"
              />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent
            class="w-[--reka-dropdown-menu-trigger-width] min-w-56 rounded-lg"
            align="start"
            :side="isMobile ? 'bottom' : 'right'"
            :side-offset="4"
          >
            <DropdownMenuLabel class="text-xs text-muted-foreground">切换租户</DropdownMenuLabel>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              v-for="tenant in tenants"
              :key="tenant.id"
              class="gap-3 p-2"
              @click="switchTenant(Number(tenant.id))"
            >
              <div class="flex size-6 items-center justify-center rounded-md border bg-background">
                <img
                  v-if="tenant.logo"
                  :src="tenant.logo"
                  :alt="tenant.name"
                  class="size-4 rounded-sm object-contain"
                />
                <span v-else class="text-xs font-medium">{{ tenant.name?.charAt(0) }}</span>
              </div>
              <span class="flex-1 truncate">{{ tenant.name }}</span>
              <Check v-if="currentTenantId === Number(tenant.id)" class="size-4" />
            </DropdownMenuItem>
          </DropdownMenuContent>
        </DropdownMenu>
        <a
          v-else
          href="/"
          class="mx-auto flex h-10 w-10 items-center justify-center rounded-md transition-colors hover:bg-sidebar-accent/50"
          :title="headerTooltip"
        >
          <img
            src="@/assets/images/logo.png"
            alt="App Logo"
            class="size-7 rounded-lg object-contain"
          />
        </a>
      </nav>

      <SidebarMenu v-else>
        <SidebarMenuItem>
          <!-- 有租户权限时，Logo区域可切换租户 -->
          <DropdownMenu v-if="showTenantSelector && tenants.length > 0">
            <DropdownMenuTrigger as-child>
              <SidebarMenuButton
                size="lg"
                :tooltip="headerTooltip"
                class="border-0 outline-none focus-visible:ring-0 data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
              >
                <div class="flex size-8 shrink-0 items-center justify-center">
                  <img
                    src="@/assets/images/logo.png"
                    alt="App Logo"
                    class="size-7 rounded-lg object-contain"
                  />
                </div>
                <div class="grid min-w-0 flex-1 text-left text-sm leading-tight">
                  <span class="truncate font-semibold">{{ projectName }}</span>
                  <span class="truncate text-xs text-muted-foreground">{{ currentTenant?.name || '选择租户' }}</span>
                </div>
                <ChevronsUpDown class="ml-auto size-4" />
              </SidebarMenuButton>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              class="w-[--reka-dropdown-menu-trigger-width] min-w-56 rounded-lg"
              align="start"
              :side="isMobile ? 'bottom' : 'right'"
              :side-offset="4"
            >
              <DropdownMenuLabel class="text-xs text-muted-foreground">切换租户</DropdownMenuLabel>
              <DropdownMenuSeparator />
              <DropdownMenuItem
                v-for="tenant in tenants"
                :key="tenant.id"
                class="gap-3 p-2"
                @click="switchTenant(Number(tenant.id))"
              >
                <div class="flex size-6 items-center justify-center rounded-md border bg-background">
                  <img
                    v-if="tenant.logo"
                    :src="tenant.logo"
                    :alt="tenant.name"
                    class="size-4 rounded-sm object-contain"
                  />
                  <span v-else class="text-xs font-medium">{{ tenant.name?.charAt(0) }}</span>
                </div>
                <span class="flex-1 truncate">{{ tenant.name }}</span>
                <Check v-if="currentTenantId === Number(tenant.id)" class="size-4" />
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
          <!-- 无租户权限时，Logo区域只显示项目名称 -->
          <SidebarMenuButton v-else size="lg" as-child :tooltip="headerTooltip">
            <a
              href="/"
              class="flex h-12 items-center overflow-hidden whitespace-nowrap px-0 transition-all duration-300 ease-[cubic-bezier(0.2,0.8,0.2,1)] hover:bg-sidebar-accent/50 active:scale-[0.98]"
            >
              <div class="flex size-8 shrink-0 items-center justify-center">
                <img
                  src="@/assets/images/logo.png"
                  alt="App Logo"
                  class="size-7 rounded-lg object-contain"
                />
              </div>
              <div class="ml-3 grid min-w-0 flex-1 text-left text-sm leading-tight">
                <span class="truncate font-semibold">{{ projectName }}</span>
              </div>
            </a>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarHeader>

    <SidebarContent class="gap-0">
      <NavMain :items="navMain" />
    </SidebarContent>

    <SidebarFooter class="border-t border-sidebar-border/60">
      <SidebarTrigger class="h-8 w-8" />
    </SidebarFooter>
  </Sidebar>
</template>
