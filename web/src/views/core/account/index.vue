<template>
  <div class="h-full flex flex-col">
    <!-- 页面头部 -->
    <div class="shrink-0 border-b bg-card">
      <div class="flex items-center gap-3 px-4 py-3">
        <div class="flex h-8 w-8 items-center justify-center rounded-md bg-primary/10">
          <Settings class="h-4 w-4 text-primary" />
        </div>
        <div>
          <h1 class="text-base font-semibold tracking-tight">账户设置</h1>
          <p class="text-xs text-muted-foreground">管理您的个人信息、安全设置和账户偏好</p>
        </div>
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="flex-1 overflow-auto p-4">
      <div class="mx-auto max-w-5xl">
        <div class="grid grid-cols-12 gap-4">
          <!-- 左侧 - 个人信息卡片 -->
          <div class="col-span-12 lg:col-span-3">
            <div class="space-y-3 lg:sticky lg:top-4">
              <!-- 用户概览卡片 -->
              <Card class="overflow-hidden border-0 shadow-sm">
                <CardContent class="p-0">
                  <!-- 卡片头部背景 -->
                  <div class="h-16 bg-gradient-to-br from-primary/20 via-primary/10 to-muted" />

                  <!-- 头像区域 -->
                  <div class="relative px-4 pb-4">
                    <div class="-mt-10 mb-3 flex justify-center">
                      <FileChooser
                        :value="profile?.avatar ?? ''"
                        mode="asset"
                        @update:value="handleAvatarUpdate"
                        file-type="image"
                        :max-number="1"
                        :show-preview="false"
                      >
                        <div class="group relative cursor-pointer">
                          <Avatar
                            class="h-20 w-20 ring-4 ring-background shadow-md transition-all group-hover:ring-primary/20"
                          >
                            <AvatarImage :src="avatarPreviewUrl" class="object-cover" />
                            <AvatarFallback
                              class="bg-gradient-to-br from-primary/20 to-primary/5 text-xl font-semibold text-primary"
                            >
                              {{ profile?.username?.charAt(0).toUpperCase() }}
                            </AvatarFallback>
                          </Avatar>
                          <div
                            class="absolute -bottom-0.5 -right-0.5 flex h-6 w-6 items-center justify-center rounded-full bg-primary text-primary-foreground opacity-0 shadow-sm transition-opacity group-hover:opacity-100"
                          >
                            <Camera class="h-3 w-3" />
                          </div>
                        </div>
                      </FileChooser>
                    </div>

                    <div class="text-center">
                      <h2 class="text-sm font-semibold">
                        {{ profile?.real_name || profile?.username }}
                      </h2>
                      <p class="text-xs text-muted-foreground">@{{ profile?.username }}</p>
                      <Badge
                        v-if="profile?.is_super"
                        variant="secondary"
                        class="mt-2 bg-primary/10 text-primary text-xs"
                      >
                        <Crown class="mr-1 h-3 w-3" />
                        管理员
                      </Badge>
                      <Badge v-else variant="outline" class="mt-2 text-xs text-muted-foreground">
                        普通用户
                      </Badge>
                    </div>
                  </div>
                </CardContent>
              </Card>

              <!-- 快速信息卡片 -->
              <Card class="border-0 shadow-sm">
                <CardContent class="space-y-0.5 p-3">
                  <div
                    class="flex items-center gap-2 rounded-md p-2 transition-colors hover:bg-muted/50"
                  >
                    <div
                      class="flex h-7 w-7 shrink-0 items-center justify-center rounded bg-blue-500/10"
                    >
                      <Mail class="h-3.5 w-3.5 text-blue-600" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-[10px] text-muted-foreground">邮箱</p>
                      <p class="truncate text-xs font-medium">{{ profile?.email || '未设置' }}</p>
                    </div>
                    <div v-if="profile?.email" class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                  </div>

                  <div
                    class="flex items-center gap-2 rounded-md p-2 transition-colors hover:bg-muted/50"
                  >
                    <div
                      class="flex h-7 w-7 shrink-0 items-center justify-center rounded bg-purple-500/10"
                    >
                      <Phone class="h-3.5 w-3.5 text-purple-600" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-[10px] text-muted-foreground">手机</p>
                      <p class="truncate text-xs font-medium">{{ profile?.mobile || '未绑定' }}</p>
                    </div>
                    <div v-if="profile?.mobile" class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
                    <div v-else class="h-1.5 w-1.5 rounded-full bg-amber-500" />
                  </div>

                  <div
                    class="flex items-center gap-2 rounded-md p-2 transition-colors hover:bg-muted/50"
                  >
                    <div
                      class="flex h-7 w-7 shrink-0 items-center justify-center rounded bg-orange-500/10"
                    >
                      <Calendar class="h-3.5 w-3.5 text-orange-600" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-[10px] text-muted-foreground">注册</p>
                      <p class="truncate text-xs font-medium">
                        {{ formatDate(profile?.created_at) }}
                      </p>
                    </div>
                  </div>

                  <div
                    class="flex items-center gap-2 rounded-md p-2 transition-colors hover:bg-muted/50"
                  >
                    <div
                      class="flex h-7 w-7 shrink-0 items-center justify-center rounded bg-green-500/10"
                    >
                      <Activity class="h-3.5 w-3.5 text-green-600" />
                    </div>
                    <div class="min-w-0 flex-1">
                      <p class="text-[10px] text-muted-foreground">活跃</p>
                      <p class="truncate text-xs font-medium">
                        {{ formatDate(profile?.last_active_at) }}
                      </p>
                    </div>
                  </div>
                </CardContent>
              </Card>

              <!-- 账号ID -->
              <Card class="border-0 shadow-sm">
                <CardContent class="flex items-center justify-between p-3">
                  <div class="flex items-center gap-1.5 text-muted-foreground">
                    <IdCard class="h-3.5 w-3.5" />
                    <span class="text-[10px]">ID</span>
                  </div>
                  <code class="rounded bg-muted px-1.5 py-0.5 text-[10px] font-mono">{{
                    profile?.id || '--'
                  }}</code>
                </CardContent>
              </Card>
            </div>
          </div>

          <!-- 右侧 - 设置内容区 -->
          <div class="col-span-12 lg:col-span-9">
            <Card class="border-0 shadow-sm">
              <CardContent class="p-0">
                <!-- 标签导航 -->
                <div class="border-b">
                  <div class="flex">
                    <button
                      v-for="tab in tabs"
                      :key="tab.value"
                      @click="handleTabChange(tab.value)"
                      :class="[
                        'relative flex items-center gap-1.5 px-4 py-3 text-sm font-medium transition-colors',
                        activeTab === tab.value
                          ? 'text-primary'
                          : 'text-muted-foreground hover:text-foreground',
                      ]"
                    >
                      <component :is="tab.icon" class="h-4 w-4" />
                      {{ tab.label }}
                      <div
                        v-if="activeTab === tab.value"
                        class="absolute bottom-0 left-0 right-0 h-0.5 bg-primary"
                      />
                    </button>
                  </div>
                </div>

                <!-- 标签内容 -->
                <div class="p-4">
                  <Transition
                    mode="out-in"
                    enter-active-class="transition-all duration-200 ease-out"
                    enter-from-class="opacity-0 translate-y-1"
                    enter-to-class="opacity-100 translate-y-0"
                    leave-active-class="transition-all duration-150 ease-in"
                    leave-from-class="opacity-100 translate-y-0"
                    leave-to-class="opacity-0 -translate-y-1"
                  >
                    <div v-if="activeTab === 'basic'" key="basic">
                      <BasicSetting :profile="profile" @refresh="loadProfile" />
                    </div>
                    <div v-else-if="activeTab === 'security'" key="security">
                      <SafetySetting :profile="profile" @refresh="loadProfile" />
                    </div>
                    <div v-else-if="activeTab === 'binding'" key="binding">
                      <ThirdBind />
                    </div>
                    <div v-else-if="activeTab === 'apps'" key="apps">
                      <AuthorizedApps />
                    </div>
                  </Transition>
                </div>
              </CardContent>
            </Card>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, shallowRef } from 'vue';
import { toast } from 'vue-sonner';
import { useRouter } from 'vue-router';
import {
  Settings,
  Camera,
  Crown,
  Mail,
  Phone,
  Calendar,
  Activity,
  IdCard,
  UserCircle,
  Shield,
  Link,
  AppWindow,
} from 'lucide-vue-next';
import { Card, CardContent } from '@/components/ui/card';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import BasicSetting from './BasicSetting.vue';
import SafetySetting from './SafetySetting.vue';
import ThirdBind from './ThirdBind.vue';
import AuthorizedApps from './AuthorizedApps.vue';
import { getProfile, updateAccount } from '@/api/core/v1/account';
import type { Account } from '@/api/types/core/v1/account';
import { getDownloadUrl } from '@/api/storage';
import FileChooser from '@/components/FileChooser/index.vue';
import { pushHashRouterParameter } from '@/utils/urlUtils';

const router = useRouter();
const profile = ref<Account | null>(null);
const activeTab = ref<'basic' | 'security' | 'binding' | 'apps'>('basic');
const avatarPreviewUrl = ref('');

async function resolveAvatarUrl(avatar: string) {
  if (!avatar) {
    avatarPreviewUrl.value = '';
    return;
  }
  try {
    const res = await getDownloadUrl(avatar);
    avatarPreviewUrl.value = res.download_url;
  } catch {
    avatarPreviewUrl.value = '';
  }
}

const tabs = shallowRef([
  { value: 'basic' as const, label: '基础信息', icon: UserCircle },
  { value: 'security' as const, label: '安全设置', icon: Shield },
  { value: 'binding' as const, label: '账号绑定', icon: Link },
  { value: 'apps' as const, label: '已授权应用', icon: AppWindow },
]);

// 格式化日期
function formatDate(date?: string) {
  if (!date) return '未知';
  try {
    const d = new Date(date);
    return d.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'short',
      day: 'numeric',
    });
  } catch {
    return date;
  }
}

// 加载用户资料
async function loadProfile() {
  try {
    profile.value = await getProfile();
    resolveAvatarUrl(profile.value?.avatar || '');
  } catch (error) {
    toast.error('加载用户资料失败');
  }
}

// 处理头像更新
async function handleAvatarUpdate(newAvatar: string | number | string[] | number[]) {
  if (!profile.value || typeof newAvatar !== 'string') return;

  try {
    await updateAccount(profile.value.id, { ...profile.value, avatar: newAvatar });
    profile.value.avatar = newAvatar;
    toast.success('头像更新成功');
  } catch (error) {
    toast.error('头像更新失败');
  }
}

// 处理标签页切换
function handleTabChange(val: string | number) {
  const v = String(val) as 'basic' | 'security' | 'binding' | 'apps';
  activeTab.value = v;
  pushHashRouterParameter(window.location.href, 'tab', v);
}

// 从路由初始化标签页
function initFromRoute() {
  const tab = router.currentRoute.value.query?.tab as string | undefined;
  if (tab && ['basic', 'security', 'binding', 'apps'].includes(tab)) {
    activeTab.value = tab as 'basic' | 'security' | 'binding' | 'apps';
  }
}

onMounted(() => {
  initFromRoute();
  loadProfile();
});
</script>
