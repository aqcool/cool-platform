import { ref } from 'vue'
import { GetActionCaptcha } from '@/api/core/v1/site'

const ACTION_TYPES = [
  'click',
  'chap_click',
  'slide',
  'slide_region',
  'rotate',
  'digit',
  'string',
  'math',
  'chinese',
] as const

export type CaptchaType = (typeof ACTION_TYPES)[number]

export interface CaptchaPayload {
  captchaType: string
  captchaKey: string
  captchaValue: string
}

export function useCaptcha() {
  const captchaType = ref<CaptchaType>('click')
  const captchaKey = ref('')
  const captchaValue = ref('')
  const showCaptchaModal = ref(false)
  const prefetchKey = ref('')
  const prefetchData = ref<Record<string, any>>({})
  const captchaVerified = ref(false)

  async function preloadCaptcha() {
    try {
      // 不指定类型，让后端决定验证码类型
      const resp = await GetActionCaptcha({ type: '' })
      // 使用后端返回的 captcha_type
      captchaType.value = resp.captcha_type as CaptchaType
      prefetchKey.value = resp.captcha_key
      prefetchData.value = {
        image: resp.captcha_image,
        thumb: resp.thumb,
        x: resp.x,
        y: resp.y,
        width: resp.width,
        height: resp.height,
        angle: resp.angle,
        thumbSize: resp.thumb_size,
      }
      return true
    } catch (error) {
      console.error('预加载验证码失败:', error)
      return false
    }
  }

  function handleCaptchaSuccess(payload: CaptchaPayload) {
    showCaptchaModal.value = false
    captchaType.value = payload.captchaType as CaptchaType
    captchaKey.value = payload.captchaKey
    captchaValue.value = payload.captchaValue
    captchaVerified.value = true
  }

  function resetCaptcha() {
    captchaKey.value = ''
    captchaValue.value = ''
    showCaptchaModal.value = false
    captchaVerified.value = false
  }

  return {
    captchaType,
    captchaKey,
    captchaValue,
    showCaptchaModal,
    prefetchKey,
    prefetchData,
    captchaVerified,
    preloadCaptcha,
    handleCaptchaSuccess,
    resetCaptcha,
  }
}
