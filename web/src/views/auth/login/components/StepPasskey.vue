<template>
  <div class="space-y-6">
    <div class="text-center">
      <div class="w-16 h-16 bg-primary/10 rounded-full flex items-center justify-center mx-auto mb-4">
        <Key class="w-8 h-8 text-primary" />
      </div>
      <h2 class="text-xl font-semibold text-foreground">Passkey 登录</h2>
      <p class="text-sm text-muted-foreground mt-2">使用您的 Passkey 进行无密码登录</p>
    </div>

    <!-- 错误提示 -->
    <Alert v-if="error" variant="destructive" class="animate-in fade-in-0 slide-in-from-top-2 duration-200">
      <AlertCircle class="h-4 w-4" />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>

    <!-- Passkey 登录按钮 -->
    <Button
      class="w-full h-12 text-[15px] font-semibold rounded-xl bg-primary hover:bg-primary/90 text-primary-foreground shadow-sm shadow-primary/25 hover:shadow-md hover:shadow-primary/30 active:shadow-none transition-all duration-200 active:scale-[0.98] disabled:opacity-50 disabled:cursor-not-allowed"
      :disabled="loading"
      @click="authenticateWithPasskey"
    >
      <Loader2 v-if="loading" class="w-4 h-4 mr-2 animate-spin" />
      <Fingerprint v-else class="w-4 h-4 mr-2" />
      {{ loading ? '验证中...' : '使用 Passkey 验证' }}
    </Button>

    <!-- 使用密码登录 -->
    <div class="text-center text-sm">
      <button
        type="button"
        @click="$emit('use-password')"
        class="text-muted-foreground hover:text-foreground hover:underline transition-colors"
      >
        使用密码登录
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { Button } from '@/components/ui/button'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Key, Fingerprint, Loader2, AlertCircle } from 'lucide-vue-next'
import { mapError } from '@/api/shared/error-mapping'

const props = defineProps<{
  identity: string
  sessionToken?: string
}>()

const emit = defineEmits<{
  (e: 'success', data: { accessToken: string; refreshToken?: string }): void
  (e: 'use-password'): void
  (e: 'error', message: string): void
}>()

const loading = ref(false)
const error = ref<string | null>(null)

async function authenticateWithPasskey() {
  if (loading.value) return

  loading.value = true
  error.value = null

  try {
    // 1. 检查 WebAuthn 支持
    if (!window.PublicKeyCredential) {
      throw new Error('您的浏览器不支持 Passkey，请使用密码登录')
    }

    // 2. 检查平台认证器可用性
    const available = await PublicKeyCredential.isUserVerifyingPlatformAuthenticatorAvailable()
    if (!available) {
      throw new Error('您的设备不支持 Passkey，请使用密码登录')
    }

    // 3. 获取认证挑战
    const challengeResponse = await getPasskeyChallenge(props.identity)

    // 4. 执行 WebAuthn 认证
    const assertion = await startAuthentication(challengeResponse)

    // 5. 验证认证结果
    const verifyResponse = await verifyPasskey({
      identity: props.identity,
      session_token: props.sessionToken,
      assertion,
    })

    // 6. 处理登录成功
    if (verifyResponse.status === 'success' && verifyResponse.access_token) {
      emit('success', {
        accessToken: verifyResponse.access_token,
        refreshToken: verifyResponse.refresh_token,
      })
    } else {
      throw new Error('Passkey 验证失败')
    }
  } catch (err: unknown) {
    const mapped = mapError(err)
    error.value = mapped.message
    emit('error', mapped.message)
  } finally {
    loading.value = false
  }
}

// WebAuthn 认证流程
async function startAuthentication(options: PublicKeyCredentialRequestOptionsJSON): Promise<any> {
  const { startAuthentication } = await import('@simplewebauthn/browser')
  return startAuthentication(options)
}

// API 调用（这些函数需要对应的后端 API）
async function getPasskeyChallenge(identity: string): Promise<PublicKeyCredentialRequestOptionsJSON> {
  // TODO: 替换为实际的 API 调用
  const response = await fetch('/api/v1/auth/passkey/challenge', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ identity }),
  })
  if (!response.ok) {
    throw new Error('获取认证挑战失败')
  }
  return response.json()
}

async function verifyPasskey(data: {
  identity: string
  session_token?: string
  assertion: any
}): Promise<any> {
  // TODO: 替换为实际的 API 调用
  const response = await fetch('/api/v1/auth/passkey/verify', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(data),
  })
  if (!response.ok) {
    throw new Error('Passkey 验证失败')
  }
  return response.json()
}
</script>

<style scoped>
.animate-in {
  animation-duration: 200ms;
}
</style>
