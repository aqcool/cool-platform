<template>
  <div class="space-y-6">
    <div class="text-center">
      <p class="text-sm text-muted-foreground">
        账号: <span class="font-medium text-foreground">{{ displayIdentity }}</span>
      </p>
    </div>

    <!-- 密码错误提示 -->
    <Alert v-if="error" variant="destructive" class="animate-in fade-in-0 slide-in-from-top-2 duration-200">
      <AlertCircle class="h-4 w-4" />
      <AlertTitle>密码错误</AlertTitle>
      <AlertDescription>
        <template v-if="remainingAttempts !== undefined && remainingAttempts > 0">
          第 {{ failedAttempts }} 次失败，
          <span :class="{ 'text-destructive font-semibold': remainingAttempts <= 1 }">
            剩余 {{ remainingAttempts }} 次机会
          </span>
        </template>
        <template v-else-if="remainingAttempts === 0">
          账户已临时锁定，请稍后再试
        </template>
        <template v-else>
          {{ error }}
        </template>
      </AlertDescription>
    </Alert>

    <!-- 锁定提示 -->
    <Alert v-if="lockedMinutes" variant="destructive">
      <Lock class="h-4 w-4" />
      <AlertTitle>账户已锁定</AlertTitle>
      <AlertDescription>
        请在 {{ lockedMinutes }} 分钟后重试
      </AlertDescription>
    </Alert>

    <div class="space-y-2">
      <div class="flex justify-between items-center">
        <label class="text-sm font-medium leading-none text-foreground">
          密码
        </label>
        <button
          type="button"
          class="text-sm text-primary hover:text-primary/80 font-medium hover:underline transition-colors"
          @click="$emit('forgot-password')"
        >
          忘记密码？
        </button>
      </div>
      <Input
        ref="inputRef"
        v-model="modelValue"
        type="password"
        autocomplete="current-password"
        placeholder="请输入密码"
        :disabled="loading || lockedMinutes"
        @keyup.enter="!lockedMinutes && $emit('submit')"
      />
    </div>

    <div class="flex items-center space-x-2">
      <Checkbox id="remember-device" :checked="rememberDevice" @update:checked="$emit('update:rememberDevice', $event)" />
      <label for="remember-device" class="text-sm cursor-pointer select-none font-medium leading-none peer-disabled:cursor-not-allowed peer-disabled:opacity-70 text-muted-foreground">
        记住此设备（30天内免验证）
      </label>
    </div>

    <Button
      class="w-full h-12 text-[15px] font-semibold rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground shadow-sm shadow-primary/25 hover:shadow-md hover:shadow-primary/30 active:shadow-none transition-all duration-200 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
      :disabled="!modelValue || loading"
      @click="$emit('submit')"
    >
      <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
      {{ loading ? '登录中...' : '登录' }}
    </Button>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, nextTick, computed } from 'vue'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertTitle, AlertDescription } from '@/components/ui/alert'
import { Loader2, AlertCircle, Lock } from 'lucide-vue-next'
import type { MappedError } from '@/api/shared/error-mapping'

const props = defineProps<{
  displayIdentity: string
  rememberDevice: boolean
  loading: boolean
  error?: string | null
  mappedError?: MappedError | null
  failedAttempts?: number
  maxPasswordAttempts?: number
  lockedMinutes?: number
}>()

// 计算剩余次数
const remainingAttempts = computed(() => {
  if (props.maxPasswordAttempts && props.failedAttempts) {
    return props.maxPasswordAttempts - props.failedAttempts
  }
  return props.mappedError?.remainingAttempts
})

const modelValue = defineModel<string>({ required: true })
const inputRef = ref<HTMLInputElement | null>(null)

// 组件挂载时自动聚焦密码输入框
onMounted(() => {
  nextTick(() => {
    // Input 是 Vue 组件，需要通过 $el 访问原生 DOM 元素
    const el = inputRef.value?.$el as HTMLElement | undefined
    if (el?.tagName === 'INPUT') {
      (el as HTMLInputElement).focus()
    } else {
      // 如果 $el 不是 input，尝试查找内部的 input 元素
      el?.querySelector('input')?.focus()
    }
  })
})

defineEmits<{
  (e: 'update:rememberDevice', value: boolean): void
  (e: 'submit'): void
  (e: 'forgot-password'): void
}>()
</script>
