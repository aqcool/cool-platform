<template>
  <div class="space-y-4">
    <!-- 绑定状态概览 -->
    <Card class="border-0 shadow-sm bg-linear-to-br from-blue-500/5 to-background">
      <CardContent class="p-4">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 rounded-full bg-blue-500/10 flex items-center justify-center">
            <Link2 class="w-5 h-5 text-blue-600" />
          </div>
          <div class="flex-1">
            <h3 class="text-base font-semibold mb-0.5">账号绑定</h3>
            <p class="text-xs text-muted-foreground">绑定第三方账号后,可使用快捷登录</p>
          </div>
          <Badge variant="outline" class="bg-orange-500/10 text-orange-600 border-orange-500/20 text-xs">
            0 / 2 已绑定
          </Badge>
        </div>
      </CardContent>
    </Card>

    <!-- 第三方账号列表 -->
    <div class="grid grid-cols-2 gap-4">
      <!-- 微信 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-all group">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center gap-2">
              <div class="w-12 h-12 rounded-lg bg-linear-to-br from-green-500/20 to-green-500/10 flex items-center justify-center ring-2 ring-green-500/20 transition-transform group-hover:scale-105">
                <MessageCircle class="w-6 h-6 text-green-600" />
              </div>
              <div>
                <h4 class="font-semibold text-base mb-0.5">微信</h4>
                <p class="text-xs text-muted-foreground">WeChat</p>
              </div>
            </div>
            <Badge variant="secondary" class="bg-orange-500/10 text-orange-600 border-orange-500/20 text-xs">
              未绑定
            </Badge>
          </div>

          <div class="space-y-2 mb-4">
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>快捷登录,无需输入密码</span>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>同步微信头像和昵称</span>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Shield class="w-3.5 h-3.5" />
              <span>安全可靠,信息加密传输</span>
            </div>
          </div>

          <Button variant="outline" class="w-full h-9 text-sm group-hover:bg-green-500/10 group-hover:border-green-500/30 transition-colors" @click="showWechatModal = true">
            <Link class="w-3.5 h-3.5 mr-1.5" />
            绑定微信
          </Button>
        </CardContent>
      </Card>

      <!-- 抖音 -->
      <Card class="border-0 shadow-sm hover:shadow-md transition-all group">
        <CardContent class="p-4">
          <div class="flex items-start justify-between mb-4">
            <div class="flex items-center gap-2">
              <div class="w-12 h-12 rounded-lg bg-linear-to-br from-pink-500/20 to-pink-500/10 flex items-center justify-center ring-2 ring-pink-500/20 transition-transform group-hover:scale-105">
                <Video class="w-6 h-6 text-pink-600" />
              </div>
              <div>
                <h4 class="font-semibold text-base mb-0.5">抖音</h4>
                <p class="text-xs text-muted-foreground">Douyin / TikTok</p>
              </div>
            </div>
            <Badge variant="secondary" class="bg-orange-500/10 text-orange-600 border-orange-500/20 text-xs">
              未绑定
            </Badge>
          </div>

          <div class="space-y-2 mb-4">
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>一键登录,方便快捷</span>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <CheckCircle2 class="w-3.5 h-3.5" />
              <span>分享内容到抖音平台</span>
            </div>
            <div class="flex items-center gap-1.5 text-xs text-muted-foreground">
              <Shield class="w-3.5 h-3.5" />
              <span>官方授权,安全可信</span>
            </div>
          </div>

          <Button variant="outline" class="w-full h-9 text-sm group-hover:bg-pink-500/10 group-hover:border-pink-500/30 transition-colors" @click="showDouyinModal = true">
            <Link class="w-3.5 h-3.5 mr-1.5" />
            绑定抖音
          </Button>
        </CardContent>
      </Card>
    </div>

    <!-- 安全提示 -->
    <Card class="border-0 shadow-sm">
      <CardContent class="p-4">
        <div class="flex items-start gap-3">
          <div class="w-8 h-8 rounded-lg bg-blue-500/10 flex items-center justify-center">
            <Info class="w-4 h-4 text-blue-600" />
          </div>
          <div class="flex-1 space-y-2">
            <h4 class="font-semibold text-sm">绑定说明</h4>
            <div class="space-y-1.5 text-xs text-muted-foreground">
              <p>• 绑定第三方账号后,您可以使用该账号快捷登录本平台</p>
              <p>• 第三方账号仅用于登录验证,不会获取您的个人隐私信息</p>
              <p>• 您可以随时解绑第三方账号,解绑后需使用其他方式登录</p>
            </div>
          </div>
        </div>
      </CardContent>
    </Card>

    <!-- 微信绑定对话框 -->
    <Dialog v-model:open="showWechatModal">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <MessageCircle class="w-5 h-5 text-green-600" />
            绑定微信账号
          </DialogTitle>
          <DialogDescription>
            使用微信扫码绑定您的账号
          </DialogDescription>
        </DialogHeader>

        <div class="py-12 text-center space-y-6">
          <div class="w-20 h-20 mx-auto rounded-full bg-muted/50 flex items-center justify-center">
            <QrCode class="w-10 h-10 text-muted-foreground/60" />
          </div>
          <div class="space-y-3">
            <p class="text-base font-medium text-muted-foreground">该功能暂未开放</p>
            <p class="text-sm text-muted-foreground/60">敬请期待,我们正在努力开发中</p>
          </div>
          <Badge variant="outline" class="bg-blue-500/10 text-blue-600 border-blue-500/20">
            <Sparkles class="w-3.5 h-3.5 mr-1.5" />
            Coming Soon
          </Badge>
        </div>

        <DialogFooter>
          <Button type="button" @click="showWechatModal = false" class="w-full h-11">
            我知道了
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <!-- 抖音绑定对话框 -->
    <Dialog v-model:open="showDouyinModal">
      <DialogContent class="sm:max-w-lg">
        <DialogHeader class="space-y-3">
          <DialogTitle class="flex items-center gap-2 text-xl">
            <Video class="w-5 h-5 text-pink-600" />
            绑定抖音账号
          </DialogTitle>
          <DialogDescription>
            使用抖音扫码绑定您的账号
          </DialogDescription>
        </DialogHeader>

        <div class="py-12 text-center space-y-6">
          <div class="w-20 h-20 mx-auto rounded-full bg-muted/50 flex items-center justify-center">
            <QrCode class="w-10 h-10 text-muted-foreground/60" />
          </div>
          <div class="space-y-3">
            <p class="text-base font-medium text-muted-foreground">该功能暂未开放</p>
            <p class="text-sm text-muted-foreground/60">敬请期待,我们正在努力开发中</p>
          </div>
          <Badge variant="outline" class="bg-blue-500/10 text-blue-600 border-blue-500/20">
            <Sparkles class="w-3.5 h-3.5 mr-1.5" />
            Coming Soon
          </Badge>
        </div>

        <DialogFooter>
          <Button type="button" @click="showDouyinModal = false" class="w-full h-11">
            我知道了
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  </div>
</template>

<script lang="ts" setup>
import { ref } from 'vue';
import {
  Link2,
  MessageCircle,
  Video,
  CheckCircle2,
  Shield,
  Link,
  Info,
  QrCode,
  Sparkles,
} from 'lucide-vue-next';
import { Card, CardContent } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Badge } from '@/components/ui/badge';
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog';

const showWechatModal = ref(false);
const showDouyinModal = ref(false);
</script>