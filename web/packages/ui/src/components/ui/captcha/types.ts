export type CaptchaType =
  | 'digit'
  | 'string'
  | 'math'
  | 'chinese'
  | 'click'
  | 'chap_click'
  | 'slide'
  | 'slide_region'
  | 'rotate'

export interface CaptchaChallengeData {
  image?: string
  thumb?: string
  thumbX?: number
  thumbY?: number
  thumbWidth?: number
  thumbHeight?: number
  angle?: number
  thumbSize?: number
  canvasWidth?: number
  canvasHeight?: number
  requiredPoints?: number
}

export interface CaptchaPoint {
  x: number
  y: number
}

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
