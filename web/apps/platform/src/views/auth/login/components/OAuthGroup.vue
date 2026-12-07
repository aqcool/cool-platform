<template>
  <div v-if="enabledProviders.length > 0" class="mt-6">
    <!-- 分隔线 -->
    <div class="relative py-3">
      <div class="absolute inset-0 flex items-center">
        <div class="w-full border-t border-border/60"></div>
      </div>
      <div class="relative flex justify-center">
        <span class="px-3 bg-card text-xs text-muted-foreground/70 font-medium tracking-wide">
          {{ locale === 'en' ? 'Or continue with' : '或使用第三方登录' }}
        </span>
      </div>
    </div>

    <!-- OAuth 按钮组 -->
    <div class="flex flex-wrap items-center justify-center gap-2 mt-3">
      <Tooltip v-for="provider in enabledProviders" :key="provider.name">
        <TooltipTrigger as-child>
          <button
            v-if="provider.icon"
            type="button"
            class="flex items-center justify-center w-10 h-10 rounded-lg bg-muted/40 hover:bg-muted active:scale-95 transition-all duration-150 ease-out group"
            @click="$emit('select', provider.name)"
          >
            <img
              :src="provider.icon"
              :alt="provider.label"
              class="w-5 h-5 object-contain opacity-75 group-hover:opacity-100 transition-opacity duration-150"
            />
          </button>
          <button
            v-else
            type="button"
            class="flex items-center justify-center h-10 px-3 rounded-lg bg-muted/40 hover:bg-muted active:scale-95 transition-all duration-150 ease-out text-xs font-medium text-foreground"
            @click="$emit('select', provider.name)"
          >
            {{ provider.label }}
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
import { onMounted, ref } from 'vue';
import { listOAuthProviders } from '@cool/api/polaris/v1/auth';
import { Tooltip, TooltipContent, TooltipTrigger } from '@cool/ui/components/ui/tooltip';
import githubIcon from '@/assets/social/github.png';
import dingtalkIcon from '@/assets/social/dingtalk.png';
import wecomIcon from '@/assets/social/wecom.png';
import larkIcon from '@/assets/social/lark.png';
import wechatIcon from '@/assets/social/wechat.png';
import qqIcon from '@/assets/social/qq.png';

withDefaults(
  defineProps<{
    locale?: 'zh-CN' | 'zh-TW' | 'en';
  }>(),
  {
    locale: 'zh-CN',
  }
);

defineEmits<{
  (e: 'select', providerName: string): void;
}>();

const ICON_MAP: Record<string, string> = {
  dingtalk: dingtalkIcon,
  wecom: wecomIcon,
  feishu: larkIcon,
  wechat: wechatIcon,
  wechat_open: wechatIcon,
  qq: qqIcon,
  github: githubIcon,
};

interface EnabledOAuthProvider {
  name: string;
  label: string;
  icon?: string;
}

const enabledProviders = ref<EnabledOAuthProvider[]>([]);

onMounted(async () => {
  try {
    const res = await listOAuthProviders();
    const list = res.providers || [];
    enabledProviders.value = list
      .filter((item) => Boolean(item.enabled))
      .map((item) => ({
        name: item.name,
        label: item.display_name || item.name,
        icon: ICON_MAP[item.provider_type || ''] || ICON_MAP[item.name],
      }));
  } catch {
    enabledProviders.value = [];
  }
});
</script>
