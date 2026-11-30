<template>
  <div class="bg-background">
    <!-- 页面头部 -->
    <div class="border-b bg-muted/30">
      <div class="container max-w-7xl mx-auto px-4 py-4">
        <div class="flex items-center gap-2 mb-1">
          <Settings class="w-5 h-5 text-primary" />
          <h1 class="text-2xl font-bold tracking-tight">账户设置</h1>
        </div>
        <p class="text-sm text-muted-foreground">管理您的个人信息、安全设置和账户偏好</p>
      </div>
    </div>

    <!-- 主内容区 -->
    <div class="container max-w-7xl mx-auto px-4 py-4">
      <div class="grid grid-cols-12 gap-4">
        <!-- 左侧 - 个人信息卡片 -->
        <div class="col-span-4">
          <Card class="border-0 shadow-lg bg-linear-to-br from-background via-background to-muted/10">
            <CardContent class="p-4">
              <!-- 头像区域 -->
              <div class="relative mb-4">
                <div class="flex justify-center">
                  <div class="relative group">
                    <FileChooser
                      :value="profile?.avatar"
                      mode="asset"
                      @update:value="handleAvatarUpdate"
                      file-type="image"
                      :max-number="1"
                      :show-preview="false"
                    >
                      <Tooltip>
                        <TooltipTrigger as-child>
                          <div class="relative cursor-pointer">
                            <Avatar class="w-24 h-24 ring-4 ring-primary/20 shadow-xl transition-all duration-300 group-hover:ring-primary/40 group-hover:scale-105">
                              <AvatarImage :src="avatarPreviewUrl" class="object-cover" />
                              <AvatarFallback class="text-3xl font-bold bg-linear-to-br from-primary/20 via-primary/10 to-primary/5">
                                {{ profile?.username?.charAt(0).toUpperCase() }}
                              </AvatarFallback>
                            </Avatar>
                            <!-- 编辑图标 -->
                            <div class="absolute -bottom-2 -right-2 bg-primary text-primary-foreground w-8 h-8 rounded-full flex items-center justify-center border-3 border-background shadow-lg transition-transform group-hover:scale-110">
                              <Camera class="w-4 h-4" />
                            </div>
                          </div>
                        </TooltipTrigger>
                        <TooltipContent side="top" class="text-xs max-w-48">
                          <p>点击更换头像</p>
                        </TooltipContent>
                      </Tooltip>
                    </FileChooser>
                  </div>
                </div>
              </div>

              <!-- 用户名和状态 -->
              <div class="text-center mb-4">
                <div class="flex items-center justify-center gap-2 mb-2">
                  <h2 class="text-xl font-bold tracking-tight">{{ profile?.real_name || profile?.username }}</h2>
                  <Badge v-if="profile?.access === 'admin'" variant="default" class="px-2 py-0.5 bg-primary/10 text-primary border-primary/20 hover:bg-primary/20">
                    <Crown class="w-3 h-3 mr-1" />
                    管理员
                  </Badge>
                </div>
                <p class="text-sm text-muted-foreground">@{{ profile?.username }}</p>
              </div>

              <!-- 快速信息 -->
              <div class="space-y-2">
                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 hover:bg-muted transition-colors">
                  <div class="w-8 h-8 rounded-full bg-blue-500/10 flex items-center justify-center">
                    <Mail class="w-4 h-4 text-blue-500" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs text-muted-foreground">邮箱地址</p>
                    <p class="text-sm font-medium truncate">{{ profile?.email || '未设置' }}</p>
                  </div>
                  <Badge v-if="profile?.email" variant="outline" class="text-xs bg-emerald-500/10 text-emerald-600 border-emerald-500/20">
                    已绑定
                  </Badge>
                </div>

                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 hover:bg-muted transition-colors">
                  <div class="w-8 h-8 rounded-full bg-purple-500/10 flex items-center justify-center">
                    <Phone class="w-4 h-4 text-purple-500" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs text-muted-foreground">手机号码</p>
                    <p class="text-sm font-medium truncate">{{ profile?.mobile || '未设置' }}</p>
                  </div>
                  <Badge v-if="profile?.mobile" variant="outline" class="text-xs bg-emerald-500/10 text-emerald-600 border-emerald-500/20">
                    已绑定
                  </Badge>
                </div>

                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 hover:bg-muted transition-colors">
                  <div class="w-8 h-8 rounded-full bg-orange-500/10 flex items-center justify-center">
                    <Calendar class="w-4 h-4 text-orange-500" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs text-muted-foreground">注册时间</p>
                    <p class="text-sm font-medium">{{ formatDate(profile?.created_at) }}</p>
                  </div>
                </div>

                <div class="flex items-center gap-2 p-2 rounded-lg bg-muted/50 hover:bg-muted transition-colors">
                  <div class="w-8 h-8 rounded-full bg-green-500/10 flex items-center justify-center">
                    <Activity class="w-4 h-4 text-green-500" />
                  </div>
                  <div class="flex-1 min-w-0">
                    <p class="text-xs text-muted-foreground">最后活跃</p>
                    <p class="text-sm font-medium">{{ formatDate(profile?.last_active_at) }}</p>
                  </div>
                </div>
              </div>

              <!-- 账号ID -->
              <div class="mt-4 pt-3 border-t">
                <div class="flex items-center justify-between">
                  <div class="flex items-center gap-2">
                    <IdCard class="w-3.5 h-3.5 text-muted-foreground" />
                    <span class="text-xs text-muted-foreground">账号ID</span>
                  </div>
                  <code class="text-xs font-mono bg-muted px-2 py-0.5 rounded">{{ profile?.id }}</code>
                </div>
              </div>
            </CardContent>
          </Card>
        </div>

        <!-- 右侧 - 设置选项 -->
        <div class="col-span-8">
          <!-- 设置导航 -->
          <Tabs :model-value="activeTab" @update:model-value="handleTabChange" class="w-full">
            <TabsList class="w-full grid grid-cols-3 h-10 bg-muted/50 mb-4">
              <TabsTrigger value="basic" class="data-[state=active]:bg-background data-[state=active]:shadow-sm h-8 transition-all">
                <div class="flex items-center gap-1.5">
                  <UserCircle class="w-4 h-4" />
                  <span class="font-medium text-sm">基础信息</span>
                </div>
              </TabsTrigger>
              <TabsTrigger value="security" class="data-[state=active]:bg-background data-[state=active]:shadow-sm h-8 transition-all">
                <div class="flex items-center gap-1.5">
                  <Shield class="w-4 h-4" />
                  <span class="font-medium text-sm">安全设置</span>
                </div>
              </TabsTrigger>
              <TabsTrigger value="binding" class="data-[state=active]:bg-background data-[state=active]:shadow-sm h-8 transition-all">
                <div class="flex items-center gap-1.5">
                  <Link class="w-4 h-4" />
                  <span class="font-medium text-sm">账号绑定</span>
                </div>
              </TabsTrigger>
            </TabsList>

            <!-- 基础信息 -->
            <TabsContent value="basic" class="mt-0 focus-visible:outline-none">
              <BasicSetting :profile="profile" @refresh="loadProfile" />
            </TabsContent>

            <!-- 安全设置 -->
            <TabsContent value="security" class="mt-0 focus-visible:outline-none">
              <SafetySetting :profile="profile" @refresh="loadProfile" />
            </TabsContent>

            <!-- 账号绑定 -->
            <TabsContent value="binding" class="mt-0 focus-visible:outline-none">
              <ThirdBind />
            </TabsContent>
          </Tabs>
        </div>
      </div>
    </div>
  </div>
</template>

<script lang="ts" setup>
import { ref, onMounted, computed } from 'vue';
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
} from 'lucide-vue-next';
import { Card, CardContent } from '@/components/ui/card';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import BasicSetting from './BasicSetting.vue';
import SafetySetting from './SafetySetting.vue';
import ThirdBind from './ThirdBind.vue';
import { getProfile, updateAccount } from '@/api/core/v1/account';
import type { Account } from '@/api/shared/types';
import { useAccessUrl, usePreviewPrefix } from '@/composables/useAccessUrl';
import FileChooser from '@/components/FileChooser/index.vue';
import { pushHashRouterParameter } from '@/utils/urlUtils';

const router = useRouter();
const { buildAccessUrl } = useAccessUrl();
const { previewPrefix } = usePreviewPrefix();
const profile = ref<Account | null>(null);
const activeTab = ref<'basic' | 'security' | 'binding'>('basic');
const avatarPreviewUrl = computed(() => buildAccessUrl(profile.value?.avatar || '', {
  previewPrefix: previewPrefix.value,
}));

// 格式化日期
function formatDate(date?: string) {
  if (!date) return '未知';
  try {
    const d = new Date(date);
    return d.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: 'long',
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
  } catch (error) {
    toast.error('加载用户资料失败');
    console.error('Load profile error:', error);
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
    console.error('Update avatar error:', error);
  }
}

// 处理标签页切换
function handleTabChange(val: string | number) {
  const v = String(val) as 'basic' | 'security' | 'binding';
  activeTab.value = v;
  pushHashRouterParameter(window.location.href, 'tab', v);
}

// 从路由初始化标签页
function initFromRoute() {
  const tab = router.currentRoute.value.query?.tab as string | undefined;
  if (tab && ['basic', 'security', 'binding'].includes(tab)) {
    activeTab.value = tab as 'basic' | 'security' | 'binding';
  }
}

onMounted(() => {
  initFromRoute();
  loadProfile();
});
</script>
