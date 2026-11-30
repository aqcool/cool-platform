<template>
  <Popover>
    <PopoverTrigger>
      <Button variant="ghost" size="icon" class="h-8 w-8 rounded-md text-foreground">
        <Paintbrush class="w-4 h-4" />
      </Button>
    </PopoverTrigger>
    <PopoverContent align="end" class="w-80 max-h-[calc(100vh-12rem)] overflow-y-auto">
      <!-- Title -->
      <div class="grid space-y-1">
        <h1 class="font-semibold text-md text-foreground">
          自定义
        </h1>
        <p class="text-xs text-muted-foreground">
          选择组件的样式和颜色。
        </p>
      </div>

      <!-- Color Mode -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">颜色模式</Label>
        <div class="grid grid-cols-3 gap-2 py-1.5">
          <Button
            v-for="item in colorModes"
            :key="item.value"
            variant="outline"
            class="justify-center items-center h-8 px-3"
            :class="currentThemeMode === item.value ? 'border-foreground border-2' : ''"
            @click="setThemeMode(item.value)"
          >
            <component :is="item.icon" class="w-4 h-4" />
            <span class="text-xs ml-1">{{ item.label }}</span>
          </Button>
        </div>
      </div>

      <!-- Theme Color -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">主题色</Label>
        <div class="grid grid-cols-2 gap-2 py-1.5">
          <Button
            v-for="color in appThemeOptions"
            :key="color.value"
            variant="outline"
            class="justify-center h-8 px-3"
            :class="currentAppTheme === color.value ? 'border-foreground border-2' : ''"
            @click="currentAppTheme = color.value"
          >
            <span
              class="w-2 h-2 rounded-full"
              :style="{ backgroundColor: color.primaryColor }"
            />
            <span class="text-xs ml-1">{{ color.label }}</span>
          </Button>
        </div>
      </div>

      <!-- Radius -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">圆角</Label>
        <div class="grid grid-cols-5 gap-2 py-1.5">
          <Button
            v-for="rayon in radiusOptions"
            :key="rayon"
            variant="outline"
            class="justify-center h-8 px-3"
            :class="currentRadius === rayon ? 'border-foreground border-2' : ''"
            @click="currentRadius = rayon"
          >
            <span class="text-xs">{{ rayon }}</span>
          </Button>
        </div>
      </div>

      <!-- Sidebar -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">侧边栏</Label>
        <div class="grid grid-cols-3 gap-2 py-1.5">
          <Button
            v-for="item in sidebarModes"
            :key="item.value"
            variant="outline"
            class="justify-center h-8 px-3"
            :class="currentSidebarMode === item.value ? 'border-foreground border-2' : ''"
            @click="setSidebarMode(item.value)"
          >
            <component :is="item.icon" class="w-4 h-4" />
            <span class="text-xs ml-1">{{ item.label }}</span>
          </Button>
        </div>
      </div>

      <!-- Layout -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">布局</Label>
        <div class="grid grid-cols-3 gap-2 py-1.5">
          <Button
            v-for="item in layoutModes"
            :key="item.value"
            variant="outline"
            class="justify-center h-8 px-3"
            :class="currentLayoutMode === item.value ? 'border-foreground border-2' : ''"
            @click="setLayoutMode(item.value)"
          >
            <component :is="item.icon" class="w-4 h-4" />
            <span class="text-xs ml-1">{{ item.label }}</span>
          </Button>
        </div>
      </div>

      <!-- Content Layout -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">内容布局</Label>
        <div class="grid grid-cols-2 gap-2 py-1.5">
          <Button
            v-for="item in contentLayouts"
            :key="item.value"
            variant="outline"
            class="justify-center h-8 px-3"
            :class="currentContentLayout === item.value ? 'border-foreground border-2' : ''"
            @click="setContentLayout(item.value)"
          >
            <component :is="item.icon" class="w-4 h-4" />
            <span class="text-xs ml-1">{{ item.label }}</span>
          </Button>
        </div>
      </div>

      <!-- Header -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">顶部</Label>
        <div class="space-y-2 py-1.5">
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">固定</span>
            <Switch v-model="headerFixed" />
          </div>
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">刷新按钮</span>
            <Switch v-model="headerIsReload" />
          </div>
        </div>
      </div>

      <!-- Breadcrumb -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">面包屑</Label>
        <div class="space-y-2 py-1.5">
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">显示</span>
            <Switch v-model="crumbsShow" />
          </div>
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">显示图标</span>
            <Switch v-model="crumbsShowIcon" />
          </div>
        </div>
      </div>

      <!-- Multi Tabs -->
      <div class="space-y-1.5 pt-6">
        <Label class="text-xs">标签页</Label>
        <div class="space-y-2 py-1.5">
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">显示</span>
            <Switch v-model="multiTabsShow" />
          </div>
          <div class="flex items-center justify-between">
            <span class="text-xs text-muted-foreground">固定</span>
            <Switch v-model="multiTabsFixed" />
          </div>
        </div>
      </div>
    </PopoverContent>
  </Popover>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useProjectSettingStore } from '@/store/modules/projectSetting';
import { THEME_PRIMARY_COLORS, type Theme } from '@/settings/projectSetting';
import { Paintbrush, Sun, Moon, SunMoon, PanelLeft, PanelLeftClose, Sidebar, LayoutGrid, LayoutList, Maximize, UnfoldHorizontal, MoveHorizontal } from 'lucide-vue-next';

// shadcn-vue components
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover';
import { Button } from '@/components/ui/button';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';

const settingStore = useProjectSettingStore();

// 主题色选择器
const appThemeOptions = THEME_PRIMARY_COLORS.map((item) => ({
  value: item.theme,
  label: item.theme.charAt(0).toUpperCase() + item.theme.slice(1),
  primaryColor: item.primaryColor,
}));

// 颜色模式：使用图标
const colorModes = [
  { value: 'system', label: '自动', icon: SunMoon },
  { value: 'light', label: '浅色', icon: Sun },
  { value: 'dark', label: '深色', icon: Moon },
];

// 侧边栏模式：使用图标
const sidebarModes = [
  { value: 'inset', label: '内嵌', icon: PanelLeft },
  { value: 'floating', label: '浮动', icon: PanelLeftClose },
  { value: 'sidebar', label: '侧边栏', icon: Sidebar },
];

// 布局模式：使用图标
const layoutModes = [
  { value: 'default', label: '默认', icon: LayoutGrid },
  { value: 'compact', label: '紧凑', icon: LayoutList },
  { value: 'full', label: '全屏', icon: Maximize },
];

// 内容布局：使用图标
const contentLayouts = [
  { value: 'full', label: '全宽', icon: UnfoldHorizontal },
  { value: 'centered', label: '居中', icon: MoveHorizontal },
];

// 圆角大小
const radiusOptions = [0, 0.25, 0.5, 0.75, 1];

// 当前主题模式
const currentThemeMode = computed(() => {
  if (settingStore.darkTheme === null || settingStore.darkTheme === undefined) {
    return 'system';
  }
  return settingStore.darkTheme ? 'dark' : 'light';
});

// 当前侧边栏模式
const currentSidebarMode = computed(() => {
  return settingStore.sidebarVariant || 'inset';
});

// 当前布局模式
const currentLayoutMode = computed(() => {
  return settingStore.layoutMode || 'default';
});

// 当前内容布局
const currentContentLayout = computed(() => {
  return settingStore.contentLayout || 'centered';
});

// 当前主题色
const currentAppTheme = computed({
  get: () => (settingStore.appTheme as Theme) || 'blue',
  set: (value) => {
    settingStore.appTheme = value;
  },
});

// 当前圆角
const currentRadius = computed({
  get: () => settingStore.radius || 0.5,
  set: (value) => {
    settingStore.radius = value;
  },
});

// 当前顶部配置
const headerFixed = computed({
  get: () => settingStore.headerSetting?.fixed ?? true,
  set: (value) => {
    settingStore.headerSetting = { ...settingStore.headerSetting, fixed: value };
  },
});

const headerIsReload = computed({
  get: () => settingStore.headerSetting?.isReload ?? true,
  set: (value) => {
    settingStore.headerSetting = { ...settingStore.headerSetting, isReload: value };
  },
});

// 当前面包屑配置
const crumbsShow = computed({
  get: () => settingStore.crumbsSetting?.show ?? true,
  set: (value) => {
    settingStore.crumbsSetting = { ...settingStore.crumbsSetting, show: value };
  },
});

const crumbsShowIcon = computed({
  get: () => settingStore.crumbsSetting?.showIcon ?? true,
  set: (value) => {
    settingStore.crumbsSetting = { ...settingStore.crumbsSetting, showIcon: value };
  },
});

// 当前多标签配置
const multiTabsShow = computed({
  get: () => settingStore.multiTabsSetting?.show ?? true,
  set: (value) => {
    settingStore.multiTabsSetting = { ...settingStore.multiTabsSetting, show: value };
  },
});

const multiTabsFixed = computed({
  get: () => settingStore.multiTabsSetting?.fixed ?? true,
  set: (value) => {
    settingStore.multiTabsSetting = { ...settingStore.multiTabsSetting, fixed: value };
  },
});

function setThemeMode(mode: string) {
  if (mode === 'system') {
    settingStore.darkTheme = null;
  } else if (mode === 'light') {
    settingStore.darkTheme = false;
  } else if (mode === 'dark') {
    settingStore.darkTheme = true;
  }
}

function setSidebarMode(mode: string) {
  settingStore.sidebarVariant = mode;
}

function setLayoutMode(mode: string) {
  settingStore.layoutMode = mode;
}

function setContentLayout(layout: string) {
  settingStore.contentLayout = layout;
}
</script>