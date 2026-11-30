<template>
  <div class="space-y-2">
    <!-- 强度条 -->
    <div class="flex gap-1">
      <div
        v-for="i in 4"
        :key="i"
        class="h-1.5 flex-1 rounded-full transition-colors duration-300"
        :class="i <= strength ? strengthColorClass : 'bg-muted'"
      />
    </div>

    <!-- 强度文本 -->
    <div v-if="showStrengthText" class="flex items-center justify-between text-xs">
      <span class="text-muted-foreground">密码强度</span>
      <span :class="strengthTextClass">{{ strengthText }}</span>
    </div>

    <!-- 复杂度要求列表 -->
    <ul v-if="showRequirements" class="space-y-1.5">
      <li
        v-for="req in visibleRequirements"
        :key="req.key"
        class="flex items-center gap-2 text-xs transition-colors duration-200"
        :class="req.met ? 'text-green-600' : 'text-muted-foreground'"
      >
        <Check v-if="req.met" class="w-3.5 h-3.5" />
        <Circle v-else class="w-3.5 h-3.5" />
        <span>{{ req.label }}</span>
      </li>
    </ul>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { Check, Circle } from 'lucide-vue-next'

interface PasswordPolicy {
  minLength?: number
  maxLength?: number
  requiresUppercase?: boolean
  requiresLowercase?: boolean
  requiresNumber?: boolean
  requiresSymbol?: boolean
}

const props = withDefaults(defineProps<{
  password: string
  policy?: PasswordPolicy
  showStrengthText?: boolean
  showRequirements?: boolean
}>(), {
  showStrengthText: true,
  showRequirements: true,
})

// 默认密码策略
const defaultPolicy: Required<PasswordPolicy> = {
  minLength: 8,
  maxLength: 128,
  requiresUppercase: true,
  requiresLowercase: true,
  requiresNumber: true,
  requiresSymbol: true,
}

// 合并策略配置
const effectivePolicy = computed(() => ({
  ...defaultPolicy,
  ...props.policy,
}))

// 计算密码强度 (0-4)
const strength = computed(() => {
  const password = props.password
  if (!password) return 0

  let score = 0

  // 长度检查
  if (password.length >= effectivePolicy.value.minLength) score++
  if (password.length >= effectivePolicy.value.minLength + 4) score++

  // 大写字母
  if (effectivePolicy.value.requiresUppercase && /[A-Z]/.test(password)) score++

  // 小写字母
  if (effectivePolicy.value.requiresLowercase && /[a-z]/.test(password)) score++

  // 数字
  if (effectivePolicy.value.requiresNumber && /[0-9]/.test(password)) score++

  // 特殊字符
  if (effectivePolicy.value.requiresSymbol && /[^A-Za-z0-9]/.test(password)) score++

  // 额外加分项
  if (password.length >= 12) score++
  if (/[!@#$%^&*(),.?":{}|<>]/.test(password)) score++

  // 标准化为 0-4
  return Math.min(4, Math.floor(score / 2))
})

// 强度颜色类
const strengthColorClass = computed(() => {
  switch (strength.value) {
    case 1: return 'bg-red-500'
    case 2: return 'bg-orange-500'
    case 3: return 'bg-yellow-500'
    case 4: return 'bg-green-500'
    default: return 'bg-muted'
  }
})

// 强度文本
const strengthText = computed(() => {
  switch (strength.value) {
    case 1: return '弱'
    case 2: return '一般'
    case 3: return '强'
    case 4: return '非常强'
    default: return ''
  }
})

// 强度文本颜色类
const strengthTextClass = computed(() => {
  switch (strength.value) {
    case 1: return 'text-red-500 font-medium'
    case 2: return 'text-orange-500 font-medium'
    case 3: return 'text-yellow-600 font-medium'
    case 4: return 'text-green-600 font-medium'
    default: return 'text-muted-foreground'
  }
})

// 复杂度要求列表
const requirements = computed(() => {
  const policy = effectivePolicy.value
  const password = props.password

  return [
    {
      key: 'length',
      label: `至少 ${policy.minLength} 个字符`,
      met: password.length >= policy.minLength,
      hidden: false,
    },
    {
      key: 'upper',
      label: '包含大写字母 (A-Z)',
      met: /[A-Z]/.test(password),
      hidden: !policy.requiresUppercase,
    },
    {
      key: 'lower',
      label: '包含小写字母 (a-z)',
      met: /[a-z]/.test(password),
      hidden: !policy.requiresLowercase,
    },
    {
      key: 'number',
      label: '包含数字 (0-9)',
      met: /[0-9]/.test(password),
      hidden: !policy.requiresNumber,
    },
    {
      key: 'symbol',
      label: '包含特殊字符 (!@#$%...)',
      met: /[^A-Za-z0-9]/.test(password),
      hidden: !policy.requiresSymbol,
    },
  ]
})

// 过滤隐藏的要求
const visibleRequirements = computed(() => {
  return requirements.value.filter(r => !r.hidden)
})
</script>
