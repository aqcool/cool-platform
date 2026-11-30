/**
 * Site API - 站点服务（验证码等）
 *
 * 接口状态：
 * - 已迁移至 /v1/captcha/* 标准 REST API
 */
import { coreAlova } from '@/api/shared/alova';

/**
 * 验证码响应
 */
export interface CaptchaResponse {
  captcha_key: string;
  captcha_type: string;
  captcha_image: string;
  thumb?: string;
  height?: number;
  width?: number;
  x?: number;
  y?: number;
  angle?: number;
  thumb_size?: number;
}

/**
 * 行为验证码类型
 */
export type CaptchaType =
  | 'digit'
  | 'string'
  | 'math'
  | 'chinese'
  | 'click'
  | 'chap_click'
  | 'slide'
  | 'slide_region'
  | 'rotate';

/**
 * 验证码类型枚举映射
 */
export const CaptchaTypeMap: Record<CaptchaType, number> = {
  digit: 1,
  string: 2,
  math: 3,
  chinese: 4,
  click: 5,
  chap_click: 6,
  slide: 7,
  slide_region: 8,
  rotate: 9,
};

/**
 * 获取验证码
 * POST /v1/captcha/generate
 */
export function GetCaptcha(params?: { type?: CaptchaType }) {
  return coreAlova.Post<CaptchaResponse>('/v1/captcha/generate', {
    captcha_type: params?.type ? CaptchaTypeMap[params.type] : undefined,
  });
}

/**
 * 获取行为验证码（别名，保持向后兼容）
 * POST /v1/captcha/generate
 */
export function GetActionCaptcha(params: { type?: CaptchaType }) {
  return coreAlova.Post<CaptchaResponse>('/v1/captcha/generate', {
    captcha_type: params?.type ? CaptchaTypeMap[params.type] : undefined,
  });
}

/**
 * 验证验证码
 * POST /v1/captcha/verify
 */
export function VerifyCaptcha(params: {
  captcha_type: CaptchaType;
  captcha_key: string;
  captcha_value: string;
}) {
  return coreAlova.Post<{ success: boolean }>('/v1/captcha/verify', params);
}

/**
 * 行为/基础验证码-统一校验（别名，保持向后兼容）
 * POST /v1/captcha/verify
 */
export function VerifyActionCaptcha(params: {
  type: CaptchaType;
  key: string;
  value: string | number;
}) {
  return coreAlova.Post<{ success: boolean }>('/v1/captcha/verify', {
    captcha_type: params.type,
    captcha_key: params.key,
    captcha_value: String(params.value),
  });
}

/**
 * 行为验证码-点选校验（已合并到统一校验接口）
 * @deprecated 使用 VerifyActionCaptcha 代替
 */
export function VerifyActionCaptchaClick(params: { key: string; dots: string }) {
  return VerifyActionCaptcha({
    type: 'click',
    key: params.key,
    value: params.dots,
  });
}

/**
 * 行为验证码-滑动校验（已合并到统一校验接口）
 * @deprecated 使用 VerifyActionCaptcha 代替
 */
export function VerifyActionCaptchaSlide(params: { key: string; point: string }) {
  return VerifyActionCaptcha({
    type: 'slide',
    key: params.key,
    value: params.point,
  });
}

/**
 * 行为验证码-旋转校验（已合并到统一校验接口）
 * @deprecated 使用 VerifyActionCaptcha 代替
 */
export function VerifyActionCaptchaRotate(params: { key: string; angle: number }) {
  return VerifyActionCaptcha({
    type: 'rotate',
    key: params.key,
    value: params.angle,
  });
}
