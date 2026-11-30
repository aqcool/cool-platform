<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Loader2 } from 'lucide-vue-next'
import { oauthBind, oauthLogin } from '@/api/core/v1/auth'
import { authorizeConsole } from '@/router/console-login'

const route = useRoute()
const router = useRouter()

const error = ref(String(route.meta.consoleLoginError || ''))
const loading = ref(!error.value)

onMounted(async () => {
  if (error.value) return
  const provider = String(route.query.provider || '')
  const code = String(route.query.code || '')
  const state = String(route.query.state || '')
  const action = String(route.query.action || 'login')

  if (!provider || !code) {
    error.value = 'OAuth 回调参数缺失'
    loading.value = false
    return
  }

  try {
    const redirectUri = new URL('/auth/callback', window.location.origin)
    if (action === 'bind') {
      redirectUri.searchParams.set('action', 'bind')
    }

    const request = {
      provider,
      code,
      state,
      redirect_uri: redirectUri.toString(),
    }

    const response = action === 'bind'
      ? await oauthBind(request)
      : await oauthLogin(request)

    if (action === 'bind') {
      router.replace('/core/account?tab=binding')
      return
    }

    if (!response.bound || !response.access_token) {
      error.value = '第三方账号尚未完成绑定'
      loading.value = false
      return
    }

    await authorizeConsole(response.access_token)
  } catch (err: any) {
    error.value = err?.message || err?.error_description || '第三方登录失败'
    loading.value = false
  }
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-slate-50">
    <div class="w-full max-w-md rounded-2xl border bg-white p-8 text-center shadow-sm">
      <div v-if="loading" class="space-y-4">
        <Loader2 class="mx-auto h-8 w-8 animate-spin text-blue-600" />
        <h1 class="text-lg font-semibold text-slate-900">正在完成第三方登录</h1>
        <p class="text-sm text-slate-500">请稍候，正在同步账号信息。</p>
      </div>

      <div v-else class="space-y-4">
        <h1 class="text-lg font-semibold text-slate-900">登录失败</h1>
        <p class="text-sm text-red-500">{{ error }}</p>
        <button class="text-sm font-medium text-blue-600 hover:text-blue-700" @click="router.replace('/login')">
          返回登录页
        </button>
      </div>
    </div>
  </div>
</template>
