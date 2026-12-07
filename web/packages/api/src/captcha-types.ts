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
