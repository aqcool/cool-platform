<template>
  <div class="mt-6">
    <!-- 分隔线 -->
    <div class="relative py-3">
      <div class="absolute inset-0 flex items-center">
        <div class="w-full border-t border-border/60"></div>
      </div>
      <div class="relative flex justify-center">
        <span class="px-3 bg-card text-xs text-muted-foreground/70 font-medium tracking-wide"
          >或使用第三方登录</span
        >
      </div>
    </div>

    <!-- OAuth 按钮组 -->
    <div class="flex items-center justify-center gap-2 mt-3">
      <Tooltip v-for="provider in providers" :key="provider.name">
        <TooltipTrigger as-child>
          <button
            class="flex items-center justify-center w-10 h-10 rounded-lg bg-muted/40 hover:bg-muted active:scale-95 transition-all duration-150 ease-out group"
            @click="$emit('select', provider.name)"
          >
            <img
              :src="provider.icon"
              :alt="provider.label"
              class="w-5 h-5 object-contain opacity-70 group-hover:opacity-100 transition-opacity duration-150"
            />
          </button>
        </TooltipTrigger>
        <TooltipContent>
          <p>{{ provider.label }}</p>
        </TooltipContent>
      </Tooltip>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip';
import dingtalkIcon from '@/assets/social/dingtalk.png';
import wecomIcon from '@/assets/social/wecom.png';
import larkIcon from '@/assets/social/lark.png';
import wechatIcon from '@/assets/social/wechat.png';
import qqIcon from '@/assets/social/qq.png';

defineEmits<{
  (e: 'select', providerName: string): void;
}>();

const providers = [
  { name: 'dingtalk', label: '钉钉', icon: dingtalkIcon },
  { name: 'wecom', label: '企微', icon: wecomIcon },
  { name: 'feishu', label: '飞书', icon: larkIcon },
  { name: 'wechat_open', label: '微信', icon: wechatIcon },
  { name: 'qq', label: 'QQ', icon: qqIcon },
];
</script>
