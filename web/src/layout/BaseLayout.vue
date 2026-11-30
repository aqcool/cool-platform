<template>
  <SidebarProvider
    :class="sidebarProviderClass"
    :style="{
      '--sidebar-width': '16rem',
      '--header-height': '3.25rem',
    }"
    :open="sidebarOpen"
    @update:open="handleSidebarOpenChange"
  >
    <AppSidebar
      :variant="sidebarVariant"
      :collapsible="sidebarCollapsible"
      :class="sidebarClass"
    />
    
    <SidebarInset 
      class="flex min-h-0 flex-col overflow-hidden" 
    >
      <!-- 新的顶部导航栏（已集成 TabsView） -->
      <header class="w-full max-w-full peer-data-[state=collapsed]:w-[calc(100%-var(--sidebar-width-icon)-1rem)] peer-data-[state=expanded]:w-[calc(100%-var(--sidebar-width))]">
        <SiteHeader />
      </header>

      <!-- 主内容区域 -->
      <div
        class="flex flex-1 min-h-0 min-w-0 flex-col overflow-hidden p-4 sm:p-6"
        :class="{ 'bg-background dark:bg-gray-900': !getDarkTheme }"
      >
        <div
          class="flex h-full min-h-0 w-full flex-col"
          :class="getContentLayout === 'centered' ? 'container mx-auto' : ''"
        >
          <div class="flex min-h-0 flex-1 flex-col" :class="{ 'pt-0': !isMultiTabs }">
            <RouterView>
              <template #default="{ Component, route }">
                {{ setKeepAlive(route) }}
                <keep-alive v-if="keepAliveComponents.length" :include="keepAliveComponents">
                  <component :is="Component" :key="route.fullPath" class="h-full min-h-0" />
                </keep-alive>
                <component :is="Component" v-else :key="route.fullPath" class="h-full min-h-0" />
              </template>
            </RouterView>
          </div>
        </div>
      </div>
    </SidebarInset>

  </SidebarProvider>
</template>

<script lang="ts" setup>
import { unref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProjectSetting } from '@/composables/useProjectSetting'
import { useDesignSetting } from '@/composables/useDesignSetting'
import { useLoadingBar } from '@/composables/useLoadingBar'
import { useProjectSettingStore } from '@/store/modules/projectSetting'
import { useI18nStore } from '@/store/modules/i18n'
import { useAsyncRouteStore } from '@/store/modules/asyncRoute'

// shadcn-vue components
import { SidebarProvider, SidebarInset } from '@/components/ui/sidebar'

// 自定义组件
import AppSidebar from './components/AppSidebar/AppSidebar.vue'
import SiteHeader from './components/Header/SiteHeader.vue'

const router = useRouter()
const asyncRouteStore = useAsyncRouteStore()
const keepAliveComponents = computed(() => asyncRouteStore.keepAliveComponents)

function getCurrentComponentName() {
  const currentMatched = router.currentRoute.value.matched
  const currentComponent = currentMatched[currentMatched.length - 1].components.default
  return currentComponent.name || currentComponent.__name
}

function setKeepAlive(route) {
  if (!route?.meta?.keepAlive) {
    return
  }

  const currentName = getCurrentComponentName()
  if (currentName === undefined || route.name === undefined) {
    return
  }
  if (!keepAliveComponents.value.includes(currentName)) {
    asyncRouteStore.keepAliveComponents.push(currentName)
  }
}

const { getDarkTheme } = useDesignSetting()
const {
  getHeaderSetting,
  getMenuSetting,
  getMultiTabsSetting,
  getSidebarVariant,
  getContentLayout,
} = useProjectSetting()

const route = useRoute()
const settingStore = useProjectSettingStore()
const i18nStore = useI18nStore()

const sidebarVariant = computed<'inset' | 'sidebar' | 'floating' | undefined>(() => getSidebarVariant.value)
const isFloatingSidebar = computed(() => sidebarVariant.value === 'floating')
const sidebarProviderClass = computed(() => [
  'h-svh overflow-hidden bg-background',
  isFloatingSidebar.value ? 'dark:bg-background' : '',
])
const sidebarClass = computed(() => {
  if (!isFloatingSidebar.value) {
    return undefined
  }

  return [
    'bg-background dark:bg-background',
    '[&_[data-sidebar=sidebar]]:border-sidebar-border/60',
    'dark:[&_[data-sidebar=sidebar]]:shadow-black/20',
  ].join(' ')
})

// 布局模式控制侧边栏的展开/收起状态和行为
const sidebarOpen = computed(() => {
  const mode = settingStore.layoutMode || 'default'
  // 默认模式展开，紧凑和全屏模式收起
  return mode === 'default'
})

const sidebarCollapsible = computed(() => {
  const mode = settingStore.layoutMode || 'default'
  // 紧凑模式使用 icon，全屏模式使用 offcanvas
  if (mode === 'compact') return 'icon'
  return 'offcanvas'
})

function handleSidebarOpenChange(open: boolean) {
  // 用户手动切换时，更新 layoutMode
  if (open) {
    settingStore.layoutMode = 'default'
  } else {
    // 根据当前 collapsible 决定收起模式
    settingStore.layoutMode = sidebarCollapsible.value === 'icon' ? 'compact' : 'full'
  }
}

const { mobileWidth } = unref(getMenuSetting)

const isMobile = computed<boolean>({
  get: () => settingStore.getIsMobile,
  set: (val) => settingStore.setIsMobile(val),
})

const fixedHeader = computed(() => {
  const { fixed } = unref(getHeaderSetting)
  return fixed ? 'absolute' : 'static'
})

const isMixMenuNoneSub = computed(() => {
  // 简化逻辑：不再检查 navMode，直接返回 true
  return true
})

const isMultiTabs = computed(() => {
  return unref(getMultiTabsSetting).show
})

const inverted = computed(() => {
  // 简化逻辑：不再检查 navTheme，直接返回 false
  return false
})

// 判断是否触发移动端模式
const checkMobileMode = () => {
  if (document.body.clientWidth <= mobileWidth) {
    isMobile.value = true
  } else {
    isMobile.value = false
  }
}

const watchWidth = () => {
  const Width = document.body.clientWidth
  checkMobileMode()
}

onMounted(() => {
  checkMobileMode()
  window.addEventListener('resize', watchWidth)
  i18nStore.initLocale()
  // 挂载在 window 方便与在js中使用
  window['$loading'] = useLoadingBar()
  window['$loading'].finish()
})

onUnmounted(() => {
  window.removeEventListener('resize', watchWidth)
})
</script>
