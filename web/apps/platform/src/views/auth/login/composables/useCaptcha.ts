import { ref, type Ref } from 'vue'
import { GetActionCaptcha, toCaptchaChallengeData } from '@cool/api/polaris/v1/site'
import type { CaptchaType } from '@cool/api/polaris/v1/site'
import type { CaptchaChallengeData } from '@cool/ui/components/ui/captcha'

export interface CaptchaPayload {
  captchaType: string
  captchaKey: string
  captchaValue: string
}

export function useCaptcha(configCaptchaType: Ref<number | undefined>) {
  const captchaType = ref<CaptchaType>('click')
  const captchaKey = ref('')
  const captchaValue = ref('')
  const showCaptchaModal = ref(false)
  const prefetchKey = ref('')
  const prefetchData = ref<CaptchaChallengeData>({})
  async function preloadCaptcha() {
    try {
      const resp = await GetActionCaptcha({ configValue: configCaptchaType.value })
      captchaType.value = resp.captcha_type as CaptchaType
      prefetchKey.value = resp.captcha_key
      prefetchData.value = toCaptchaChallengeData(resp)
      return true
    } catch (error) {
      return false
    }
  }

  function handleCaptchaSuccess(payload: CaptchaPayload) {
    showCaptchaModal.value = false
    captchaType.value = payload.captchaType as CaptchaType
    captchaKey.value = payload.captchaKey
    captchaValue.value = payload.captchaValue
  }

  function resetCaptcha() {
    captchaKey.value = ''
    captchaValue.value = ''
    prefetchKey.value = ''
    prefetchData.value = {}
    showCaptchaModal.value = false
  }

  return {
    captchaType,
    captchaKey,
    captchaValue,
    showCaptchaModal,
    prefetchKey,
    prefetchData,
    preloadCaptcha,
    handleCaptchaSuccess,
    resetCaptcha,
  }
}
