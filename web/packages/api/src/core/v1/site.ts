/**
 * Site API - 站点服务（验证码等）
 *
 * 接口状态：
 * - 已迁移至 /v1/captcha/* 标准 REST API
 */
import { coreAlova } from '../../shared/alova';
import type { CaptchaResponse as CaptchaApiResponse } from '../../types/core/v1/captcha';
import type { CaptchaChallengeData, CaptchaType } from '../../captcha-types';

export type CaptchaResponse = CaptchaApiResponse;
export type { CaptchaType } from '../../captcha-types';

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

export const CaptchaTypeLabels: Record<CaptchaType, string> = {
  digit: '数字验证码',
  string: '字符验证码',
  math: '算数验证码',
  chinese: '中文验证码',
  click: '文字点选',
  chap_click: '图形点选',
  slide: '滑动拼图',
  slide_region: '区域滑动',
  rotate: '旋转验证码',
};

/** 配置中心：0 = 随机（对应 proto CAPTCHA_TYPE_UNSPECIFIED） */
export const CAPTCHA_CONFIG_RANDOM = 0;

export const CAPTCHA_TYPE_OPTIONS = [
  { value: CAPTCHA_CONFIG_RANDOM, label: '随机验证码', type: 'random' as const },
  ...(Object.keys(CaptchaTypeMap) as CaptchaType[]).map((type) => ({
    value: CaptchaTypeMap[type],
    label: CaptchaTypeLabels[type],
    type,
  })),
];

export function captchaTypeFromValue(value?: number | null): CaptchaType | undefined {
  if (value === undefined || value === null || value === CAPTCHA_CONFIG_RANDOM) {
    return undefined;
  }
  const matched = CAPTCHA_TYPE_OPTIONS.find((item) => item.value === value);
  if (!matched || matched.type === 'random') return undefined;
  return matched.type as CaptchaType;
}

export function captchaConfigToGenerateValue(value?: number | null): number | undefined {
  if (value === undefined || value === null) return undefined;
  return value;
}

export function toCaptchaChallengeData(resp: CaptchaResponse): CaptchaChallengeData {
  return {
    image: resp.captcha_image,
    thumb: resp.thumb,
    thumbX: resp.x,
    thumbY: resp.y,
    thumbWidth: resp.width,
    thumbHeight: resp.height,
    angle: resp.angle,
    thumbSize: resp.thumb_size,
    canvasWidth: resp.canvas_width,
    canvasHeight: resp.canvas_height,
    requiredPoints: resp.required_points,
  };
}

/**
 * 获取验证码
 * POST /v1/captcha/generate
 */
export function GetCaptcha(params?: { type?: CaptchaType; configValue?: number }) {
  const captcha_type =
    params?.configValue !== undefined
      ? captchaConfigToGenerateValue(params.configValue)
      : params?.type
        ? CaptchaTypeMap[params.type]
        : undefined;
  return coreAlova.Post<CaptchaResponse>(
    '/core/v1/captcha/generate',
    { captcha_type },
    { meta: { auth: 'none' } }
  );
}

/**
 * 获取行为验证码（别名，保持向后兼容）
 * POST /v1/captcha/generate
 */
export function GetActionCaptcha(params?: { type?: CaptchaType; configValue?: number }) {
  return GetCaptcha(params);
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
  return coreAlova.Post<{ success: boolean }>('/core/v1/captcha/verify', params, {
    meta: { auth: 'none' },
  });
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
  return coreAlova.Post<{ success: boolean }>(
    '/core/v1/captcha/verify',
    {
      captcha_type: params.type,
      captcha_key: params.key,
      captcha_value: String(params.value),
    },
    { meta: { auth: 'none' } }
  );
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
