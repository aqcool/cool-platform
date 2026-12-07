<template>
  <Captcha
    :type="props.type"
    :data="data"
    :loading="loading"
    :error="error"
    @refresh="fetchCaptcha"
    @complete="emitPass"
  />
</template>

<script lang="ts" setup>
import { ref } from 'vue'
import { toast } from 'vue-sonner'
import { GetActionCaptcha, toCaptchaChallengeData, type CaptchaType } from '@cool/api/polaris/v1/site'
import { Captcha, type CaptchaChallengeData } from '@cool/ui/components/ui/captcha'

interface Props {
  type?: CaptchaType
  enabled?: boolean
  prefetch?: {
    key?: string
    type?: CaptchaType
    data?: CaptchaChallengeData
  }
}

const props = withDefaults(defineProps<Props>(), {
  type: 'slide',
  enabled: true,
  prefetch: undefined,
})

const emit = defineEmits<{
  (e: 'pass', payload: { captchaType: string; captchaKey: string; captchaValue: string }): void
}>()

const key = ref('')
const loading = ref(false)
const error = ref('')
const data = ref<CaptchaChallengeData>({})

async function openCaptcha() {
  if (!props.enabled) return
  if (props.prefetch?.key && props.prefetch.type === props.type) {
    key.value = props.prefetch.key
    data.value = { ...props.prefetch.data }
    error.value = ''
    return
  }
  await fetchCaptcha()
}

async function preloadCaptcha() {
  if (!props.enabled) return
  await fetchCaptcha(false)
}

async function fetchCaptcha(showError = true) {
  if (loading.value) return
  loading.value = true
  key.value = ''
  data.value = {}
  error.value = ''
  try {
    const resp = await GetActionCaptcha({ type: props.type })
    key.value = resp.captcha_key
    data.value = toCaptchaChallengeData(resp)
  } catch {
    error.value = '验证码获取失败，请稍后重试'
    if (showError) toast.error(error.value)
  } finally {
    loading.value = false
  }
}

function emitPass(value: string) {
  if (!key.value) {
    toast.error('验证码尚未加载完成')
    return
  }
  emit('pass', {
    captchaType: props.type,
    captchaKey: key.value,
    captchaValue: value,
  })
}

defineExpose({ openCaptcha, preloadCaptcha, fetchCaptcha })
</script>
