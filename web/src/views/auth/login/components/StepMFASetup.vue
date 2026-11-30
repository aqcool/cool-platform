<template>
  <div class="space-y-6">
    <!-- 强制 MFA 提示 -->
    <Alert variant="destructive" class="border-amber-500/50 bg-amber-50 dark:bg-amber-950/20">
      <ShieldAlert class="h-4 w-4 text-amber-600" />
      <AlertTitle class="text-amber-700 dark:text-amber-400">安全设置要求</AlertTitle>
      <AlertDescription class="text-amber-600 dark:text-amber-300">
        您的组织要求启用多因素认证，请选择一种方式设置
      </AlertDescription>
    </Alert>

    <div class="text-center">
      <h2 class="text-xl font-semibold text-foreground">设置多因素认证</h2>
      <p class="text-sm text-muted-foreground mt-2">选择一种方式保护您的账户安全</p>
    </div>

    <!-- MFA 设置选项 -->
    <div class="space-y-3">
      <button
        v-for="option in mfaOptions"
        :key="option.type"
        type="button"
        @click="handleSelect(option.type)"
        :disabled="loading"
        class="w-full p-4 rounded-xl border border-border hover:border-primary hover:bg-primary/5 transition-all flex items-center gap-4 group disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <div class="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center group-hover:bg-primary/20 transition-colors">
          <component :is="option.icon" class="w-5 h-5 text-primary" />
        </div>
        <div class="flex-1 text-left">
          <div class="font-medium text-foreground">{{ option.label }}</div>
          <div class="text-sm text-muted-foreground">{{ option.description }}</div>
        </div>
        <div v-if="option.recommended" class="text-xs px-2 py-0.5 rounded-full bg-primary/10 text-primary font-medium">
          推荐
        </div>
        <ChevronRight class="w-5 h-5 text-muted-foreground group-hover:text-primary transition-colors" />
      </button>
    </div>

    <!-- 跳过提示（仅当允许跳过时显示） -->
    <div v-if="allowSkip" class="text-center text-sm text-muted-foreground">
      <button
        type="button"
        @click="$emit('skip')"
        class="hover:text-foreground hover:underline transition-colors"
      >
        稍后再设置
      </button>
      <p class="mt-1 text-xs">（您可以稍后在账户设置中配置）</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert'
import { ShieldAlert, Smartphone, Mail, KeyRound, Fingerprint, ChevronRight } from 'lucide-vue-next'

const props = defineProps<{
  availableTypes: string[]
  loading?: boolean
  allowSkip?: boolean
  maskedEmail?: string
  maskedMobile?: string
}>()

const emit = defineEmits<{
  (e: 'select', type: string): void
  (e: 'skip'): void
}>()

// MFA 设置选项配置
const optionConfigs: Record<string, { label: string; description: string; icon: any; recommended?: boolean }> = {
  totp: {
    label: '认证器应用',
    description: '使用 Google Authenticator、Microsoft Authenticator 等',
    icon: KeyRound,
    recommended: true,
  },
  webauthn: {
    label: '安全密钥',
    description: '使用 YubiKey、Passkey 等硬件密钥',
    icon: Fingerprint,
  },
  sms: {
    label: '短信验证码',
    description: '每次登录发送验证码到手机',
    icon: Smartphone,
  },
  email: {
    label: '邮件验证码',
    description: '每次登录发送验证码到邮箱',
    icon: Mail,
  },
}

// 根据可用类型构建选项列表
const mfaOptions = computed(() => {
  return props.availableTypes.map(type => {
    const config = optionConfigs[type] || {
      label: type.toUpperCase(),
      description: '',
      icon: KeyRound,
    }

    // 为短信和邮件添加脱敏号码/邮箱
    let description = config.description
    if (type === 'sms' && props.maskedMobile) {
      description = `发送至 ${props.maskedMobile}`
    } else if (type === 'email' && props.maskedEmail) {
      description = `发送至 ${props.maskedEmail}`
    }

    return {
      type,
      label: config.label,
      description,
      icon: config.icon,
      recommended: config.recommended,
    }
  })
})

function handleSelect(type: string) {
  emit('select', type)
}
</script>
