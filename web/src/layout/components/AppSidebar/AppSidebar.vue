<script setup lang="ts">
import { computed, ref, onMounted, watch } from 'vue';
import { storeToRefs } from 'pinia';
import { useRoute } from 'vue-router';
import { ChevronsUpDown, Check } from 'lucide-vue-next';
import { useUserStore } from '@/store/modules/user';
import { useAsyncRouteStore } from '@/store/modules/asyncRoute';
import { useGlobSetting } from '@/composables/useGlobSetting';
import { generatorMenu } from '@/utils';
import { listTenants } from '@/api/core/v1/tenant';
import type { Tenant } from '@/api/shared/types/tenant';

import NavMain from '@/components/NavMain.vue';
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
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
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
const { isMobile } = useSidebar();

const tenants = ref<Tenant[]>([]);
const loading = ref(false);

const projectName = computed(() => {
  const title = userStore.loginConfig?.projectName || globSetting.title;
  return title === '加载中' ? 'Cool Platform' : title || 'Cool Platform';
});

const currentTenant = computed(() => {
  return tenants.value.find(t => Number(t.id) === currentTenantId.value);
});

const showTenantSelector = computed(() => {
  const permissions = userStore.getPermissions;
  return permissions.some(p => p.includes('tenant') || p === 'admin');
});

const headerTooltip = computed(() => {
  if (showTenantSelector.value && currentTenant.value?.name) {
    return `${projectName.value} · ${currentTenant.value.name}`;
  }
  return projectName.value;
});

async function loadTenants() {
  if (loading.value) return
  loading.value = true
  try {
    const response = await listTenants({ page: 1, page_size: 100 })
    tenants.value = response.items || []
  } catch (error) {
    console.error('Failed to load tenants:', error)
  } finally {
    loading.value = false
  }
}

function switchTenant(tenantId: number) {
  userStore.setCurrentTenantId(tenantId)
  window.location.reload()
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
    <SidebarHeader class="flex h-[var(--header-height,3.25rem)] shrink-0 flex-col justify-center gap-0 px-2 py-0">
      <SidebarMenu>
        <SidebarMenuItem>
          <!-- 有租户权限时，Logo区域可切换租户 -->
          <DropdownMenu v-if="showTenantSelector && tenants.length > 0">
            <DropdownMenuTrigger as-child>
              <SidebarMenuButton
                size="lg"
                :tooltip="headerTooltip"
                class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground border-0 outline-none focus-visible:ring-0 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:gap-0"
              >
                <div class="flex size-8 shrink-0 items-center justify-center">
                  <img
                    src="@/assets/images/logo.png"
                    alt="App Logo"
                    class="size-7 rounded-lg object-contain"
                  />
                </div>
                <div class="grid min-w-0 flex-1 text-left text-sm leading-tight group-data-[collapsible=icon]:hidden">
                  <span class="truncate font-semibold">{{ projectName }}</span>
                  <span class="truncate text-xs text-muted-foreground">{{ currentTenant?.name || '选择租户' }}</span>
                </div>
                <ChevronsUpDown class="ml-auto size-4 group-data-[collapsible=icon]:hidden" />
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
              class="flex h-12 items-center overflow-hidden whitespace-nowrap transition-all duration-300 ease-[cubic-bezier(0.2,0.8,0.2,1)] hover:bg-sidebar-accent/50 active:scale-[0.98] group-data-[collapsible=icon]:size-8 group-data-[collapsible=icon]:justify-center group-data-[collapsible=icon]:p-2"
            >
              <div class="flex size-8 shrink-0 items-center justify-center">
                <img
                  src="@/assets/images/logo.png"
                  alt="App Logo"
                  class="size-7 rounded-lg object-contain"
                />
              </div>
              <div class="grid min-w-0 flex-1 text-left text-sm leading-tight ml-3 group-data-[collapsible=icon]:hidden">
                <span class="truncate font-semibold">{{ projectName }}</span>
              </div>
            </a>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    </SidebarHeader>

    <SidebarContent>
      <NavMain :items="navMain" />
    </SidebarContent>
  </Sidebar>
</template>
