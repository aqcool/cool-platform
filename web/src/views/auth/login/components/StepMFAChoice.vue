<template>
  <div class="space-y-6">
    <div class="text-center">
      <div class="w-16 h-16 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
        <Shield class="w-8 h-8 text-primary" />
      </div>
      <h2 class="text-xl font-semibold text-foreground">选择验证方式</h2>
      <p class="text-sm text-muted-foreground mt-2">请选择一种方式完成身份验证</p>
    </div>

    <div class="space-y-3">
      <button
        v-for="method in availableMethods"
        :key="method.type"
        type="button"
        @click="$emit('select', method.type)"
        :disabled="loading"
        class="w-full p-4 rounded-xl border border-border hover:border-primary hover:bg-primary/5 transition-all flex items-center gap-4 group disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <div class="w-10 h-10 rounded-lg bg-primary/10 flex items-center justify-center group-hover:bg-primary/20 transition-colors">
          <component :is="method.icon" class="w-5 h-5 text-primary" />
        </div>
        <div class="flex-1 text-left">
          <div class="font-medium text-foreground">{{ method.label }}</div>
          <div class="text-sm text-muted-foreground">{{ method.description }}</div>
        </div>
        <ChevronRight class="w-5 h-5 text-muted-foreground group-hover:text-primary transition-colors" />
      </button>
    </div>

    <div class="text-center text-sm text-muted-foreground">
      <button
        type="button"
        @click="$emit('use-backup')"
        class="hover:text-foreground hover:underline transition-colors"
      >
        使用备用码
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Shield, KeyRound, Smartphone, Mail, Fingerprint, ChevronRight } from 'lucide-vue-next'

const props = defineProps<{
  mfaMethods: string[]
  maskedEmail?: string
  maskedMobile?: string
  loading?: boolean
}>()

defineEmits<{
  (e: 'select', method: string): void
  (e: 'use-backup'): void
}>()

// MFA 方法配置
const methodConfigs: Record<string, { label: string; description: string; icon: any }> = {
  totp: {
    label: '认证器应用',
    description: '使用 Google Authenticator 等',
    icon: KeyRound,
  },
  sms: {
    label: '短信验证码',
    description: '发送至手机',
    icon: Smartphone,
  },
  email: {
    label: '邮件验证码',
    description: '发送至邮箱',
    icon: Mail,
  },
  webauthn: {
    label: '安全密钥',
    description: '使用 Passkey 或 U2F',
    icon: Fingerprint,
  },
}

// 根据传入的方法列表构建可用方法
const availableMethods = computed(() => {
  return props.mfaMethods.map(type => {
    const config = methodConfigs[type] || {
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
    }
  })
})
</script>