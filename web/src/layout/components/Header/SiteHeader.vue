<script setup lang="ts">
import { computed, onMounted, onUnmounted, provide, ref, unref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { storeToRefs } from 'pinia'
import { toast } from 'vue-sonner'
import {
  Bell,
  Bot,
  ChevronLeft,
  ChevronRight,
  Globe,
  LogOut,
  Maximize,
  Minimize,
  RefreshCw,
  ShieldCheck,
  X,
} from 'lucide-vue-next'
import MessageBell from '../MessageBell.vue'
import NotificationBell from '../NotificationBell.vue'
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
  BreadcrumbPage,
  BreadcrumbSeparator,
} from '@/components/ui/breadcrumb'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { SidebarTrigger } from '@/components/ui/sidebar'
import Search from './Search.vue'
import ThemeSetting from '@/components/ThemeSetting.vue'
import NavUser from '@/components/NavUser.vue'
import { useDesignSetting } from '@/composables/useDesignSetting'
import { useProjectSetting } from '@/composables/useProjectSetting'
import { useGo } from '@/composables/usePage'
import { PageEnum } from '@/enums/pageEnum'
import { useI18nStore, availableLocales } from '@/store/modules/i18n'
import { TABS_ROUTES } from '@/store/mutation-types'
import { useTabsViewStore } from '@/store/modules/tabsView'
import type { RouteItem } from '@/store/modules/tabsView'
import { useUserStore } from '@/store/modules/user'
import { storage } from '@/utils/storage'
import { useTabsContextMenu } from '@/composables/useTabsContextMenu'
import { useTabsOperations } from '@/composables/useTabsOperations'
import { useTabsScroll } from '@/composables/useTabsScroll'
import { getLucideIconComponent } from '@/utils/icons'

interface LocaleOption {
  key: string
  label: string
  abbr: string
  color: string
}

interface BreadcrumbRoute {
  name?: string
  key?: string
  meta?: {
    title?: string
    icon?: unknown
  }
  children?: BreadcrumbRoute[]
  label?: string
}

const route = useRoute()
const router = useRouter()
const i18nStore = useI18nStore()
const userStore = useUserStore()
const tabsViewStore = useTabsViewStore()
const go = useGo()
const { getDarkTheme } = useDesignSetting()
const { getHeaderSetting, getCrumbsSetting, getMultiTabsSetting } = useProjectSetting()

const isMultiTabs = computed(() => unref(getMultiTabsSetting).show)
const isFullscreen = ref(false)

const headerSetting = computed(() => getHeaderSetting.value)
const crumbsSetting = computed(() => getCrumbsSetting.value)
const locale = computed(() => i18nStore.getLocale())
const showLocaleSwitch = computed(() => Boolean(userStore.loginConfig?.i18n_switch))
const userDisplayName = computed(() => userStore.realName || userStore.username || 'Administrator')
const userRoleLabel = computed(() => userStore.info?.roleName || 'Workspace Admin')
const userAvatar = computed(() => userStore.avatar || '')

const {
  navScroll,
  navWrap,
  scrollable,
  scrollPrev,
  scrollNext,
  updateNavScroll,
  observeResize,
} = useTabsScroll()

const {
  dropdownX,
  dropdownY,
  showContextMenu,
  contextMenuOptions,
  handleContextMenu,
  closeContextMenu,
} = useTabsContextMenu()

const {
  getSimpleRoute,
  removeTab,
  reloadPage,
  closeOther,
  closeAll,
  dropdownMenuOptions,
} = useTabsOperations()

const { tabsList } = storeToRefs(tabsViewStore)
const activeKey = ref(route.fullPath)

const tabBaseClass = computed(() => {
  if (getDarkTheme.value) {
    return 'border-transparent bg-transparent text-muted-foreground hover:bg-muted/60 hover:text-foreground'
  }
  return 'border-transparent bg-transparent text-muted-foreground hover:bg-muted/60 hover:text-foreground'
})

const activeTabClass = computed(() => {
  if (getDarkTheme.value) {
    return 'border-border bg-background text-foreground'
  }
  return 'border-border bg-background text-foreground'
})

const whiteList = new Set<string>([
  PageEnum.BASE_LOGIN_NAME,
  PageEnum.REDIRECT_NAME,
  `${PageEnum.REDIRECT_NAME}Son`,
  PageEnum.ERROR_PAGE_NAME,
])

let cacheRoutes: RouteItem[] = []
const simpleRoute = getSimpleRoute(route)
try {
  const routesStr = storage.get(TABS_ROUTES) as string | null | undefined
  cacheRoutes = routesStr ? JSON.parse(routesStr) : [simpleRoute]
} catch {
  cacheRoutes = [simpleRoute]
}

const routes = router.getRoutes()
cacheRoutes.forEach((cacheRoute) => {
  const matchedRoute = routes.find((item) => item.path === cacheRoute.path)
  if (matchedRoute) {
    cacheRoute.meta = matchedRoute.meta || cacheRoute.meta
    cacheRoute.name = (matchedRoute.name || cacheRoute.name) as string
  }
})

tabsViewStore.initTabs(cacheRoutes)

watch(
  () => route.fullPath,
  (to) => {
    if (whiteList.has(route.name as string)) return
    activeKey.value = to
    tabsViewStore.addTabs(getSimpleRoute(route))
    updateNavScroll(activeKey.value, true)
  },
  { immediate: true }
)

const handleBeforeUnload = () => {
  storage.set(TABS_ROUTES, JSON.stringify(tabsList.value))
}
window.addEventListener('beforeunload', handleBeforeUnload)

onUnmounted(() => {
  window.removeEventListener('beforeunload', handleBeforeUnload)
})

watch(
  () => tabsViewStore.signal,
  (key) => {
    if (key !== '') {
      closeHandleSelect(key)
      tabsViewStore.closeSignal('')
    }
  }
)

provide('reloadPage', reloadPage)

function updateActiveKey(key: string) {
  activeKey.value = key
}

function goPage(tab: RouteItem) {
  if (tab.fullPath === route.fullPath) return
  activeKey.value = tab.fullPath
  go(tab.fullPath, true)
}

function closeTabItem(tab: RouteItem) {
  const routeInfo = tabsList.value.find((item) => item.fullPath === tab.fullPath)
  if (!routeInfo) return
  removeTab(routeInfo, activeKey.value, updateActiveKey)
  updateNavScroll(activeKey.value, false)
}

function handleMenuClick(key: string, event: MouseEvent) {
  event.stopPropagation()
  closeContextMenu()
  const targetRoute = tabsList.value.find((item) => item.fullPath === activeKey.value)
  if (targetRoute) {
    handleTabOperation(key, targetRoute)
  }
}

function handleTabOperation(key: string, targetRoute: RouteItem) {
  switch (key) {
    case '1':
      reloadPage()
      break
    case '2':
      removeTab(targetRoute, activeKey.value, updateActiveKey)
      break
    case '3':
      closeOther(targetRoute, updateActiveKey)
      break
    case '4':
      closeAll()
      updateActiveKey(PageEnum.BASE_HOME)
      break
  }
  updateNavScroll(activeKey.value, false)
}

function closeHandleSelect(key: string) {
  const targetRoute = tabsList.value.find((item) => item.fullPath === activeKey.value)
  if (targetRoute) {
    handleTabOperation(key, targetRoute)
  }
}

let cleanupResizeObserver: (() => void) | null = null

const handleFullscreenChange = () => {
  isFullscreen.value = document.fullscreenElement !== null;
};

onMounted(() => {
  document.addEventListener('fullscreenchange', handleFullscreenChange);
  cleanupResizeObserver = observeResize(() => {
    updateNavScroll(activeKey.value, true)
  })
})

onUnmounted(() => {
  document.removeEventListener('fullscreenchange', handleFullscreenChange);
  if (cleanupResizeObserver) {
    cleanupResizeObserver()
  }
})

const generator = (routerMap: any[]) => {
  return routerMap.map((item: any) => {
    const currentMenu = {
      ...item,
      label: item.meta?.title,
      key: item.name,
      disabled: item.path === '/',
      meta: {
        ...item.meta,
        // 将字符串图标转换为 Vue 组件
        icon: typeof item.meta?.icon === 'string' 
          ? getLucideIconComponent(item.meta.icon || '')
          : item.meta?.icon,
      },
    }
    if (item.children && item.children.length > 0) {
      currentMenu.children = generator(item.children)
    }
    return currentMenu
  })
}

const breadcrumbList = computed(() => generator(route.matched))

function toggleFullScreen() {
  if (!document.fullscreenElement) {
    document.documentElement.requestFullscreen()
    return
  }
  if (document.exitFullscreen) {
    document.exitFullscreen()
  }
}

function openChat() {
  router.push('/mindcore/develop')
}

function localeSelect(key: string) {
  i18nStore.setLocale(key)
  toast.success('切换成功')
  setTimeout(() => {
    location.reload()
  }, 800)
}
</script>

<template>
  <header class="flex shrink-0 flex-col">
    <div class="rounded-xl bg-background">
      <div class="flex h-[var(--header-height,3.25rem)] items-center gap-3 px-3 sm:px-4">
        <div class="flex min-w-0 items-center gap-3">
          <div class="flex items-center gap-2">
            <SidebarTrigger class="h-8 w-8 rounded-md text-foreground" />
          </div>

          <div v-if="crumbsSetting.show" class="hidden min-w-0 lg:block">
            <Breadcrumb>
              <BreadcrumbList class="flex-nowrap">
                <template v-for="(routeItem, index) in breadcrumbList" :key="routeItem.name || routeItem.key || index">
                  <BreadcrumbItem class="shrink-0">
                    <BreadcrumbPage
                      class="inline-flex items-center gap-1.5 rounded-md px-2 py-1 text-foreground"
                    >
                      <component
                        :is="routeItem.meta?.icon"
                        v-if="crumbsSetting.showIcon && routeItem.meta?.icon"
                        class="h-3.5 w-3.5 text-muted-foreground"
                      />
                      <span>{{ routeItem.meta?.title }}</span>
                    </BreadcrumbPage>
                  </BreadcrumbItem>
                  <BreadcrumbSeparator v-if="index < breadcrumbList.length - 1" class="shrink-0" />
                </template>
              </BreadcrumbList>
            </Breadcrumb>
          </div>

          <!-- 当面包屑隐藏时，显示搜索框 -->
          <div v-else class="hidden min-w-0 lg:block">
            <Search variant="input" />
          </div>
        </div>

        <div class="ml-auto flex items-center gap-2">
          <div v-if="crumbsSetting.show" class="hidden md:block">
            <Search variant="input" />
          </div>

          <div class="hidden items-center gap-1 md:flex">
            <TooltipProvider v-if="headerSetting.isReload">
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 rounded-md text-foreground" @click="reloadPage">
                    <RefreshCw class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>刷新页面</TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button variant="ghost" size="icon" class="h-8 w-8 rounded-md text-foreground" @click="openChat">
                    <Bot class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>AI 助手</TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <MessageBell />
            <NotificationBell />

            <TooltipProvider>
              <Tooltip>
                <TooltipTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon"
                    class="hidden h-8 w-8 rounded-md text-foreground lg:inline-flex"
                    @click="toggleFullScreen"
                  >
                    <Maximize v-if="!isFullscreen" class="h-4 w-4" />
                    <Minimize v-else class="h-4 w-4" />
                  </Button>
                </TooltipTrigger>
                <TooltipContent>{{ isFullscreen ? '退出全屏' : '全屏显示' }}</TooltipContent>
              </Tooltip>
            </TooltipProvider>

            <DropdownMenu v-if="showLocaleSwitch">
              <TooltipProvider>
                <Tooltip>
                  <TooltipTrigger as-child>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon" class="h-8 w-8 rounded-md text-foreground">
                        <Globe class="h-4 w-4" />
                      </Button>
                    </DropdownMenuTrigger>
                  </TooltipTrigger>
                  <TooltipContent>切换语言</TooltipContent>
                </Tooltip>
              </TooltipProvider>
              <DropdownMenuContent align="end" class="z-50 w-48">
                <DropdownMenuLabel>语言</DropdownMenuLabel>
                <DropdownMenuSeparator />
                <DropdownMenuRadioGroup :model-value="locale" @update:model-value="localeSelect($event)">
                  <DropdownMenuRadioItem
                    v-for="item in availableLocales"
                    :key="item.key"
                    :value="item.key"
                    class="gap-3"
                  >
                    <span
                      class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-full text-[10px] font-semibold text-white"
                      :style="{ backgroundColor: item.color }"
                    >
                      {{ item.abbr }}
                    </span>
                    <span>{{ item.label }}</span>
                  </DropdownMenuRadioItem>
                </DropdownMenuRadioGroup>
              </DropdownMenuContent>
            </DropdownMenu>
            <ThemeSetting />
            <NavUser variant="header" />
          </div>
        </div>
      </div>
    </div>

    <div v-if="isMultiTabs" class="pb-3">
      <div class="rounded-xl bg-background px-2 py-1.5">
        <div class="flex min-w-full max-w-full items-center gap-2">
          <div
            ref="navWrap"
            class="relative flex-1 overflow-hidden"
            :class="{ 'px-8': scrollable }"
          >
          <button
            type="button"
            class="absolute left-0 top-1/2 z-10 flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded-md bg-background transition hover:bg-muted"
            :class="{ hidden: !scrollable }"
            aria-label="向左滚动标签栏"
            @click="scrollPrev"
          >
            <ChevronLeft class="h-4 w-4" aria-hidden="true" />
          </button>

          <button
            type="button"
            class="absolute right-0 top-1/2 z-10 flex h-7 w-7 -translate-y-1/2 items-center justify-center rounded-md bg-background transition hover:bg-muted"
            :class="{ hidden: !scrollable }"
            aria-label="向右滚动标签栏"
            @click="scrollNext"
          >
            <ChevronRight class="h-4 w-4" aria-hidden="true" />
          </button>

          <div ref="navScroll" class="overflow-hidden whitespace-nowrap">
            <div class="flex gap-1.5">
              <div
                v-for="element in tabsList"
                :key="element.fullPath"
                class="relative flex shrink-0 items-center"
              >
                <button
                  :id="`tag${element.fullPath.split('/').join('\\/')}`"
                  type="button"
                  class="group inline-flex h-8 items-center rounded-md border px-3 py-1.5 text-[13px] transition-colors focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30"
                  :class="[
                    tabBaseClass,
                    activeKey === element.fullPath ? `${activeTabClass} pr-7 font-medium` : !element.meta.affix ? 'pr-7' : 'pr-3',
                  ]"
                  :aria-current="activeKey === element.fullPath ? 'page' : undefined"
                  :aria-label="`切换到 ${element.meta.title}`"
                  @click.stop="goPage(element)"
                  @contextmenu.prevent="handleContextMenu($event, tabsList.length, element.path, PageEnum.BASE_HOME_REDIRECT)"
                >
                  <span
                    class="max-w-40 truncate align-middle"
                    :class="activeKey === element.fullPath ? 'text-foreground' : 'text-muted-foreground group-hover:text-foreground'"
                  >
                    {{ element.meta.title }}
                  </span>
                </button>
                <button
                  v-if="!element.meta.affix"
                  type="button"
                  class="absolute right-1.5 inline-flex h-4 w-4 items-center justify-center rounded-sm text-muted-foreground transition hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30"
                  :aria-label="`关闭标签 ${element.meta.title}`"
                  @click.stop="closeTabItem(element)"
                >
                  <X class="h-3.5 w-3.5" aria-hidden="true" />
                </button>
              </div>
            </div>
          </div>

          <Teleport to="body">
            <div
              v-if="showContextMenu"
              class="fixed inset-0 z-50"
              @click="closeContextMenu"
              @contextmenu.prevent="closeContextMenu"
            >
              <div
                class="absolute z-50 min-w-36 overflow-hidden rounded-lg border bg-popover p-1 text-popover-foreground shadow-md"
                :style="{ left: dropdownX + 'px', top: dropdownY + 'px' }"
              >
                <button
                  v-for="item in contextMenuOptions"
                  :key="item.key"
                  :disabled="item.disabled"
                  class="relative flex w-full cursor-pointer select-none items-center rounded-md px-2.5 py-1.5 text-sm outline-none transition-colors hover:bg-accent hover:text-accent-foreground disabled:pointer-events-none disabled:opacity-50"
                  @click="handleMenuClick(item.key, $event)"
                >
                  <component :is="item.icon" class="mr-2 h-4 w-4" v-if="item.icon" />
                  {{ item.label }}
                </button>
              </div>
            </div>
          </Teleport>
          </div>

          <div class="flex h-8 w-8 min-w-8 items-center justify-center rounded-md">
          <DropdownMenu>
            <DropdownMenuTrigger as-child>
              <button
                type="button"
                class="flex h-full w-full items-center justify-center rounded-md focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary/30 hover:bg-muted"
                aria-label="打开标签页操作菜单"
              >
                <ChevronDown class="h-4 w-4" aria-hidden="true" />
              </button>
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end" class="z-50 w-40 rounded-lg">
              <DropdownMenuItem
                v-for="item in dropdownMenuOptions"
                :key="item.key"
                :disabled="item.disabled"
                @click="closeHandleSelect(item.key)"
              >
                <component :is="item.icon" class="mr-2 h-4 w-4" v-if="item.icon" />
                {{ item.label }}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </div>
    </div>
    </div>
  </header>
</template>
