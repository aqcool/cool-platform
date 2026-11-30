import type { CaptchaChallengeData } from '@/types/captcha'

export type { CaptchaChallengeData, CaptchaPoint, CaptchaType } from '@/types/captcha'

export const CAPTCHA_STAGE_WIDTH = 300
export const CAPTCHA_STAGE_HEIGHT = 220

export function captchaStageWidth(data: CaptchaChallengeData) {
  return data.canvasWidth || CAPTCHA_STAGE_WIDTH
}

export function captchaStageHeight(data: CaptchaChallengeData) {
  return data.canvasHeight || CAPTCHA_STAGE_HEIGHT
}

export function clampCaptchaValue(value: number, min: number, max: number) {
  return Math.min(Math.max(value, min), max)
}
